package deepseek

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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
		Categories: []classifier.CategoryCandidate{
			{ID: 1, Name: "餐饮", Type: "expense"},
			{ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: int64Ptr(1)},
		},
		Items: []classifier.Item{{ItemKey: "item-1", Source: "cmb", Date: "2026-03-02", Amount: 26.5, Summary: "快捷支付", Counterparty: "星巴克"}},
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
	if captured["stream"] != false {
		t.Fatalf("expected non-streaming request, got %+v", captured["stream"])
	}
	if captured["temperature"] != 0.1 {
		t.Fatalf("expected temperature 0.1, got %+v", captured["temperature"])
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
		{"empty content", `{"choices":[{"finish_reason":"stop","message":{"content":" "}}]}`, http.StatusOK},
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

func TestClientClassifyIncludesHTTPErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid request: unsupported parameter thinking"}}`))
	}))
	defer server.Close()

	client := New(Config{APIKey: "test-key", BaseURL: server.URL, Model: "deepseek-v4-flash", Timeout: time.Second})
	_, err := client.Classify(context.Background(), classifier.Request{Items: []classifier.Item{{ItemKey: "item-1"}}})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "status 400") || !strings.Contains(err.Error(), "unsupported parameter thinking") {
		t.Fatalf("expected status and response body in error, got %q", err.Error())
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
