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

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara1528" || h["porta"] != float64(15280) {
		t.Fatalf("health=%v", h)
	}
	resp, err = http.Post(srv.URL+"/api/checklist", "application/json", strings.NewReader(`{"totalAssets":1,"assetsWithDocuments":1,"beneficiariesNamed":1}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("post status=%v err=%v", resp.StatusCode, err)
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1528-lang"} {
		if !strings.Contains(pagina, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	m := regexp.MustCompile(`(?s)/\*I18N_START\*/(.*)/\*I18N_END\*/`).FindStringSubmatch(pagina)
	if m == nil {
		t.Fatal("i18n block not found")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) || len(d["en"]) < 20 {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(d["en"]), len(d["pt"]), len(d["es"]))
	}
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := d["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), l) {
				t.Fatalf("%s missing %s", f, l)
			}
		}
	}
}
