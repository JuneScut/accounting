package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/testutil"
)

func TestCreateAndFilterTransactions(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	categoryResp := testutil.PostJSON(t, server.URL+"/api/categories", `{
		"name":"餐饮",
		"type":"expense",
		"isActive":true
	}`)
	defer categoryResp.Body.Close()

	var category domain.Category
	if err := json.NewDecoder(categoryResp.Body).Decode(&category); err != nil {
		t.Fatalf("decode category: %v", err)
	}

	resp := testutil.PostJSONWithToken(t, server.URL+"/api/transactions", `{
		"amount":16.9,
		"type":"expense",
		"categoryId":`+itoa(category.ID)+`,
		"occurredAt":"2026-04-12T09:30:00Z",
		"note":"瑞幸咖啡",
		"merchant":"瑞幸咖啡",
		"source":"manual"
	}`, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var created domain.Transaction
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode transaction: %v", err)
	}
	if created.Source != "manual" {
		t.Fatalf("expected source manual, got %s", created.Source)
	}

	listResp := testutil.GetWithToken(t, server.URL+"/api/transactions?type=expense", token)
	defer listResp.Body.Close()

	var transactions []domain.Transaction
	if err := json.NewDecoder(listResp.Body).Decode(&transactions); err != nil {
		t.Fatalf("decode transactions: %v", err)
	}

	if len(transactions) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(transactions))
	}
	if transactions[0].Note != "瑞幸咖啡" {
		t.Fatalf("expected note 瑞幸咖啡, got %s", transactions[0].Note)
	}
}

func TestCreateTransferTransaction(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	listResp := testutil.Get(t, server.URL+"/api/categories")
	defer listResp.Body.Close()

	var categories []domain.Category
	if err := json.NewDecoder(listResp.Body).Decode(&categories); err != nil {
		t.Fatalf("decode categories: %v", err)
	}

	var transferCategoryID int64
	for _, category := range categories {
		if category.Type == "transfer" && category.ParentID == nil {
			transferCategoryID = category.ID
			break
		}
	}
	if transferCategoryID == 0 {
		t.Fatal("expected a seeded transfer category")
	}

	resp := testutil.PostJSONWithToken(t, server.URL+"/api/transactions", `{
		"amount":200,
		"type":"transfer",
		"categoryId":`+itoa(transferCategoryID)+`,
		"occurredAt":"2026-04-12T19:00:00Z",
		"note":"账户互转",
		"merchant":"",
		"source":"manual"
	}`, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}
}

func TestTransactionsAreScopedToAuthenticatedUser(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	firstToken := testutil.RegisterAndTokenForEmail(t, server.URL, "first@example.com")
	secondToken := testutil.RegisterAndTokenForEmail(t, server.URL, "second@example.com")

	listResp := testutil.Get(t, server.URL+"/api/categories")
	defer listResp.Body.Close()

	var categories []domain.Category
	if err := json.NewDecoder(listResp.Body).Decode(&categories); err != nil {
		t.Fatalf("decode categories: %v", err)
	}
	var expenseCategoryID int64
	for _, category := range categories {
		if category.Type == "expense" && category.ParentID == nil {
			expenseCategoryID = category.ID
			break
		}
	}
	if expenseCategoryID == 0 {
		t.Fatal("expected seeded expense category")
	}

	createResp := testutil.PostJSONWithToken(t, server.URL+"/api/transactions", `{
		"amount":39.9,
		"type":"expense",
		"categoryId":`+itoa(expenseCategoryID)+`,
		"occurredAt":"2026-04-12T09:30:00Z",
		"note":"first user only",
		"merchant":"merchant",
		"source":"manual"
	}`, firstToken)
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, createResp.StatusCode, testutil.Body(t, createResp))
	}

	firstListResp := testutil.GetWithToken(t, server.URL+"/api/transactions", firstToken)
	defer firstListResp.Body.Close()
	var firstTransactions []domain.Transaction
	if err := json.NewDecoder(firstListResp.Body).Decode(&firstTransactions); err != nil {
		t.Fatalf("decode first user transactions: %v", err)
	}
	if len(firstTransactions) != 1 {
		t.Fatalf("expected first user to see 1 transaction, got %d", len(firstTransactions))
	}

	secondListResp := testutil.GetWithToken(t, server.URL+"/api/transactions", secondToken)
	defer secondListResp.Body.Close()
	var secondTransactions []domain.Transaction
	if err := json.NewDecoder(secondListResp.Body).Decode(&secondTransactions); err != nil {
		t.Fatalf("decode second user transactions: %v", err)
	}
	if len(secondTransactions) != 0 {
		t.Fatalf("expected second user to see 0 transactions, got %d", len(secondTransactions))
	}
}

func TestTransactionsEndpointHandlesCorsPreflight(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	req, err := http.NewRequest(http.MethodOptions, server.URL+"/api/transactions", nil)
	if err != nil {
		t.Fatalf("build preflight request: %v", err)
	}
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "content-type")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("send preflight request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusNoContent, resp.StatusCode, string(body))
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected allow-origin header for localhost frontend, got %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("expected allow-methods header on preflight response")
	}
	if got := resp.Header.Get("Access-Control-Allow-Headers"); got == "" {
		t.Fatal("expected allow-headers header on preflight response")
	}
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
