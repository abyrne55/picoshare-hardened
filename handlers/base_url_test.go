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

func TestUploadURLScheme(t *testing.T) {
	for _, tt := range []struct {
		explanation   string
		behindProxy   string
		urlPrefixWant string
	}{
		{
			explanation:   "an unset PS_BEHIND_PROXY should produce http links",
			behindProxy:   "",
			urlPrefixWant: "http://example.com/-",
		},
		{
			explanation:   "PS_BEHIND_PROXY=true should produce https links",
			behindProxy:   "true",
			urlPrefixWant: "https://example.com/-",
		},
		{
			explanation:   "PS_BEHIND_PROXY=1 should produce https links",
			behindProxy:   "1",
			urlPrefixWant: "https://example.com/-",
		},
		{
			explanation:   "PS_BEHIND_PROXY=false should produce http links",
			behindProxy:   "false",
			urlPrefixWant: "http://example.com/-",
		},
		{
			explanation:   "PS_BEHIND_PROXY=0 should produce http links",
			behindProxy:   "0",
			urlPrefixWant: "http://example.com/-",
		},
	} {
		t.Run(tt.explanation, func(t *testing.T) {
			t.Setenv("PS_BEHIND_PROXY", tt.behindProxy)
			dataStore := test_sqlite.New(t)
			now := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
			if err := dataStore.InsertGuestLink(picoshare.GuestLink{
				ID:              picoshare.GuestLinkID("abcdefgh23456789"),
				Created:         now,
				UrlExpires:      picoshare.NeverExpire,
				MaxFileLifetime: picoshare.FileLifetimeInfinite,
			}); err != nil {
				t.Fatalf("failed to insert guest link: %v", err)
			}
			s := handlers.New(mockAuthenticator{}, &dataStore, nilSpaceCheckFunc, nilGarbageCollector, func() time.Time { return now })
			formData, contentType := createMultipartFormBody("dummy.txt", "", "", strings.NewReader("dummy data"))
			req := httptest.NewRequest(http.MethodPost, "/api/guest/abcdefgh23456789", formData)
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()

			s.Router().ServeHTTP(rec, req)

			if got, want := rec.Code, http.StatusOK; got != want {
				t.Fatalf("status=%d, want=%d", got, want)
			}
			if got, want := rec.Body.String(), tt.urlPrefixWant; !strings.HasPrefix(got, want) {
				t.Errorf("body=%q, want prefix %q", got, want)
			}
		})
	}
}
