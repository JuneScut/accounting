package service

import (
	"bytes"
	"context"
	"errors"
	"log"
	"path/filepath"
	"strings"
	"testing"

	"accounting/apps/api/internal/classifier"
	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
)

type mockClassifier struct {
	requests []classifier.Request
	results  []classifier.Result
	err      error
}

func (m *mockClassifier) Classify(ctx context.Context, request classifier.Request) ([]classifier.Result, error) {
	m.requests = append(m.requests, request)
	if m.err != nil {
		return nil, m.err
	}
	return m.results, nil
}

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
	if expenseItem.Status != "skipped_unmapped" {
		t.Fatalf("expected expense item status skipped_unmapped without LLM, got %q", expenseItem.Status)
	}
	if expenseItem.CategoryID != nil || expenseItem.SubcategoryID != nil {
		t.Fatalf("expected no local category fallback, got %+v", expenseItem)
	}
	if counters != (importCounters{skippedUnmapped: 1}) {
		t.Fatalf("expected skipped unmapped counter for ambiguous expense item, got %+v", counters)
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

func TestImportParsedStatementUsesLLMClassifierForAmbiguousCMBExpense(t *testing.T) {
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

	ctx := context.Background()

	baseSvc := NewImportService(db)
	categoriesByID, err := baseSvc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}
	restaurantRoot, coffeeChild := findCategoryPair(t, categoriesByID, "餐饮", "餐饮-咖啡", "expense")
	mock := &mockClassifier{
		results: []classifier.Result{
			{
				ItemKey:       "1",
				Type:          "expense",
				CategoryID:    &restaurantRoot.ID,
				SubcategoryID: &coffeeChild.ID,
				Confidence:    0.9,
				Reason:        "咖啡消费",
			},
		},
	}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)

	batch, err := svc.importParsedStatement(ctx, 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{
			{
				Source:       "cmb",
				Sequence:     1,
				Date:         "2026-03-02",
				Amount:       -26.5,
				Summary:      "快捷支付",
				Counterparty: "星巴克",
			},
		},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 1 {
		t.Fatalf("expected one classifier request, got %d", len(mock.requests))
	}
	if len(mock.requests[0].Categories) == 0 {
		t.Fatal("expected active categories in classifier request")
	}
	if len(mock.requests[0].Items) != 1 {
		t.Fatalf("expected one classifier item, got %+v", mock.requests[0].Items)
	}
	if mock.requests[0].Items[0].Counterparty != "星巴克" {
		t.Fatalf("expected counterparty in classifier request, got %+v", mock.requests[0].Items[0])
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	item := batch.Items[0]
	if item.Status != "ready" {
		t.Fatalf("expected ready item, got %q", item.Status)
	}
	if item.CategoryID == nil || *item.CategoryID != restaurantRoot.ID {
		t.Fatalf("expected category %d, got %+v", restaurantRoot.ID, item.CategoryID)
	}
	if item.SubcategoryID == nil || *item.SubcategoryID != coffeeChild.ID {
		t.Fatalf("expected subcategory %d, got %+v", coffeeChild.ID, item.SubcategoryID)
	}
}

func TestImportParsedStatementMarksAmbiguousExpenseUnmappedWhenLLMFails(t *testing.T) {
	var logOutput bytes.Buffer
	previousLogOutput := log.Writer()
	log.SetOutput(&logOutput)
	t.Cleanup(func() {
		log.SetOutput(previousLogOutput)
	})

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

	mock := &mockClassifier{err: errors.New("llm unavailable")}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(context.Background(), 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{
			{
				Source:       "cmb",
				Sequence:     1,
				Date:         "2026-03-02",
				Amount:       -88,
				Summary:      "快捷支付",
				Counterparty: "拼多多商家",
			},
		},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 1 {
		t.Fatalf("expected one classifier request, got %d", len(mock.requests))
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	item := batch.Items[0]
	if item.Status != "skipped_unmapped" {
		t.Fatalf("expected skipped_unmapped without LLM result, got %q", item.Status)
	}
	if item.CategoryID != nil || item.SubcategoryID != nil {
		t.Fatalf("expected no hardcoded category fallback, got %+v", item)
	}
	if !strings.Contains(logOutput.String(), "LLM classification failed") || !strings.Contains(logOutput.String(), "llm unavailable") {
		t.Fatalf("expected classifier failure in logs, got %q", logOutput.String())
	}
}

func TestImportParsedStatementDoesNotCallLLMForStrongSemanticRefund(t *testing.T) {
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

	mock := &mockClassifier{}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(context.Background(), 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{
			{
				Source:       "cmb",
				Sequence:     1,
				Date:         "2026-03-02",
				Amount:       -26.5,
				Summary:      "退款",
				Counterparty: "星巴克",
			},
		},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 0 {
		t.Fatalf("expected no classifier request for refund, got %d", len(mock.requests))
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	item := batch.Items[0]
	if item.Status != "ready_refund" {
		t.Fatalf("expected ready_refund, got %q", item.Status)
	}
	if item.CategoryID == nil {
		t.Fatal("expected deterministic refund category")
	}
}

func TestImportParsedStatementDoesNotCallLLMForCMBCreditCardRepayment(t *testing.T) {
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

	ctx := context.Background()
	baseSvc := NewImportService(db)
	categoriesByID, err := baseSvc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}
	repaymentRoot, repaymentChild := findCategoryPair(t, categoriesByID, "还款", "还款-信用卡", "transfer")

	mock := &mockClassifier{}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(ctx, 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{
			{
				Source:       "cmb",
				Sequence:     1,
				Date:         "2026-03-02",
				Amount:       -1000,
				Summary:      "信用卡还款",
				Counterparty: "招商银行信用卡",
			},
		},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 0 {
		t.Fatalf("expected no classifier request for credit card repayment, got %d", len(mock.requests))
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	item := batch.Items[0]
	if item.Status != "ready" {
		t.Fatalf("expected ready item, got %q", item.Status)
	}
	if item.CategoryID == nil || *item.CategoryID != repaymentRoot.ID {
		t.Fatalf("expected repayment category %d, got %+v", repaymentRoot.ID, item.CategoryID)
	}
	if item.SubcategoryID == nil || *item.SubcategoryID != repaymentChild.ID {
		t.Fatalf("expected repayment subcategory %d, got %+v", repaymentChild.ID, item.SubcategoryID)
	}
}

func TestImportParsedStatementRejectsEntireLLMBatchForInvalidResponseShape(t *testing.T) {
	tests := []struct {
		name    string
		results func(categoryID int64) []classifier.Result
	}{
		{
			name: "unknown item key",
			results: func(categoryID int64) []classifier.Result {
				return []classifier.Result{
					{ItemKey: "1", Type: "expense", CategoryID: &categoryID, Confidence: 0.9},
					{ItemKey: "unexpected", Type: "expense", CategoryID: &categoryID, Confidence: 0.9},
				}
			},
		},
		{
			name: "duplicate item key",
			results: func(categoryID int64) []classifier.Result {
				return []classifier.Result{
					{ItemKey: "1", Type: "expense", CategoryID: &categoryID, Confidence: 0.9},
					{ItemKey: "1", Type: "expense", CategoryID: &categoryID, Confidence: 0.9},
				}
			},
		},
		{
			name: "missing item key",
			results: func(categoryID int64) []classifier.Result {
				return []classifier.Result{}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

			ctx := context.Background()
			baseSvc := NewImportService(db)
			categoriesByID, err := baseSvc.loadCategoryLookup(ctx)
			if err != nil {
				t.Fatalf("load categories by id: %v", err)
			}
			restaurantRoot, _ := findCategoryPair(t, categoriesByID, "餐饮", "", "expense")

			mock := &mockClassifier{results: tt.results(restaurantRoot.ID)}
			svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
			batch, err := svc.importParsedStatement(ctx, 1, "statement.pdf", parsedImportStatement{
				Bank:        "cmb",
				AccountMask: "1234****5678",
				PeriodStart: "2026-03-01",
				PeriodEnd:   "2026-03-31",
				Items: []parsedImportItem{
					{
						Source:       "cmb",
						Sequence:     1,
						Date:         "2026-03-02",
						Amount:       -26.5,
						Summary:      "快捷支付",
						Counterparty: "星巴克",
					},
				},
			})
			if err != nil {
				t.Fatalf("import parsed statement: %v", err)
			}
			if len(batch.Items) != 1 {
				t.Fatalf("expected one batch item, got %d", len(batch.Items))
			}
			item := batch.Items[0]
			if item.Status != "skipped_unmapped" {
				t.Fatalf("expected skipped_unmapped for invalid LLM batch response, got %q", item.Status)
			}
			if item.CategoryID != nil || item.SubcategoryID != nil {
				t.Fatalf("expected invalid batch response to reject valid-looking result, got %+v", item)
			}
		})
	}
}

func TestImportParsedStatementUsesLLMClassifierForAmbiguousWechatExpense(t *testing.T) {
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

	ctx := context.Background()
	baseSvc := NewImportService(db)
	categoriesByID, err := baseSvc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}
	restaurantRoot, _ := findCategoryPair(t, categoriesByID, "餐饮", "", "expense")
	mock := &mockClassifier{
		results: []classifier.Result{
			{
				ItemKey:    "1",
				Type:       "expense",
				CategoryID: &restaurantRoot.ID,
				Confidence: 0.88,
				Reason:     "外卖消费",
			},
		},
	}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(ctx, 1, "wechat.xlsx", parsedImportStatement{
		Bank:        "wechat",
		PeriodStart: "2026-04-01",
		PeriodEnd:   "2026-04-30",
		Items: []parsedImportItem{
			{
				Source:        "wechat",
				Sequence:      1,
				Date:          "2026-04-20",
				Amount:        45,
				Summary:       "商户消费",
				Counterparty:  "美团",
				Direction:     "支出",
				TransactionID: "4200000000999",
			},
		},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 1 {
		t.Fatalf("expected one classifier request, got %d", len(mock.requests))
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	item := batch.Items[0]
	if item.Status != "ready" {
		t.Fatalf("expected ready item, got %q", item.Status)
	}
	if item.CategoryID == nil || *item.CategoryID != restaurantRoot.ID {
		t.Fatalf("expected category %d, got %+v", restaurantRoot.ID, item.CategoryID)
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

func findCategoryPair(t *testing.T, categories map[int64]domain.Category, rootName string, childName string, categoryType string) (domain.Category, domain.Category) {
	t.Helper()

	var root domain.Category
	for _, category := range categories {
		if category.Name == rootName && category.Type == categoryType && category.ParentID == nil {
			root = category
			break
		}
	}
	if root.ID == 0 {
		t.Fatalf("missing root category %s/%s", categoryType, rootName)
	}
	if childName == "" {
		return root, domain.Category{}
	}

	for _, category := range categories {
		if category.Name == childName && category.Type == categoryType && category.ParentID != nil && *category.ParentID == root.ID {
			return root, category
		}
	}

	t.Fatalf("missing child category %s/%s under %s", categoryType, childName, rootName)
	return domain.Category{}, domain.Category{}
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
