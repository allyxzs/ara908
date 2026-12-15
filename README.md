# ARA 908 — Semântica

![Demonstração do Semântica](assets/demo.gif)

<img src="assets/logo.svg" width="96" align="left" alt="Logo do ARA 908">

**Significado, contexto e linguagem profunda — no fichário da biblioteca.**

O ARA 908 é um agente local e privado de **semântica distributiva
clássica**: cada palavra vira um **vetor de coocorrência** sobre um corpus
local (quem aparece perto de quem, janela de ±3), a semelhança entre
palavras é a **similaridade de cosseno** entre vetores, e a
**desambiguação** agrupa os contextos de uma palavra ambígua em dois
sentidos (k-means esférico) para escolher o sentido do contexto dado.
Só a biblioteca padrão do Go.

> 🗂️ **Modelo de brinquedo, rotulado.** O corpus da demo tem 39 frases
> inventadas. Não há LLM, embedding neural nem “entendimento” aqui: é
> contagem de companhias de palavras, a ideia distributiva de Firth
> (“conhecerás a palavra pela companhia que ela mantém”) em miniatura
> honesta e verificável.

![Fichário de biblioteca do ARA 908](assets/print.png)

## O que ele faz

- **Tokenização em português**: minúsculas, sem acentos (ç→c, á→a),
  palavras vazias removidas (*o, a, de, para, com…*).
- **Vizinhos de palavra**: as palavras de contexto mais parecidas por
  cosseno — quem anda com as mesmas companhias.
- **Desambiguação por contexto**: as ocorrências da palavra são agrupadas
  em 2 sentidos (k-means com reinícios determinísticos, vetores de
  contexto de segunda ordem); cada sentido ganha um rótulo com suas
  palavras mais fortes, e o contexto novo escolhe o centroide mais perto.
- **Corpus seu**: `--corpus arquivo.txt`, uma frase por linha.

## Exemplos reais (demo offline, valores conferidos)

Corpus da demo: **39 frases**, vocabulário de **116 palavras** (o mesmo
texto de `exemplo/corpus.txt`). Vizinhos de **“gato”**:

| Vizinho | Cosseno |
|---|---|
| cachorro | **0,577** |
| quintal | 0,471 |
| dorme | 0,408 |
| casa | 0,400 |
| agua | 0,333 |

Desambiguação de **“banco”** (10 ocorrências, agrupadas 5/5):

| Contexto | Sentido escolhido | Cosseno |
|---|---|---|
| “sentou na praça para descansar” | `praca · arvore · estava · fica` (assento) | **0,941** |
| “depositou dinheiro e pagou os juros” | `juros · emprestimo · explicou · economias` (financeiro) | **0,692** |

![Vizinhos de “gato” em fichas](assets/grafico.svg)

## Como rodar

Só Go 1.22+ da biblioteca padrão — nenhuma dependência.

```bash
./bin/ara908 demo                                   # demonstração offline
./bin/ara908 vizinhos gato --top 5                  # vizinhos por cosseno
./bin/ara908 desambiguar banco sentou na praça      # qual sentido?
./bin/ara908 estatisticas                           # frases e vocabulário
./bin/ara908 vizinhos rio --corpus meu-corpus.txt   # seu corpus local
./bin/ara908 grafico                                # regenera assets/grafico.svg
./bin/ara908 serve                                  # http://127.0.0.1:9080
```

## Interface web

Em `http://127.0.0.1:9080` (só localhost) fica o **fichário de
biblioteca**: móvel de madeira com gavetas etiquetadas (A–C … T–Z),
cartão de verbete pautado com os vizinhos da palavra consultada em barras
de similaridade, e o cartão de desambiguação com os dois sentidos e o
escolhido carimbado pelo contexto.

## API JSON

| Rota | O que faz |
|---|---|
| `GET /api/health` | saúde do agente |
| `GET /api/demo` | vizinhos de “gato” + desambiguação de “banco” |
| `GET /api/vizinhos?palavra=gato&top=8` | vizinhos por cosseno |
| `GET /api/desambiguar?palavra=banco&contexto=sentou+na+praça` | sentido escolhido |

## Testes

```bash
make test    # go vet + go test: tokenização, cosseno, vizinhos, sentidos, web
make check   # testes + grafico.svg byte a byte + demo
```

## Privacidade

Local e privado: o corpus nunca sai da máquina, sem nuvem, sem CDN, sem
telemetria. O servidor escuta só em `127.0.0.1:9080`.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
