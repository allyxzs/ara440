package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// demoQueries são as investigações fixas da demo (determinísticas).
var demoQueries = []string{
	"autenticação de usuário",
	"cobrança",
	"cache e expiração",
}

func projectRoot() string {
	if r := os.Getenv("ARA440_ROOT"); r != "" {
		return r
	}
	if _, err := os.Stat(filepath.Join("examples", "loja", "autenticacao.go")); err == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, cand := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(cand, "examples", "loja", "autenticacao.go")); err == nil {
				return cand
			}
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func examplesDir() string {
	return filepath.Join(projectRoot(), "examples", "loja")
}

func resolveUserPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if cwd := os.Getenv("ARA440_CWD"); cwd != "" {
		cand := filepath.Join(cwd, p)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return p
}

func printResult(res Result) {
	fmt.Printf("\nCASO: %q\n", res.Query)
	fmt.Printf("  termos: %s", strings.Join(res.Terms, ", "))
	if len(res.Expanded) > 0 {
		fmt.Printf("  · pistas sinônimas: %s", strings.Join(res.Expanded, ", "))
	}
	fmt.Println()
	if len(res.Hits) == 0 {
		fmt.Println("  nenhuma pista encontrada.")
	}
	for i, h := range res.Hits {
		fmt.Printf("  %d. %s  relevância %.3f  [%s]\n", i+1, h.Path, h.Score, strings.Join(h.Matched, ", "))
		fmt.Printf("     linha %d: %s\n", h.Line, h.Snippet)
	}
	if len(res.Related) > 0 {
		parts := make([]string, len(res.Related))
		for i, r := range res.Related {
			parts[i] = fmt.Sprintf("%s (%d)", r.Term, r.Files)
		}
		fmt.Printf("  termos relacionados: %s\n", strings.Join(parts, ", "))
	}
}

func printStats(idx *Index, label string) {
	st := idx.Stats()
	fmt.Printf("ARA 440 Lupa — %s\n", slogan)
	fmt.Printf("%s: %s\n", label, st.Root)
	fmt.Printf("arquivos indexados: %d · termos únicos: %d · postagens: %d · ocorrências: %d\n",
		st.Files, st.Terms, st.Postings, st.Tokens)
}

func runDemo() error {
	idx, err := BuildIndex(examplesDir())
	if err != nil {
		return err
	}
	printStats(idx, "projeto de exemplo (examples/loja)")
	for _, q := range demoQueries {
		printResult(idx.Search(q, 3))
	}
	fmt.Println("\nBusca 100% local: nenhum arquivo, termo ou consulta saiu desta máquina.")
	return nil
}

func runScan(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uso: bin/ara440 scan <pasta> [termos da busca...]")
	}
	idx, err := BuildIndex(resolveUserPath(args[0]))
	if err != nil {
		return err
	}
	printStats(idx, "pasta escaneada")
	if len(args) > 1 {
		printResult(idx.Search(strings.Join(args[1:], " "), 10))
	} else {
		fmt.Println("\ntermos mais frequentes do índice:")
		for _, t := range idx.TopTerms(12) {
			fmt.Printf("  %-18s %d ocorrências\n", t.Term, t.Files)
		}
		fmt.Println("\ndica: bin/ara440 scan <pasta> <termos> investiga uma consulta.")
	}
	fmt.Println("\nBusca 100% local: nenhum arquivo, termo ou consulta saiu desta máquina.")
	return nil
}

func usage() {
	fmt.Println("ARA 440 Lupa — " + slogan)
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  bin/ara440 demo                 investiga o projeto de exemplo embutido (examples/loja)")
	fmt.Println("  bin/ara440 scan <pasta> [termos]  indexa a pasta e, se houver termos, ranqueia os arquivos")
	fmt.Println("  bin/ara440 serve                sobe a mesa de detetive em http://127.0.0.1:4400")
	fmt.Println("  bin/ara440 grafico [arquivo]    gera assets/grafico.svg a partir da demo")
	fmt.Println("  bin/ara440 help                 mostra esta ajuda")
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "demo":
		err = runDemo()
	case "scan":
		err = runScan(args[1:])
	case "serve":
		err = serve()
	case "grafico":
		out := filepath.Join(projectRoot(), "assets", "grafico.svg")
		if len(args) > 1 {
			out = resolveUserPath(args[1])
		}
		err = writeGrafico(out)
		if err == nil {
			fmt.Println("gráfico gerado:", out)
		}
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
