# Contributing to termux-mcp

Thanks for helping! This is a small Go project; the bar is simple:
changes should be correct, tested, and honest about security impact.

## Development

```bash
go build ./...
go vet ./...
go test -race ./...
gofmt -l .   # must print nothing
```

Go 1.25.5+ (see `go.mod`). Release binaries are built for
`GOOS=android GOARCH=arm64` — a `GOOS=linux` build crashes on Termux
(see `.github/workflows/release.yml` for why), so test on-device when
touching process execution, paths, or syscalls.

## Guidelines

- **Security boundaries first.** Anything touching auth, OAuth, shell
  execution, file roots, or the security gate needs a regression test
  that fails without the change.
- **Fail closed.** Missing tokens, unknown clients, and unverifiable
  downloads must refuse, not degrade to "allow".
- **Docs match code.** If you change a command, default, or permission,
  update `README.md`, `config.example.yaml`, and `docs/` in the same PR.
- **No secrets in PRs.** Never paste tokens, `config.yaml`, audit logs,
  or device data into issues or pull requests.
- Keep tool names unique across modules — duplicates are a startup error.

## Pull requests

Open a PR against `main`, wait for CI, and describe: what changed, why,
how you tested it, and any security implications. See
`docs/AI_REVIEW.md` for the optional AI-review workflow.
