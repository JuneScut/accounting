package tests

import (
	"net/http"
	"testing"

	"accounting/apps/api/internal/testutil"
)

func TestHealthEndpointReturnsOK(t *testing.T) {
	server := testutil.NewServer(t)

	resp := testutil.Get(t, server.URL+"/api/health")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body := testutil.Body(t, resp)
	if body != `{"status":"ok"}`+"\n" && body != `{"status":"ok"}` {
		t.Fatalf("unexpected response body: %s", body)
	}
}
