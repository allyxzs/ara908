package main

// grafico.svg do ARA 908, gerado pelo próprio código (determinístico):
// barras de similaridade dos vizinhos de "gato" como fichas de verbete.

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	d := executarDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f7efdb"/>` + "\n")
	b.WriteString(`<text x="40" y="44" font-family="Georgia,serif" font-size="24" fill="#3d2c17">ARA 908 · Semântica de brinquedo</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="72" font-family="monospace" font-size="14" fill="#6b5322">vizinhos de "%s" por cosseno de coocorrência (corpus de %d frases, %d palavras)</text>`+"\n",
		d.Palavra, d.Frases, d.Vocabulario)
	for i, v := range d.Vizinhos {
		y := 105 + i*52
		largura := int(v.Score * 520)
		fmt.Fprintf(&b, `<rect x="40" y="%d" width="740" height="40" rx="4" fill="#fffaf0" stroke="#c9b078"/>`+"\n", y)
		fmt.Fprintf(&b, `<text x="58" y="%d" font-family="Georgia,serif" font-size="19" fill="#3d2c17">%s</text>`+"\n", y+27, v.Palavra)
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="%d" height="18" rx="9" fill="#8a5a2b"/>`+"\n", y+11, largura)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#3d2c17">%.3f</text>`+"\n", 210+largura, y+26, v.Score)
	}
	escolhido := d.Desambiguacao[0].Sentidos[d.Desambiguacao[0].Escolhido]
	fmt.Fprintf(&b, `<text x="40" y="402" font-family="monospace" font-size="14" fill="#3d2c17">"banco" + sentou/praça/descansar → sentido [%s]</text>`+"\n",
		strings.Join(escolhido.Rotulo, " · "))
	b.WriteString(`<text x="40" y="438" font-family="monospace" font-size="12" fill="#8a7a55">modelo de brinquedo, sem LLM · gerado por ./bin/ara908 grafico</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
