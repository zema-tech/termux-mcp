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
	consent   ConsentInfo
}

// ConsentInfo describes what an approved client can actually reach under the
// current server configuration, so the consent page shows real permissions
// instead of a generic list.
type ConsentInfo struct {
	Sensitive bool
	Dangerous bool
	Shell     bool
	// FileRoots are the effective file roots after config defaults are
	// applied (empty config means $HOME + /sdcard in the files module),
	// never the raw config value.
	FileRoots []string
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

// SetConsentInfo records the effective permissions shown on the consent page.
func (s *Server) SetConsentInfo(info ConsentInfo) {
	s.mu.Lock()
	s.consent = info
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
	// WriteFile does not tighten permissions on a pre-existing tmp file.
	if err := os.Chmod(tmp, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.StorePath)
}

func (s *Server) baseURL(r *http.Request) string {
	if s.PublicBase != "" {
		return s.PublicBase
	}
	// Forwarded headers come from the tunnel proxy, but on a direct LAN
	// connection any client can send them: only accept well-formed values
	// so metadata URLs cannot be poisoned with arbitrary schemes/hosts.
	scheme := "https"
	switch p := strings.ToLower(r.Header.Get("X-Forwarded-Proto")); p {
	case "http", "https":
		scheme = p
	default:
		if r.TLS == nil {
			scheme = "http"
		}
	}
	host := r.Host
	if fh := r.Header.Get("X-Forwarded-Host"); validHost(fh) {
		host = fh
	}
	if !validHost(host) {
		host = "localhost"
	}
	return scheme + "://" + host
}

func validHost(h string) bool {
	if h == "" || strings.ContainsAny(h, " /\\@") {
		return false
	}
	u, err := url.Parse("//" + h)
	return err == nil && u.Host == h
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
	// Registration is unauthenticated: cap the body well below the global
	// limit so a single request cannot bloat the persisted client store.
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
		return
	}
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > 5 {
		http.Error(w, `{"error":"invalid_redirect_uri"}`, http.StatusBadRequest)
		return
	}
	for _, u := range req.RedirectURIs {
		if !validRedirectURI(u) {
			http.Error(w, `{"error":"invalid_redirect_uri"}`, http.StatusBadRequest)
			return
		}
	}
	if len(req.ClientName) > 200 {
		http.Error(w, `{"error":"invalid_client_name"}`, http.StatusBadRequest)
		return
	}
	if req.LogoURI != "" {
		u, err := url.Parse(req.LogoURI)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(req.LogoURI) > 2048 {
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
	if scope != "mcp" {
		http.Error(w, "unsupported scope", http.StatusBadRequest)
		return
	}
	if !validCodeChallenge(challenge) {
		http.Error(w, "invalid code_challenge", http.StatusBadRequest)
		return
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
	s.mu.RLock()
	staticSet := s.StaticBearer != ""
	consent := s.consent
	s.mu.RUnlock()
	tokenLabel, tokenAttr := "obbligatorio", "required"
	tokenHelp := "Incolla il valore di <code>auth.token</code> da <code>$PREFIX/var/lib/termux-mcp/config.yaml</code> <strong>senza</strong> prefisso <code>Bearer</code>. È la prova che sei il proprietario del dispositivo: senza, l'approvazione viene rifiutata."
	if !staticSet {
		tokenLabel, tokenAttr = "non configurato", "disabled"
		tokenHelp = "<strong>Attenzione:</strong> sul server non è configurato nessun <code>auth.token</code>, quindi non c'è modo di verificare il proprietario e l'approvazione è disabilitata. Genera un token con <code>termux-mcp token new --write</code> e riprova."
	}
	redirectHost := redirectURI
	if u, err := url.Parse(redirectURI); err == nil && u.Host != "" {
		redirectHost = u.Host
	}
	setSecurityHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := strings.NewReplacer(
		"{{LOGO_BLOCK}}", logoBlock,
		"{{APP_NAME}}", html.EscapeString(name),
		"{{CLIENT_ID}}", html.EscapeString(clientID),
		"{{REDIRECT_URI}}", html.EscapeString(redirectURI),
		"{{REDIRECT_HOST}}", html.EscapeString(redirectHost),
		"{{PERMISSION_ROWS}}", permissionRows(consent),
		"{{STATE}}", html.EscapeString(state),
		"{{CODE_CHALLENGE}}", html.EscapeString(challenge),
		"{{CODE_CHALLENGE_METHOD}}", html.EscapeString(method),
		"{{SCOPE}}", html.EscapeString(scope),
		"{{TOKEN_LABEL}}", tokenLabel,
		"{{TOKEN_ATTR}}", tokenAttr,
		"{{TOKEN_HELP}}", tokenHelp,
	).Replace(consentHTML)
	_, _ = io.WriteString(w, page)
}

func (s *Server) authorizePOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if r.Form.Get("decision") != "approve" {
		// Only redirect to a URI registered for this client. Redirecting to
		// an arbitrary form-supplied URI would make this endpoint an open
		// redirector on the tunnel hostname.
		ru := r.Form.Get("redirect_uri")
		s.mu.RLock()
		c, ok := s.clients[r.Form.Get("client_id")]
		var registered []string
		if ok {
			registered = append([]string{}, c.RedirectURIs...)
		}
		s.mu.RUnlock()
		if ok && redirectURIAllowed(registered, ru) {
			if u, err := url.Parse(ru); err == nil {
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

	if scope != "mcp" {
		http.Error(w, "unsupported scope", http.StatusBadRequest)
		return
	}
	if !validCodeChallenge(challenge) || (method != "" && method != "S256") {
		http.Error(w, "invalid code_challenge", http.StatusBadRequest)
		return
	}
	if method == "" {
		method = "S256"
	}
	s.mu.RLock()
	static := s.StaticBearer
	s.mu.RUnlock()
	if static == "" {
		// Fail closed: without a static token there is no proof that the
		// person approving owns the device, so anyone who can reach the
		// consent page (e.g. through a tunnel) could approve themselves.
		slog.Warn("oauth: approve rejected — no static bearer configured", "client_id", clientID)
		http.Error(w, "approval disabled: no auth.token configured on the server (run: termux-mcp token new --write)", http.StatusServiceUnavailable)
		return
	}
	pasted := strings.TrimSpace(r.Form.Get("bearer_token"))
	if len(pasted) >= 7 && strings.EqualFold(pasted[:7], "Bearer ") {
		pasted = strings.TrimSpace(pasted[7:])
	}
	{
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
	c, clientOK := s.clients[clientID]
	if !clientOK {
		writeOAuthError(w, "invalid_client", "unknown client", http.StatusUnauthorized)
		return
	}
	if c.Secret != "" {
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
	setSecurityHeaders(w)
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
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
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
		// An empty client_id/code/token would be far worse than crashing:
		// crypto/rand failure means the platform RNG is broken.
		panic("oauth: crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// setSecurityHeaders hardens the HTML consent/landing pages: no framing
// (clickjacking), no scripts, no caching of a page that carries PKCE state.
func setSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src https:; base-uri 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
}

// validRedirectURI accepts https URIs and http loopback URIs (local MCP
// clients), without fragments or embedded credentials.
func validRedirectURI(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Fragment != "" || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		host := u.Hostname()
		return host == "localhost" || host == "127.0.0.1" || host == "::1"
	default:
		return false
	}
}

// validCodeChallenge checks the RFC 7636 shape of a PKCE S256 challenge:
// 43-128 unreserved/base64url characters.
func validCodeChallenge(c string) bool {
	if len(c) < 43 || len(c) > 128 {
		return false
	}
	for _, r := range c {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '-' || r == '.' || r == '_' || r == '~':
		default:
			return false
		}
	}
	return true
}

func permissionRows(info ConsentInfo) string {
	// FileRoots must carry the *effective* roots (see ConsentInfo): an empty
	// config list means the files module falls back to $HOME + /sdcard, and
	// the consent page must never claim "no roots" in that case.
	roots := "root predefinite: cartella home e /sdcard"
	if len(info.FileRoots) > 0 {
		roots = "root: " + strings.Join(info.FileRoots, ", ")
	}
	type row struct {
		title string
		desc  string
		on    bool
	}
	rows := []row{
		{"Device tools", "Batteria, sensori, posizione, clipboard, info di sistema", true},
		{"Files", roots, info.Sensitive},
		{"Shell", "Comandi shell con allowlist", info.Shell && info.Dangerous},
		{"Tool sensitive", "SMS, contatti, media, file", info.Sensitive},
		{"Tool dangerous", "UI automation, shell, azioni distruttive", info.Dangerous},
	}
	var b strings.Builder
	for i, r := range rows {
		pill, label := "off", "SPENTI"
		if r.on {
			pill, label = "on", "ATTIVI"
		}
		fmt.Fprintf(&b, "      <li><span class=\"idx\">%02d</span><div class=\"what\"><strong>%s</strong><span class=\"desc\">%s</span></div><span class=\"pill %s\">%s</span></li>",
			i+1, html.EscapeString(r.title), html.EscapeString(r.desc), pill, label)
		if i < len(rows)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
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
		return subtle.ConstantTimeCompare([]byte(calc), []byte(challenge)) == 1
	}
	return false
}
