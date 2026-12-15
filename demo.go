package main

// Demonstração determinística e offline do ARA 908.

type resultadoDemo struct {
	Rotulo        string                    `json:"rotulo"`
	Frases        int                       `json:"frases"`
	Vocabulario   int                       `json:"vocabulario"`
	Palavra       string                    `json:"palavra"`
	Vizinhos      []Vizinho                 `json:"vizinhos"`
	Desambiguacao []*ResultadoDesambiguacao `json:"desambiguacao"`
}

func executarDemo() resultadoDemo {
	corpus := novoCorpus(corpusDemo)
	vizinhos, _ := corpus.Vizinhos("gato", 5)
	d1, _ := corpus.Desambiguar("banco", "sentou na praça para descansar")
	d2, _ := corpus.Desambiguar("banco", "depositou dinheiro e pagou os juros")
	return resultadoDemo{
		Rotulo:        "modelo de brinquedo (coocorrência) — sem LLM",
		Frases:        len(corpus.Frases),
		Vocabulario:   len(corpus.Vetores),
		Palavra:       "gato",
		Vizinhos:      vizinhos,
		Desambiguacao: []*ResultadoDesambiguacao{d1, d2},
	}
}
