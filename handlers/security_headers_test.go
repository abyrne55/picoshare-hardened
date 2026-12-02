package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"codefloe.com/mtlynch/picoshare/handlers"
	"codefloe.com/mtlynch/picoshare/picoshare"
	"codefloe.com/mtlynch/picoshare/store/test_sqlite"
)

func TestSecurityHeaders(t *testing.T) {
	for _, tt := range []struct {
		explanation    string
		route          string
		statusExpected int
		cspExpected    string
		cspContains    []string
	}{
		{
			explanation:    "the login page should carry the hardening headers and page CSP directives",
			route:          "/login",
			statusExpected: http.StatusOK,
			cspContains:    []string{"frame-ancestors 'none'", "base-uri 'none'", "form-action 'self'"},
		},
		{
			explanation:    "the index page should carry the hardening headers and page CSP directives",
			route:          "/",
			statusExpected: http.StatusOK,
			cspContains:    []string{"frame-ancestors 'none'", "base-uri 'none'", "form-action 'self'"},
		},
		{
			explanation:    "static files should carry the hardening headers",
			route:          "/css/style.css",
			statusExpected: http.StatusOK,
		},
		{
			explanation:    "the health check should carry the hardening headers",
			route:          "/healthz",
			statusExpected: http.StatusOK,
		},
		{
			explanation:    "downloads should carry the hardening headers and keep the sandbox CSP",
			route:          "/-TTTTTTTTTT",
			statusExpected: http.StatusOK,
			cspExpected:    "sandbox",
		},
		{
			explanation:    "downloads without a stored content type should carry the hardening headers and keep the media sandbox CSP",
			route:          "/-AAAAAAAA22",
			statusExpected: http.StatusOK,
			cspExpected:    "sandbox allow-same-origin",
		},
	} {
		t.Run(tt.explanation, func(t *testing.T) {
			dataStore := test_sqlite.New(t)
			for _, e := range []mockEntry{dummyTextEntry, dummyAudioEntryWithoutContentType} {
				data := "dummy data"
				if err := dataStore.InsertEntry(strings.NewReader(data), picoshare.UploadMetadata{
					ID:          picoshare.MustCreateEntryID(e.ID),
					Filename:    e.Filename,
					ContentType: e.ContentType,
					Uploaded:    mustParseTime("2023-01-01T00:00:00Z"),
					Expires:     picoshare.NeverExpire,
					Size:        mustParseFileSize(len(data)),
				}); err != nil {
					t.Fatalf("failed to insert entry: %v", err)
				}
			}
			s := handlers.New(mockAuthenticator{}, &dataStore, nilSpaceCheckFunc, nilGarbageCollector, time.Now)

			req := httptest.NewRequest(http.MethodGet, tt.route, nil)
			rec := httptest.NewRecorder()

			s.Router().ServeHTTP(rec, req)

			if got, want := rec.Code, tt.statusExpected; got != want {
				t.Fatalf("status=%d, want=%d", got, want)
			}
			if got, want := rec.Header().Get("X-Content-Type-Options"), "nosniff"; got != want {
				t.Errorf("X-Content-Type-Options=%q, want=%q", got, want)
			}
			if got, want := rec.Header().Get("Referrer-Policy"), "no-referrer"; got != want {
				t.Errorf("Referrer-Policy=%q, want=%q", got, want)
			}
			csp := rec.Header().Get("Content-Security-Policy")
			if tt.cspExpected != "" {
				if got, want := csp, tt.cspExpected; got != want {
					t.Errorf("Content-Security-Policy=%q, want=%q", got, want)
				}
			}
			for _, directive := range tt.cspContains {
				if !strings.Contains(csp, directive) {
					t.Errorf("Content-Security-Policy=%q, want it to contain %q", csp, directive)
				}
			}
		})
	}
}
