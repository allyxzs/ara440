package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func demoIndex(t *testing.T) *Index {
	t.Helper()
	idx, err := BuildIndex(examplesDir())
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestTokenizeQuebraIdentificadores(t *testing.T) {
	got := tokenize("AutenticarUsuario cobrar_cartao HTTPServer sessão")
	want := []string{"autenticar", "usuario", "cobrar", "cartao", "http", "server", "sessao"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("tokenize = %v, esperado %v", got, want)
	}
}

func TestTokenizeRemoveStopwordsEAcentos(t *testing.T) {
	got := tokenize("a autenticação do usuário e o login")
	want := "autenticacao,usuario,login"
	if strings.Join(got, ",") != want {
		t.Fatalf("tokenize = %v, esperado %s", got, want)
	}
}

func TestFold(t *testing.T) {
	if fold("Autenticação ÇÃÕ") != "autenticacao cao" {
		t.Fatalf("fold inesperado: %q", fold("Autenticação ÇÃÕ"))
	}
}

func TestSplitIdentSiglasEDigitos(t *testing.T) {
	got := strings.Join(splitIdent("parseJSON2XML"), ",")
	if got != "parse,JSON,2,XML" {
		t.Fatalf("splitIdent = %s", got)
	}
}

func TestIndiceDaDemoValoresAncora(t *testing.T) {
	st := demoIndex(t).Stats()
	if st.Files != 8 || st.Terms != 129 || st.Postings != 150 || st.Tokens != 418 {
		t.Fatalf("stats = %+v, esperado 8 arquivos/129 termos/150 postagens/418 ocorrências", st)
	}
}

func TestBuscaAutenticacaoAncora(t *testing.T) {
	res := demoIndex(t).Search("autenticação de usuário", 3)
	if len(res.Hits) != 3 {
		t.Fatalf("hits = %d, esperado 3", len(res.Hits))
	}
	top := res.Hits[0]
	if top.Path != "autenticacao.go" || math.Abs(top.Score-25.678) > 0.001 {
		t.Fatalf("top = %+v, esperado autenticacao.go com 25.678", top)
	}
	if res.Hits[1].Path != "sessao.go" || math.Abs(res.Hits[1].Score-9.726) > 0.001 {
		t.Fatalf("segundo = %+v, esperado sessao.go com 9.726", res.Hits[1])
	}
	if top.Line != 3 || !strings.Contains(top.Snippet, "Autenticação de usuário") {
		t.Fatalf("trecho inesperado: linha %d %q", top.Line, top.Snippet)
	}
}

func TestBuscaCobrancaUsaSinonimos(t *testing.T) {
	res := demoIndex(t).Search("cobrança", 3)
	if len(res.Hits) == 0 || res.Hits[0].Path != "pagamento.go" {
		t.Fatalf("top inesperado: %+v", res.Hits)
	}
	if math.Abs(res.Hits[0].Score-18.182) > 0.001 {
		t.Fatalf("score = %.3f, esperado 18.182", res.Hits[0].Score)
	}
	joined := strings.Join(res.Expanded, ",")
	for _, syn := range []string{"cartao", "cobrar", "fatura", "pagamento"} {
		if !strings.Contains(joined, syn) {
			t.Fatalf("expansão %q sem %q", joined, syn)
		}
	}
}

func TestBuscaCacheAncora(t *testing.T) {
	res := demoIndex(t).Search("cache e expiração", 3)
	if len(res.Hits) < 2 || res.Hits[0].Path != "cache.go" || res.Hits[1].Path != "sessao.go" {
		t.Fatalf("hits inesperados: %+v", res.Hits)
	}
	if math.Abs(res.Hits[0].Score-17.854) > 0.001 {
		t.Fatalf("score = %.3f, esperado 17.854", res.Hits[0].Score)
	}
}

func TestRankingDecrescenteEDeterministico(t *testing.T) {
	idx := demoIndex(t)
	a := idx.Search("usuário token sessão", 10)
	b := idx.Search("usuário token sessão", 10)
	if len(a.Hits) != len(b.Hits) {
		t.Fatal("buscas repetidas divergem")
	}
	for i := range a.Hits {
		if a.Hits[i].Path != b.Hits[i].Path || a.Hits[i].Score != b.Hits[i].Score {
			t.Fatalf("hit %d diverge: %+v vs %+v", i, a.Hits[i], b.Hits[i])
		}
		if i > 0 && a.Hits[i-1].Score < a.Hits[i].Score {
			t.Fatal("ranking não está decrescente")
		}
	}
}

func TestTermosRelacionados(t *testing.T) {
	res := demoIndex(t).Search("autenticação de usuário", 3)
	if len(res.Related) == 0 || res.Related[0].Term != "emitir" || res.Related[0].Files != 2 {
		t.Fatalf("relacionados inesperados: %+v", res.Related)
	}
	for _, r := range res.Related {
		if r.Term == "autenticacao" || r.Term == "usuario" || r.Term == "token" {
			t.Fatalf("relacionado não deveria repetir a consulta/expansão: %s", r.Term)
		}
	}
}

func TestBuscaSemResultado(t *testing.T) {
	res := demoIndex(t).Search("xilofone quântico", 5)
	if len(res.Hits) != 0 {
		t.Fatalf("esperado nenhum hit, veio %+v", res.Hits)
	}
}

func TestLimiteDeResultados(t *testing.T) {
	res := demoIndex(t).Search("usuario", 1)
	if len(res.Hits) != 1 {
		t.Fatalf("hits = %d, esperado 1", len(res.Hits))
	}
}

func TestBonusDeDefinicao(t *testing.T) {
	dir := t.TempDir()
	// mesmo tf (1 ocorrência); quem define o termo vence quem só menciona
	os.WriteFile(filepath.Join(dir, "define.go"), []byte("package x\n\nfunc Zebra() {}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "menciona.go"), []byte("package x\n\n// zebra aparece aqui\nvar a = 1\n"), 0o644)
	idx, err := BuildIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	res := idx.Search("zebra", 5)
	if len(res.Hits) != 2 || res.Hits[0].Path != "define.go" {
		t.Fatalf("bônus de definição falhou: %+v", res.Hits)
	}
	if math.Abs(res.Hits[0].Score/res.Hits[1].Score-1.5) > 0.01 {
		t.Fatalf("razão de scores = %.3f, esperado 1.5", res.Hits[0].Score/res.Hits[1].Score)
	}
}

func TestIndiceIgnoraBinariosEVendor(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package x\n\n// pista visível\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "foto.png"), []byte("pista escondida"), 0o644)
	os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755)
	os.WriteFile(filepath.Join(dir, "node_modules", "dep.js"), []byte("pista de terceiro"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("pista secreta"), 0o644)
	idx, err := BuildIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if idx.Stats().Files != 1 {
		t.Fatalf("arquivos = %d, esperado 1", idx.Stats().Files)
	}
}

func TestPastaInexistente(t *testing.T) {
	if _, err := BuildIndex(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Fatal("esperado erro para pasta inexistente")
	}
}

func TestTopTermos(t *testing.T) {
	top := demoIndex(t).TopTerms(3)
	if len(top) != 3 || top[0].Files < top[1].Files || top[1].Files < top[2].Files {
		t.Fatalf("top termos inesperados: %+v", top)
	}
}

func TestGraficoConfereByteAByte(t *testing.T) {
	svg, err := graficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(projectRoot(), "assets", "grafico.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if svg != string(saved) {
		t.Fatal("assets/grafico.svg diverge do gerado pelo código; rode bin/ara440 grafico")
	}
	for _, frag := range []string{"CASO Nº 440", "autenticacao.go", "25.678", "129 termos"} {
		if !strings.Contains(svg, frag) {
			t.Fatalf("gráfico sem %q", frag)
		}
	}
}

func doReq(method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestAPIUI200(t *testing.T) {
	rec := doReq("GET", "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "CASO Nº 440") {
		t.Fatalf("UI: status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "http://cdn") || strings.Contains(rec.Body.String(), "https://cdn") {
		t.Fatal("UI não pode depender de CDN")
	}
}

func TestAPIDemo200(t *testing.T) {
	rec := doReq("GET", "/api/demo")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Stats struct {
			Files int `json:"files"`
		} `json:"stats"`
		Resultados []Result `json:"resultados"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Stats.Files != 8 || len(body.Resultados) != 3 ||
		body.Resultados[0].Hits[0].Path != "autenticacao.go" {
		t.Fatalf("demo inesperada: %+v", body)
	}
}

func TestAPISearch200(t *testing.T) {
	rec := doReq("GET", "/api/search?q=cobran%C3%A7a")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var res Result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) == 0 || res.Hits[0].Path != "pagamento.go" {
		t.Fatalf("hits inesperados: %+v", res.Hits)
	}
}

func TestAPISearch400SemConsulta(t *testing.T) {
	for _, target := range []string{"/api/search", "/api/search?q=", "/api/search?q=de+o+a",
		"/api/search?q=cache&limit=abc", "/api/search?q=cache&limit=0",
		"/api/search?q=cache&dir=/pasta/que/nao/existe", "/api/related"} {
		if rec := doReq("GET", target); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: status %d, esperado 400", target, rec.Code)
		}
	}
}

func TestAPIStatsERelated200(t *testing.T) {
	if rec := doReq("GET", "/api/stats"); rec.Code != http.StatusOK {
		t.Fatalf("stats: status %d", rec.Code)
	}
	rec := doReq("GET", "/api/related?term=autentica%C3%A7%C3%A3o")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "relacionados") {
		t.Fatalf("related: status %d", rec.Code)
	}
}

func TestAPI404E405(t *testing.T) {
	if rec := doReq("GET", "/api/inexistente"); rec.Code != http.StatusNotFound {
		t.Fatalf("404 esperado, veio %d", rec.Code)
	}
	if rec := doReq("POST", "/api/search?q=cache"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 esperado, veio %d", rec.Code)
	}
	if rec := doReq("DELETE", "/"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 esperado na UI, veio %d", rec.Code)
	}
}

func TestServidorSoLocal(t *testing.T) {
	if addr != "127.0.0.1:4400" {
		t.Fatalf("endereço = %s, esperado 127.0.0.1:4400", addr)
	}
}
