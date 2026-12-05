package oauth

import (
	"net/http/httptest"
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
