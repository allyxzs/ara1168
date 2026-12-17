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

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1168" || body["porta"] != float64(11680) {
		t.Fatalf("health %+v", body)
	}
}

func TestDemoAndPlanAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var p Plan
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.LoadScore == 0 {
		t.Fatalf("demo %v %+v", err, p)
	}
	payload, _ := json.Marshal(DemoInput())
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(string(payload)))
	Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"caregiver":""}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("expected 400, got", rec.Code)
	}
}

// Trilingual: same i18n key set in en/pt/es, selector + localStorage, EN default.
func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1168-lang", `|| "en"`, "document.documentElement.lang",
		"does not replace health", "Não substitui profissionais de saúde", "No sustituye a profesionales de salud",
	} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	// Each dictionary key must appear exactly 3 times as "key":
	keyRe := regexp.MustCompile(`"([A-Za-z_]+)":`)
	counts := map[string]int{}
	// Only scan the I18N block.
	start := strings.Index(paginaHTML, "const I18N")
	end := strings.Index(paginaHTML[start:], "};")
	block := paginaHTML[start : start+end]
	for _, m := range keyRe.FindAllStringSubmatch(block, -1) {
		counts[m[1]]++
	}
	if len(counts) < 40 {
		t.Fatalf("too few i18n keys: %d", len(counts))
	}
	for k, c := range counts {
		if c != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, c)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(f, err)
		}
		s := string(data)
		for _, want := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg", "127.0.0.1:11680"} {
			if !strings.Contains(s, want) {
				t.Fatalf("%s missing %s", f, want)
			}
		}
	}
	en, _ := os.ReadFile("README.md")
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "does **not** replace") {
		t.Fatal("EN disclaimer")
	}
	if !strings.Contains(string(pt), "não substitui") {
		t.Fatal("PT disclaimer")
	}
	if !strings.Contains(string(es), "No sustituye") {
		t.Fatal("ES disclaimer")
	}
}
