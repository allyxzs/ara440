// ARA 440 Lupa — busca semântica local de código.
//
// Índice invertido sobre os arquivos de texto de um projeto, ranking de
// relevância TF-IDF com bônus de definição, expansão por sinônimos
// pt-BR/inglês de domínio e termos relacionados por coocorrência.
// Tudo em memória, na máquina do usuário: nenhuma rede, nenhum modelo
// externo, nenhum código analisado é executado.
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

const slogan = "Nenhuma pista escapa da lupa"

// Doc é um arquivo indexado.
type Doc struct {
	Path  string   `json:"path"` // caminho relativo à raiz escaneada
	Lines []string `json:"-"`
	Terms map[string]int
	Defs  map[string]int // termos que aparecem em linhas de definição
}

// Index é o índice invertido: termo -> documentos que o contêm.
type Index struct {
	Root     string
	Docs     []*Doc
	Postings map[string][]int // termo -> índices em Docs (ordenados)
	Tokens   int              // total de ocorrências indexadas
}

// Stats resume o índice.
type Stats struct {
	Root     string `json:"root"`
	Files    int    `json:"files"`
	Terms    int    `json:"terms"`    // termos únicos
	Postings int    `json:"postings"` // pares (termo, arquivo)
	Tokens   int    `json:"tokens"`   // ocorrências totais
}

// Hit é um resultado ranqueado.
type Hit struct {
	Path    string   `json:"path"`
	Score   float64  `json:"score"`
	Matched []string `json:"matched"` // termos (já expandidos) encontrados
	Snippet string   `json:"snippet"` // melhor linha, com número
	Line    int      `json:"line"`
}

// Related é um termo relacionado por coocorrência.
type Related struct {
	Term  string `json:"term"`
	Files int    `json:"files"` // arquivos em comum com a consulta
}

// Result é a resposta completa de uma busca.
type Result struct {
	Query    string    `json:"query"`
	Terms    []string  `json:"terms"`    // termos da consulta, normalizados
	Expanded []string  `json:"expanded"` // sinônimos acrescentados (peso menor)
	Hits     []Hit     `json:"hits"`
	Related  []Related `json:"related"`
	Stats    Stats     `json:"stats"`
}

var textExts = map[string]bool{
	".go": true, ".py": true, ".js": true, ".ts": true, ".tsx": true, ".jsx": true,
	".rs": true, ".java": true, ".c": true, ".h": true, ".cpp": true, ".hpp": true,
	".cs": true, ".rb": true, ".php": true, ".swift": true, ".kt": true, ".scala": true,
	".md": true, ".txt": true, ".json": true, ".toml": true, ".yaml": true, ".yml": true,
	".html": true, ".css": true, ".sql": true, ".sh": true, ".ex": true, ".exs": true,
	".erl": true, ".hs": true, ".ml": true, ".lua": true, ".pl": true, ".r": true,
	".vue": true, ".svelte": true, ".dart": true, ".zig": true, ".nim": true, ".cr": true,
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".hg": true, ".svn": true,
	"__pycache__": true, "dist": true, "build": true, "target": true, ".idea": true,
	".vscode": true, "assets": true,
}

// stopwords: palavras de ligação pt/en e palavras-chave ubíquas de código.
// Elas não distinguem arquivo nenhum, então ficam fora do índice.
var stopwords = map[string]bool{
	"a": true, "o": true, "e": true, "de": true, "da": true, "do": true, "das": true,
	"dos": true, "em": true, "no": true, "na": true, "nos": true, "nas": true,
	"um": true, "uma": true, "para": true, "por": true, "com": true, "sem": true,
	"que": true, "se": true, "ao": true, "aos": true, "as": true, "os": true,
	"the": true, "and": true, "or": true, "of": true, "to": true, "in": true,
	"is": true, "for": true, "on": true, "with": true, "an": true, "be": true,
	"func": true, "return": true, "if": true, "else": true, "var": true,
	"const": true, "package": true, "import": true, "type": true, "struct": true,
	"class": true, "def": true, "function": true, "true": true, "false": true,
	"nil": true, "null": true, "none": true, "int": true, "string": true,
	"bool": true, "void": true, "new": true, "this": true, "self": true,
	"len": true, "fmt": true, "id": true,
}

// synonyms expande a consulta com vocabulário de domínio pt-BR <-> código.
// É a parte "semântica": procurar "cobrança" encontra cobrarCartao.
var synonyms = map[string][]string{
	"autenticacao": {"login", "token", "senha", "auth"},
	"login":        {"autenticacao", "token", "senha"},
	"usuario":      {"user", "cliente", "conta"},
	"senha":        {"password", "hash", "login"},
	"sessao":       {"session", "token", "expirar"},
	"cobranca":     {"cobrar", "pagamento", "cartao", "fatura"},
	"pagamento":    {"cobrar", "cartao", "fatura", "payment"},
	"compra":       {"pedido", "pagamento", "cliente"},
	"pedido":       {"order", "itens", "estoque", "entrega"},
	"estoque":      {"reservar", "itens", "inventory"},
	"banco":        {"database", "sql", "consulta", "transacao"},
	"consulta":     {"query", "sql", "buscar"},
	"cache":        {"memoria", "expirar", "guardar"},
	"expiracao":    {"expirar", "expira", "validade"},
	"email":        {"notificacao", "avisar", "destinatario"},
	"notificacao":  {"email", "avisar", "alerta"},
	"relatorio":    {"vendas", "receita", "periodo", "report"},
	"erro":         {"error", "falha", "excecao"},
	"teste":        {"test", "assert", "verificar"},
	"arquivo":      {"file", "ler", "gravar"},
	"rede":         {"http", "servidor", "request"},
	"servidor":     {"server", "http", "porta"},
	"busca":        {"search", "buscar", "consulta", "indice"},
	"indice":       {"index", "busca", "termos"},
}

// fold remove acentos e baixa a caixa: "Autenticação" -> "autenticacao".
func fold(s string) string {
	var b strings.Builder
	for _, r := range s {
		r = unicode.ToLower(r)
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î', 'ï':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'ñ':
			r = 'n'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// splitIdent quebra um identificador em palavras: camelCase, snake_case,
// dígitos e siglas (HTTPServer -> http, server).
func splitIdent(s string) []string {
	runes := []rune(s)
	var words []string
	start := 0
	flush := func(end int) {
		if end > start {
			words = append(words, string(runes[start:end]))
		}
	}
	for i, r := range runes {
		if r == '_' || r == '-' {
			flush(i)
			start = i + 1
			continue
		}
		if i > start {
			prev := runes[i-1]
			camel := unicode.IsLower(prev) && unicode.IsUpper(r)
			sigla := unicode.IsUpper(prev) && unicode.IsUpper(r) &&
				i+1 < len(runes) && unicode.IsLower(runes[i+1])
			digit := unicode.IsLetter(prev) != unicode.IsLetter(r) &&
				unicode.IsDigit(prev) != unicode.IsDigit(r)
			if camel || sigla || digit {
				flush(i)
				start = i
			}
		}
	}
	flush(len(runes))
	return words
}

// tokenize extrai os termos indexáveis de um texto (código ou consulta).
func tokenize(text string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		for _, w := range splitIdent(cur.String()) {
			t := fold(w)
			if len(t) >= 2 && !stopwords[t] && !allDigits(t) {
				out = append(out, t)
			}
		}
		cur.Reset()
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func allDigits(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return s != ""
}

var defPrefixes = []string{
	"func ", "def ", "class ", "type ", "interface ", "struct ", "enum ",
	"fn ", "function ", "public ", "private ", "export ", "module ",
}

// isDefLine diz se a linha parece definir algo (função, tipo, classe...).
func isDefLine(line string) bool {
	t := strings.TrimSpace(line)
	for _, p := range defPrefixes {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

// BuildIndex lê a pasta (recursivo, ordem determinística) e monta o índice.
func BuildIndex(root string) (*Index, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("pasta não encontrada: %s", root)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("não é uma pasta: %s", root)
	}
	var paths []string
	err = filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil // arquivo ilegível não derruba a investigação
		}
		if fi.IsDir() {
			if path != root && (skipDirs[fi.Name()] || strings.HasPrefix(fi.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if fi.Size() > 512*1024 {
			return nil
		}
		if textExts[strings.ToLower(filepath.Ext(fi.Name()))] {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)

	idx := &Index{Root: root, Postings: map[string][]int{}}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil || strings.ContainsRune(string(data), '\x00') {
			continue
		}
		rel, _ := filepath.Rel(root, path)
		doc := &Doc{Path: filepath.ToSlash(rel), Terms: map[string]int{}, Defs: map[string]int{}}
		doc.Lines = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		// o nome do arquivo também é pista — e das boas (bônus de definição)
		for _, t := range tokenize(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))) {
			doc.Terms[t]++
			doc.Defs[t]++
			idx.Tokens++
		}
		for _, line := range doc.Lines {
			if strings.HasPrefix(strings.TrimSpace(line), "package ") {
				continue // nome do pacote aparece em todo arquivo; não distingue nada
			}
			def := isDefLine(line)
			for _, t := range tokenize(line) {
				doc.Terms[t]++
				idx.Tokens++
				if def {
					doc.Defs[t]++
				}
			}
		}
		di := len(idx.Docs)
		idx.Docs = append(idx.Docs, doc)
		for term := range doc.Terms {
			idx.Postings[term] = append(idx.Postings[term], di)
		}
	}
	return idx, nil
}

func (idx *Index) Stats() Stats {
	postings := 0
	for _, docs := range idx.Postings {
		postings += len(docs)
	}
	return Stats{Root: idx.Root, Files: len(idx.Docs), Terms: len(idx.Postings),
		Postings: postings, Tokens: idx.Tokens}
}

// idf: termo raro vale mais. ln(1 + N/df).
func (idx *Index) idf(term string) float64 {
	df := len(idx.Postings[term])
	if df == 0 {
		return 0
	}
	return math.Log(1 + float64(len(idx.Docs))/float64(df))
}

// expand devolve os sinônimos dos termos, sem repetir os próprios termos.
func expand(terms []string) []string {
	seen := map[string]bool{}
	for _, t := range terms {
		seen[t] = true
	}
	var out []string
	for _, t := range terms {
		for _, syn := range synonyms[t] {
			if !seen[syn] {
				seen[syn] = true
				out = append(out, syn)
			}
		}
	}
	sort.Strings(out)
	return out
}

// Search ranqueia os arquivos para a consulta.
// Pontuação por termo: peso * idf * (1 + ln(tf)), com +50% se o termo
// aparece numa linha de definição ou no nome do arquivo. Termos da
// consulta pesam 1; sinônimos expandidos, 0,45.
func (idx *Index) Search(query string, limit int) Result {
	terms := tokenize(query)
	// consulta sem duplicatas, ordem estável
	seen := map[string]bool{}
	uniq := terms[:0]
	for _, t := range terms {
		if !seen[t] {
			seen[t] = true
			uniq = append(uniq, t)
		}
	}
	terms = uniq
	expanded := expand(terms)

	type scored struct {
		di      int
		score   float64
		matched map[string]bool
	}
	acc := map[int]*scored{}
	add := func(term string, weight float64) {
		idf := idx.idf(term)
		if idf == 0 {
			return
		}
		for _, di := range idx.Postings[term] {
			doc := idx.Docs[di]
			tf := 1 + math.Log(float64(doc.Terms[term]))
			s := weight * idf * tf
			if doc.Defs[term] > 0 {
				s *= 1.5
			}
			cur := acc[di]
			if cur == nil {
				cur = &scored{di: di, matched: map[string]bool{}}
				acc[di] = cur
			}
			cur.score += s
			cur.matched[term] = true
		}
	}
	for _, t := range terms {
		add(t, 1)
	}
	for _, t := range expanded {
		add(t, 0.45)
	}

	hits := make([]Hit, 0, len(acc))
	for _, sc := range acc {
		doc := idx.Docs[sc.di]
		matched := make([]string, 0, len(sc.matched))
		for m := range sc.matched {
			matched = append(matched, m)
		}
		sort.Strings(matched)
		line, snippet := bestLine(doc, sc.matched)
		hits = append(hits, Hit{Path: doc.Path, Score: math.Round(sc.score*1000) / 1000,
			Matched: matched, Line: line, Snippet: snippet})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Path < hits[j].Path
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	if hits == nil {
		hits = []Hit{}
	}
	if expanded == nil {
		expanded = []string{}
	}
	return Result{Query: query, Terms: terms, Expanded: expanded, Hits: hits,
		Related: idx.related(terms, expanded, 8), Stats: idx.Stats()}
}

// bestLine escolhe a linha com mais termos casados (desempate: a primeira).
func bestLine(doc *Doc, matched map[string]bool) (int, string) {
	best, bestN := 0, 0
	for i, line := range doc.Lines {
		n := 0
		for _, t := range tokenize(line) {
			if matched[t] {
				n++
			}
		}
		if n > bestN {
			best, bestN = i, n
		}
	}
	snippet := strings.TrimSpace(doc.Lines[best])
	if len(snippet) > 110 {
		snippet = snippet[:107] + "..."
	}
	return best + 1, snippet
}

// related: termos que coocorrem nos mesmos arquivos que a consulta,
// fora os termos da própria consulta/expansão. Ordena por arquivos em
// comum (desc), ocorrências (desc) e nome (asc) — determinístico.
func (idx *Index) related(terms, expanded []string, limit int) []Related {
	exclude := map[string]bool{}
	for _, t := range append(append([]string{}, terms...), expanded...) {
		exclude[t] = true
	}
	docsWith := map[int]bool{}
	for _, t := range terms {
		for _, di := range idx.Postings[t] {
			docsWith[di] = true
		}
	}
	// sem ocorrência direta, usa os arquivos dos sinônimos
	if len(docsWith) == 0 {
		for _, t := range expanded {
			for _, di := range idx.Postings[t] {
				docsWith[di] = true
			}
		}
	}
	counts := map[string]int{}
	occ := map[string]int{}
	for di := range docsWith {
		for term, n := range idx.Docs[di].Terms {
			if !exclude[term] {
				counts[term]++
				occ[term] += n
			}
		}
	}
	out := make([]Related, 0, len(counts))
	for term, n := range counts {
		out = append(out, Related{Term: term, Files: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Files != out[j].Files {
			return out[i].Files > out[j].Files
		}
		if occ[out[i].Term] != occ[out[j].Term] {
			return occ[out[i].Term] > occ[out[j].Term]
		}
		return out[i].Term < out[j].Term
	})
	if len(out) > limit {
		out = out[:limit]
	}
	if out == nil {
		out = []Related{}
	}
	return out
}

// TopTerms devolve os termos mais frequentes do índice (para o scan sem
// consulta e para o gráfico de pistas).
func (idx *Index) TopTerms(limit int) []Related {
	counts := map[string]int{}
	for _, doc := range idx.Docs {
		for term, n := range doc.Terms {
			counts[term] += n
		}
	}
	out := make([]Related, 0, len(counts))
	for term, n := range counts {
		out = append(out, Related{Term: term, Files: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Files != out[j].Files {
			return out[i].Files > out[j].Files
		}
		return out[i].Term < out[j].Term
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
