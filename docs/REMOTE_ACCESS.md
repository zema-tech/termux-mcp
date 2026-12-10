# Remote access

Three modes:

1. **Local stdio** — `termux-mcp serve stdio` (default). Used by on-device agents.
2. **LAN HTTP** — `termux-mcp serve http` with `server.bind: 0.0.0.0` and a token.
3. **Remote HTTPS** — `termux-mcp tunnel start` (cloudflared quick tunnel).

## 1. LAN

```bash
termux-mcp token new --write
termux-mcp serve http --config $PREFIX/var/lib/termux-mcp/config.yaml
# => http://192.168.x.x:3000/mcp
```

Client config (`claude_desktop_config.json` / MCP settings):

```json
{
  "mcpServers": {
    "termux": {
      "url": "http://192.168.1.20:3000/mcp",
      "headers": { "Authorization": "Bearer YOUR_TOKEN" }
    }
  }
}
```

## 2. Remote via cloudflared

```bash
# Enforce auth (static token and/or OAuth):
# auth.require: true
# auth.token: <from termux-mcp token new --write>
# auth.oauth: true   # default
termux-mcp serve http &
termux-mcp tunnel start                    # prints https://xxx.trycloudflare.com
```

`termux-mcp tunnel start` refuses to run unless `auth.token` is set **and**
either `auth.require: true` or `auth.oauth: true`. The token is always
required: on the OAuth consent page it is the proof that the person
approving owns the device, so OAuth without a token cannot approve anyone.

It also performs a preflight TCP probe against the configured
`server.bind`/`server.port` (wildcard binds are probed on `127.0.0.1`). If no
server is listening it exits before launching cloudflared:

```
tunnel preflight: no server listening at 127.0.0.1:3000 (dial tcp ... connect: connection refused); start it first with: termux-mcp serve http
```

This prevents an orphan quick tunnel that publishes 502s for the whole hostname
lifetime.

Tunnel traffic arrives from the local cloudflared proxy (loopback).

### Static Bearer clients

```json
{
  "mcpServers": {
    "termux": {
      "url": "https://xxx.trycloudflare.com/mcp",
      "headers": { "Authorization": "Bearer YOUR_TOKEN" }
    }
  }
}
```

### OAuth 2.1 clients (Grok custom connector, Claude, Composio)

Point the connector at:

```
https://xxx.trycloudflare.com/mcp
```

The client will:

1. Discover `/.well-known/oauth-protected-resource`
2. Read AS metadata from `/.well-known/oauth-authorization-server`
3. Register via `POST /oauth/register`
4. Open `/oauth/authorize` → paste `auth.token` and **Approva** on the consent page (check the redirect host shown there is really your client)
5. Exchange the code at `/oauth/token` (PKCE S256)
6. Call `/mcp` with `Authorization: Bearer <access_token>`

Optional: set `auth.public_base: "https://xxx.trycloudflare.com"` so metadata
URLs stay stable even if Host headers vary.

## 3. Hosts that only support stdio

Use the `mcp-remote` bridge on the desktop machine:

```bash
npx -y mcp-remote --transport http-first https://xxx.trycloudflare.com/mcp
# then point your stdio host at `npx mcp-remote ...`
```

## Keeping it alive

- `termux-services`: `sv up termux-mcp` (installed by `scripts/install.sh`)
- Termux:Boot: `~/.termux/boot/start-mcp.sh`
- `termux-wake-lock` is taken on start; exempt Termux from battery optimization.
