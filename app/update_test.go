package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckRelease(t *testing.T) {
	for _, tc := range []struct {
		current, body string
		code          int
		newer         bool
	}{
		{"1.9.0", `{"tag_name":"v1.10.0","body":"<script>","html_url":"https://example.net"}`, 200, true},
		{"v1.10.0", `{"tag_name":"v1.9.0"}`, 200, false},
		{"dev", `{"tag_name":"v1.9.0"}`, 200, false},
		{"v1.9.0", `{"tag_name":"v1.9.0"}`, 200, false},
		{"1.0.0", `{"tag_name":"v2.0.0","draft":true}`, 502, false},
		{"1.0.0", `{"tag_name":"v2.0.0","prerelease":true}`, 502, false},
		{"1.0.0", `{"tag_name":"v2.0.0-rc1"}`, 502, false},
		{"1.0.0", `{"tag_name":"bad"}`, 502, false},
		{"1.0.0", `{`, 502, false},
	} {
		client := &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != latestRelease || r.Method != "GET" {
				t.Fatalf("unexpected request %v", r)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		w := httptest.NewRecorder()
		updateRoutes(BuildInfo{Version: tc.current}, nil, client).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/api/update/check", nil))
		if w.Code != tc.code {
			t.Fatalf("%s: got %d", tc.body, w.Code)
		}
		if tc.code == 200 {
			var result struct{ Newer bool }
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Newer != tc.newer || strings.Contains(w.Body.String(), "example.net") {
				t.Fatalf("%s: %s", tc.body, w.Body)
			}
		}
	}
}

func TestOpenOfficialRelease(t *testing.T) {
	opened := ""
	handler := UpdateHandler(BuildInfo{}, func(url string) error { opened = url; return nil })
	for _, tag := range []string{"https://example.net", "v1.0.0/../../other", "v2.0.0-rc1", "v1", ""} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/api/update/open?tag="+tag, nil))
		if w.Code != 400 || opened != "" {
			t.Fatalf("accepted %q", tag)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/api/update/open?tag=v1.2.3", nil))
	if w.Code != 204 || opened != "https://github.com/omegaatt36/dub/releases/tag/v1.2.3" {
		t.Fatalf("opened %q", opened)
	}
}
