package handlers

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"codefloe.com/mtlynch/picoshare/random"
)

type contextKey struct {
	name string
}

var contextKeyCSPNonce = new(contextKey{name: "csp-nonce"})

func enforceContentSecurityPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := base64.StdEncoding.EncodeToString(random.Bytes(16))

		type cspDirective struct {
			name   string
			values []string
		}
		directives := []cspDirective{
			{
				// Forbid other sites from embedding any page in a frame.
				name:   "frame-ancestors",
				values: []string{"'none'"},
			},
			{
				// No page needs a <base> tag, so an injected one can't redirect
				// relative URLs.
				name:   "base-uri",
				values: []string{"'none'"},
			},
			{
				// Forms post only back to PicoShare.
				name:   "form-action",
				values: []string{"'self'"},
			},
			{
				name: "default-src",
				values: []string{
					"'self'",
				},
			},
			{
				name: "script-src",
				values: []string{
					"'self'",
					"'nonce-" + nonce + "'",
				},
			},
			{
				name: "style-src-elem",
				values: []string{
					"'self'",
					// Firefox refuses to load an inline <style> tag in an HTML custom
					// element, even if we specify a nonce:
					// https://codefloe.com/mtlynch/picoshare/issues/249
					"'unsafe-inline'",
				},
			},
			{
				name: "img-src",
				values: []string{
					"'self'",
					// Bootstrap uses data URIs for the navbar toggle icon.
					"data:",
				},
			},
			{
				name: "media-src",
				values: []string{
					"'self'",
					// For some reason, Firefox throws an error if we don't allow data in
					// as a media-src, even on pages where there are no video, audio, or
					// track tags.
					"data:",
				},
			},
		}
		policyParts := []string{}
		for _, directive := range directives {
			policyParts = append(policyParts, fmt.Sprintf("%s %s", directive.name, strings.Join(directive.values, " ")))
		}
		policy := strings.Join(policyParts, "; ") + ";"

		w.Header().Set("Content-Security-Policy", policy)

		ctx := context.WithValue(r.Context(), contextKeyCSPNonce, nonce)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func cspNonce(ctx context.Context) string {
	key, ok := ctx.Value(contextKeyCSPNonce).(string)
	if !ok {
		panic("CSP nonce is missing from request context")
	}
	return key
}
