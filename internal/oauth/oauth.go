// Package oauth implements a minimal OAuth 2.1 authorization server with
// PKCE (S256), dynamic client registration, and protected-resource metadata
// suitable for MCP Streamable HTTP clients (Grok, Claude, Composio, ...).
//
// Tokens are opaque and stored in memory. Registered clients are persisted
// to disk so restarts do not invalidate in-flight consent. The static Bearer
// token from config continues to work alongside OAuth access tokens.
package oauth

// TEMPORARY RESTORE MARKER - full file will follow in next commit if truncated
