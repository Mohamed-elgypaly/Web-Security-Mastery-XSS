package xssguard

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWithCSPNonce(t *testing.T) {
	var seenNonces []string
	h := WithCSPNonce(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := NonceFromContext(r.Context())
		if n == "" {
			t.Fatal("expected non-empty nonce in request context")
		}
		seenNonces = append(seenNonces, n)
		w.WriteHeader(http.StatusOK)
	}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/", nil))
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/", nil))

	if len(seenNonces) != 2 || seenNonces[0] == seenNonces[1] {
		t.Fatalf("expected unique per-request CSP nonces, got %v", seenNonces)
	}
	csp := rec1.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "'nonce-"+seenNonces[0]+"'") || !strings.Contains(csp, "object-src 'none'") {
		t.Fatalf("unexpected CSP header: %s", csp)
	}
}

func TestSanitizeHrefAndRenderSafeBadge(t *testing.T) {
	maliciousURLs := []string{
		"javascript:alert(document.domain)",
		"JaVaScRiPt:alert(1)",
		"   \t\njavascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"vbscript:msgbox(1)",
		"//evil.example/phish",
	}
	for _, bad := range maliciousURLs {
		got, ok := SanitizeHref(bad)
		if ok || got != "#" {
			t.Fatalf("expected %q to be blocked, got (%q, %v)", bad, got, ok)
		}
	}

	if got, ok := SanitizeHref("https://mohamed-elgypaly.github.io/projects"); !ok || got == "#" {
		t.Fatalf("expected valid https URL to pass, got %q", got)
	}
	if got, ok := SanitizeHref("/dashboard/settings"); !ok || got != "/dashboard/settings" {
		t.Fatalf("expected relative path to pass, got %q", got)
	}

	var buf bytes.Buffer
	err := RenderSafeBadge(&buf, `<img src=x onerror=alert(1)>`, "javascript:alert(1)")
	if err != nil {
		t.Fatalf("RenderSafeBadge error: %v", err)
	}
	htmlOut := buf.String()
	if strings.Contains(htmlOut, "javascript:") || strings.Contains(htmlOut, "<img") {
		t.Fatalf("unsafe output rendered: %s", htmlOut)
	}
	if !strings.Contains(htmlOut, `href="#"`) || !strings.Contains(htmlOut, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Fatalf("expected escaped HTML and neutralized href, got: %s", htmlOut)
	}
}
