package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"accounting/apps/api/internal/testutil"
)

func TestAuthRegisterLoginMeAndLogout(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	registerResp := testutil.PostJSON(t, server.URL+"/api/auth/register", `{"email":"Elena@example.com","password":"password123"}`)
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", registerResp.StatusCode, testutil.Body(t, registerResp))
	}
	var registerBody struct {
		Token string `json:"token"`
		User  struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.NewDecoder(registerResp.Body).Decode(&registerBody); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if registerBody.Token == "" {
		t.Fatal("expected auth token")
	}
	if registerBody.User.Email != "elena@example.com" {
		t.Fatalf("expected normalized email, got %q", registerBody.User.Email)
	}

	duplicateResp := testutil.PostJSON(t, server.URL+"/api/auth/register", `{"email":"elena@example.com","password":"password123"}`)
	if duplicateResp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d", duplicateResp.StatusCode)
	}
	_ = duplicateResp.Body.Close()

	loginResp := testutil.PostJSON(t, server.URL+"/api/auth/login", `{"email":"elena@example.com","password":"password123"}`)
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", loginResp.StatusCode, testutil.Body(t, loginResp))
	}
	var loginBody struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginBody); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	meReq, err := http.NewRequest(http.MethodGet, server.URL+"/api/auth/me", nil)
	if err != nil {
		t.Fatalf("build me request: %v", err)
	}
	meReq.Header.Set("Authorization", "Bearer "+loginBody.Token)
	meResp, err := http.DefaultClient.Do(meReq)
	if err != nil {
		t.Fatalf("get me: %v", err)
	}
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", meResp.StatusCode, testutil.Body(t, meResp))
	}
	_ = meResp.Body.Close()

	logoutReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/auth/logout", strings.NewReader(""))
	if err != nil {
		t.Fatalf("build logout request: %v", err)
	}
	logoutReq.Header.Set("Authorization", "Bearer "+loginBody.Token)
	logoutResp, err := http.DefaultClient.Do(logoutReq)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", logoutResp.StatusCode, testutil.Body(t, logoutResp))
	}
	_ = logoutResp.Body.Close()

	meAfterLogoutReq, err := http.NewRequest(http.MethodGet, server.URL+"/api/auth/me", nil)
	if err != nil {
		t.Fatalf("build me request after logout: %v", err)
	}
	meAfterLogoutReq.Header.Set("Authorization", "Bearer "+loginBody.Token)
	meAfterLogoutResp, err := http.DefaultClient.Do(meAfterLogoutReq)
	if err != nil {
		t.Fatalf("get me after logout: %v", err)
	}
	if meAfterLogoutResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", meAfterLogoutResp.StatusCode)
	}
	_ = meAfterLogoutResp.Body.Close()
}

func TestAuthRejectsInvalidCredentials(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	shortPasswordResp := testutil.PostJSON(t, server.URL+"/api/auth/register", `{"email":"bad@example.com","password":"short"}`)
	if shortPasswordResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", shortPasswordResp.StatusCode)
	}
	_ = shortPasswordResp.Body.Close()

	loginResp := testutil.PostJSON(t, server.URL+"/api/auth/login", `{"email":"missing@example.com","password":"password123"}`)
	if loginResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", loginResp.StatusCode)
	}
	_ = loginResp.Body.Close()
}
