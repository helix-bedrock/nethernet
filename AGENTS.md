# AGENTS.md

Rules for AI coding agents working in this repo. Also read the org-wide rules in
`../.github/AGENT_RULES.md` (online:
<https://github.com/helix-bedrock/.github/blob/main/AGENT_RULES.md>). Where they
disagree, this file wins for this repo.

## What this repo is

The NetherNet transport for Helix: Minecraft Bedrock connections over WebRTC
data channels, LAN discovery, and signaling. The WebRTC stack itself is Pion.

## Commands

```bash
go build ./...
go vet ./...
golangci-lint run
go test -race ./...
```

## Layout

- Root package: `Listener`, `Dialer`, `Conn`, signaling and negotiation, port mappings (`portmapping.go`, BDS's server-udp-ports), the server identity key file (`identity_key.go`, as BDS keeps it) and limits and pion settings (`limits.go`).
- `discovery`: LAN discovery packets and listener.
- `endpoint`: HTTP signaling as BDS does it (`Handler.ServeListener` is its own HTTP server, with its routes, replies, limits and TLS refusal), and signaling through Minecraft services.
- `signaling`: signing in to Microsoft's signaling service as BDS does (Azure AD token, WebSocket JSON-RPC, ICE servers).
- `examples`: runnable examples.

## No hard-coded values (strict)

No raw strings, keys, IDs or numbers for things that have a name: use typed values, or one named
constant in the package that owns them. Values belong to their type as fields and methods, come from
the game data or a rule, and have one source; no copied code and no special cases. What a server
owner may want to change goes in the config. Never add a new one, fix what you touch. Full rule:
"No hard-coded values" in `../.github/AGENT_RULES.md`.

## Invariants: do not break these

1. Behaviour matches vanilla Bedrock NetherNet for real clients. The limits in `limits.go`, the per-address cap in `endpoint/server.go` and the local-only LAN check in `discovery/local.go` are stricter than BDS on purpose: they only stop floods and oversized input.
2. The original MIT license of the first import stays in `licenses/`, and `CREDITS.md` keeps listing it.
3. Never panic (see the org rules).

## Gotchas

- **Tests open sockets on loopback only**, or the Windows firewall asks the user about every test binary. Give each `ListenConfig` and `Dialer` in a test `API: loopback.API(ApplySettings)` (`internal/loopback`), listen on `127.0.0.1:0`, and never on `""`, `:port` or `0.0.0.0`.
- Imported from go-nethernet; see `CREDITS.md`.
