# Cross-Site Scripting (XSS) Audit Checklist & Go CSP/Output-Encoding Guard

Practical XSS assessment notes paired with a zero-dependency Go `net/http` defensive package (`xssguard`) implementing per-request cryptographic Content-Security-Policy (`CSP`) nonces, context-aware `html/template` rendering, and strict URI scheme allowlisting (`http`/`https`/`mailto`) against `javascript:` and `data:` payloads.

## Included Components
- `xss_guard.go` & `xss_guard_test.go` — Per-request CSP nonce middleware (`'strict-dynamic'`), control-character-resistant `SanitizeHref`, and `html/template` context-aware badge rendering.
- `Hunting_Checklist.md` — Structured DOM, Reflected, and Stored XSS review checklist across HTML, attribute, URL, and JavaScript sinks.

## Verify Locally

```bash
go vet ./...
go test -race -v ./...
```
