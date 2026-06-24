# DeepSeek Import Classification Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace hardcoded import merchant classification rules with validated DeepSeek LLM classification for ambiguous import draft items.

**Architecture:** Keep deterministic accounting rules in `ImportService`, then send only ambiguous/default-expense candidates to a new classifier boundary. The classifier sends current active category candidates to DeepSeek, receives category IDs, and the service validates every ID before writing draft selections.

**Tech Stack:** Go standard library HTTP/JSON, SQLite-backed repositories, existing Go test suite, DeepSeek OpenAI-compatible Chat Completions API.

---

## File Structure

- Create `apps/api/internal/classifier/classifier.go`
  - Defines the classifier interface and request/result DTOs.
- Create `apps/api/internal/classifier/validation.go`
  - Converts active `domain.Category` rows into candidates.
  - Validates LLM results into `categoryTargets`.
- Create `apps/api/internal/classifier/deepseek/client.go`
  - Implements the DeepSeek Chat Completions client.
- Create `apps/api/internal/classifier/deepseek/client_test.go`
  - Tests HTTP request construction, response parsing, and failure modes.
- Create `apps/api/internal/classifier/validation_test.go`
  - Tests confidence, ID, parent/child, and type validation.
- Modify `apps/api/internal/config/config.go`
  - Adds DeepSeek env configuration with defaults.
- Modify `apps/api/internal/service/import_service.go`
  - Adds classifier dependency.
  - Splits deterministic default resolution from LLM candidate selection.
  - Removes `resolveMerchantKeywordExpenseTarget`.
- Modify `apps/api/internal/service/import_service_test.go`
  - Replaces hardcoded merchant tests with mock-classifier tests.
  - Adds regression tests ensuring old hardcoded merchant rules are gone.
- Modify `apps/api/internal/handler/imports.go`
  - Wires production DeepSeek classifier through the import service constructor.
- Modify `apps/api/internal/http/router.go`
  - Accepts import handler dependencies through existing constructor shape if needed.

---

### Task 1: Classifier Boundary And Validation

**Files:**
- Create: `apps/api/internal/classifier/classifier.go`
- Create: `apps/api/internal/classifier/validation.go`
- Test: `apps/api/internal/classifier/validation_test.go`

- [ ] **Step 1: Write validation tests**

Create `apps/api/internal/classifier/validation_test.go` with focused tests:

```go
package classifier

import (
	"testing"

	"accounting/apps/api/internal/domain"
)

func TestCategoryCandidatesIncludeOnlyActiveCategories(t *testing.T) {
	parentID := int64(1)
	categories := []domain.Category{
		{ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		{ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
		{ID: 3, Name: "停用", Type: "expense", IsActive: false},
	}

	candidates := CategoryCandidates(categories)

	if len(candidates) != 2 {
		t.Fatalf("expected 2 active candidates, got %d", len(candidates))
	}
	if candidates[0].ID != 1 || candidates[1].ID != 2 {
		t.Fatalf("expected active category ids [1 2], got %+v", candidates)
	}
}

func TestValidateResultAcceptsRootAndChildSelection(t *testing.T) {
	parentID := int64(1)
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		2: {ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
	}
	result := Result{ItemKey: "item-1", Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(2), Confidence: 0.8}

	target, ok := ValidateResult(result, categories, 0.65)

	if !ok {
		t.Fatal("expected valid result")
	}
	if target.CategoryID != 1 || target.SubcategoryID == nil || *target.SubcategoryID != 2 || target.TransactionType != "expense" {
		t.Fatalf("unexpected target %+v", target)
	}
}

func TestValidateResultAcceptsRootOnlySelection(t *testing.T) {
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "购物", Type: "expense", IsActive: true},
	}
	result := Result{ItemKey: "item-1", Type: "expense", CategoryID: int64Ptr(1), Confidence: 0.9}

	target, ok := ValidateResult(result, categories, 0.65)

	if !ok {
		t.Fatal("expected valid root-only result")
	}
	if target.CategoryID != 1 || target.SubcategoryID != nil {
		t.Fatalf("unexpected target %+v", target)
	}
}

func TestValidateResultRejectsInvalidSelections(t *testing.T) {
	parentID := int64(1)
	otherParentID := int64(5)
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		2: {ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
		3: {ID: 3, Name: "工资", Type: "income", IsActive: true},
		4: {ID: 4, Name: "停用", Type: "expense", IsActive: false},
		5: {ID: 5, Name: "购物", Type: "expense", IsActive: true},
		6: {ID: 6, Name: "购物-网购", Type: "expense", ParentID: &otherParentID, IsActive: true},
	}

	tests := []struct {
		name   string
		result Result
	}{
		{"low confidence", Result{Type: "expense", CategoryID: int64Ptr(1), Confidence: 0.64}},
		{"unknown type", Result{Type: "unknown", CategoryID: int64Ptr(1), Confidence: 0.9}},
		{"missing category", Result{Type: "expense", Confidence: 0.9}},
		{"inactive category", Result{Type: "expense", CategoryID: int64Ptr(4), Confidence: 0.9}},
		{"child as root", Result{Type: "expense", CategoryID: int64Ptr(2), Confidence: 0.9}},
		{"type mismatch", Result{Type: "expense", CategoryID: int64Ptr(3), Confidence: 0.9}},
		{"subcategory under different root", Result{Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(6), Confidence: 0.9}},
		{"subcategory missing", Result{Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(99), Confidence: 0.9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := ValidateResult(tt.result, categories, 0.65); ok {
				t.Fatalf("expected result to be rejected: %+v", tt.result)
			}
		})
	}
}

func int64Ptr(value int64) *int64 {
	return &value
}
```

- [ ] **Step 2: Run validation tests and verify they fail**

Run:

```bash
cd apps/api
go test ./internal/classifier
```

Expected: FAIL because `classifier` package files and symbols do not exist yet.

- [ ] **Step 3: Implement classifier interface and validation**

Create `apps/api/internal/classifier/classifier.go`:

```go
package classifier

import "context"

type Classifier interface {
	Classify(ctx context.Context, request Request) ([]Result, error)
}

type Request struct {
	Categories []CategoryCandidate `json:"categories"`
	Items      []Item              `json:"items"`
}

type CategoryCandidate struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID *int64 `json:"parentId"`
}

type Item struct {
	ItemKey      string  `json:"itemKey"`
	Source       string  `json:"source"`
	Date         string  `json:"date"`
	Amount       float64 `json:"amount"`
	Summary      string  `json:"summary"`
	Counterparty string  `json:"counterparty"`
	Direction    string  `json:"direction"`
}

type Result struct {
	ItemKey       string  `json:"itemKey"`
	Type          string  `json:"type"`
	CategoryID    *int64  `json:"categoryId"`
	SubcategoryID *int64  `json:"subcategoryId"`
	Confidence    float64 `json:"confidence"`
	Reason        string  `json:"reason"`
}

type Target struct {
	CategoryID      int64
	SubcategoryID   *int64
	TransactionType string
}
```

Create `apps/api/internal/classifier/validation.go`:

```go
package classifier

import "accounting/apps/api/internal/domain"

func CategoryCandidates(categories []domain.Category) []CategoryCandidate {
	candidates := make([]CategoryCandidate, 0, len(categories))
	for _, category := range categories {
		if !category.IsActive {
			continue
		}
		candidates = append(candidates, CategoryCandidate{
			ID:       category.ID,
			Name:     category.Name,
			Type:     category.Type,
			ParentID: category.ParentID,
		})
	}
	return candidates
}

func ValidateResult(result Result, categoriesByID map[int64]domain.Category, minConfidence float64) (Target, bool) {
	if result.Confidence < minConfidence || result.Type == "" || result.Type == "unknown" || result.CategoryID == nil {
		return Target{}, false
	}

	root, ok := categoriesByID[*result.CategoryID]
	if !ok || !root.IsActive || root.ParentID != nil || root.Type != result.Type {
		return Target{}, false
	}

	target := Target{
		CategoryID:      root.ID,
		TransactionType: root.Type,
	}

	if result.SubcategoryID == nil {
		return target, true
	}

	child, ok := categoriesByID[*result.SubcategoryID]
	if !ok || !child.IsActive || child.ParentID == nil || *child.ParentID != root.ID || child.Type != root.Type {
		return Target{}, false
	}

	target.SubcategoryID = &child.ID
	return target, true
}
```

- [ ] **Step 4: Run validation tests and verify they pass**

Run:

```bash
cd apps/api
go test ./internal/classifier
```

Expected: PASS.

- [ ] **Step 5: Commit classifier boundary**

Run:

```bash
git add apps/api/internal/classifier
git commit -m "feat: add import classifier validation"
```

---

### Task 2: DeepSeek Client And Configuration

**Files:**
- Create: `apps/api/internal/classifier/deepseek/client.go`
- Test: `apps/api/internal/classifier/deepseek/client_test.go`
- Modify: `apps/api/internal/config/config.go`

- [ ] **Step 1: Write DeepSeek client tests**

Create `apps/api/internal/classifier/deepseek/client_test.go`:

```go
package deepseek

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"accounting/apps/api/internal/classifier"
)

func TestClientClassifySendsCategoriesAndParsesResults(t *testing.T) {
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Fatalf("unexpected authorization header %q", auth)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {"content": "{\"items\":[{\"itemKey\":\"item-1\",\"type\":\"expense\",\"categoryId\":1,\"subcategoryId\":2,\"confidence\":0.82,\"reason\":\"coffee\"}]}"}
			}]
		}`))
	}))
	defer server.Close()

	client := New(Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
		Model:   "deepseek-v4-flash",
		Timeout: time.Second,
	})
	results, err := client.Classify(context.Background(), classifier.Request{
		Categories: []classifier.CategoryCandidate{{ID: 1, Name: "餐饮", Type: "expense"}, {ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: int64Ptr(1)}},
		Items:      []classifier.Item{{ItemKey: "item-1", Source: "cmb", Date: "2026-03-02", Amount: 26.5, Summary: "快捷支付", Counterparty: "星巴克"}},
	})
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if len(results) != 1 || results[0].CategoryID == nil || *results[0].CategoryID != 1 {
		t.Fatalf("unexpected results %+v", results)
	}
	if captured["model"] != "deepseek-v4-flash" {
		t.Fatalf("expected model deepseek-v4-flash, got %+v", captured["model"])
	}
	if responseFormat, ok := captured["response_format"].(map[string]any); !ok || responseFormat["type"] != "json_object" {
		t.Fatalf("expected json_object response_format, got %+v", captured["response_format"])
	}
}

func TestClientClassifyReturnsErrorForInvalidResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{"non 2xx", `{"error":"bad"}`, http.StatusUnauthorized},
		{"empty choices", `{"choices":[]}`, http.StatusOK},
		{"length finish", `{"choices":[{"finish_reason":"length","message":{"content":"{}"}}]}`, http.StatusOK},
		{"invalid json content", `{"choices":[{"finish_reason":"stop","message":{"content":"not-json"}}]}`, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.code)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := New(Config{APIKey: "test-key", BaseURL: server.URL, Model: "deepseek-v4-flash", Timeout: time.Second})
			_, err := client.Classify(context.Background(), classifier.Request{Items: []classifier.Item{{ItemKey: "item-1"}}})
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestClientClassifyReturnsErrorWhenAPIKeyMissing(t *testing.T) {
	client := New(Config{BaseURL: "http://example.test", Model: "deepseek-v4-flash", Timeout: time.Second})
	_, err := client.Classify(context.Background(), classifier.Request{Items: []classifier.Item{{ItemKey: "item-1"}}})
	if err == nil {
		t.Fatal("expected missing api key error")
	}
}

func int64Ptr(value int64) *int64 {
	return &value
}
```

- [ ] **Step 2: Run DeepSeek tests and verify they fail**

Run:

```bash
cd apps/api
go test ./internal/classifier/deepseek
```

Expected: FAIL because `deepseek.New` and `deepseek.Config` do not exist.

- [ ] **Step 3: Implement DeepSeek client**

Create `apps/api/internal/classifier/deepseek/client.go` with these concrete types and behavior:

```go
package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"accounting/apps/api/internal/classifier"
)

type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

type Client struct {
	config Config
	http   *http.Client
}

func New(config Config) *Client {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.deepseek.com"
	}
	if config.Model == "" {
		config.Model = "deepseek-v4-flash"
	}
	if config.Timeout <= 0 {
		config.Timeout = 15 * time.Second
	}
	return &Client{
		config: config,
		http:   &http.Client{Timeout: config.Timeout},
	}
}

func (c *Client) Classify(ctx context.Context, request classifier.Request) ([]classifier.Result, error) {
	if strings.TrimSpace(c.config.APIKey) == "" {
		return nil, errors.New("deepseek api key is not configured")
	}

	body := chatCompletionRequest{
		Model: c.config.Model,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: mustJSON(request)},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
		Temperature:    0.1,
		Stream:         false,
		Thinking:       map[string]string{"type": "disabled"},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	url := strings.TrimRight(c.config.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("deepseek request failed with status %d", resp.StatusCode)
	}

	var completion chatCompletionResponse
	if err := json.Unmarshal(respBody, &completion); err != nil {
		return nil, err
	}
	if len(completion.Choices) == 0 {
		return nil, errors.New("deepseek response has no choices")
	}
	choice := completion.Choices[0]
	if choice.FinishReason != "stop" {
		return nil, fmt.Errorf("deepseek finish reason %q", choice.FinishReason)
	}
	if strings.TrimSpace(choice.Message.Content) == "" {
		return nil, errors.New("deepseek response content is empty")
	}

	var parsed classifyResponse
	if err := json.Unmarshal([]byte(choice.Message.Content), &parsed); err != nil {
		return nil, err
	}
	return parsed.Items, nil
}

const systemPrompt = `You classify personal accounting import items.
Return only a JSON object with an "items" array.
Each result must use only category IDs provided in the input categories.
If uncertain, return type "unknown" with null categoryId and null subcategoryId.
Do not create categories. Do not return Markdown.`

type chatCompletionRequest struct {
	Model          string         `json:"model"`
	Messages       []message      `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
	Temperature    float64        `json:"temperature"`
	Stream         bool           `json:"stream"`
	Thinking       map[string]string `json:"thinking,omitempty"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatCompletionResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type classifyResponse struct {
	Items []classifier.Result `json:"items"`
}

func mustJSON(value any) string {
	payload, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(payload)
}
```

- [ ] **Step 4: Add config fields**

Modify `apps/api/internal/config/config.go`:

```go
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address                   string
	DatabasePath              string
	DeepSeekAPIKey            string
	DeepSeekBaseURL           string
	DeepSeekModel             string
	DeepSeekBatchSize         int
	DeepSeekTimeout           time.Duration
	DeepSeekMinimumConfidence float64
}

func Load() Config {
	address := os.Getenv("API_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "./accounting.db"
	}

	return Config{
		Address:                   address,
		DatabasePath:              databasePath,
		DeepSeekAPIKey:            os.Getenv("DEEPSEEK_API_KEY"),
		DeepSeekBaseURL:           envString("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:             envString("DEEPSEEK_MODEL", "deepseek-v4-flash"),
		DeepSeekBatchSize:         envInt("DEEPSEEK_BATCH_SIZE", 20),
		DeepSeekTimeout:           time.Duration(envInt("DEEPSEEK_TIMEOUT_SECONDS", 15)) * time.Second,
		DeepSeekMinimumConfidence: envFloat("DEEPSEEK_MIN_CONFIDENCE", 0.65),
	}
}

func envString(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func envFloat(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(os.Getenv(key), 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
```

- [ ] **Step 5: Run client/config tests**

Run:

```bash
cd apps/api
go test ./internal/classifier/... ./internal/config
```

Expected: PASS.

- [ ] **Step 6: Commit DeepSeek client**

Run:

```bash
git add apps/api/internal/classifier/deepseek apps/api/internal/config/config.go
git commit -m "feat: add deepseek classifier client"
```

---

### Task 3: Import Service Integration And Hardcoded Rule Removal

**Files:**
- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/cmd/server/main.go`
- Test: `apps/api/internal/service/import_service_test.go`

- [ ] **Step 1: Write service tests with a mock classifier**

Modify `apps/api/internal/service/import_service_test.go`:

```go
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
```

Add imports:

```go
import (
	"errors"

	"accounting/apps/api/internal/classifier"
)
```

Replace the old hardcoded merchant tests with:

```go
func TestPreviewStatementItemUsesLLMClassifierForAmbiguousCMBExpense(t *testing.T) {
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

	ctx := context.Background()
	baseSvc := NewImportService(db)
	categoriesByID, err := baseSvc.loadCategoryLookup(ctx)
	if err != nil {
		t.Fatalf("load categories by id: %v", err)
	}
	coffeeRoot, coffeeChild := findCategoryPair(t, categoriesByID, "餐饮", "餐饮-咖啡", "expense")

	mock := &mockClassifier{
		results: []classifier.Result{
			{ItemKey: "1", Type: "expense", CategoryID: &coffeeRoot.ID, SubcategoryID: &coffeeChild.ID, Confidence: 0.9},
		},
	}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)

	batch, err := svc.importParsedStatement(ctx, 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{{
			Source:       "cmb",
			Sequence:     1,
			Date:         "2026-03-02",
			Amount:       -26.5,
			Summary:      "快捷支付",
			Counterparty: "星巴克",
		}},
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
	if len(batch.Items) != 1 || batch.Items[0].CategoryID == nil || *batch.Items[0].CategoryID != coffeeRoot.ID {
		t.Fatalf("expected LLM category on batch item, got %+v", batch.Items)
	}
	if batch.Items[0].SubcategoryID == nil || *batch.Items[0].SubcategoryID != coffeeChild.ID {
		t.Fatalf("expected LLM subcategory on batch item, got %+v", batch.Items[0].SubcategoryID)
	}
}

func TestPreviewStatementItemMarksAmbiguousExpenseUnmappedWhenLLMFails(t *testing.T) {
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

	mock := &mockClassifier{err: errors.New("llm unavailable")}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(context.Background(), 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{{
			Source:       "cmb",
			Sequence:     1,
			Date:         "2026-03-02",
			Amount:       -88,
			Summary:      "快捷支付",
			Counterparty: "拼多多商家",
		}},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(batch.Items) != 1 {
		t.Fatalf("expected one batch item, got %d", len(batch.Items))
	}
	if batch.Items[0].Status != "skipped_unmapped" {
		t.Fatalf("expected skipped_unmapped without LLM result, got %q", batch.Items[0].Status)
	}
	if batch.Items[0].CategoryID != nil || batch.Items[0].SubcategoryID != nil {
		t.Fatalf("expected no hardcoded category fallback, got %+v", batch.Items[0])
	}
}

func TestPreviewStatementItemDoesNotCallLLMForStrongSemanticRefund(t *testing.T) {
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

	mock := &mockClassifier{}
	svc := NewImportServiceWithClassifier(db, mock, 20, 0.65)
	batch, err := svc.importParsedStatement(context.Background(), 1, "statement.pdf", parsedImportStatement{
		Bank:        "cmb",
		AccountMask: "1234****5678",
		PeriodStart: "2026-03-01",
		PeriodEnd:   "2026-03-31",
		Items: []parsedImportItem{{
			Source:       "cmb",
			Sequence:     1,
			Date:         "2026-03-02",
			Amount:       -26.5,
			Summary:      "退款",
			Counterparty: "星巴克",
		}},
	})
	if err != nil {
		t.Fatalf("import parsed statement: %v", err)
	}
	if len(mock.requests) != 0 {
		t.Fatalf("expected no classifier request for refund, got %d", len(mock.requests))
	}
	if batch.Items[0].Status != "ready_refund" {
		t.Fatalf("expected ready_refund, got %q", batch.Items[0].Status)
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
```

- [ ] **Step 2: Run service tests and verify they fail**

Run:

```bash
cd apps/api
go test ./internal/service
```

Expected: FAIL because `NewImportServiceWithClassifier` and LLM integration do not exist.

- [ ] **Step 3: Add classifier dependency to ImportService**

Modify the service struct and constructors:

```go
type ImportService struct {
	importRepo            *sqlite.ImportRepository
	transactionRepo       *sqlite.TransactionRepository
	categoryRepo          *sqlite.CategoryRepository
	classifier            classifier.Classifier
	classifierBatchSize   int
	classifierMinConfidence float64
}

func NewImportService(db *sql.DB) *ImportService {
	return NewImportServiceWithClassifier(db, nil, 20, 0.65)
}

func NewImportServiceWithClassifier(db *sql.DB, classify classifier.Classifier, batchSize int, minConfidence float64) *ImportService {
	if batchSize <= 0 {
		batchSize = 20
	}
	if minConfidence <= 0 {
		minConfidence = 0.65
	}
	return &ImportService{
		importRepo:              sqlite.NewImportRepository(db),
		transactionRepo:         sqlite.NewTransactionRepository(db),
		categoryRepo:            sqlite.NewCategoryRepository(db),
		classifier:              classify,
		classifierBatchSize:     batchSize,
		classifierMinConfidence: minConfidence,
	}
}
```

Add imports for `accounting/apps/api/internal/classifier`.

- [ ] **Step 4: Split deterministic rules from LLM candidates**

Replace `resolveDefaultCategoryTarget` with a deterministic resolver that returns whether the item should be sent to the classifier:

```go
type defaultCategoryDecision struct {
	target      categoryTargets
	hasTarget   bool
	needsLLM    bool
}

func resolveDefaultCategoryDecision(item parsedImportItem, categoryLookup map[string]domain.Category) defaultCategoryDecision {
	switch item.Source {
	case "wechat":
		return resolveWeChatCategoryDecision(item, categoryLookup)
	default:
		return resolveCMBCategoryDecision(item, categoryLookup)
	}
}
```

For CMB:

```go
func resolveCMBCategoryDecision(item parsedImportItem, categoryLookup map[string]domain.Category) defaultCategoryDecision {
	switch item.Summary {
	case "代发工资":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "代发工资", "income"))
	case "汇入汇款":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "汇入汇款", "income"))
	case "快捷退款", "退款":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", item.Summary, "refund"))
	case "账户结息":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "账户结息", "income"))
	case "快捷支付", "消费", "一网通支付", "转账汇款", "信用卡还款":
		return defaultCategoryDecision{needsLLM: true}
	default:
		return defaultCategoryDecision{}
	}
}
```

For WeChat, keep strong semantic branches and send generic expense branches to LLM:

```go
case item.Direction == "支出":
	return defaultCategoryDecision{needsLLM: true}
...
case strings.Contains(item.Summary, "付款"):
	return defaultCategoryDecision{needsLLM: true}
```

Keep income and transfer branches as deterministic.

Add helper:

```go
func targetDecision(target categoryTargets, ok bool) defaultCategoryDecision {
	return defaultCategoryDecision{target: target, hasTarget: ok}
}
```

Delete `resolveMerchantKeywordExpenseTarget`.

- [ ] **Step 5: Add LLM classification after initial item preview**

In `importParsedStatement`, create all draft items with deterministic decisions first. Collect ambiguous candidates before inserting, call the classifier in batches, then write the final items.

Use this shape:

```go
categories, err := s.categoryRepo.List(ctx)
...
categoryLookup := buildImportCategoryLookup(categories)
categoriesByID := buildCategoryIDLookup(categories)
candidates := classifier.CategoryCandidates(categories)
...
previewed := make([]domain.ImportBatchItem, 0, len(statement.Items))
llmCandidates := make([]llmPreviewCandidate, 0)
for _, item := range statement.Items {
	preview, counters, needsLLM, err := s.previewStatementItemForImport(ctx, userID, batch.ID, item, categoryLookup)
	...
	if needsLLM && preview.Status == "skipped_unmapped" {
		llmCandidates = append(llmCandidates, llmPreviewCandidate{index: len(previewed), item: item})
	}
	previewed = append(previewed, preview)
}
s.applyLLMClassification(ctx, previewed, llmCandidates, candidates, categoriesByID)
for _, batchItem := range previewed {
	s.importRepo.CreateItem(ctx, batchItem)
}
summarizeBatchItems(&batch)
```

The helper should:

- Return immediately if `s.classifier == nil`.
- Convert each candidate to `classifier.Item`.
- Use item key as the candidate sequence string.
- Call `s.classifier.Classify` per batch.
- Validate each result with `classifier.ValidateResult`.
- Apply valid targets to `previewed[index]`, set status `ready`, clear reason.
- Leave invalid/missing/failed results as `skipped_unmapped` with an LLM reason.

- [ ] **Step 6: Wire production DeepSeek classifier**

Update handler/server construction so production uses config:

```go
func NewImportHandler(db *sql.DB, importService *service.ImportService) *ImportHandler {
	if importService == nil {
		importService = service.NewImportService(db)
	}
	return &ImportHandler{
		service:     importService,
		authService: service.NewAuthService(sqlite.NewAuthRepository(db)),
	}
}
```

In `main.go`, construct:

```go
deepseekClient := deepseek.New(deepseek.Config{
	APIKey:  cfg.DeepSeekAPIKey,
	BaseURL: cfg.DeepSeekBaseURL,
	Model:   cfg.DeepSeekModel,
	Timeout: cfg.DeepSeekTimeout,
})
importService := service.NewImportServiceWithClassifier(db, deepseekClient, cfg.DeepSeekBatchSize, cfg.DeepSeekMinimumConfidence)
server := &http.Server{
	Addr:    cfg.Address,
	Handler: httpserver.NewRouter(db, importService),
}
```

Update `NewRouter` to accept optional `*service.ImportService` and pass it to `NewImportHandler`.

- [ ] **Step 7: Run service tests**

Run:

```bash
cd apps/api
go test ./internal/service
```

Expected: PASS.

- [ ] **Step 8: Commit service integration**

Run:

```bash
git add apps/api/internal/service/import_service.go apps/api/internal/service/import_service_test.go apps/api/internal/handler/imports.go apps/api/internal/http/router.go apps/api/cmd/server/main.go
git commit -m "feat: classify ambiguous imports with deepseek"
```

---

### Task 4: API Regression Tests And Old Rule Removal Proof

**Files:**
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/api/internal/testutil/sqlite.go` if router signature requires service injection updates

- [ ] **Step 1: Update test server router call**

If `NewRouter` now accepts optional import service, update `apps/api/internal/testutil/sqlite.go`:

```go
return httptest.NewServer(httpserver.NewRouter(db, nil))
```

- [ ] **Step 2: Add an API regression for missing DeepSeek key**

Add to `apps/api/tests/imports_api_test.go`:

```go
func TestImportPDFKeepsAmbiguousItemsUnmappedWithoutDeepSeekKey(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
		token,
	)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	foundAmbiguous := false
	for _, item := range batch.Items {
		if item.Summary != "快捷支付" {
			continue
		}
		foundAmbiguous = true
		if item.Status != "skipped_unmapped" {
			t.Fatalf("expected ambiguous item skipped_unmapped without DeepSeek key, got %+v", item)
		}
		if item.CategoryID != nil || item.SubcategoryID != nil {
			t.Fatalf("expected no hardcoded category fallback, got %+v", item)
		}
		break
	}
	if !foundAmbiguous {
		t.Fatal("expected at least one ambiguous 快捷支付 item in PDF sample")
	}
}
```

- [ ] **Step 3: Run API tests and adjust expected counts only where changed by design**

Run:

```bash
cd apps/api
go test ./tests
```

Expected: The new test passes. Existing tests may need count updates because ambiguous items without LLM are now unmapped instead of ready. Update assertions only to reflect the approved design:

- Draft imports may contain more `skipped_unmapped` items.
- Commits may import fewer items unless tests manually select categories.
- Refund, duplicate, wealth, auth, edit/delete behavior must remain unchanged.

- [ ] **Step 4: Prove old hardcoded rule is gone**

Run:

```bash
rg -n "resolveMerchantKeywordExpenseTarget|拼多多|美团" apps/api/internal/service apps/api/tests
```

Expected: no service implementation hits for `resolveMerchantKeywordExpenseTarget`; any remaining `拼多多` or `美团` references are tests asserting no local hardcoded fallback or legacy normalization fixtures.

- [ ] **Step 5: Commit API regression updates**

Run:

```bash
git add apps/api/tests/imports_api_test.go apps/api/internal/testutil/sqlite.go
git commit -m "test: cover deepseek import fallback behavior"
```

---

### Task 5: Full Verification And Local UI Self-Check

**Files:**
- No planned source edits unless verification exposes a bug.

- [ ] **Step 1: Run full API tests**

Run:

```bash
cd apps/api
go test ./...
```

Expected: PASS.

- [ ] **Step 2: Run web tests**

Run:

```bash
cd apps/web
npm test -- --run
```

Expected: PASS.

- [ ] **Step 3: Start local servers**

Run API:

```bash
cd apps/api
API_ADDRESS=:8080 go run ./cmd/server
```

Run web:

```bash
cd apps/web
npm run dev
```

Expected:

- API listens on `http://localhost:8080`.
- Web listens on `http://localhost:3000`.

- [ ] **Step 4: Use browser or Computer Use to verify `/imports`**

Open `http://localhost:3000/imports` and exercise:

- Login or register a test user.
- Upload `apps/api/testdata/cmb-statement-sample.pdf`.
- Confirm the draft batch renders.
- Confirm ambiguous records without a configured DeepSeek key show as needing manual classification instead of carrying old merchant hardcoded categories.
- Manually select a category for one skipped item.
- Commit that selected item.
- Confirm no obvious UI logic bug blocks the workflow.

- [ ] **Step 5: Fix interaction bugs if found**

If local UI verification reveals a bug caused by this change:

- Write a focused failing test in `apps/web/tests/imports.test.tsx` or `apps/api/tests/imports_api_test.go`.
- Patch the smallest affected component or service.
- Re-run the failing test.
- Re-run `go test ./...` and `npm test -- --run`.

- [ ] **Step 6: Final status check**

Run:

```bash
git status --short
```

Expected: only intentional implementation changes remain, or a clean tree if every task committed.

---

## Self-Review

- Spec coverage: The plan covers DeepSeek config, Chat Completions client, JSON output parsing, active category candidates in each request, ID-based validation, strong semantic rule preservation, LLM fallback to `skipped_unmapped`, deletion of merchant keyword hardcoding, and local UI verification.
- Placeholder scan: No placeholder markers or vague implementation steps remain.
- Type consistency: The plan consistently uses `classifier.Request`, `classifier.Item`, `classifier.Result`, `classifier.Target`, `CategoryID`, `SubcategoryID`, `ItemKey`, and `NewImportServiceWithClassifier`.
