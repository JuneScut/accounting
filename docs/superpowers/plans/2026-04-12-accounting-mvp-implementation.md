# Accounting MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the first runnable version of the accounting app with a Go API, SQLite persistence, a mobile-first Next.js H5 frontend, manual bookkeeping, reporting, and a review-first PDF import flow.

**Architecture:** Implement this as two applications in one workspace: `apps/api` for the Go service and `apps/web` for the Next.js frontend. Deliver the work in vertical slices so the system becomes usable early: first boot the stack, then add categories and manual transactions, then reports, then the PDF import review flow.

**Tech Stack:** Go 1.24+, Chi, `database/sql`, SQLite, Next.js, TypeScript, Tailwind CSS, Vitest, React Testing Library, Playwright

---

## File Structure

### Backend

- Create: `apps/api/go.mod` — module definition
- Create: `apps/api/cmd/server/main.go` — API entrypoint and HTTP server boot
- Create: `apps/api/internal/config/config.go` — environment parsing and defaults
- Create: `apps/api/internal/http/router.go` — route registration and middleware wiring
- Create: `apps/api/internal/http/respond.go` — JSON response helpers
- Create: `apps/api/internal/domain/category.go` — category model and validation helpers
- Create: `apps/api/internal/domain/transaction.go` — transaction model and validation helpers
- Create: `apps/api/internal/domain/report.go` — report DTOs
- Create: `apps/api/internal/domain/imports.go` — import batch and candidate DTOs
- Create: `apps/api/internal/repository/sqlite/db.go` — SQLite connection factory
- Create: `apps/api/internal/repository/sqlite/migrations.go` — schema creation
- Create: `apps/api/internal/repository/sqlite/category_repository.go` — category persistence
- Create: `apps/api/internal/repository/sqlite/transaction_repository.go` — transaction persistence and filters
- Create: `apps/api/internal/repository/sqlite/report_repository.go` — SQL aggregations
- Create: `apps/api/internal/repository/sqlite/import_repository.go` — import batch and candidate persistence
- Create: `apps/api/internal/service/category_service.go` — category business rules
- Create: `apps/api/internal/service/transaction_service.go` — transaction business rules
- Create: `apps/api/internal/service/report_service.go` — report orchestration
- Create: `apps/api/internal/service/import_service.go` — upload, parse, review, confirm orchestration
- Create: `apps/api/internal/importer/parser.go` — text extraction abstraction and line parsing entrypoint
- Create: `apps/api/internal/importer/rules.go` — refund and category suggestion rules
- Create: `apps/api/internal/handler/categories.go` — category endpoints
- Create: `apps/api/internal/handler/transactions.go` — transaction endpoints
- Create: `apps/api/internal/handler/reports.go` — report endpoints
- Create: `apps/api/internal/handler/imports.go` — import endpoints
- Create: `apps/api/internal/testutil/http.go` — API test helpers
- Create: `apps/api/internal/testutil/sqlite.go` — temp DB helpers
- Create: `apps/api/tests/categories_api_test.go` — category integration tests
- Create: `apps/api/tests/transactions_api_test.go` — transaction integration tests
- Create: `apps/api/tests/reports_api_test.go` — report integration tests
- Create: `apps/api/tests/imports_api_test.go` — import flow integration tests
- Create: `apps/api/tests/import_rules_test.go` — parser and rule unit tests

### Frontend

- Create: `apps/web/package.json` — frontend scripts and dependencies
- Create: `apps/web/next.config.ts` — Next.js config
- Create: `apps/web/tsconfig.json` — TS config
- Create: `apps/web/postcss.config.js` — Tailwind postcss config
- Create: `apps/web/tailwind.config.ts` — theme tokens
- Create: `apps/web/app/layout.tsx` — root layout
- Create: `apps/web/app/globals.css` — shared tokens and visual system
- Create: `apps/web/app/page.tsx` — dashboard page
- Create: `apps/web/app/transactions/page.tsx` — transaction list page
- Create: `apps/web/app/reports/page.tsx` — reports page
- Create: `apps/web/app/imports/page.tsx` — import review page
- Create: `apps/web/components/shell/mobile-shell.tsx` — page shell and sticky navigation
- Create: `apps/web/components/dashboard/summary-cards.tsx` — dashboard totals
- Create: `apps/web/components/dashboard/category-overview.tsx` — category overview widget
- Create: `apps/web/components/transactions/transaction-form.tsx` — manual bookkeeping form
- Create: `apps/web/components/transactions/transaction-list.tsx` — transaction list UI
- Create: `apps/web/components/reports/trend-chart.tsx` — trend chart
- Create: `apps/web/components/reports/category-chart.tsx` — category chart
- Create: `apps/web/components/imports/import-upload.tsx` — PDF upload form
- Create: `apps/web/components/imports/candidate-review-list.tsx` — review list
- Create: `apps/web/lib/api.ts` — fetch client
- Create: `apps/web/lib/types.ts` — shared frontend DTOs
- Create: `apps/web/lib/format.ts` — money and date helpers
- Create: `apps/web/lib/mock-data.ts` — fallback fixtures for tests/stories
- Create: `apps/web/tests/dashboard.test.tsx` — dashboard UI tests
- Create: `apps/web/tests/transactions.test.tsx` — bookkeeping UI tests
- Create: `apps/web/tests/reports.test.tsx` — report UI tests
- Create: `apps/web/tests/imports.test.tsx` — import review UI tests
- Create: `apps/web/e2e/manual-bookkeeping.spec.ts` — end-to-end happy path

### Workspace

- Create: `Makefile` — shared dev, test, and run commands
- Create: `README.md` — setup and run instructions
- Create: `.gitignore` — Node, Go, SQLite, uploads, and test artifacts

### Scope Note

The design spec spans two subsystems, but they are tightly coupled around a single shared API contract. This plan keeps them in one document and delivers them in vertical slices so each completed task is runnable and testable.

### Task 1: Bootstrap The Monorepo And Shared Tooling

**Files:**
- Create: `Makefile`
- Create: `README.md`
- Create: `.gitignore`
- Create: `apps/api/go.mod`
- Create: `apps/web/package.json`
- Create: `apps/web/tsconfig.json`
- Create: `apps/web/next.config.ts`
- Create: `apps/web/postcss.config.js`
- Create: `apps/web/tailwind.config.ts`

- [ ] **Step 1: Write the failing workspace smoke test checklist**

Use this checklist as the first failing target:

```text
1. `make test-api` should fail because the API module does not exist yet.
2. `npm run test --prefix apps/web` should fail because the frontend app does not exist yet.
```

- [ ] **Step 2: Run the commands to verify the workspace is not bootstrapped**

Run: `make test-api`
Expected: FAIL with "No rule to make target `test-api`" or missing file output

Run: `npm run test --prefix apps/web`
Expected: FAIL with missing `package.json`

- [ ] **Step 3: Add the minimal workspace files**

```make
test-api:
	cd apps/api && go test ./...

test-web:
	cd apps/web && npm test

dev-api:
	cd apps/api && go run ./cmd/server

dev-web:
	cd apps/web && npm run dev
```

```gitignore
node_modules
.next
dist
coverage
*.db
*.sqlite
uploads
```

```json
{
  "name": "accounting-web",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "test": "vitest run"
  }
}
```

```go
module accounting/apps/api

go 1.24
```

- [ ] **Step 4: Run the workspace smoke commands again**

Run: `make test-api`
Expected: PASS or `go test` output with `[no test files]`

Run: `npm run test --prefix apps/web`
Expected: PASS with zero test files or a clean Vitest run

### Task 2: Stand Up The Go API With Health Check And SQLite Boot

**Files:**
- Create: `apps/api/cmd/server/main.go`
- Create: `apps/api/internal/config/config.go`
- Create: `apps/api/internal/http/router.go`
- Create: `apps/api/internal/http/respond.go`
- Create: `apps/api/internal/repository/sqlite/db.go`
- Create: `apps/api/internal/repository/sqlite/migrations.go`
- Test: `apps/api/tests/health_api_test.go`

- [ ] **Step 1: Write the failing health endpoint test**

```go
func TestHealthEndpointReturnsOK(t *testing.T) {
	server := testutil.NewServer(t)

	resp := testutil.Get(t, server.URL+"/api/health")

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.JSONEq(t, `{"status":"ok"}`, testutil.Body(t, resp))
}
```

- [ ] **Step 2: Run the test to verify it fails for the right reason**

Run: `cd apps/api && go test ./tests -run TestHealthEndpointReturnsOK -v`
Expected: FAIL because the route or server constructor does not exist

- [ ] **Step 3: Add the minimal HTTP server and schema bootstrap**

```go
func main() {
	cfg := config.Load()
	db := sqlite.Open(cfg.DatabasePath)
	sqlite.MustMigrate(db)

	server := &http.Server{
		Addr:    cfg.Address,
		Handler: httpserver.NewRouter(db),
	}

	log.Fatal(server.ListenAndServe())
}
```

```go
func NewRouter(db *sql.DB) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return r
}
```

- [ ] **Step 4: Re-run the health test**

Run: `cd apps/api && go test ./tests -run TestHealthEndpointReturnsOK -v`
Expected: PASS

- [ ] **Step 5: Verify the whole API module still passes**

Run: `cd apps/api && go test ./...`
Expected: PASS

### Task 3: Create Categories Schema And CRUD API

**Files:**
- Create: `apps/api/internal/domain/category.go`
- Create: `apps/api/internal/repository/sqlite/category_repository.go`
- Create: `apps/api/internal/service/category_service.go`
- Create: `apps/api/internal/handler/categories.go`
- Test: `apps/api/tests/categories_api_test.go`

- [ ] **Step 1: Write the failing category CRUD test**

```go
func TestCategoryCRUD(t *testing.T) {
	server := testutil.NewServer(t)

	created := testutil.PostJSON[Category](t, server.URL+"/api/categories", `{
	  "name":"餐饮",
	  "type":"expense"
	}`)
	require.Equal(t, "餐饮", created.Name)

	list := testutil.GetJSON[[]Category](t, server.URL+"/api/categories")
	require.Len(t, list, 1)
	require.Equal(t, "expense", list[0].Type)
}
```

- [ ] **Step 2: Run the category test and confirm it fails**

Run: `cd apps/api && go test ./tests -run TestCategoryCRUD -v`
Expected: FAIL because the category types, routes, or tables are missing

- [ ] **Step 3: Implement the category slice**

```go
type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	ParentID  *int64 `json:"parentId,omitempty"`
	SortOrder int    `json:"sortOrder"`
	IsActive  bool   `json:"isActive"`
}
```

```go
func (h *CategoryHandler) Register(r chi.Router) {
	r.Get("/api/categories", h.List)
	r.Post("/api/categories", h.Create)
	r.Patch("/api/categories/{id}", h.Update)
}
```

- [ ] **Step 4: Re-run the category test**

Run: `cd apps/api && go test ./tests -run TestCategoryCRUD -v`
Expected: PASS

- [ ] **Step 5: Run all API tests**

Run: `cd apps/api && go test ./...`
Expected: PASS

### Task 4: Create Transactions Schema, Filters, And Manual Entry API

**Files:**
- Create: `apps/api/internal/domain/transaction.go`
- Create: `apps/api/internal/repository/sqlite/transaction_repository.go`
- Create: `apps/api/internal/service/transaction_service.go`
- Create: `apps/api/internal/handler/transactions.go`
- Test: `apps/api/tests/transactions_api_test.go`

- [ ] **Step 1: Write the failing manual bookkeeping test**

```go
func TestCreateAndFilterTransactions(t *testing.T) {
	server := testutil.NewServer(t)

	tx := testutil.PostJSON[Transaction](t, server.URL+"/api/transactions", `{
	  "amount":16.9,
	  "type":"expense",
	  "categoryId":1,
	  "occurredAt":"2026-04-12T09:30:00Z",
	  "note":"瑞幸咖啡",
	  "source":"manual"
	}`)
	require.Equal(t, "manual", tx.Source)

	items := testutil.GetJSON[[]Transaction](t, server.URL+"/api/transactions?type=expense")
	require.Len(t, items, 1)
	require.Equal(t, "瑞幸咖啡", items[0].Note)
}
```

- [ ] **Step 2: Run the transaction test to verify red**

Run: `cd apps/api && go test ./tests -run TestCreateAndFilterTransactions -v`
Expected: FAIL because transaction persistence or routes are missing

- [ ] **Step 3: Implement the minimal transaction slice**

```go
type Transaction struct {
	ID            int64     `json:"id"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	CategoryID    int64     `json:"categoryId"`
	SubcategoryID *int64    `json:"subcategoryId,omitempty"`
	OccurredAt    time.Time `json:"occurredAt"`
	Note          string    `json:"note"`
	Merchant      string    `json:"merchant"`
	Source        string    `json:"source"`
	Status        string    `json:"status"`
}
```

```go
func (h *TransactionHandler) Register(r chi.Router) {
	r.Get("/api/transactions", h.List)
	r.Post("/api/transactions", h.Create)
	r.Get("/api/transactions/{id}", h.Get)
	r.Patch("/api/transactions/{id}", h.Update)
	r.Delete("/api/transactions/{id}", h.Delete)
}
```

- [ ] **Step 4: Re-run the transaction test**

Run: `cd apps/api && go test ./tests -run TestCreateAndFilterTransactions -v`
Expected: PASS

- [ ] **Step 5: Run all API tests**

Run: `cd apps/api && go test ./...`
Expected: PASS

### Task 5: Add Summary, Trend, And Category Report APIs

**Files:**
- Create: `apps/api/internal/domain/report.go`
- Create: `apps/api/internal/repository/sqlite/report_repository.go`
- Create: `apps/api/internal/service/report_service.go`
- Create: `apps/api/internal/handler/reports.go`
- Test: `apps/api/tests/reports_api_test.go`

- [ ] **Step 1: Write the failing report aggregation test**

```go
func TestSummaryReportUsesIncomeRefundMinusExpense(t *testing.T) {
	server := seededServerWithTransactions(t)

	summary := testutil.GetJSON[SummaryReport](t, server.URL+"/api/reports/summary?start=2026-04-01&end=2026-04-30")

	require.Equal(t, 12000.0, summary.Income)
	require.Equal(t, 4980.0, summary.Expense)
	require.Equal(t, 626.5, summary.Refund)
	require.Equal(t, 7646.5, summary.Net)
}
```

- [ ] **Step 2: Run the report test and verify red**

Run: `cd apps/api && go test ./tests -run TestSummaryReportUsesIncomeRefundMinusExpense -v`
Expected: FAIL because report queries or DTOs are missing

- [ ] **Step 3: Implement report aggregation**

```go
type SummaryReport struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Refund  float64 `json:"refund"`
	Net     float64 `json:"net"`
}
```

```sql
SELECT
  COALESCE(SUM(CASE WHEN type = 'income' THEN amount END), 0) AS income,
  COALESCE(SUM(CASE WHEN type = 'expense' THEN amount END), 0) AS expense,
  COALESCE(SUM(CASE WHEN type = 'refund' THEN amount END), 0) AS refund
FROM transactions
WHERE occurred_at BETWEEN ? AND ?;
```

- [ ] **Step 4: Re-run the report test**

Run: `cd apps/api && go test ./tests -run TestSummaryReportUsesIncomeRefundMinusExpense -v`
Expected: PASS

- [ ] **Step 5: Run all API tests**

Run: `cd apps/api && go test ./...`
Expected: PASS

### Task 6: Build The PDF Import Parsing And Review-First API

**Files:**
- Create: `apps/api/internal/domain/imports.go`
- Create: `apps/api/internal/importer/parser.go`
- Create: `apps/api/internal/importer/rules.go`
- Create: `apps/api/internal/repository/sqlite/import_repository.go`
- Create: `apps/api/internal/service/import_service.go`
- Create: `apps/api/internal/handler/imports.go`
- Test: `apps/api/tests/import_rules_test.go`
- Test: `apps/api/tests/imports_api_test.go`

- [ ] **Step 1: Write the failing import rule tests**

```go
func TestRefundKeywordsMapToRefundType(t *testing.T) {
	candidate := ParseLine("2026-04-10 美团买菜退货 18.80")
	require.Equal(t, "refund", candidate.Type)
}

func TestUnknownMerchantFallsBackToUncategorized(t *testing.T) {
	candidate := ParseLine("2026-04-10 某某商户 88.00")
	require.Equal(t, "未分类", candidate.SuggestedCategoryName)
}
```

- [ ] **Step 2: Run the parser tests and verify red**

Run: `cd apps/api && go test ./tests -run 'TestRefundKeywordsMapToRefundType|TestUnknownMerchantFallsBackToUncategorized' -v`
Expected: FAIL because parsing functions do not exist yet

- [ ] **Step 3: Implement parsing rules and review-first persistence**

```go
var refundKeywords = []string{"退款", "退货", "退回", "售后", "冲退"}

func InferType(raw string) string {
	for _, keyword := range refundKeywords {
		if strings.Contains(raw, keyword) {
			return "refund"
		}
	}
	return "expense"
}
```

```go
func (s *ImportService) Confirm(ctx context.Context, batchID int64) error {
	candidates := s.repo.ListAcceptedOrEditedCandidates(ctx, batchID)
	return s.repo.WriteConfirmedTransactions(ctx, batchID, candidates)
}
```

- [ ] **Step 4: Add the failing end-to-end import API test**

```go
func TestImportCandidatesRequireReviewBeforeConfirm(t *testing.T) {
	server := testutil.NewServer(t)

	batch := uploadFixturePDF(t, server.URL, "fixtures/sample-statement.pdf")
	items := testutil.GetJSON[[]ImportCandidate](t, server.URL+"/api/imports/"+batch.ID+"/candidates")
	require.NotEmpty(t, items)
	require.Equal(t, "pending", items[0].ReviewStatus)
}
```

- [ ] **Step 5: Run the import API tests**

Run: `cd apps/api && go test ./tests -run TestImportCandidatesRequireReviewBeforeConfirm -v`
Expected: PASS after handlers and repository support are added

- [ ] **Step 6: Run all API tests**

Run: `cd apps/api && go test ./...`
Expected: PASS

### Task 7: Build The Frontend Shell And Dashboard Against Mocked API Data

**Files:**
- Create: `apps/web/app/layout.tsx`
- Create: `apps/web/app/globals.css`
- Create: `apps/web/app/page.tsx`
- Create: `apps/web/components/shell/mobile-shell.tsx`
- Create: `apps/web/components/dashboard/summary-cards.tsx`
- Create: `apps/web/components/dashboard/category-overview.tsx`
- Create: `apps/web/lib/types.ts`
- Create: `apps/web/lib/mock-data.ts`
- Test: `apps/web/tests/dashboard.test.tsx`

- [ ] **Step 1: Write the failing dashboard rendering test**

```tsx
it("shows the current period summary cards", async () => {
  render(<HomePage />);

  expect(screen.getByText("本月净额")).toBeInTheDocument();
  expect(screen.getByText("¥8,246.50")).toBeInTheDocument();
  expect(screen.getByText("分类概览")).toBeInTheDocument();
});
```

- [ ] **Step 2: Run the dashboard test and verify red**

Run: `cd apps/web && npm test -- --run tests/dashboard.test.tsx`
Expected: FAIL because the page and components do not exist

- [ ] **Step 3: Implement the minimal dashboard slice**

```tsx
export default function HomePage() {
  const data = mockDashboard;
  return (
    <MobileShell title="云账本">
      <SummaryCards summary={data.summary} />
      <CategoryOverview items={data.categories} />
    </MobileShell>
  );
}
```

- [ ] **Step 4: Re-run the dashboard test**

Run: `cd apps/web && npm test -- --run tests/dashboard.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the frontend test suite**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 8: Build Manual Bookkeeping And Transaction List UI

**Files:**
- Create: `apps/web/app/transactions/page.tsx`
- Create: `apps/web/components/transactions/transaction-form.tsx`
- Create: `apps/web/components/transactions/transaction-list.tsx`
- Create: `apps/web/lib/api.ts`
- Create: `apps/web/lib/format.ts`
- Test: `apps/web/tests/transactions.test.tsx`
- Test: `apps/web/e2e/manual-bookkeeping.spec.ts`

- [ ] **Step 1: Write the failing manual entry UI test**

```tsx
it("submits a manual expense and renders it in the list", async () => {
  render(<TransactionsPage />);

  await user.type(screen.getByLabelText("备注"), "瑞幸咖啡");
  await user.type(screen.getByLabelText("金额"), "16.9");
  await user.click(screen.getByRole("button", { name: "保存" }));

  expect(await screen.findByText("瑞幸咖啡")).toBeInTheDocument();
});
```

- [ ] **Step 2: Run the UI test to verify red**

Run: `cd apps/web && npm test -- --run tests/transactions.test.tsx`
Expected: FAIL because the form and list flow is missing

- [ ] **Step 3: Implement the manual bookkeeping slice**

```tsx
const createTransaction = async (input: CreateTransactionInput) => {
  return api.post<Transaction>("/api/transactions", input);
};
```

```tsx
export function TransactionForm({ onSaved }: Props) {
  // keep only the fields required by the spec: type, amount, category, time, note
}
```

- [ ] **Step 4: Re-run the UI test**

Run: `cd apps/web && npm test -- --run tests/transactions.test.tsx`
Expected: PASS

- [ ] **Step 5: Add and run the end-to-end manual bookkeeping test**

Run: `cd apps/web && npx playwright test e2e/manual-bookkeeping.spec.ts`
Expected: PASS after wiring the page to the running API

### Task 9: Build Reports UI Against Live API

**Files:**
- Create: `apps/web/app/reports/page.tsx`
- Create: `apps/web/components/reports/trend-chart.tsx`
- Create: `apps/web/components/reports/category-chart.tsx`
- Test: `apps/web/tests/reports.test.tsx`

- [ ] **Step 1: Write the failing reports page test**

```tsx
it("renders summary, trend, and category sections", async () => {
  render(<ReportsPage />);

  expect(screen.getByText("收支趋势")).toBeInTheDocument();
  expect(screen.getByText("支出占比")).toBeInTheDocument();
});
```

- [ ] **Step 2: Run the reports test and verify red**

Run: `cd apps/web && npm test -- --run tests/reports.test.tsx`
Expected: FAIL because the reports page is missing

- [ ] **Step 3: Implement the reports slice**

```tsx
const summary = await api.get<SummaryReport>("/api/reports/summary?start=2026-04-01&end=2026-04-30");
const trend = await api.get<TrendPoint[]>("/api/reports/trend?groupBy=week");
const categories = await api.get<CategoryShare[]>("/api/reports/categories");
```

- [ ] **Step 4: Re-run the reports test**

Run: `cd apps/web && npm test -- --run tests/reports.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the frontend test suite**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 10: Build The Import Review UI And Confirmation Flow

**Files:**
- Create: `apps/web/app/imports/page.tsx`
- Create: `apps/web/components/imports/import-upload.tsx`
- Create: `apps/web/components/imports/candidate-review-list.tsx`
- Test: `apps/web/tests/imports.test.tsx`

- [ ] **Step 1: Write the failing import review test**

```tsx
it("shows parsed candidates as pending until the user reviews them", async () => {
  render(<ImportsPage />);

  expect(await screen.findByText("待确认")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "确认导入" })).toBeDisabled();
});
```

- [ ] **Step 2: Run the import review test and verify red**

Run: `cd apps/web && npm test -- --run tests/imports.test.tsx`
Expected: FAIL because the imports page is missing

- [ ] **Step 3: Implement the import review slice**

```tsx
export function CandidateReviewList({ items }: { items: ImportCandidate[] }) {
  return items.map((item) => (
    <article key={item.id}>
      <h3>{item.merchant || item.note}</h3>
      <p>{item.reviewStatus === "pending" ? "待确认" : "已处理"}</p>
    </article>
  ));
}
```

- [ ] **Step 4: Re-run the import review test**

Run: `cd apps/web && npm test -- --run tests/imports.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the frontend test suite**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 11: Final Integration Verification And Documentation

**Files:**
- Modify: `README.md`
- Verify: `apps/api/tests/*.go`
- Verify: `apps/web/tests/*.tsx`
- Verify: `apps/web/e2e/manual-bookkeeping.spec.ts`

- [ ] **Step 1: Document the full local workflow**

Add README sections for:

```md
- prerequisites: Go, Node, npm
- install steps for `apps/web`
- API startup with SQLite path
- frontend startup
- test commands
- how uploads are stored locally
```

- [ ] **Step 2: Run the full verification sequence**

Run: `cd apps/api && go test ./...`
Expected: PASS

Run: `cd apps/web && npm test`
Expected: PASS

Run: `cd apps/web && npx playwright test`
Expected: PASS

- [ ] **Step 3: Capture the working-dev commands in Makefile if missing**

Ensure these commands exist:

```make
setup-web:
	cd apps/web && npm install

verify:
	cd apps/api && go test ./...
	cd apps/web && npm test
	cd apps/web && npx playwright test
```

- [ ] **Step 4: Re-run the verification sequence**

Run: `make verify`
Expected: PASS
