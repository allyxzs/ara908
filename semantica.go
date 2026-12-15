package main

// Núcleo do ARA 908 — Semântica distributiva de brinquedo.
//
// Vetores de coocorrência sobre um corpus local, similaridade de cosseno,
// vizinhos de palavra e desambiguação por agrupamento (k-means, k=2) dos
// contextos de ocorrência. Modelo de brinquedo rotulado: não é LLM, não
// "entende" linguagem — conta palavras que aparecem juntas, só isso.

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

var palavrasVazias = map[string]bool{
	"a": true, "o": true, "e": true, "de": true, "da": true, "do": true,
	"das": true, "dos": true, "em": true, "no": true, "na": true,
	"nos": true, "nas": true, "um": true, "uma": true, "uns": true,
	"umas": true, "para": true, "com": true, "por": true, "pelo": true,
	"pela": true, "que": true, "se": true, "ao": true, "aos": true,
	"as": true, "os": true, "ele": true, "ela": true, "foi": true,
	"sobre": true, "sob": true, "perto": true,
}

// normalizar: minúsculas e sem acentos (ç→c, á→a, õ→o...).
func normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// tokenizar quebra uma frase em palavras de conteúdo normalizadas.
func tokenizar(frase string) []string {
	campos := strings.FieldsFunc(normalizar(frase), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	saida := campos[:0]
	for _, c := range campos {
		if !palavrasVazias[c] && len(c) > 1 {
			saida = append(saida, c)
		}
	}
	return saida
}

// Corpus é um conjunto de frases (uma por linha).
type Corpus struct {
	Frases [][]string
	// Vetores de coocorrência: palavra -> contexto -> contagem.
	Vetores  map[string]map[string]float64
	Contagem map[string]int
}

const janela = 3

func novoCorpus(linhas []string) *Corpus {
	c := &Corpus{
		Vetores:  map[string]map[string]float64{},
		Contagem: map[string]int{},
	}
	for _, linha := range linhas {
		tokens := tokenizar(linha)
		if len(tokens) == 0 {
			continue
		}
		c.Frases = append(c.Frases, tokens)
		for i, palavra := range tokens {
			c.Contagem[palavra]++
			if c.Vetores[palavra] == nil {
				c.Vetores[palavra] = map[string]float64{}
			}
			for j := max(0, i-janela); j <= min(len(tokens)-1, i+janela); j++ {
				if j != i {
					c.Vetores[palavra][tokens[j]]++
				}
			}
		}
	}
	return c
}

func cosseno(a, b map[string]float64) float64 {
	var produto, na, nb float64
	for k, va := range a {
		produto += va * b[k]
		na += va * va
	}
	for _, vb := range b {
		nb += vb * vb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return produto / (math.Sqrt(na) * math.Sqrt(nb))
}

type Vizinho struct {
	Palavra string  `json:"palavra"`
	Score   float64 `json:"score"`
}

// Vizinhos devolve as palavras de contexto mais parecidas (cosseno).
func (c *Corpus) Vizinhos(palavra string, top int) ([]Vizinho, error) {
	palavra = normalizar(palavra)
	vetor, ok := c.Vetores[palavra]
	if !ok {
		return nil, fmt.Errorf("palavra %q fora do vocabulário do corpus", palavra)
	}
	var lista []Vizinho
	for outra, v := range c.Vetores {
		if outra == palavra {
			continue
		}
		if s := cosseno(vetor, v); s > 0 {
			lista = append(lista, Vizinho{outra, s})
		}
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].Score != lista[j].Score {
			return lista[i].Score > lista[j].Score
		}
		return lista[i].Palavra < lista[j].Palavra
	})
	if top > 0 && len(lista) > top {
		lista = lista[:top]
	}
	return lista, nil
}

// --- Desambiguação: k-means (k=2) sobre os contextos de ocorrência ---

type Sentido struct {
	Rotulo      []string `json:"rotulo"` // palavras mais fortes do centroide
	Ocorrencias int      `json:"ocorrencias"`
	centroide   map[string]float64
}

type ResultadoDesambiguacao struct {
	Palavra   string    `json:"palavra"`
	Contexto  []string  `json:"contexto"`
	Sentidos  []Sentido `json:"sentidos"`
	Escolhido int       `json:"escolhido"`
	Scores    []float64 `json:"scores"`
}

// vetorDeContexto soma os vetores de coocorrência das palavras do
// contexto (segunda ordem): contextos sem palavra em comum ainda podem
// ser parecidos se as palavras deles andam com as mesmas companhias.
func (c *Corpus) vetorDeContexto(palavras []string, excluir string) map[string]float64 {
	ctx := map[string]float64{}
	for _, palavra := range palavras {
		if palavra == excluir {
			continue
		}
		for vizinha, peso := range c.Vetores[palavra] {
			if vizinha != excluir {
				ctx[vizinha] += peso
			}
		}
	}
	return ctx
}

// contextosDe coleta o vetor de contexto de cada ocorrência da palavra.
func (c *Corpus) contextosDe(palavra string) []map[string]float64 {
	var contextos []map[string]float64
	for _, frase := range c.Frases {
		for i, p := range frase {
			if p != palavra {
				continue
			}
			var palavras []string
			for j := max(0, i-4); j <= min(len(frase)-1, i+4); j++ {
				if j != i {
					palavras = append(palavras, frase[j])
				}
			}
			contextos = append(contextos, c.vetorDeContexto(palavras, palavra))
		}
	}
	return contextos
}

func rotuloDoCentroide(centroide map[string]float64, top int) []string {
	type par struct {
		palavra string
		peso    float64
	}
	var pares []par
	for p, peso := range centroide {
		if peso > 0 {
			pares = append(pares, par{p, peso})
		}
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].peso != pares[j].peso {
			return pares[i].peso > pares[j].peso
		}
		return pares[i].palavra < pares[j].palavra
	})
	var rotulo []string
	for i := 0; i < len(pares) && i < top; i++ {
		rotulo = append(rotulo, pares[i].palavra)
	}
	return rotulo
}

// agrupar roda o k-means esférico (k=2) a partir de dois centroides iniciais.
func agrupar(ocorrencias []map[string]float64, inicial0, inicial1 map[string]float64) ([]int, []map[string]float64, float64) {
	centroides := []map[string]float64{inicial0, inicial1}
	var atribuicao []int
	for iteracao := 0; iteracao < 25; iteracao++ {
		nova := make([]int, len(ocorrencias))
		for i, ctx := range ocorrencias {
			if cosseno(ctx, centroides[1]) > cosseno(ctx, centroides[0]) {
				nova[i] = 1
			}
		}
		if fmt.Sprint(nova) == fmt.Sprint(atribuicao) {
			break
		}
		atribuicao = nova
		for k := 0; k < 2; k++ {
			soma := map[string]float64{}
			n := 0
			for i, ctx := range ocorrencias {
				if atribuicao[i] == k {
					n++
					for p, peso := range ctx {
						soma[p] += peso
					}
				}
			}
			if n > 0 {
				for p := range soma {
					soma[p] /= float64(n)
				}
				centroides[k] = soma
			}
		}
	}
	inercia := 0.0
	for i, ctx := range ocorrencias {
		inercia += 1 - cosseno(ctx, centroides[atribuicao[i]])
	}
	return atribuicao, centroides, inercia
}

// Desambiguar agrupa as ocorrências da palavra em 2 sentidos e escolhe o
// sentido cujo centroide é mais parecido (cosseno) com o contexto dado.
func (c *Corpus) Desambiguar(palavra, contexto string) (*ResultadoDesambiguacao, error) {
	palavra = normalizar(palavra)
	ocorrencias := c.contextosDe(palavra)
	if len(ocorrencias) < 2 {
		return nil, fmt.Errorf("palavra %q ocorre %d vez(es); desambiguação pede 2+",
			palavra, len(ocorrencias))
	}
	// k-means esférico com reinícios determinísticos: testa pares de
	// ocorrências como centroides iniciais e fica com a menor inércia.
	// (Um único início pode colapsar num sentido só — os reinícios evitam.)
	limite := min(len(ocorrencias), 20)
	var atribuicao []int
	var centroides []map[string]float64
	melhorInercia := math.Inf(1)
	for i := 0; i < limite; i++ {
		for j := i + 1; j < limite; j++ {
			candAtribuicao, candCentroides, inercia := agrupar(
				ocorrencias, ocorrencias[i], ocorrencias[j])
			if inercia < melhorInercia-1e-12 {
				melhorInercia = inercia
				atribuicao, centroides = candAtribuicao, candCentroides
			}
		}
	}
	tokensContexto := tokenizar(contexto)
	vetorContexto := c.vetorDeContexto(tokensContexto, palavra)
	resultado := &ResultadoDesambiguacao{Palavra: palavra, Contexto: tokensContexto}
	for k := 0; k < 2; k++ {
		n := 0
		for _, a := range atribuicao {
			if a == k {
				n++
			}
		}
		resultado.Sentidos = append(resultado.Sentidos, Sentido{
			Rotulo: rotuloDoCentroide(centroides[k], 4), Ocorrencias: n,
			centroide: centroides[k],
		})
		resultado.Scores = append(resultado.Scores, cosseno(vetorContexto, centroides[k]))
	}
	if resultado.Scores[1] > resultado.Scores[0] {
		resultado.Escolhido = 1
	}
	return resultado, nil
}
