package handlers

import "net/http"

// setSecurityHeaders adds response headers that harden every route.
func setSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Stop browsers from sniffing a response into a more dangerous type than
		// the one the server declared.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Keep entry IDs and guest link IDs out of the Referer header.
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
