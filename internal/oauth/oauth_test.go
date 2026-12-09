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

	req := httptest.NewRequest("GET", "/oauth/authorize?client_id=test-client&redirect_uri=http%3A%2F%2F127.0.0.1%2Fcallback&response_type=code&code_challenge=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa&code_challenge_method=S256", nil)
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
		"code_challenge":        {strings.Repeat("a", 43)},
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
	s.SetStaticBearer("secret-token")
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", RedirectURIs: []string{"http://127.0.0.1/callback"}}
	s.mu.Unlock()

	form := url.Values{
		"decision":              {"approve"},
		"client_id":             {"c1"},
		"redirect_uri":          {"http://evil.example/cb"},
		"code_challenge":        {strings.Repeat("a", 43)},
		"code_challenge_method": {"S256"},
		"bearer_token":          {"secret-token"},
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

func TestApproveFailsClosedWithoutStaticBearer(t *testing.T) {
	s := New("", "")
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", RedirectURIs: []string{"https://example.com/cb"}}
	s.mu.Unlock()
	form := url.Values{
		"decision":              {"approve"},
		"client_id":             {"c1"},
		"redirect_uri":          {"https://example.com/cb"},
		"code_challenge":        {strings.Repeat("a", 43)},
		"code_challenge_method": {"S256"},
	}
	req := httptest.NewRequest("POST", "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.authorizePOST(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s, want 503 fail-closed", rec.Code, rec.Body.String())
	}
}

func TestDenyDoesNotOpenRedirect(t *testing.T) {
	s := New("", "")
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", RedirectURIs: []string{"https://example.com/cb"}}
	s.mu.Unlock()
	form := url.Values{
		"decision":     {"deny"},
		"client_id":    {"c1"},
		"redirect_uri": {"https://evil.example/phish"},
		"state":        {"xyz"},
	}
	req := httptest.NewRequest("POST", "/oauth/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.authorizePOST(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403 (no redirect to unregistered URI)", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Fatalf("unexpected Location %q", loc)
	}
}

func TestRegisterRejectsUnsafeRedirectURI(t *testing.T) {
	s := New("", "")
	for _, uri := range []string{
		"http://evil.example/cb",          // plain http, non-loopback
		"https://example.com/cb#fragment", // fragment not allowed
		"javascript:alert(1)",             // non-http scheme
	} {
		body := `{"redirect_uris":["` + uri + `"],"client_name":"x"}`
		req := httptest.NewRequest("POST", "/oauth/register", strings.NewReader(body))
		rec := httptest.NewRecorder()
		s.handleRegister(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("uri %q: status=%d, want 400", uri, rec.Code)
		}
	}
}

func TestConsentPageShowsRedirectHostAndRealPermissions(t *testing.T) {
	s := New("", "")
	s.SetStaticBearer("secret-token")
	s.SetConsentInfo(ConsentInfo{Shell: false, Dangerous: true, FileRoots: []string{"/sdcard"}})
	s.mu.Lock()
	s.clients["c1"] = &client{ID: "c1", Name: "Composio", RedirectURIs: []string{"https://backend.example.com/cb"}}
	s.mu.Unlock()
	req := httptest.NewRequest("GET", "/oauth/authorize?client_id=c1&redirect_uri=https%3A%2F%2Fbackend.example.com%2Fcb&response_type=code&code_challenge="+strings.Repeat("a", 43)+"&code_challenge_method=S256", nil)
	rec := httptest.NewRecorder()
	s.authorizeGET(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{"backend.example.com", "formnovalidate", "/sdcard", "Tool dangerous", "ATTIVI", `lang="it"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("consent page missing %q", want)
		}
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing Content-Security-Policy header")
	}
}

func TestConsentPageEmptyFileRootsShowsDefaults(t *testing.T) {
	// Regression (Codex P2 on PR #12): empty file_roots means the files
	// module defaults to $HOME + /sdcard; the consent page must not claim
	// there are no roots.
	rows := permissionRows(ConsentInfo{Sensitive: true})
	if strings.Contains(rows, "nessuna root") {
		t.Fatalf("empty roots must not render as no access:\n%s", rows)
	}
	if !strings.Contains(rows, "/sdcard") || !strings.Contains(rows, "home") {
		t.Fatalf("empty roots must show the defaults:\n%s", rows)
	}
}
