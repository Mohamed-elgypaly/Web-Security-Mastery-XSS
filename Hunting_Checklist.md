# Cross-Site Scripting (XSS) Assessment Checklist

## 1. Context Mapping (Reflection & Storage Sinks)
- [ ] Identify exact output context before testing payloads: HTML body, quoted/unquoted attribute, URL attribute (`href`, `src`, `action`), inline `<script>` string/JSON, or DOM sink.
- [ ] Trace stored user fields rendered across secondary surfaces (admin dashboards, audit logs, invoice PDFs, email previews).

## 2. DOM & Client-Side Sinks
- [ ] Audit dangerous sinks: `innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`, `dangerouslySetInnerHTML`, `v-html`, `eval`, `Function`, and `location.assign`.
- [ ] Inspect `postMessage` event listeners for missing `event.origin` verification.
- [ ] Test user-supplied links (`profile_url`, `website`, `redirect`, Markdown links) for `javascript:` and `data:` scheme execution.

## 3. Content-Security-Policy (CSP) & Mitigations Review
- [ ] Check whether CSP relies on `'unsafe-inline'`, `'unsafe-eval'`, overly broad CDN wildcards (JSONP/Angular gadgets), or static reused nonces.
- [ ] Confirm `X-Content-Type-Options: nosniff` and safe `Content-Disposition: attachment` headers on user-uploaded files (SVG/HTML/XML).
