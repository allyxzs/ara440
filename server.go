package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const addr = "127.0.0.1:4400"

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"erro": msg})
}

// indexFor resolve a pasta pedida (padrão: exemplo embutido) e indexa.
func indexFor(w http.ResponseWriter, r *http.Request) *Index {
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		dir = examplesDir()
	} else {
		dir = resolveUserPath(dir)
	}
	idx, err := BuildIndex(dir)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return nil
	}
	return idx
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeError(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
			return
		}
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "método não permitido: "+r.Method)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, uiHTML)
	})
	api := func(fn func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				writeError(w, http.StatusMethodNotAllowed, "método não permitido: "+r.Method)
				return
			}
			fn(w, r)
		}
	}
	mux.HandleFunc("/api/demo", api(func(w http.ResponseWriter, r *http.Request) {
		idx, err := BuildIndex(examplesDir())
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		results := make([]Result, len(demoQueries))
		for i, q := range demoQueries {
			results[i] = idx.Search(q, 3)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"nome": "ARA 440 Lupa", "slogan": slogan,
			"stats": idx.Stats(), "resultados": results,
		})
	}))
	mux.HandleFunc("/api/search", api(func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" || len(tokenize(q)) == 0 {
			writeError(w, http.StatusBadRequest, "parâmetro q é obrigatório e precisa de um termo buscável")
			return
		}
		limit := 10
		if raw := r.URL.Query().Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 100 {
				writeError(w, http.StatusBadRequest, "limit deve ser um inteiro entre 1 e 100")
				return
			}
			limit = n
		}
		if idx := indexFor(w, r); idx != nil {
			writeJSON(w, http.StatusOK, idx.Search(q, limit))
		}
	}))
	mux.HandleFunc("/api/stats", api(func(w http.ResponseWriter, r *http.Request) {
		if idx := indexFor(w, r); idx != nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"stats": idx.Stats(), "top_termos": idx.TopTerms(12),
			})
		}
	}))
	mux.HandleFunc("/api/related", api(func(w http.ResponseWriter, r *http.Request) {
		term := strings.TrimSpace(r.URL.Query().Get("term"))
		if term == "" || len(tokenize(term)) == 0 {
			writeError(w, http.StatusBadRequest, "parâmetro term é obrigatório")
			return
		}
		if idx := indexFor(w, r); idx != nil {
			res := idx.Search(term, 5)
			writeJSON(w, http.StatusOK, map[string]any{
				"term": term, "relacionados": res.Related, "arquivos": res.Hits,
			})
		}
	}))
	return mux
}

func serve() error {
	fmt.Printf("ARA 440 Lupa — %s\n", slogan)
	fmt.Printf("Mesa de detetive em http://%s (somente esta máquina; Ctrl+C encerra)\n", addr)
	return http.ListenAndServe(addr, handler())
}
