# Import Merchant Default Category Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Improve import draft default category suggestions so `counterparty` values containing `拼多多` map to root category `购物`, and `美团` maps to root category `餐饮`.

**Architecture:** Keep the change entirely inside the API import service's default category suggestion path. Add a small merchant-keyword helper that returns root-only expense targets, call it after existing strong semantic rules and before generic expense fallbacks, and cover both CMB and WeChat import sources with focused service tests.

**Tech Stack:** Go, SQLite seed defaults, existing import service tests

---

## File Structure

- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/internal/service/import_service_test.go`

### Task 1: Add failing tests for merchant-keyword root suggestions

**Files:**
- Modify: `apps/api/internal/service/import_service_test.go`

- [ ] **Step 1: Write the failing service tests**

Add two focused tests after the existing preview tests:

```go
func TestPreviewStatementItemUsesCounterpartyKeywordForCMBExpenseRootCategory(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := sqlite.SeedDefaults(db); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}

	svc := NewImportService(db)
	ctx := context.Background()

	categoryMap, err := svc.loadImportCategories(ctx)
	if err != nil {
		t.Fatalf("load import categories: %v", err)
	}
	categoriesByID, err := svc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}

	item, counters, err := svc.previewStatementItem(ctx, 1, parsedImportItem{
		Source:       "cmb",
		Sequence:     1,
		Date:         "2026-04-20",
		Amount:       88,
		Summary:      "快捷支付",
		Counterparty: "拼多多商家",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview item: %v", err)
	}
	if item.Status != "ready" {
		t.Fatalf("expected ready item, got %q", item.Status)
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters, got %+v", counters)
	}
	if item.CategoryID == nil {
		t.Fatal("expected root category suggestion")
	}

	root := categoriesByID[*item.CategoryID]
	if root.Name != "购物" {
		t.Fatalf("expected root category 购物, got %q", root.Name)
	}
	if item.SubcategoryID != nil {
		t.Fatalf("expected no subcategory, got %+v", item.SubcategoryID)
	}
}

func TestPreviewStatementItemUsesCounterpartyKeywordForWechatExpenseRootCategory(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := sqlite.SeedDefaults(db); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}

	svc := NewImportService(db)
	ctx := context.Background()

	categoryMap, err := svc.loadImportCategories(ctx)
	if err != nil {
		t.Fatalf("load import categories: %v", err)
	}
	categoriesByID, err := svc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}

	item, counters, err := svc.previewStatementItem(ctx, 1, parsedImportItem{
		Source:        "wechat",
		Sequence:      1,
		Date:          "2026-04-20",
		Amount:        45,
		Summary:       "商户消费",
		Counterparty:  "美团",
		Direction:     "支出",
		TransactionID: "4200000000999",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview item: %v", err)
	}
	if item.Status != "ready" {
		t.Fatalf("expected ready item, got %q", item.Status)
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters, got %+v", counters)
	}
	if item.CategoryID == nil {
		t.Fatal("expected root category suggestion")
	}

	root := categoriesByID[*item.CategoryID]
	if root.Name != "餐饮" {
		t.Fatalf("expected root category 餐饮, got %q", root.Name)
	}
	if item.SubcategoryID != nil {
		t.Fatalf("expected no subcategory, got %+v", item.SubcategoryID)
	}
}
```

- [ ] **Step 2: Run the focused service tests and verify they fail**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/service -run 'TestPreviewStatementItemUsesCounterpartyKeywordForCMBExpenseRootCategory|TestPreviewStatementItemUsesCounterpartyKeywordForWechatExpenseRootCategory' -count=1
```

Expected: FAIL because the current default suggestion logic ignores `counterparty` keywords and still falls back to generic `银行账单支出`.

### Task 2: Implement merchant-keyword root-category rules

**Files:**
- Modify: `apps/api/internal/service/import_service.go`

- [ ] **Step 1: Add a reusable merchant-keyword helper**

Add a helper near the other target resolution helpers:

```go
func resolveMerchantKeywordExpenseTarget(item parsedImportItem, categoryLookup map[string]domain.Category) (categoryTargets, bool) {
	counterparty := strings.TrimSpace(item.Counterparty)

	switch {
	case strings.Contains(counterparty, "拼多多"):
		return targetFromNames(categoryLookup, "expense", "购物", "", "expense")
	case strings.Contains(counterparty, "美团"):
		return targetFromNames(categoryLookup, "expense", "餐饮", "", "expense")
	default:
		return categoryTargets{}, false
	}
}
```

The empty child name is intentional so the result stays on the root category.

- [ ] **Step 2: Call the helper from CMB default suggestion after strong semantic matches**

Update `resolveCMBCategoryTarget` so generic expense summaries defer to merchant keywords before falling back:

```go
func resolveCMBCategoryTarget(item parsedImportItem, categoryLookup map[string]domain.Category) (categoryTargets, bool) {
	switch item.Summary {
	case "代发工资":
		return targetFromNames(categoryLookup, "income", "银行账单收入", "代发工资", "income")
	case "汇入汇款":
		return targetFromNames(categoryLookup, "income", "银行账单收入", "汇入汇款", "income")
	case "快捷退款", "退款":
		return targetFromNames(categoryLookup, "income", "银行账单收入", item.Summary, "refund")
	case "账户结息":
		return targetFromNames(categoryLookup, "income", "银行账单收入", "账户结息", "income")
	case "快捷支付", "消费", "一网通支付", "转账汇款", "信用卡还款":
		if target, ok := resolveMerchantKeywordExpenseTarget(item, categoryLookup); ok {
			return target, true
		}
		return targetFromNames(categoryLookup, "expense", "银行账单支出", item.Summary, "expense")
	default:
		return categoryTargets{}, false
	}
}
```

- [ ] **Step 3: Call the helper from WeChat default suggestion after existing high-priority semantic rules**

Update `resolveWeChatCategoryTarget` so `退款` / `还款` / `零钱通` / `收款` / `红包` still win, then merchant keywords are checked before generic expense fallbacks:

```go
func resolveWeChatCategoryTarget(item parsedImportItem, categoryLookup map[string]domain.Category) (categoryTargets, bool) {
	switch {
	case isWeChatRefundSummary(item.Summary):
		return targetFromNames(categoryLookup, "income", "银行账单收入", "退款", "refund")
	case strings.Contains(item.Summary, "信用卡还款"):
		return targetFromNames(categoryLookup, "transfer", "还款", "还款-信用卡", "transfer")
	case strings.Contains(item.Summary, "零钱通"):
		return targetFromNames(categoryLookup, "transfer", "账户互转", "账户互转-平台账户", "transfer")
	case strings.Contains(item.Summary, "二维码收款"):
		return targetFromNames(categoryLookup, "income", "转账收入", "转账收入-收款到账", "income")
	case strings.Contains(item.Summary, "转账") && item.Direction == "收入":
		return targetFromNames(categoryLookup, "income", "转账收入", "转账收入-他人转入", "income")
	case strings.Contains(item.Summary, "群收款"):
		return targetFromNames(categoryLookup, "transfer", "收款", "收款-个人往来", "transfer")
	case strings.Contains(item.Summary, "红包") && item.Direction == "收入":
		return targetFromNames(categoryLookup, "income", "红包", "红包-微信红包", "income")
	case item.Direction == "中性交易":
		return targetFromNames(categoryLookup, "transfer", "账户互转", "", "transfer")
	case item.Direction == "收入":
		return targetFromNames(categoryLookup, "income", "银行账单收入", "", "income")
	case item.Direction == "支出":
		if target, ok := resolveMerchantKeywordExpenseTarget(item, categoryLookup); ok {
			return target, true
		}
		return targetFromNames(categoryLookup, "expense", "银行账单支出", "消费", "expense")
	default:
		switch {
		case strings.Contains(item.Summary, "付款"):
			if target, ok := resolveMerchantKeywordExpenseTarget(item, categoryLookup); ok {
				return target, true
			}
			return targetFromNames(categoryLookup, "expense", "银行账单支出", "消费", "expense")
		case strings.Contains(item.Summary, "收款"):
			return targetFromNames(categoryLookup, "income", "转账收入", "转账收入-收款到账", "income")
		default:
			return categoryTargets{}, false
		}
	}
}
```

- [ ] **Step 4: Run the focused service tests again and verify they pass**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/service -run 'TestPreviewStatementItemUsesCounterpartyKeywordForCMBExpenseRootCategory|TestPreviewStatementItemUsesCounterpartyKeywordForWechatExpenseRootCategory' -count=1
```

Expected: PASS. `拼多多` defaults to root `购物`, and `美团` defaults to root `餐饮`, with no subcategory selected.

### Task 3: Run broader regression checks for existing import suggestion behavior

**Files:**
- Modify: `apps/api/internal/service/import_service_test.go`

- [ ] **Step 1: Run the existing import service test suite**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/service -count=1
```

Expected: PASS. Existing refund, transfer, and generic import suggestion behaviors remain intact.

- [ ] **Step 2: Review behavior against the spec**

Check these points explicitly:

```text
- 拼多多 命中一级分类 购物
- 美团 命中一级分类 餐饮
- subcategoryId remains nil for both rules
- refund / credit-card-repayment / 零钱通 rules still win when applicable
- no frontend or schema changes were introduced
```

- [ ] **Step 3: Commit if this is running in a git workspace**

If the workspace is actually a git repo, run:

```bash
git add apps/api/internal/service/import_service.go apps/api/internal/service/import_service_test.go
git commit -m "feat: improve import merchant default categories"
```

If not in a git workspace, skip this step and note that commit was intentionally not attempted.
