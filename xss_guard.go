package xssguard

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode"
)

type ctxKey struct{}

// GenerateNonce returns a 128-bit base64-encoded cryptographic CSP nonce.
func GenerateNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf), nil
}

// NonceFromContext extracts the per-request CSP nonce attached by WithCSPNonce.
func NonceFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ctxKey{}).(string)
	return v
}

// WithCSPNonce attaches a fresh cryptographic CSP nonce header and defensive browser headers.
func WithCSPNonce(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := GenerateNonce()
		if err != nil {
			http.Error(w, "failed to initialize security policy", http.StatusInternalServerError)
			return
		}
		csp := fmt.Sprintf(
			"default-src 'self'; script-src 'nonce-%s' 'strict-dynamic'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'",
			nonce,
		)
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		ctx := context.WithValue(r.Context(), ctxKey{}, nonce)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SanitizeHref strips control/whitespace obfuscation and permits only relative paths ("/...")
// or explicit http/https/mailto schemes, blocking javascript:, data:, and vbscript: URIs.
func SanitizeHref(raw string) (string, bool) {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))

	if cleaned == "" {
		return "#", false
	}
	if strings.HasPrefix(cleaned, "/") && !strings.HasPrefix(cleaned, "//") && !strings.HasPrefix(cleaned, `/\`) {
		return cleaned, true
	}

	u, err := url.Parse(cleaned)
	if err != nil || u.Scheme == "" {
		return "#", false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Host == "" {
			return "#", false
		}
		return u.String(), true
	case "mailto":
		return u.String(), true
	default:
		return "#", false
	}
}

var badgeTpl = template.Must(template.New("badge").Parse(
	`<a class="user-badge" href="{{.Href}}" rel="noopener noreferrer">{{.Username}}</a>`,
))

// RenderSafeBadge renders an HTML anchor using context-aware html/template escaping and strict URL scheme allowlisting.
func RenderSafeBadge(w io.Writer, username, profileURL string) error {
	safeHref, _ := SanitizeHref(profileURL)
	return badgeTpl.Execute(w, struct {
		Username string
		Href     string
	}{
		Username: username,
		Href:     safeHref,
	})
}
