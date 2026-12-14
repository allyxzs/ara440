package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

// graficoSVG desenha, a partir da demo real, as fichas do caso
// "autenticação de usuário": barras de relevância sobre papel envelhecido,
// barbante vermelho ligando os alfinetes e o carimbo CASO Nº 440.
// Saída determinística — conferida byte a byte nos testes e no CI.
func graficoSVG() (string, error) {
	idx, err := BuildIndex(examplesDir())
	if err != nil {
		return "", err
	}
	res := idx.Search(demoQueries[0], 5)
	st := idx.Stats()
	max := 0.0
	for _, h := range res.Hits {
		if h.Score > max {
			max = h.Score
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#3a2a1c"/>` + "\n") // tampo da mesa
	// folha do dossiê, levemente torta
	b.WriteString(`<g transform="rotate(-1 410 230)">` + "\n")
	b.WriteString(`<rect x="70" y="36" width="680" height="388" fill="#efe3c2" stroke="#c9b384" stroke-width="2"/>` + "\n")
	for y := 118; y <= 398; y += 40 {
		fmt.Fprintf(&b, `<line x1="96" y1="%d" x2="724" y2="%d" stroke="#cdbb8d" stroke-width="1"/>`+"\n", y, y)
	}
	b.WriteString(`<line x1="118" y1="36" x2="118" y2="424" stroke="#b3543f" stroke-width="2" opacity="0.55"/>` + "\n")
	fmt.Fprintf(&b, `<text x="140" y="78" font-family="Georgia, serif" font-size="27" font-weight="bold" fill="#2e2114">ARA 440 · Lupa</text>`+"\n")
	fmt.Fprintf(&b, `<text x="140" y="104" font-family="Georgia, serif" font-size="15" font-style="italic" fill="#6b5233">%s — caso: %s</text>`+"\n",
		html.EscapeString(slogan), html.EscapeString(res.Query))
	// lupa sobre o título
	b.WriteString(`<circle cx="668" cy="72" r="34" fill="#ffffff" fill-opacity="0.18" stroke="#8a6a35" stroke-width="7"/>` + "\n")
	b.WriteString(`<line x1="692" y1="98" x2="728" y2="140" stroke="#5d3d1e" stroke-width="13" stroke-linecap="round"/>` + "\n")

	// barbante vermelho entre os alfinetes das fichas
	points := make([]string, len(res.Hits))
	for i := range res.Hits {
		points[i] = fmt.Sprintf("%d,%d", 150, 150+i*52)
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#a52a1e" stroke-width="2.5"/>`+"\n", strings.Join(points, " "))

	for i, h := range res.Hits {
		y := 132 + i*52
		w := 0.0
		if max > 0 {
			w = h.Score / max * 330
		}
		fmt.Fprintf(&b, `<circle cx="150" cy="%d" r="7" fill="#a52a1e" stroke="#6e150c" stroke-width="2"/>`+"\n", y+18)
		fmt.Fprintf(&b, `<text x="172" y="%d" font-family="'Courier New', monospace" font-size="16" font-weight="bold" fill="#2e2114">%s</text>`+"\n",
			y+12, html.EscapeString(h.Path))
		fmt.Fprintf(&b, `<rect x="172" y="%d" width="%.1f" height="13" fill="#8a6a35"/>`+"\n", y+20, w)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="'Courier New', monospace" font-size="14" fill="#6b5233">%.3f</text>`+"\n",
			180+w, y+31, h.Score)
	}
	fmt.Fprintf(&b, `<text x="140" y="408" font-family="'Courier New', monospace" font-size="13" fill="#6b5233">%d arquivos · %d termos únicos · %d postagens · %d ocorrências — índice 100%% local</text>`+"\n",
		st.Files, st.Terms, st.Postings, st.Tokens)
	// carimbo
	b.WriteString(`<g transform="rotate(-11 640 372)">` + "\n")
	b.WriteString(`<rect x="548" y="344" width="184" height="52" fill="none" stroke="#a52a1e" stroke-width="4"/>` + "\n")
	b.WriteString(`<text x="640" y="379" text-anchor="middle" font-family="'Courier New', monospace" font-size="25" font-weight="bold" fill="#a52a1e">CASO Nº 440</text>` + "\n")
	b.WriteString("</g>\n</g>\n</svg>\n")
	return b.String(), nil
}

func writeGrafico(out string) error {
	svg, err := graficoSVG()
	if err != nil {
		return err
	}
	if dir := filepath.Dir(out); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(out, []byte(svg), 0o644)
}
