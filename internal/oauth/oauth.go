// Package oauth implements a minimal OAuth 2.1 authorization server with
// PKCE (S256), dynamic client registration, and protected-resource metadata
// suitable for MCP Streamable HTTP clients (Grok, Claude, Composio, ...).
//
// Tokens are opaque and stored in memory. Registered clients are persisted
// to disk so restarts do not invalidate in-flight consent. The static Bearer
// token from config continues to work alongside OAuth access tokens.
package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	codeTTL              = 10 * time.Minute
	tokenTTL             = 24 * time.Hour
	maxRegisteredClients = 256
)

// Server is an in-process OAuth 2.1 AS + resource server helper.
type Server struct {
	mu           sync.RWMutex
	clients      map[string]*client
	codes        map[string]*authCode
	tokens       map[string]*accessToken
	PublicBase   string
	ResourcePath string
	StaticBearer string
	// StorePath is where registered clients are persisted (JSON). Empty disables persistence.
	StorePath string
}

type client struct {
	ID           string    `json:"client_id"`
	Secret       string    `json:"client_secret,omitempty"`
	RedirectURIs []string  `json:"redirect_uris"`
	Name         string    `json:"client_name,omitempty"`
	LogoURI      string    `json:"logo_uri,omitempty"`
	Created      time.Time `json:"created"`
}

type authCode struct {
	Code                string
	ClientID            string
	RedirectURI         string
	CodeChallenge       string
	CodeChallengeMethod string
	Scope               string
	Expires             time.Time
	Used                bool
}

type accessToken struct {
	Token    string
	ClientID string
	Scope    string
	Expires  time.Time
	Created  time.Time
}

type clientsFile struct {
	Clients []*client `json:"clients"`
}

// New creates an OAuth server. publicBase may be empty (inferred per-request).
// storePath, when non-empty, loads/saves registered clients across restarts.
func New(publicBase, storePath string) *Server {
	s := &Server{
		clients:      make(map[string]*client),
		codes:        make(map[string]*authCode),
		tokens:       make(map[string]*accessToken),
		PublicBase:   strings.TrimRight(publicBase, "/"),
		ResourcePath: "/mcp",
		StorePath:    storePath,
	}
	if err := s.loadClients(); err != nil {
		slog.Warn("oauth: could not load persisted clients", "path", storePath, "err", err)
	} else if storePath != "" {
		s.mu.RLock()
		n := len(s.clients)
		s.mu.RUnlock()
		if n > 0 {
			slog.Info("oauth: restored registered clients", "count", n, "path", storePath)
		}
	}
	go s.janitor()
	return s
}

// SetStaticBearer configures the static token required on the consent form
// when non-empty. Approve without a matching token is rejected.
func (s *Server) SetStaticBearer(token string) {
	s.mu.Lock()
	s.StaticBearer = token
	s.mu.Unlock()
}

func (s *Server) janitor() {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for range t.C {
		now := time.Now()
		s.mu.Lock()
		for k, c := range s.codes {
			if now.After(c.Expires) {
				delete(s.codes, k)
			}
		}
		for k, tk := range s.tokens {
			if now.After(tk.Expires) {
				delete(s.tokens, k)
			}
		}
		s.mu.Unlock()
	}
}

func (s *Server) loadClients() error {
	if s.StorePath == "" {
		return nil
	}
	data, err := os.ReadFile(s.StorePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var f clientsFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range f.Clients {
		if c == nil || c.ID == "" {
			continue
		}
		s.clients[c.ID] = c
	}
	return nil
}

func (s *Server) saveClientsLocked() error {
	if s.StorePath == "" {
		return nil
	}
	f := clientsFile{Clients: make([]*client, 0, len(s.clients))}
	for _, c := range s.clients {
		f.Clients = append(f.Clients, c)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.StorePath), 0o700); err != nil {
		return err
	}
	tmp := s.StorePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.StorePath)
}

func (s *Server) baseURL(r *http.Request) string {
	if s.PublicBase != "" {
		return s.PublicBase
	}
	scheme := "https"
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = p
	} else if r.TLS == nil {
		scheme = "http"
	}
	host := r.Host
	if fh := r.Header.Get("X-Forwarded-Host"); fh != "" {
		host = fh
	}
	return scheme + "://" + host
}

func (s *Server) resourceURL(r *http.Request) string {
	return s.baseURL(r) + s.ResourcePath
}

// ValidAccessToken reports whether token is a live OAuth access token.
func (s *Server) ValidAccessToken(token string) bool {
	if token == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	at, ok := s.tokens[token]
	return ok && time.Now().Before(at.Expires)
}

// Mount registers all OAuth routes on mux.
func (s *Server) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/.well-known/oauth-protected-resource", s.handleProtectedResource)
	mux.HandleFunc("/.well-known/oauth-authorization-server", s.handleASMetadata)
	mux.HandleFunc("/oauth/register", s.handleRegister)
	mux.HandleFunc("/oauth/authorize", s.handleAuthorize)
	mux.HandleFunc("/oauth/token", s.handleToken)
	mux.HandleFunc("/oauth/consent", s.handleConsentPage)
}

func (s *Server) handleProtectedResource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	base := s.baseURL(r)
	writeJSON(w, map[string]any{
		"resource":                 s.resourceURL(r),
		"authorization_servers":    []string{base},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{"mcp"},
		"resource_name":            "termux-mcp",
	})
}

func (s *Server) handleASMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	base := s.baseURL(r)
	writeJSON(w, map[string]any{
		"issuer":                                base,
		"authorization_endpoint":                base + "/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"registration_endpoint":                 base + "/oauth/register",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post"},
		"scopes_supported":                      []string{"mcp"},
	})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	full := len(s.clients) >= maxRegisteredClients
	s.mu.RUnlock()
	if full {
		http.Error(w, `{"error":"server_error","error_description":"client registry full"}`, http.StatusServiceUnavailable)
		return
	}
	var req struct {
		RedirectURIs []string `json:"redirect_uris"`
		ClientName   string   `json:"client_name"`
		LogoURI      string   `json:"logo_uri"`
		TokenAuth    string   `json:"token_endpoint_auth_method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
		return
	}
	if len(req.RedirectURIs) == 0 {
		http.Error(w, `{"error":"invalid_redirect_uri"}`, http.StatusBadRequest)
		return
	}
	for _, u := range req.RedirectURIs {
		if _, err := url.ParseRequestURI(u); err != nil {
			http.Error(w, `{"error":"invalid_redirect_uri"}`, http.StatusBadRequest)
			return
		}
	}
	if req.LogoURI != "" {
		if u, err := url.ParseRequestURI(req.LogoURI); err != nil || (u.Scheme != "https" && u.Scheme != "http") {
			http.Error(w, `{"error":"invalid_logo_uri"}`, http.StatusBadRequest)
			return
		}
	}
	id := randomToken(16)
	secret := ""
	if req.TokenAuth == "client_secret_post" || req.TokenAuth == "client_secret_basic" {
		secret = randomToken(24)
	}
	c := &client{
		ID: id, Secret: secret, RedirectURIs: req.RedirectURIs,
		Name: req.ClientName, LogoURI: req.LogoURI, Created: time.Now(),
	}
	s.mu.Lock()
	s.clients[id] = c
	if err := s.saveClientsLocked(); err != nil {
		slog.Warn("oauth: persist clients failed after register", "err", err)
	}
	s.mu.Unlock()

	slog.Info("oauth: client registered",
		"client_id", id,
		"name", c.Name,
		"redirect_uris", c.RedirectURIs,
	)

	resp := map[string]any{
		"client_id":                  id,
		"client_id_issued_at":        c.Created.Unix(),
		"redirect_uris":              c.RedirectURIs,
		"grant_types":                []string{"authorization_code"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	}
	if secret != "" {
		resp["client_secret"] = secret
		resp["token_endpoint_auth_method"] = req.TokenAuth
	}
	if req.ClientName != "" {
		resp["client_name"] = req.ClientName
	}
	if req.LogoURI != "" {
		resp["logo_uri"] = req.LogoURI
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.authorizeGET(w, r)
	case http.MethodPost:
		s.authorizePOST(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) authorizeGET(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	clientID := q.Get("client_id")
	redirectURI := q.Get("redirect_uri")
	respType := q.Get("response_type")
	state := q.Get("state")
	challenge := q.Get("code_challenge")
	method := q.Get("code_challenge_method")
	scope := q.Get("scope")
	if scope == "" {
		scope = "mcp"
	}
	if respType != "code" {
		http.Error(w, "unsupported response_type", http.StatusBadRequest)
		return
	}
	if clientID == "" || redirectURI == "" || challenge == "" {
		http.Error(w, "missing required parameters", http.StatusBadRequest)
		return
	}
	if method != "" && method != "S256" {
		http.Error(w, "code_challenge_method must be S256", http.StatusBadRequest)
		return
	}
	if method == "" {
		method = "S256"
	}
	s.mu.RLock()
	c, ok := s.clients[clientID]
	s.mu.RUnlock()
	if !ok {
		slog.Warn("oauth: authorize GET unknown client", "client_id", clientID)
		http.Error(w, fmt.Sprintf("unknown client_id=%s (client not registered — start OAuth again from the AI client)", clientID), http.StatusBadRequest)
		return
	}
	if !redirectURIAllowed(c.RedirectURIs, redirectURI) {
		slog.Warn("oauth: authorize GET redirect mismatch",
			"client_id", clientID,
			"got", redirectURI,
			"registered", c.RedirectURIs,
		)
		http.Error(w, fmt.Sprintf("redirect_uri mismatch: got=%q registered=%v", redirectURI, c.RedirectURIs), http.StatusBadRequest)
		return
	}
	name := c.Name
	if name == "" {
		name = clientID
	}
	initial := strings.ToUpper(string([]rune(name)[0]))
	logoBlock := fmt.Sprintf(`<div class="app-avatar" aria-hidden="true">%s</div>`, html.EscapeString(initial))
	if c.LogoURI != "" {
		logoBlock = fmt.Sprintf(`<img class="app-logo" src="%s" alt="" width="56" height="56" referrerpolicy="no-referrer">`, html.EscapeString(c.LogoURI))
	}
	tokenRequired := ""
	s.mu.RLock()
	staticSet := s.StaticBearer != ""
	s.mu.RUnlock()
	if staticSet {
		tokenRequired = "required"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := strings.NewReplacer(
		"{{LOGO_BLOCK}}", logoBlock,
		"{{APP_NAME}}", html.EscapeString(name),
		"{{CLIENT_ID}}", html.EscapeString(clientID),
		"{{REDIRECT_URI}}", html.EscapeString(redirectURI),
		"{{STATE}}", html.EscapeString(state),
		"{{CODE_CHALLENGE}}", html.EscapeString(challenge),
		"{{CODE_CHALLENGE_METHOD}}", html.EscapeString(method),
		"{{SCOPE}}", html.EscapeString(scope),
		"{{TOKEN_REQUIRED}}", tokenRequired,
	).Replace(consentHTML)
	_, _ = io.WriteString(w, page)
}

func (s *Server) authorizePOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if r.Form.Get("decision") != "approve" {
		ru := r.Form.Get("redirect_uri")
		if ru != "" {
			u, err := url.Parse(ru)
			if err == nil {
				q := u.Query()
				q.Set("error", "access_denied")
				if st := r.Form.Get("state"); st != "" {
					q.Set("state", st)
				}
				u.RawQuery = q.Encode()
				http.Redirect(w, r, u.String(), http.StatusFound)
				return
			}
		}
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	clientID := r.Form.Get("client_id")
	redirectURI := r.Form.Get("redirect_uri")
	state := r.Form.Get("state")
	challenge := r.Form.Get("code_challenge")
	method := r.Form.Get("code_challenge_method")
	scope := r.Form.Get("scope")
	if scope == "" {
		scope = "mcp"
	}

	s.mu.RLock()
	static := s.StaticBearer
	s.mu.RUnlock()
	pasted := strings.TrimSpace(r.Form.Get("bearer_token"))
	if len(pasted) >= 7 && strings.EqualFold(pasted[:7], "Bearer ") {
		pasted = strings.TrimSpace(pasted[7:])
	}
	if static != "" {
		if pasted == "" {
			slog.Warn("oauth: approve rejected — bearer required but empty", "client_id", clientID)
			http.Error(w, "bearer token required: paste auth.token from config, then Approve", http.StatusUnauthorized)
			return
		}
		if subtle.ConstantTimeCompare([]byte(pasted), []byte(static)) != 1 {
			slog.Warn("oauth: approve rejected — invalid bearer", "client_id", clientID)
			http.Error(w, "invalid bearer token (must match auth.token in config.yaml)", http.StatusUnauthorized)
			return
		}
	}

	s.mu.RLock()
	c, ok := s.clients[clientID]
	var registered []string
	if ok {
		registered = append([]string{}, c.RedirectURIs...)
	}
	s.mu.RUnlock()
	if !ok {
		slog.Warn("oauth: approve unknown client", "client_id", clientID, "redirect_uri", redirectURI)
		http.Error(w, fmt.Sprintf("unknown client_id=%s — client not in registry (start OAuth again from the AI client; registry is now persisted across restarts)", clientID), http.StatusBadRequest)
		return
	}
	if !redirectURIAllowed(registered, redirectURI) {
		slog.Warn("oauth: approve redirect mismatch",
			"client_id", clientID,
			"got", redirectURI,
			"registered", registered,
		)
		http.Error(w, fmt.Sprintf("redirect_uri mismatch: got=%q registered=%v", redirectURI, registered), http.StatusBadRequest)
		return
	}

	code := randomToken(24)
	ac := &authCode{
		Code: code, ClientID: clientID, RedirectURI: redirectURI,
		CodeChallenge: challenge, CodeChallengeMethod: method,
		Scope: scope, Expires: time.Now().Add(codeTTL),
	}
	s.mu.Lock()
	s.codes[code] = ac
	s.mu.Unlock()

	slog.Info("oauth: approved",
		"client_id", clientID,
		"name", c.Name,
		"redirect_uri", redirectURI,
		"scope", scope,
	)

	u, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, "bad redirect", http.StatusBadRequest)
		return
	}
	q := u.Query()
	q.Set("code", code)
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, "invalid_request", "cannot parse form", http.StatusBadRequest)
		return
	}
	if r.Form.Get("grant_type") != "authorization_code" {
		writeOAuthError(w, "unsupported_grant_type", "only authorization_code", http.StatusBadRequest)
		return
	}
	code := r.Form.Get("code")
	redirectURI := r.Form.Get("redirect_uri")
	clientID := r.Form.Get("client_id")
	verifier := r.Form.Get("code_verifier")
	if code == "" || redirectURI == "" || clientID == "" || verifier == "" {
		writeOAuthError(w, "invalid_request", "missing parameters", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ac, ok := s.codes[code]
	if !ok || ac.Used || time.Now().After(ac.Expires) {
		writeOAuthError(w, "invalid_grant", "code invalid or expired", http.StatusBadRequest)
		return
	}
	if ac.ClientID != clientID || ac.RedirectURI != redirectURI {
		writeOAuthError(w, "invalid_grant", "client/redirect mismatch", http.StatusBadRequest)
		return
	}
	if !verifyPKCE(verifier, ac.CodeChallenge, ac.CodeChallengeMethod) {
		writeOAuthError(w, "invalid_grant", "pkce verification failed", http.StatusBadRequest)
		return
	}
	if c, ok := s.clients[clientID]; ok && c.Secret != "" {
		if subtle.ConstantTimeCompare([]byte(r.Form.Get("client_secret")), []byte(c.Secret)) != 1 {
			writeOAuthError(w, "invalid_client", "bad client_secret", http.StatusUnauthorized)
			return
		}
	}
	ac.Used = true
	tok := randomToken(32)
	s.tokens[tok] = &accessToken{
		Token: tok, ClientID: clientID, Scope: ac.Scope,
		Expires: time.Now().Add(tokenTTL), Created: time.Now(),
	}
	slog.Info("oauth: token issued", "client_id", clientID, "expires_in", int(tokenTTL.Seconds()))
	writeJSON(w, map[string]any{
		"access_token": tok, "token_type": "Bearer",
		"expires_in": int(tokenTTL.Seconds()), "scope": ac.Scope,
	})
}

func (s *Server) handleConsentPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, landingHTML)
}

// WWWAuthenticate returns the header value clients use to discover the AS.
func (s *Server) WWWAuthenticate(r *http.Request) string {
	meta := s.baseURL(r) + "/.well-known/oauth-protected-resource"
	return fmt.Sprintf(`Bearer realm="termux-mcp", resource_metadata="%s"`, meta)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeOAuthError(w http.ResponseWriter, code, desc string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": desc})
}

func randomToken(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func containsURI(list []string, u string) bool {
	for _, x := range list {
		if x == u {
			return true
		}
	}
	return false
}

// redirectURIAllowed matches exact URI, or with trailing-slash normalized.
func redirectURIAllowed(list []string, u string) bool {
	if containsURI(list, u) {
		return true
	}
	norm := strings.TrimRight(u, "/")
	for _, x := range list {
		if strings.TrimRight(x, "/") == norm {
			return true
		}
	}
	return false
}

func verifyPKCE(verifier, challenge, method string) bool {
	if method == "" || method == "S256" {
		h := sha256.Sum256([]byte(verifier))
		calc := base64.RawURLEncoding.EncodeToString(h[:])
		return calc == challenge
	}
	return false
}
