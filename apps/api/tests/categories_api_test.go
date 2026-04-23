package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/testutil"
)

func TestCategoryCRUD(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	listResp := testutil.Get(t, server.URL+"/api/categories")
	defer listResp.Body.Close()

	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, listResp.StatusCode)
	}

	var seeded []domain.Category
	if err := json.NewDecoder(listResp.Body).Decode(&seeded); err != nil {
		t.Fatalf("decode seeded categories: %v", err)
	}
	if len(seeded) == 0 {
		t.Fatal("expected default categories to be seeded")
	}

	var hasTransfer bool
	for _, category := range seeded {
		if category.Type == "transfer" {
			hasTransfer = true
			break
		}
	}
	if !hasTransfer {
		t.Fatal("expected transfer categories in seeded data")
	}

	resp := testutil.PostJSON(t, server.URL+"/api/categories", `{
		"name":"测试分类",
		"type":"expense",
		"isActive":true
	}`)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var created domain.Category
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created category: %v", err)
	}

	if created.Name != "测试分类" {
		t.Fatalf("expected category name 测试分类, got %s", created.Name)
	}

	verifyResp := testutil.Get(t, server.URL+"/api/categories")
	defer verifyResp.Body.Close()

	if verifyResp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, verifyResp.StatusCode)
	}

	var categories []domain.Category
	if err := json.NewDecoder(verifyResp.Body).Decode(&categories); err != nil {
		t.Fatalf("decode categories: %v", err)
	}

	var found bool
	for _, category := range categories {
		if category.ID == created.ID && category.Type == "expense" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected created category in list")
	}
}
