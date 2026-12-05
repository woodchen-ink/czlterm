package update

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serveManifest(t *testing.T, status int, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	old := manifestURL
	manifestURL = srv.URL
	t.Cleanup(func() { manifestURL = old })
}

func TestLatestParsesManifest(t *testing.T) {
	alias := platformAlias()
	if alias == "" {
		t.Skip("no installer for this platform")
	}
	serveManifest(t, http.StatusOK, `{"tag":"v2026.12.1","notes":"n","prerelease":false,
		"publishedAt":"2026-12-05T04:14:42Z","aliases":{
		"`+alias+`":{"name":"pkg","size":12,"sha256":"AB`+strings.Repeat("0", 62)+`","url":"https://x/pkg"},
		"SHA256SUMS":{"name":"SHA256SUMS","size":1,"url":"https://x/sums"}}}`)
	r, err := Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "v2026.12.1" || r.AssetURL != "https://x/pkg" || r.AssetSize != 12 || r.URL != ChangelogPage {
		t.Fatalf("unexpected release %+v", r)
	}
	if r.sha256 != "ab"+strings.Repeat("0", 62) || r.sumsURL != "https://x/sums" {
		t.Fatalf("checksum not parsed: %q %q", r.sha256, r.sumsURL)
	}
}

func TestLatestNoRelease(t *testing.T) {
	serveManifest(t, http.StatusNotFound, `{"error":"release_not_found"}`)
	if _, err := Latest(context.Background()); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("want ErrNoRelease, got %v", err)
	}
}

func TestLatestSourceError(t *testing.T) {
	serveManifest(t, http.StatusServiceUnavailable, `{"error":"source_unavailable"}`)
	_, err := Latest(context.Background())
	if err == nil || errors.Is(err, ErrNoRelease) {
		t.Fatalf("want a plain error, got %v", err)
	}
}
