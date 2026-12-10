package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"codefloe.com/mtlynch/picoshare/handlers"
)

func TestHealthGet(t *testing.T) {
	for _, tt := range []struct {
		explanation    string
		method         string
		forwardProto   string
		statusExpected int
		bodyExpected   string
	}{
		{
			explanation:    "unauthenticated GET requests should report healthy",
			method:         http.MethodGet,
			forwardProto:   "",
			statusExpected: http.StatusOK,
			bodyExpected:   "OK",
		},
		{
			explanation:    "GET requests forwarded over plaintext HTTP should not redirect to HTTPS",
			method:         http.MethodGet,
			forwardProto:   "http",
			statusExpected: http.StatusOK,
			bodyExpected:   "OK",
		},
		{
			explanation:    "POST requests should be rejected",
			method:         http.MethodPost,
			forwardProto:   "",
			statusExpected: http.StatusMethodNotAllowed,
			bodyExpected:   "",
		},
	} {
		t.Run(tt.explanation, func(t *testing.T) {
			s := handlers.New(mockAuthenticator{}, nil, nilSpaceCheckFunc, nilGarbageCollector, time.Now)

			req := httptest.NewRequest(tt.method, "/healthz", nil)
			if tt.forwardProto != "" {
				req.Header.Set("X-Forwarded-Proto", tt.forwardProto)
			}
			rec := httptest.NewRecorder()

			s.Router().ServeHTTP(rec, req)

			if got, want := rec.Code, tt.statusExpected; got != want {
				t.Fatalf("status=%d, want=%d", got, want)
			}
			if tt.statusExpected != http.StatusOK {
				return
			}
			if got, want := strings.TrimSpace(rec.Body.String()), tt.bodyExpected; got != want {
				t.Errorf("body=%q, want=%q", got, want)
			}
		})
	}
}
