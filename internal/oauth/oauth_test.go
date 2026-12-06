package oauth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthorizeGETRendersConsentTemplateLiterally(t *testing.T) {
	s := &Server{clients: make(map[string]*client), codes: make(map[string]*authCode), tokens: make(map[string]*accessToken), ResourcePath: "/mcp"}
	s.clients["test-client"] = &client{
		ID:           "test-client",
		Name:         "Test App",
		RedirectURIs: []string{"http://127.0.0.1/callback"},
	}

	req := httptest.NewRequest("GET", "/oauth/authorize?client_id=test-client&redirect_uri=http%3A%2F%2F127.0.0.1%2Fcallback&response_type=code&code_challenge=challenge&code_challenge_method=S256", nil)
	rec := httptest.NewRecorder()
	s.authorizeGET(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "width:100%") {
		t.Fatal("CSS percentage was not preserved in rendered consent page")
	}
	if !strings.Contains(body, "Test App") {
		t.Fatal("client name was not rendered")
	}
	if strings.Contains(body, "{{") || strings.Contains(body, "%!") {
		t.Fatal("template contains an unresolved placeholder or formatting error")
	}
}

func TestClientPersistenceAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "oauth-clients.json")
	s1 := New("", path)
	s1.mu.Lock()
	s1.clients["persist-me"] = &client{
		ID: "persist-me", Name: "Persisted",
		RedirectURIs: []string{"https://example.com/cb"},
	}
	if err := s1.saveClientsLocked(); err != nil {
		t.Fatal(err)
	}
	s1.mu.Unlock()

	s2 := New("", path)
	s2.mu.RLock()
	c, ok := s2.clients["persist-me"]
	s2.mu.RUnlock()
	if !ok || c.Name != "Persisted" {
		t.Fatalf("client not restored: ok=%v c=%+v", ok, c)
	}
}

func TestApproveRequiresBearerWhenConfigured(t *testing.T) {
	s := New("", "")
	s.SetStaticBearer("secret-token")
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", RedirectURIs: []string{"http://127.0.0.1/callback"}}
	s.mu.Unlock()

	form := url.Values{
		"decision":              {"approve"},
		"client_id":             {"c1"},
		"redirect_uri":          {"http://127.0.0.1/callback"},
		"code_challenge":        {"x"},
		"code_challenge_method": {"S256"},
		"scope":                 {"mcp"},
	}
	req := httptest.NewRequest("POST", "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.authorizePOST(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestApproveRedirectMismatchMessage(t *testing.T) {
	s := New("", "")
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", RedirectURIs: []string{"http://127.0.0.1/callback"}}
	s.mu.Unlock()

	form := url.Values{
		"decision":              {"approve"},
		"client_id":             {"c1"},
		"redirect_uri":          {"http://evil.example/cb"},
		"code_challenge":        {"x"},
		"code_challenge_method": {"S256"},
	}
	req := httptest.NewRequest("POST", "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.authorizePOST(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "redirect_uri mismatch") {
		t.Fatalf("body=%s", rec.Body.String())
	}
}

func TestRedirectURITrailingSlashTolerance(t *testing.T) {
	if !redirectURIAllowed([]string{"https://a.com/cb"}, "https://a.com/cb/") {
		t.Fatal("expected trailing slash tolerance")
	}
}
