package main

// CLI do ARA 908 — Semântica (coocorrência local, modelo de brinquedo).

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func carregarCorpus(arquivo string) (*Corpus, error) {
	if arquivo == "" {
		return novoCorpus(corpusDemo), nil
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	return novoCorpus(strings.Split(string(dados), "\n")), nil
}

func ajuda() {
	fmt.Printf(`ara908 %s — Semântica de brinquedo (coocorrência local, sem LLM)

USO:
  ara908 demo                              demonstração determinística offline
  ara908 vizinhos <palavra> [--top N] [--corpus arquivo.txt]
  ara908 desambiguar <palavra> <contexto...> [--corpus arquivo.txt]
  ara908 estatisticas [--corpus arquivo.txt]
  ara908 grafico [arquivo]                 gera o grafico.svg
  ara908 serve [--porta N]                 fichário em http://127.0.0.1:%d
  ara908 --version | --help
`, versao, portaPadrao)
}

func executar(args []string) error {
	if len(args) == 0 {
		ajuda()
		return nil
	}
	switch args[0] {
	case "--help", "-h", "ajuda":
		ajuda()
		return nil
	case "--version", "-V":
		fmt.Println("ara908", versao)
		return nil
	case "demo":
		d := executarDemo()
		fmt.Println("ARA 908 — Semântica (significado, contexto e linguagem profunda)")
		fmt.Printf("[%s]\n", d.Rotulo)
		fmt.Printf("corpus local: %d frases, vocabulário de %d palavras\n", d.Frases, d.Vocabulario)
		fmt.Printf("vizinhos de %q (cosseno de coocorrência):\n", d.Palavra)
		for _, v := range d.Vizinhos {
			fmt.Printf("  %-12s %.3f\n", v.Palavra, v.Score)
		}
		for _, des := range d.Desambiguacao {
			fmt.Printf("desambiguar %q com contexto [%s]:\n",
				des.Palavra, strings.Join(des.Contexto, " "))
			for i, s := range des.Sentidos {
				marca := ""
				if i == des.Escolhido {
					marca = " ← escolhido"
				}
				fmt.Printf("  sentido %d (%d ocorrências) [%s] cosseno %.3f%s\n",
					i+1, s.Ocorrencias, strings.Join(s.Rotulo, " · "), des.Scores[i], marca)
			}
		}
		return nil
	case "vizinhos":
		fs := flag.NewFlagSet("vizinhos", flag.ContinueOnError)
		top := fs.Int("top", 8, "quantos vizinhos")
		arquivo := fs.String("corpus", "", "arquivo de corpus (uma frase por linha)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() < 1 {
			return fmt.Errorf("uso: ara908 vizinhos <palavra>")
		}
		corpus, err := carregarCorpus(*arquivo)
		if err != nil {
			return err
		}
		vizinhos, err := corpus.Vizinhos(fs.Arg(0), *top)
		if err != nil {
			return err
		}
		fmt.Printf("vizinhos de %q:\n", normalizar(fs.Arg(0)))
		for _, v := range vizinhos {
			fmt.Printf("  %-14s %.3f\n", v.Palavra, v.Score)
		}
		return nil
	case "desambiguar":
		fs := flag.NewFlagSet("desambiguar", flag.ContinueOnError)
		arquivo := fs.String("corpus", "", "arquivo de corpus (uma frase por linha)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() < 2 {
			return fmt.Errorf("uso: ara908 desambiguar <palavra> <contexto...>")
		}
		corpus, err := carregarCorpus(*arquivo)
		if err != nil {
			return err
		}
		resultado, err := corpus.Desambiguar(fs.Arg(0), strings.Join(fs.Args()[1:], " "))
		if err != nil {
			return err
		}
		for i, s := range resultado.Sentidos {
			marca := ""
			if i == resultado.Escolhido {
				marca = " ← escolhido"
			}
			fmt.Printf("sentido %d (%d ocorrências) [%s] cosseno %.3f%s\n",
				i+1, s.Ocorrencias, strings.Join(s.Rotulo, " · "), resultado.Scores[i], marca)
		}
		return nil
	case "estatisticas":
		fs := flag.NewFlagSet("estatisticas", flag.ContinueOnError)
		arquivo := fs.String("corpus", "", "arquivo de corpus (uma frase por linha)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		corpus, err := carregarCorpus(*arquivo)
		if err != nil {
			return err
		}
		total := 0
		maisFrequente, maior := "", 0
		for palavra, n := range corpus.Contagem {
			total += n
			if n > maior || (n == maior && palavra < maisFrequente) {
				maisFrequente, maior = palavra, n
			}
		}
		fmt.Printf("frases: %d · palavras de conteúdo: %d · vocabulário: %d\n",
			len(corpus.Frases), total, len(corpus.Vetores))
		fmt.Printf("mais frequente: %q (%d ocorrências)\n", maisFrequente, maior)
		return nil
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
		return nil
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		porta := fs.Int("porta", portaPadrao, "porta local")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return servir(*porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}
}
