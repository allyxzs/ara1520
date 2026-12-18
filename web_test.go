package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoAndPost(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1520"`) || !strings.Contains(rec.Body.String(), `"porta":15200`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var res Result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || len(res.Items) == 0 {
		t.Fatalf("demo: %v", err)
	}
	body, _ := os.ReadFile("exemplo/ata.json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/minutes", strings.NewReader(string(body))))
	if rec.Code != 200 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/minutes", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad json should 400, got %d", rec.Code)
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `localStorage.getItem("ara1520-lang")||"en"`, `localStorage.setItem("ara1520-lang"`, `<html lang="en">`} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("i18n json missing")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("want 3 dicts, got %d", len(dicts))
	}
	for lang, d := range dicts {
		if len(d) != len(dicts["en"]) {
			t.Fatalf("%s keys %d != en %d", lang, len(d), len(dicts["en"]))
		}
		for k, v := range d {
			if strings.TrimSpace(v) == "" {
				t.Fatalf("empty %s.%s", lang, k)
			}
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		head := string(b)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(b), "assets/demo.gif") || !strings.Contains(string(b), "127.0.0.1:15200") {
			t.Fatalf("%s missing demo.gif/port", f)
		}
	}
}
