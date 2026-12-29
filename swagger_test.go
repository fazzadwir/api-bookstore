package main

// Menjaga docs/swagger/openapi.json tetap sama dengan route di kode. Tidak butuh database.

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSwaggerPage(t *testing.T) {
	for path, want := range map[string]string{
		"/swagger/":                     "text/html",
		"/swagger/openapi.json":         "application/json",
		"/swagger/swagger-ui-bundle.js": "text/javascript",
		"/swagger/swagger-ui.css":       "text/css",
		"/swagger/theme.css":            "text/css",
	} {
		rec := httptest.NewRecorder()
		newMux(nil, nil).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if ct := rec.Header().Get("Content-Type"); rec.Code != 200 || !strings.HasPrefix(ct, want) {
			t.Errorf("GET %s: status %d, type %q", path, rec.Code, ct)
		}
	}
}

// specRoutes membaca semua route dari openapi.json, misalnya "GET /books/{id}".
func specRoutes(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("docs/swagger/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("openapi.json bukan JSON yang valid: %v", err)
	}
	inSpec := map[string]bool{}
	for path, ops := range spec.Paths {
		for method := range ops {
			if method != "parameters" { // parameter bersama, bukan method
				inSpec[strings.ToUpper(method)+" "+path] = true
			}
		}
	}
	return inSpec
}

func TestSwaggerSpecMatchesRoutes(t *testing.T) {
	inSpec := specRoutes(t)

	// Kumpulkan semua route dari kode, misalnya mux.HandleFunc("GET /books/{id}", ...).
	inCode := map[string]bool{}
	re := regexp.MustCompile(`mux\.HandleFunc\("([A-Z]+ /[^"]*)"`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			inCode[m[1]] = true
		}
	}
	delete(inCode, "GET /docs") // halaman, bukan endpoint API

	for r := range inCode {
		if !inSpec[r] {
			t.Errorf("%s ada di kode, tetapi belum ada di docs/swagger/openapi.json", r)
		}
	}
	for r := range inSpec {
		if !inCode[r] {
			t.Errorf("%s ada di docs/swagger/openapi.json, tetapi tidak ada di kode", r)
		}
	}

	// Server benar-benar mengenali route-nya (reset hanya aktif dengan ALLOW_RESET).
	t.Setenv("ALLOW_RESET", "true")
	mux := newMux(nil, nil)
	for r := range inSpec {
		method, path, _ := strings.Cut(r, " ")
		req := httptest.NewRequest(method, strings.NewReplacer("{id}", "1", "{file}", "a.png").Replace(path), nil)
		if _, pattern := mux.Handler(req); pattern != r {
			t.Errorf("%s dilayani oleh %q", r, pattern)
		}
	}
}
