// Package security — always-on secret protection (cannot be disabled by config).
package security

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Always-on: no config flag turns this off.

var secretPathNames = []string{
	".env", ".env.local", ".env.production", ".env.development", ".env.staging",
	".netrc", ".npmrc", ".pypirc",
	"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519",
	"credentials.json", "service-account.json", "service_account.json",
	"secrets.yaml", "secrets.yml", "secrets.json",
	"auth.json", "token.json", "api_keys.json",
	".aws", "credentials",
}

var secretPathExt = []string{
	".pem", ".p12", ".pfx", ".jks", ".keystore", ".kdbx",
}

var secretPathSubstr = []string{
	".env.", "id_rsa", "id_ed25519", "private_key", "service-account",
	"service_account", "firebase-adminsdk",
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`(?i)gh[pousr]_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`(?i)github_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`(?i)sk-[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`(?i)sk-proj-[A-Za-z0-9_-]{20,}`),
	regexp.MustCompile(`(?i)xox[baprs]-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`(?i)AIza[0-9A-Za-z_-]{30,}`),
	regexp.MustCompile(`(?i)ya29\.[0-9A-Za-z_-]+`),
	regexp.MustCompile(`(?i)xai-[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`(?i)(api[_-]?key|api[_-]?secret|access[_-]?token|auth[_-]?token|client[_-]?secret|private[_-]?key|secret[_-]?key)\s*[=:]\s*["']?[^\s"']{12,}`),
	regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._\-+/=]{20,}`),
	regexp.MustCompile(`(?i)Basic\s+[A-Za-z0-9+/=]{20,}`),
}

const redactedPlaceholder = "[REDACTED_SECRET]"

// ForbiddenSecretPath reports whether a filesystem path looks like a secrets store.
// Always enforced — not configurable.
func ForbiddenSecretPath(p string) error {
	base := strings.ToLower(filepath.Base(p))
	for _, n := range secretPathNames {
		if base == n {
			return denyError("security: refusing to access secret path " + base + " (always-on secret guard)")
		}
	}
	for _, ext := range secretPathExt {
		if strings.HasSuffix(base, ext) {
			return denyError("security: refusing to access secret file type " + ext + " (always-on secret guard)")
		}
	}
	if strings.HasSuffix(base, ".pub") {
		return nil
	}
	low := strings.ToLower(filepath.ToSlash(p))
	if strings.Contains(low, "/.ssh/") {
		switch base {
		case "config", "known_hosts", "authorized_keys":
			return nil
		}
		if strings.HasSuffix(base, ".pub") {
			return nil
		}
		return denyError("security: refusing access under .ssh to non-public material (always-on secret guard)")
	}
	for _, sub := range secretPathSubstr {
		if strings.Contains(base, sub) || strings.Contains(low, "/"+sub) {
			return denyError("security: refusing path that looks like secrets storage (always-on secret guard)")
		}
	}
	return nil
}

// ContainsSecret reports whether s likely embeds a credential.
func ContainsSecret(s string) bool {
	if s == "" {
		return false
	}
	for _, re := range secretPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

// RedactText replaces detected secret substrings. Always available; not optional.
func RedactText(s string) (out string, found bool) {
	if s == "" {
		return s, false
	}
	out = s
	for _, re := range secretPatterns {
		if re.MatchString(out) {
			found = true
			out = re.ReplaceAllString(out, redactedPlaceholder)
		}
	}
	return out, found
}

// GuardRead applies always-on path + content rules for a file read.
func GuardRead(path, content string) (string, error) {
	if err := ForbiddenSecretPath(path); err != nil {
		return "", err
	}
	if redacted, found := RedactText(content); found {
		return redacted, nil
	}
	return content, nil
}
