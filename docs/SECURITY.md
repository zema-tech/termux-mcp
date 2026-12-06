# Security model

See repository docs for the full security model.

## Always-on secret guard

Independent of `hard_mode` and tool tiers — **cannot be disabled**:

1. **Path block** — refuses access to `.env*`, `*.pem`, SSH private keys, `credentials.json`, service-account files, etc.
2. **Content redaction** — `read_file` and shell stdout/stderr replace API keys, tokens, private key blocks with `[REDACTED_SECRET]`.
3. **Audit** — argument values matching secret patterns are redacted even when the key name is not sensitive.

There is no config flag to turn this off.
