package httpapi

import (
	"io"
	"io/fs"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ieuforu/little-garden/server/internal/assets"
)

func TestEmbeddedFrontendRouting(t *testing.T) {
	files := assets.Files()
	if _, err := fs.Stat(files, "index.html"); err != nil {
		t.Skip("run pnpm build:web to test the production embed")
	}
	api, _ := testServer(t)
	api.setStatic(files)
	for _, tc := range []struct {
		path     string
		status   int
		fragment string
	}{
		{"/", 200, "Little Garden"}, {"/flower.svg", 200, "<svg"}, {"/placeholder.txt", 404, "404"}, {"/does-not-exist.js", 404, "404"}, {"/api/missing", 404, "not_found"},
	} {
		recorder := httptest.NewRecorder()
		api.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", tc.path, nil))
		response := recorder.Result()
		body, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if response.StatusCode != tc.status || !strings.Contains(string(body), tc.fragment) {
			t.Fatalf("%s returned %d %s", tc.path, response.StatusCode, body)
		}
	}
}

func TestStaticAssetCachingAndDotfiles(t *testing.T) {
	api, _ := testServer(t)
	api.setStatic(fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><title>Little Garden</title>")},
		"flower.svg":        {Data: []byte("<svg></svg>")},
		"assets/app-123.js": {Data: []byte("console.log('garden')")},
		"placeholder.txt":   {Data: []byte("placeholder")},
		".env":              {Data: []byte("SECRET=1")},
		"assets/.hidden.js": {Data: []byte("secret")},
	})
	handler := api.Handler()
	for _, tc := range []struct {
		path         string
		status       int
		cacheControl string
	}{
		{"/", 200, "no-cache"},
		{"/flower.svg", 200, "public, max-age=3600"},
		{"/assets/app-123.js", 200, "public, max-age=31536000, immutable"},
		{"/assets/missing-chunk.js", 404, "no-store"},
		{"/assets", 404, "no-store"},
		{"/assets/", 404, "no-store"},
		{"/does-not-exist.js", 404, "no-store"},
		{"/placeholder.txt", 404, "no-store"},
		{"/.env", 404, "no-store"},
		{"/assets/.hidden.js", 404, "no-store"},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest("GET", tc.path, nil))
		response := recorder.Result()
		response.Body.Close()
		gotCache := response.Header.Get("Cache-Control")
		if response.StatusCode != tc.status {
			t.Fatalf("%s status=%d, want %d", tc.path, response.StatusCode, tc.status)
		}
		if gotCache != tc.cacheControl {
			t.Fatalf("%s Cache-Control=%q, want %q", tc.path, gotCache, tc.cacheControl)
		}
		if tc.status == 404 && strings.Contains(gotCache, "immutable") {
			t.Fatalf("%s 404 response must never include immutable Cache-Control: %q", tc.path, gotCache)
		}
	}
}
