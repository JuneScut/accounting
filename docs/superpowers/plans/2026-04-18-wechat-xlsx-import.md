# WeChat XLSX Import Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add WeChat payment `xlsx` bill import to the existing `/imports` workflow while preserving draft review, manual category selection, and root-category-only commit.

**Architecture:** Keep the current batch and draft-item model, add a dedicated `wechatxlsx` parser, and route uploads through a generic import entrypoint in the API service. The backend should convert both CMB PDF and WeChat XLSX parser outputs into one internal import item shape so preview, dedupe, category suggestion, edit, and commit logic stay shared.

**Tech Stack:** Go 1.20, stdlib `archive/zip` + `encoding/xml`, SQLite repositories, Next.js 15, React 19, Vitest

---

## File Structure

- Create: `apps/api/internal/importer/wechatxlsx/parser.go`
- Create: `apps/api/internal/importer/wechatxlsx/parser_test.go`
- Create: `apps/api/testdata/wechat-pay-statement-sample.xlsx`
- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/internal/service/import_service_test.go`
- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/internal/http/router.go`
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/web/lib/api.ts`
- Modify: `apps/web/components/imports/imports-page-client.tsx`
- Modify: `apps/web/tests/imports.test.tsx`

### Task 1: Add a WeChat XLSX parser with fixture-backed tests

**Files:**
- Create: `apps/api/internal/importer/wechatxlsx/parser.go`
- Create: `apps/api/internal/importer/wechatxlsx/parser_test.go`
- Create: `apps/api/testdata/wechat-pay-statement-sample.xlsx`

- [ ] **Step 1: Write the failing parser tests**

```go
package wechatxlsx

import (
	"path/filepath"
	"testing"
)

func TestParseFileExtractsMetadataAndMixedTransactionRows(t *testing.T) {
	statement, err := ParseFile(filepath.Join("..", "..", "..", "testdata", "wechat-pay-statement-sample.xlsx"))
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}

	if statement.Bank != "wechat" {
		t.Fatalf("expected bank wechat, got %q", statement.Bank)
	}
	if statement.PeriodStart != "2026-01-18" || statement.PeriodEnd != "2026-04-18" {
		t.Fatalf("expected parsed statement period, got %s to %s", statement.PeriodStart, statement.PeriodEnd)
	}
	if len(statement.Items) == 0 {
		t.Fatal("expected parsed rows")
	}

	var hasExpense bool
	var hasIncome bool
	var hasNeutral bool

	for _, item := range statement.Items {
		switch item.Direction {
		case "支出":
			hasExpense = true
		case "收入":
			hasIncome = true
		case "中性交易":
			hasNeutral = true
		}
		if item.TransactionID == "" {
			t.Fatalf("expected transaction id for row %+v", item)
		}
	}

	if !hasExpense || !hasIncome || !hasNeutral {
		t.Fatalf("expected mixed direction rows, got expense=%v income=%v neutral=%v", hasExpense, hasIncome, hasNeutral)
	}
}

func TestParseFileRejectsUnexpectedHeaderLayout(t *testing.T) {
	if _, err := parseWorksheetRows([][]string{
		{"不是", "微信", "账单"},
		{"1", "2", "3"},
	}); err == nil {
		t.Fatal("expected unsupported header error")
	}
}
```

- [ ] **Step 2: Run the parser tests to verify they fail**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/importer/wechatxlsx -run 'TestParseFile|TestParseFileRejectsUnexpectedHeaderLayout' -count=1
```

Expected: FAIL because `ParseFile` and `parseWorksheetRows` do not exist yet.

- [ ] **Step 3: Add the XLSX fixture and minimal parser implementation**

Copy the reviewed sample file into repo testdata:

```bash
cp /Users/ellilachen/Downloads/微信支付账单流水文件\(20260118-20260418\)——【解压密码可在微信支付公众号查看】.xlsx \
  /Users/ellilachen/githubProject/accounting/apps/api/testdata/wechat-pay-statement-sample.xlsx
```

Implement parser types and ZIP/XML decoding:

```go
package wechatxlsx

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Statement struct {
	Bank        string
	PeriodStart string
	PeriodEnd   string
	Items       []Item
}

type Item struct {
	Sequence      int
	OccurredAt    time.Time
	Date          string
	Type          string
	Counterparty  string
	Product       string
	Direction     string
	Amount        float64
	PaymentMethod string
	Status        string
	TransactionID string
	MerchantID    string
	Remark        string
}

func ParseFile(path string) (Statement, error) {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return Statement{}, err
	}
	defer reader.Close()

	sharedStrings, err := readSharedStrings(reader.File)
	if err != nil {
		return Statement{}, err
	}

	rows, err := readSheetRows(reader.File, "xl/worksheets/sheet1.xml", sharedStrings)
	if err != nil {
		return Statement{}, err
	}

	return parseWorksheetRows(rows)
}

func parseWorksheetRows(rows [][]string) (Statement, error) {
	headerIndex := findHeaderRow(rows)
	if headerIndex == -1 {
		return Statement{}, errors.New("unsupported wechat statement layout")
	}

	statement := Statement{Bank: "wechat"}
	if start, end, ok := extractPeriod(rows[:headerIndex]); ok {
		statement.PeriodStart = start
		statement.PeriodEnd = end
	}

	columnIndex := buildColumnIndex(rows[headerIndex])
	for _, row := range rows[headerIndex+1:] {
		item, ok, err := parseItemRow(row, columnIndex)
		if err != nil {
			return Statement{}, err
		}
		if !ok {
			continue
		}
		item.Sequence = len(statement.Items) + 1
		statement.Items = append(statement.Items, item)
	}

	if statement.PeriodStart == "" || statement.PeriodEnd == "" || len(statement.Items) == 0 {
		return Statement{}, errors.New("unsupported wechat statement layout")
	}
	return statement, nil
}

func parseItemRow(row []string, columns map[string]int) (Item, bool, error) {
	transactionTime := valueAt(row, columns, "交易时间")
	transactionType := valueAt(row, columns, "交易类型")
	transactionID := valueAt(row, columns, "交易单号")
	if strings.TrimSpace(transactionTime) == "" || strings.TrimSpace(transactionType) == "" || strings.TrimSpace(transactionID) == "" {
		return Item{}, false, nil
	}

	occurredAt, err := time.ParseInLocation("2006-01-02 15:04:05", transactionTime, time.Local)
	if err != nil {
		return Item{}, false, fmt.Errorf("parse wechat transaction time %q: %w", transactionTime, err)
	}

	amount, err := strconv.ParseFloat(strings.TrimPrefix(strings.ReplaceAll(valueAt(row, columns, "金额(元)"), ",", ""), "¥"), 64)
	if err != nil {
		return Item{}, false, fmt.Errorf("parse wechat amount: %w", err)
	}

	return Item{
		OccurredAt:    occurredAt,
		Date:          occurredAt.Format("2006-01-02"),
		Type:          transactionType,
		Counterparty:  normalizeSlashValue(valueAt(row, columns, "交易对方")),
		Product:       normalizeSlashValue(valueAt(row, columns, "商品")),
		Direction:     valueAt(row, columns, "收/支"),
		Amount:        amount,
		PaymentMethod: normalizeSlashValue(valueAt(row, columns, "支付方式")),
		Status:        normalizeSlashValue(valueAt(row, columns, "当前状态")),
		TransactionID: transactionID,
		MerchantID:    normalizeSlashValue(valueAt(row, columns, "商户单号")),
		Remark:        normalizeSlashValue(valueAt(row, columns, "备注")),
	}, true, nil
}

var expectedHeaders = []string{
	"交易时间", "交易类型", "交易对方", "商品", "收/支", "金额(元)", "支付方式", "当前状态", "交易单号", "商户单号", "备注",
}

func findHeaderRow(rows [][]string) int {
	for rowIndex, row := range rows {
		columnIndex := buildColumnIndex(row)
		matched := true
		for _, header := range expectedHeaders {
			if _, ok := columnIndex[header]; !ok {
				matched = false
				break
			}
		}
		if matched {
			return rowIndex
		}
	}
	return -1
}

func extractPeriod(rows [][]string) (string, string, bool) {
	periodPattern := regexp.MustCompile(`(\d{4})年(\d{1,2})月(\d{1,2})日[-至](\d{4})年(\d{1,2})月(\d{1,2})日`)
	for _, row := range rows {
		for _, cell := range row {
			match := periodPattern.FindStringSubmatch(strings.ReplaceAll(cell, " ", ""))
			if len(match) != 7 {
				continue
			}
			start := fmt.Sprintf("%s-%02s-%02s", match[1], match[2], match[3])
			end := fmt.Sprintf("%s-%02s-%02s", match[4], match[5], match[6])
			return start, end, true
		}
	}
	return "", "", false
}

func buildColumnIndex(row []string) map[string]int {
	index := make(map[string]int, len(row))
	for column, value := range row {
		index[strings.TrimSpace(value)] = column
	}
	return index
}

func valueAt(row []string, columns map[string]int, key string) string {
	position, ok := columns[key]
	if !ok || position >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[position])
}

func normalizeSlashValue(value string) string {
	if trimmed := strings.TrimSpace(value); trimmed == "/" {
		return ""
	}
	return strings.TrimSpace(value)
}
```

- [ ] **Step 4: Re-run the parser tests**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/importer/wechatxlsx -run 'TestParseFile|TestParseFileRejectsUnexpectedHeaderLayout' -count=1
```

Expected: PASS, with the parser extracting the sample bill period and mixed `收入` / `支出` / `中性交易` rows.

- [ ] **Step 5: Commit the parser slice**

```bash
cd /Users/ellilachen/githubProject/accounting
git add apps/api/internal/importer/wechatxlsx/parser.go apps/api/internal/importer/wechatxlsx/parser_test.go apps/api/testdata/wechat-pay-statement-sample.xlsx
git commit -m "feat: add wechat xlsx statement parser"
```

### Task 2: Generalize backend import service and preserve shared draft flow

**Files:**
- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/internal/service/import_service_test.go`

- [ ] **Step 1: Write failing service tests for WeChat defaults and WeChat fingerprints**

```go
func TestPreviewStatementItemSupportsWechatTransferAndIncomeDefaults(t *testing.T) {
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

	neutralItem, counters, err := svc.previewStatementItem(ctx, 1, parsedImportItem{
		Source:        "wechat",
		Date:          "2026-04-01",
		Amount:        88,
		Summary:       "信用卡还款",
		Counterparty:  "招商银行信用卡",
		Direction:     "中性交易",
		ExternalRef:   "wechat:credit-card-001",
		TransactionID: "4200000000001",
	}, categoryMap)
	if err != nil {
		t.Fatalf("preview neutral item: %v", err)
	}
	if neutralItem.Status != "ready" {
		t.Fatalf("expected neutral item ready, got %q", neutralItem.Status)
	}
	if neutralItem.CategoryID == nil {
		t.Fatal("expected root category suggestion for neutral item")
	}
	if counters != (importCounters{}) {
		t.Fatalf("expected no counters for ready neutral item, got %+v", counters)
	}

	incomeItem, _, err := svc.previewStatementItem(ctx, 1, parsedImportItem{
		Source:        "wechat",
		Date:          "2026-04-02",
		Amount:        66,
		Summary:       "二维码收款",
		Counterparty:  "朋友A",
		Direction:     "收入",
		ExternalRef:   "wechat:incoming-001",
		TransactionID: "4200000000002",
	})
	if err != nil {
		t.Fatalf("preview income item: %v", err)
	}
	if incomeItem.Status != "ready" {
		t.Fatalf("expected income item ready, got %q", incomeItem.Status)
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
```

- [ ] **Step 2: Run the focused service tests to verify they fail**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/service -run 'TestPreviewStatementItemSupportsWechatTransferAndIncomeDefaults|TestBuildFingerprintPrefersWechatTransactionID' -count=1
```

Expected: FAIL because `parsedImportItem` and WeChat default mapping do not exist yet.

- [ ] **Step 3: Refactor the service to accept both CMB and WeChat parser outputs**

Introduce a shared internal item shape and a generic upload entrypoint:

```go
type parsedImportStatement struct {
	Bank        string
	AccountMask string
	PeriodStart string
	PeriodEnd   string
	Items       []parsedImportItem
}

type parsedImportItem struct {
	Source        string
	Sequence      int
	Date          string
	Amount        float64
	Summary       string
	Counterparty  string
	Direction     string
	TransactionID string
	ExternalRef   string
}

func (s *ImportService) ImportStatementFile(ctx context.Context, header *multipart.FileHeader, file multipart.File) (domain.ImportBatch, error) {
	if header == nil || file == nil {
		return domain.ImportBatch{}, errors.New("missing uploaded file")
	}

	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".pdf":
		statement, err := parseCMBUpload(file)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		return s.importParsedStatement(ctx, filepath.Base(header.Filename), statement)
	case ".xlsx":
		statement, err := parseWechatUpload(file)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		return s.importParsedStatement(ctx, filepath.Base(header.Filename), statement)
	default:
		return domain.ImportBatch{}, errors.New("unsupported import file type")
	}
}

func (s *ImportService) ImportCMBPDF(ctx context.Context, header *multipart.FileHeader, file multipart.File) (domain.ImportBatch, error) {
	if header == nil || file == nil {
		return domain.ImportBatch{}, errors.New("missing uploaded file")
	}
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
		return domain.ImportBatch{}, errors.New("only pdf files are supported")
	}
	return s.ImportStatementFile(ctx, header, file)
}

func parseCMBUpload(file multipart.File) (parsedImportStatement, error) {
	tempFile, err := os.CreateTemp("", "cmb-statement-*.pdf")
	if err != nil {
		return parsedImportStatement{}, err
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := tempFile.ReadFrom(file); err != nil {
		return parsedImportStatement{}, err
	}

	statement, err := cmb.ParseFile(tempFile.Name())
	if err != nil {
		return parsedImportStatement{}, err
	}

	items := make([]parsedImportItem, 0, len(statement.Items))
	for _, item := range statement.Items {
		items = append(items, parsedImportItem{
			Source:       "cmb",
			Sequence:     item.Sequence,
			Date:         item.Date,
			Amount:       item.Amount,
			Summary:      item.Summary,
			Counterparty: item.Counterparty,
		})
	}

	return parsedImportStatement{
		Bank:        statement.Bank,
		AccountMask: statement.AccountMask,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Items:       items,
	}, nil
}

func parseWechatUpload(file multipart.File) (parsedImportStatement, error) {
	tempFile, err := os.CreateTemp("", "wechat-statement-*.xlsx")
	if err != nil {
		return parsedImportStatement{}, err
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := tempFile.ReadFrom(file); err != nil {
		return parsedImportStatement{}, err
	}

	statement, err := wechatxlsx.ParseFile(tempFile.Name())
	if err != nil {
		return parsedImportStatement{}, err
	}

	items := make([]parsedImportItem, 0, len(statement.Items))
	for _, item := range statement.Items {
		items = append(items, parsedImportItem{
			Source:        "wechat",
			Sequence:      item.Sequence,
			Date:          item.Date,
			Amount:        item.Amount,
			Summary:       item.Type,
			Counterparty:  item.Counterparty,
			Direction:     item.Direction,
			TransactionID: item.TransactionID,
			ExternalRef:   "wechat:" + item.TransactionID,
		})
	}

	return parsedImportStatement{
		Bank:        statement.Bank,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Items:       items,
	}, nil
}
```

Move batch creation and preview logic behind the new shared item type:

```go
func (s *ImportService) importParsedStatement(ctx context.Context, fileName string, statement parsedImportStatement) (domain.ImportBatch, error) {
	categoryMap, err := s.loadImportCategories(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	batch, err := s.importRepo.CreateBatch(ctx, domain.ImportBatch{
		FileName:    fileName,
		Bank:        statement.Bank,
		AccountMask: statement.AccountMask,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Status:      "draft",
	})
	if err != nil {
		return domain.ImportBatch{}, err
	}

	for _, item := range statement.Items {
		batchItem, counters, err := s.previewStatementItem(ctx, batch.ID, item, categoryMap)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		if _, err := s.importRepo.CreateItem(ctx, batchItem); err != nil {
			return domain.ImportBatch{}, err
		}
		batch.ImportedCount += counters.imported
		batch.SkippedWealthCount += counters.skippedWealth
		batch.SkippedDuplicateCount += counters.skippedDuplicate
		batch.SkippedUnmappedCount += counters.skippedUnmapped
		batch.MatchedRefundReversalCount += counters.matchedRefundReversal
		batch.ImportedUnmatchedRefundCount += counters.importedUnmatchedRefund
	}

	if err := s.importRepo.UpdateBatch(ctx, batch); err != nil {
		return domain.ImportBatch{}, err
	}
	return s.importRepo.GetBatch(ctx, batch.ID)
}
```

Update defaults and fingerprints so WeChat rules work without breaking CMB:

```go
func buildFingerprint(item parsedImportItem) string {
	if item.Source == "wechat" && strings.TrimSpace(item.TransactionID) != "" {
		sum := sha1.Sum([]byte("wechat:" + strings.TrimSpace(item.TransactionID)))
		return hex.EncodeToString(sum[:])
	}

	normalized := strings.Join([]string{
		item.Date,
		fmt.Sprintf("%.2f", item.Amount),
		normalizeText(item.Summary),
		normalizeText(item.Counterparty),
	}, "|")
	sum := sha1.Sum([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

func resolveDefaultCategoryTarget(item parsedImportItem, lookup map[string]domain.Category) (categoryTargets, bool) {
	switch item.Source {
	case "wechat":
		return resolveWechatCategoryTarget(item, lookup)
	default:
		return resolveCMBCategoryTarget(item, lookup)
	}
}
```

Use WeChat heuristics that preserve manual review:

```go
func resolveWechatCategoryTarget(item parsedImportItem, lookup map[string]domain.Category) (categoryTargets, bool) {
	switch {
	case item.Direction == "中性交易" && strings.Contains(item.Summary, "信用卡还款"):
		return targetFromNames(lookup, "transfer", "还款", "还款-信用卡")
	case item.Direction == "中性交易" && (strings.Contains(item.Summary, "零钱通") || strings.Contains(item.Summary, "转账")):
		return targetFromNames(lookup, "transfer", "账户互转", "")
	case item.Direction == "收入" && strings.Contains(item.Summary, "二维码收款"):
		return targetFromNames(lookup, "income", "转账收入", "转账收入-收款到账")
	case item.Direction == "收入" && strings.Contains(item.Summary, "红包"):
		return targetFromNames(lookup, "income", "红包", "红包-微信红包")
	case item.Direction == "支出" && isWechatRefundSummary(item.Summary):
		return targetFromNames(lookup, "income", "银行账单收入", "退款")
	case item.Direction == "支出":
		return targetFromNames(lookup, "expense", "银行账单支出", "消费")
	case item.Direction == "收入":
		return targetFromNames(lookup, "income", "银行账单收入", "")
	default:
		return categoryTargets{}, false
	}
}

func resolveCMBCategoryTarget(item parsedImportItem, lookup map[string]domain.Category) (categoryTargets, bool) {
	switch item.Summary {
	case "代发工资":
		return targetFromNames(lookup, "income", "银行账单收入", "代发工资")
	case "汇入汇款":
		return targetFromNames(lookup, "income", "银行账单收入", "汇入汇款")
	case "快捷退款", "退款":
		target, ok := targetFromNames(lookup, "income", "银行账单收入", item.Summary)
		target.transactionType = "refund"
		return target, ok
	case "账户结息":
		return targetFromNames(lookup, "income", "银行账单收入", "账户结息")
	case "快捷支付", "消费", "一网通支付", "转账汇款", "信用卡还款":
		return targetFromNames(lookup, "expense", "银行账单支出", item.Summary)
	default:
		return categoryTargets{}, false
	}
}

func targetFromNames(lookup map[string]domain.Category, categoryType string, rootName string, childName string) (categoryTargets, bool) {
	root, rootOK := lookup[categoryType+":"+rootName]
	if !rootOK {
		return categoryTargets{}, false
	}

	target := categoryTargets{
		categoryID:      root.ID,
		transactionType: categoryType,
	}
	if childName == "" {
		return target, true
	}

	child, childOK := lookup[categoryType+":"+childName]
	if !childOK {
		return categoryTargets{}, false
	}
	target.subcategoryID = child.ID
	return target, true
}

func isWechatRefundSummary(summary string) bool {
	return strings.Contains(summary, "退款")
}
```

- [ ] **Step 4: Re-run the service tests**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/service -run 'TestPreviewStatementItemSupportsWechatTransferAndIncomeDefaults|TestBuildFingerprintPrefersWechatTransactionID|TestPreviewStatementItemSupportsCreditCardExpenseAndRefundTypes' -count=1
```

Expected: PASS, with old CMB preview behavior unchanged and new WeChat defaults covered.

- [ ] **Step 5: Commit the service refactor**

```bash
cd /Users/ellilachen/githubProject/accounting
git add apps/api/internal/service/import_service.go apps/api/internal/service/import_service_test.go
git commit -m "feat: generalize import service for wechat uploads"
```

### Task 3: Expose a generic upload endpoint and cover the API flow end to end

**Files:**
- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/internal/http/router.go`
- Modify: `apps/api/tests/imports_api_test.go`

- [ ] **Step 1: Write failing API tests for `/api/imports/upload` with WeChat XLSX**

```go
func TestImportUploadAcceptsWechatXLSXAndCreatesDraftBatch(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	resp := testutil.PostMultipartFile(
		t,
		server.URL+"/api/imports/upload",
		"file",
		filepath.Join("..", "testdata", "wechat-pay-statement-sample.xlsx"),
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	if batch.Bank != "wechat" {
		t.Fatalf("expected bank wechat, got %q", batch.Bank)
	}
	if batch.Status != "draft" {
		t.Fatalf("expected draft batch, got %q", batch.Status)
	}
	if len(batch.Items) == 0 {
		t.Fatal("expected imported draft items")
	}

	var hasNeutral bool
	for _, item := range batch.Items {
		if item.Status == "ready" && item.CategoryID != nil {
			hasNeutral = true
			break
		}
	}
	if !hasNeutral {
		t.Fatal("expected at least one ready wechat item with a default category")
	}
}

func TestImportUploadRejectsUnsupportedExtensions(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	filePath := filepath.Join(t.TempDir(), "unsupported.txt")
	if err := os.WriteFile(filePath, []byte("not a statement"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	resp := testutil.PostMultipartFile(t, server.URL+"/api/imports/upload", "file", filePath)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, resp.StatusCode, testutil.Body(t, resp))
	}
}
```

- [ ] **Step 2: Run the API tests to verify they fail**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportUploadAcceptsWechatXLSXAndCreatesDraftBatch|TestImportUploadRejectsUnsupportedExtensions' -count=1
```

Expected: FAIL because `/api/imports/upload` is not registered yet.

- [ ] **Step 3: Add the generic handler and keep `/api/imports/pdf` for compatibility**

Add a new handler method that both routes can share:

```go
func (h *ImportHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "missing uploaded file")
		return
	}
	defer file.Close()

	batch, err := h.service.ImportStatementFile(r.Context(), header, file)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sql.ErrNoRows) ||
			err.Error() == "missing uploaded file" ||
			err.Error() == "unsupported import file type" {
			status = http.StatusBadRequest
		}
		respond.Error(w, status, err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, batch)
}

func (h *ImportHandler) HandlePDFImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	h.HandleUpload(w, r)
}
```

Register the new route:

```go
mux.HandleFunc("/api/imports/pdf", importHandler.HandlePDFImport)
mux.HandleFunc("/api/imports/upload", importHandler.HandleUpload)
mux.HandleFunc("/api/imports", importHandler.HandleCollection)
```

- [ ] **Step 4: Re-run the API tests and the existing import API coverage**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportUploadAcceptsWechatXLSXAndCreatesDraftBatch|TestImportUploadRejectsUnsupportedExtensions|TestImportPDFCreatesDraftAndCommitsTransactions|TestImportBatchItemCanBeEditedAndDeletedBeforeCommit|TestImportBatchItemCategorySelectionAllowsRootOnlyCommit' -count=1
```

Expected: PASS, confirming the new generic route works and the existing PDF workflow still passes.

- [ ] **Step 5: Commit the API slice**

```bash
cd /Users/ellilachen/githubProject/accounting
git add apps/api/internal/handler/imports.go apps/api/internal/http/router.go apps/api/tests/imports_api_test.go
git commit -m "feat: add generic import upload endpoint"
```

### Task 4: Update the `/imports` UI to upload XLSX and show WeChat batches

**Files:**
- Modify: `apps/web/lib/api.ts`
- Modify: `apps/web/components/imports/imports-page-client.tsx`
- Modify: `apps/web/tests/imports.test.tsx`

- [ ] **Step 1: Write failing UI tests for XLSX upload and WeChat batch labels**

```tsx
it("uploads an xlsx file through the generic import endpoint", async () => {
  const user = userEvent.setup();
  render(await ImportsPage());

  const file = new File(["xlsx"], "wechat-bill.xlsx", {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  });

  await user.upload(screen.getByLabelText("选择账单文件"), file);
  await user.click(screen.getByRole("button", { name: "开始导入" }));

  await waitFor(() => {
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/imports/upload",
      expect.objectContaining({ method: "POST" }),
    );
  });
});

it("renders wechat as a visible batch source", async () => {
  render(
    await ImportsPage({
      searchParams: Promise.resolve({}),
    }),
  );

  expect(screen.getByText("来源：微信支付")).toBeInTheDocument();
});
```

- [ ] **Step 2: Run the UI tests to verify they fail**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: FAIL because the upload label and endpoint still mention PDF only.

- [ ] **Step 3: Switch the client API and upload affordance to the generic import flow**

Update the API helper:

```ts
export async function uploadImportFileRequest(file: File) {
  const formData = new FormData();
  formData.append("file", file);

  const response = await fetch(buildApiUrl("/api/imports/upload"), {
    method: "POST",
    body: formData,
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }

  return (await response.json()) as ApiImportBatch;
}
```

Update the page copy, accepted MIME types, and source badge:

```tsx
function batchSourceLabel(bank: ApiImportBatch["bank"]) {
  switch (bank) {
    case "wechat":
      return "微信支付";
    case "cmb":
      return "招商银行";
    default:
      return bank;
  }
}

<p>支持招商银行 PDF 和微信支付 XLSX。上传后先进入草稿批次，再手动修正分类与摘要。</p>

<label className="imports-file-field">
  <span>选择账单文件</span>
  <input
    aria-label="选择账单文件"
    type="file"
    accept="application/pdf,.xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
    onChange={(event) => {
      setSelectedFile(event.target.files?.[0] ?? null);
    }}
  />
</label>

<p className="imports-batch-source">来源：{batchSourceLabel(batch.bank)}</p>
```

Use the new request helper in `handleUpload`:

```tsx
const createdBatch = await uploadImportFileRequest(selectedFile);
```

- [ ] **Step 4: Re-run the UI tests**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: PASS, with the upload control accepting `.xlsx` and the list rendering `来源：微信支付`.

- [ ] **Step 5: Commit the web slice**

```bash
cd /Users/ellilachen/githubProject/accounting
git add apps/web/lib/api.ts apps/web/components/imports/imports-page-client.tsx apps/web/tests/imports.test.tsx
git commit -m "feat: support xlsx uploads on imports page"
```

### Task 5: Final verification pass

**Files:**
- Modify: `apps/api/internal/importer/wechatxlsx/parser.go`
- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/web/components/imports/imports-page-client.tsx`
- Modify: `apps/web/tests/imports.test.tsx`

- [ ] **Step 1: Run backend verification**

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./internal/importer/wechatxlsx ./internal/service ./tests -count=1
```

Expected: PASS.

- [ ] **Step 2: Run frontend verification**

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: PASS.

- [ ] **Step 3: Smoke-check both upload routes still behave as intended**

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportPDFCreatesDraftAndCommitsTransactions|TestImportUploadAcceptsWechatXLSXAndCreatesDraftBatch' -count=1
```

Expected: PASS, confirming old `/api/imports/pdf` and new `/api/imports/upload` coexist cleanly.

- [ ] **Step 4: Commit any last verification-only fixes**

```bash
cd /Users/ellilachen/githubProject/accounting
git add apps/api apps/web
git commit -m "test: verify wechat xlsx import flow"
```

## Self-Review

- Spec coverage: parser, generic upload route, `/imports` UI update, draft retention of `中性交易`, root-category commit, and tests are all mapped to Tasks 1-5.
- Placeholder scan: no `TODO`, `TBD`, or hand-wavy “handle later” instructions remain.
- Type consistency: the plan consistently uses `parsedImportStatement` / `parsedImportItem` as the shared service shape and keeps WeChat transaction-id dedupe inside `buildFingerprint`.
