package service

import (
	"context"
	"path/filepath"
	"testing"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
)

func TestPreviewStatementItemSupportsCreditCardExpenseAndRefundTypes(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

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

	expenseItem, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
		Source:       "cmb",
		Sequence:     1,
		Date:         "2026-03-09",
		Amount:       303,
		Summary:      "消费",
		Counterparty: "支付宝-杭州星界品牌运营管理有限公司",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview expense item: %v", err)
	}
	if expenseItem.Status != "ready" {
		t.Fatalf("expected expense item status ready, got %q", expenseItem.Status)
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters for ready expense item, got %+v", counters)
	}

	refundItem, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
		Source:       "cmb",
		Sequence:     2,
		Date:         "2026-03-10",
		Amount:       -1871.40,
		Summary:      "退款",
		Counterparty: "支付宝-耐克商业（中国）有限公司",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview refund item: %v", err)
	}
	if refundItem.Status != "ready_refund" {
		t.Fatalf("expected refund item status ready_refund, got %q", refundItem.Status)
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters for ready refund item, got %+v", counters)
	}

	unmappedItem, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
		Source:       "cmb",
		Sequence:     3,
		Date:         "2026-03-04",
		Amount:       -8059.67,
		Summary:      "还款",
		Counterparty: "手机银行还款",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview repayment item: %v", err)
	}
	if unmappedItem.Status != "skipped_unmapped" {
		t.Fatalf("expected repayment item status skipped_unmapped, got %q", unmappedItem.Status)
	}
	if unmappedItem.Reason != "暂不支持的信用卡交易类型：还款" {
		t.Fatalf("expected repayment item reason to explain unsupported type, got %q", unmappedItem.Reason)
	}
	if counters != (importCounters{skippedUnmapped: 1}) {
		t.Fatalf("expected skipped unmapped counter for repayment item, got %+v", counters)
	}
}

func TestPreviewStatementItemSupportsWechatTransferAndIncomeDefaults(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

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

	neutralItem, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
		Source:        "wechat",
		Sequence:      1,
		Date:          "2026-04-01",
		Amount:        88,
		Summary:       "信用卡还款",
		Counterparty:  "招商银行信用卡",
		Direction:     "中性交易",
		TransactionID: "4200000000001",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview neutral item: %v", err)
	}
	if neutralItem.Status != "ready" {
		t.Fatalf("expected neutral item status ready, got %q", neutralItem.Status)
	}
	if neutralItem.CategoryID == nil {
		t.Fatal("expected root category suggestion for neutral item")
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters for ready neutral item, got %+v", counters)
	}

	incomeItem, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
		Source:        "wechat",
		Sequence:      2,
		Date:          "2026-04-02",
		Amount:        66,
		Summary:       "二维码收款",
		Counterparty:  "朋友A",
		Direction:     "收入",
		TransactionID: "4200000000002",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview income item: %v", err)
	}
	if incomeItem.Status != "ready" {
		t.Fatalf("expected income item status ready, got %q", incomeItem.Status)
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters for ready income item, got %+v", counters)
	}
}

func TestPreviewStatementItemUsesCounterpartyKeywordForCMBExpenseRootCategory(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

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

	item, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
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
	if root.ParentID != nil {
		t.Fatalf("expected suggested category to be root, got child category %+v", root)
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
	t.Cleanup(func() {
		_ = db.Close()
	})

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

	item, counters, err := svc.previewStatementItem(ctx, 1, 1, parsedImportItem{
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
	if root.ParentID != nil {
		t.Fatalf("expected suggested category to be root, got child category %+v", root)
	}
	if item.SubcategoryID != nil {
		t.Fatalf("expected no subcategory, got %+v", item.SubcategoryID)
	}
}

func TestGetBatchNormalizesLegacyRootOnlyCategoryStoredAsChild(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := sqlite.SeedDefaults(db); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}

	svc := NewImportService(db)
	ctx := context.Background()

	categoriesByID, err := svc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}

	var restaurantRoot domain.Category
	var restaurantChild domain.Category
	for _, category := range categoriesByID {
		if category.Type != "expense" || category.Name != "餐饮" {
			continue
		}
		if category.ParentID == nil {
			restaurantRoot = category
			continue
		}
		restaurantChild = category
	}
	if restaurantRoot.ID == 0 || restaurantChild.ID == 0 {
		t.Fatalf("expected both restaurant root and same-name child, got root=%+v child=%+v", restaurantRoot, restaurantChild)
	}

	batch, err := svc.importRepo.CreateBatch(ctx, domain.ImportBatch{
		UserID:      1,
		FileName:    "legacy-wechat.xlsx",
		Bank:        "wechat",
		PeriodStart: "2026-04-01",
		PeriodEnd:   "2026-04-30",
		Status:      "draft",
	})
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}

	legacyCategoryID := restaurantChild.ID
	created, err := svc.importRepo.CreateItem(ctx, domain.ImportBatchItem{
		BatchID:      batch.ID,
		Sequence:     1,
		EntryDate:    "2026-04-18",
		Amount:       26.7,
		Summary:      "商户消费",
		Counterparty: "美团",
		CategoryID:   &legacyCategoryID,
		Status:       "ready",
	})
	if err != nil {
		t.Fatalf("create legacy item: %v", err)
	}

	loadedBatch, err := svc.GetBatch(ctx, 1, batch.ID)
	if err != nil {
		t.Fatalf("get batch: %v", err)
	}
	if len(loadedBatch.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(loadedBatch.Items))
	}

	normalized := loadedBatch.Items[0]
	if normalized.CategoryID == nil || *normalized.CategoryID != restaurantRoot.ID {
		t.Fatalf("expected normalized root category id %d, got %+v", restaurantRoot.ID, normalized.CategoryID)
	}
	if normalized.SubcategoryID != nil {
		t.Fatalf("expected no subcategory after normalization, got %+v", normalized.SubcategoryID)
	}

	reloadedBatch, err := svc.importRepo.GetBatch(ctx, 1, batch.ID)
	if err != nil {
		t.Fatalf("reload batch: %v", err)
	}
	if len(reloadedBatch.Items) != 1 {
		t.Fatalf("expected 1 item after reload, got %d", len(reloadedBatch.Items))
	}
	if reloadedBatch.Items[0].CategoryID == nil || *reloadedBatch.Items[0].CategoryID != restaurantRoot.ID {
		t.Fatalf("expected persisted normalized root category id %d, got %+v", restaurantRoot.ID, reloadedBatch.Items[0].CategoryID)
	}
	if reloadedBatch.Items[0].ID != created.ID {
		t.Fatalf("expected same item id %d after normalization, got %d", created.ID, reloadedBatch.Items[0].ID)
	}
}

func TestBuildFingerprintPrefersWechatTransactionID(t *testing.T) {
	first := buildFingerprint(parsedImportItem{
		Source:        "wechat",
		Date:          "2026-04-01",
		Amount:        100,
		Summary:       "商户消费",
		Counterparty:  "商户A",
		TransactionID: "4200000000123456789",
	})
	second := buildFingerprint(parsedImportItem{
		Source:        "wechat",
		Date:          "2026-04-01",
		Amount:        100,
		Summary:       "商户消费-已改名",
		Counterparty:  "商户B",
		TransactionID: "4200000000123456789",
	})

	if first != second {
		t.Fatalf("expected transaction-id based fingerprint, got %q and %q", first, second)
	}
}
