package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestNormalizarETokenizar(t *testing.T) {
	if normalizar("Praça ÁGUA coração") != "praca agua coracao" {
		t.Fatalf("normalizar: %q", normalizar("Praça ÁGUA coração"))
	}
	tokens := tokenizar("O gato dorme no telhado da casa.")
	esperado := []string{"gato", "dorme", "telhado", "casa"}
	if strings.Join(tokens, " ") != strings.Join(esperado, " ") {
		t.Fatalf("tokens %v, esperado %v", tokens, esperado)
	}
}

func TestCosseno(t *testing.T) {
	a := map[string]float64{"x": 1, "y": 2}
	if math.Abs(cosseno(a, a)-1) > 1e-12 {
		t.Fatal("cosseno consigo mesmo deveria ser 1")
	}
	if cosseno(a, map[string]float64{"z": 5}) != 0 {
		t.Fatal("vetores ortogonais deveriam dar 0")
	}
	if cosseno(nil, a) != 0 {
		t.Fatal("vetor vazio deveria dar 0")
	}
}

func TestVizinhosDoGato(t *testing.T) {
	corpus := novoCorpus(corpusDemo)
	vizinhos, err := corpus.Vizinhos("gato", 5)
	if err != nil {
		t.Fatal(err)
	}
	if vizinhos[0].Palavra != "cachorro" {
		t.Fatalf("vizinho mais próximo do gato: %v", vizinhos)
	}
	if math.Abs(vizinhos[0].Score-0.577) > 0.001 {
		t.Fatalf("score cachorro %.3f, esperado ~0.577", vizinhos[0].Score)
	}
	for i := 1; i < len(vizinhos); i++ {
		if vizinhos[i].Score > vizinhos[i-1].Score {
			t.Fatal("vizinhos fora de ordem decrescente")
		}
	}
}

func TestVizinhosAcentoEForaDoVocabulario(t *testing.T) {
	corpus := novoCorpus(corpusDemo)
	if _, err := corpus.Vizinhos("praça", 3); err != nil {
		t.Fatalf("praça com acento deveria funcionar: %v", err)
	}
	if _, err := corpus.Vizinhos("xilofone", 3); err == nil {
		t.Fatal("palavra fora do corpus deveria dar erro")
	}
}

func TestDesambiguarBanco(t *testing.T) {
	corpus := novoCorpus(corpusDemo)
	assento, err := corpus.Desambiguar("banco", "sentou na praça para descansar")
	if err != nil {
		t.Fatal(err)
	}
	financeiro, err := corpus.Desambiguar("banco", "depositou dinheiro e pagou os juros")
	if err != nil {
		t.Fatal(err)
	}
	if assento.Escolhido == financeiro.Escolhido {
		t.Fatalf("contextos opostos escolheram o mesmo sentido: %+v / %+v",
			assento, financeiro)
	}
	for _, r := range []*ResultadoDesambiguacao{assento, financeiro} {
		if r.Sentidos[0].Ocorrencias != 5 || r.Sentidos[1].Ocorrencias != 5 {
			t.Fatalf("esperado agrupamento 5/5: %+v", r.Sentidos)
		}
		if r.Scores[r.Escolhido] <= 0.5 {
			t.Fatalf("score do sentido escolhido baixo: %v", r.Scores)
		}
	}
	rotuloAssento := strings.Join(assento.Sentidos[assento.Escolhido].Rotulo, " ")
	if !strings.Contains(rotuloAssento, "praca") {
		t.Fatalf("rótulo do sentido assento sem praca: %q", rotuloAssento)
	}
}

func TestDesambiguarPoucasOcorrencias(t *testing.T) {
	corpus := novoCorpus(corpusDemo)
	if _, err := corpus.Desambiguar("xilofone", "tocou na orquestra"); err == nil {
		t.Fatal("palavra ausente deveria dar erro")
	}
	if _, err := corpus.Desambiguar("pescador", "jogou a rede"); err == nil {
		t.Fatal("ocorrência única deveria dar erro")
	}
}

func TestCorpusExemploIgualAoEmbutido(t *testing.T) {
	dados, err := os.ReadFile("exemplo/corpus.txt")
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(strings.TrimSpace(string(dados)), "\n")
	if len(linhas) != len(corpusDemo) {
		t.Fatalf("exemplo com %d frases, embutido com %d", len(linhas), len(corpusDemo))
	}
	for i := range linhas {
		if linhas[i] != corpusDemo[i] {
			t.Fatalf("frase %d difere: %q vs %q", i, linhas[i], corpusDemo[i])
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := executarDemo(), executarDemo()
	if a.Frases != 39 || a.Vocabulario != 116 {
		t.Fatalf("demo: %d frases, %d palavras", a.Frases, a.Vocabulario)
	}
	if a.Vizinhos[0] != b.Vizinhos[0] ||
		a.Desambiguacao[0].Escolhido != b.Desambiguacao[0].Escolhido {
		t.Fatal("demo não determinística")
	}
	if !strings.Contains(a.Rotulo, "brinquedo") {
		t.Fatal("demo sem rótulo de modelo de brinquedo")
	}
}

func TestGrafico(t *testing.T) {
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Fatal("grafico não determinístico")
	}
	for _, trecho := range []string{"ARA 908", "cachorro", "0.577", "sem LLM"} {
		if !strings.Contains(svg, trecho) {
			t.Fatalf("grafico sem %q", trecho)
		}
	}
}
