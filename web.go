package main

// Fichário de biblioteca do ARA 908 — UI-objeto (HTML/CSS/JS inline, sem CDN).

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 9080

func pagina() string {
	d := executarDemo()
	dados, _ := json.Marshal(d)
	return strings.Replace(paginaHTML, "__DADOS__", string(dados), 1)
}

func responderJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func manipulador() http.Handler {
	mux := http.NewServeMux()
	corpus := novoCorpus(corpusDemo)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara908", "versao": versao, "porta": portaPadrao,
			"rotulo": "modelo de brinquedo (coocorrência), sem LLM",
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, executarDemo())
	})
	mux.HandleFunc("/api/vizinhos", func(w http.ResponseWriter, r *http.Request) {
		palavra := r.URL.Query().Get("palavra")
		top, _ := strconv.Atoi(r.URL.Query().Get("top"))
		if top <= 0 {
			top = 8
		}
		vizinhos, err := corpus.Vizinhos(palavra, top)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"palavra": normalizar(palavra), "vizinhos": vizinhos,
		})
	})
	mux.HandleFunc("/api/desambiguar", func(w http.ResponseWriter, r *http.Request) {
		resultado, err := corpus.Desambiguar(
			r.URL.Query().Get("palavra"), r.URL.Query().Get("contexto"))
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, resultado)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 908 — Semântica em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), manipulador())
}

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 908 — Semântica · fichário de biblioteca</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#241a10;color:#3d2c17;
font-family:Georgia,'Times New Roman',serif}
.fichario{max-width:960px;margin:22px auto;padding:0 14px 30px}
.movel{background:linear-gradient(180deg,#6e4f2a,#553c1f);border:4px solid #332416;
border-radius:10px;padding:20px;box-shadow:0 14px 34px rgba(0,0,0,.65)}
.placa{background:#17130f;border:2px solid #c9973f;border-radius:8px;text-align:center;
padding:12px;color:#f0c569}
.placa h1{margin:0;letter-spacing:3px;font-size:27px}
.placa p{margin:3px 0 0;font-style:italic;color:#c9b078}
.aviso{background:#f7e8b0;color:#5a4300;border:2px dashed #b8860b;border-radius:4px;
padding:7px 12px;margin:14px 0;font-family:monospace;font-size:13px;text-align:center}
.gavetas{display:grid;grid-template-columns:repeat(6,1fr);gap:8px;margin-bottom:16px}
.gaveta{background:linear-gradient(180deg,#7d5a30,#654823);border:2px solid #332416;
border-radius:5px;height:52px;position:relative}
.gaveta span{position:absolute;left:50%;top:7px;transform:translateX(-50%);
background:#f7efdb;border:1px solid #8a7a55;border-radius:2px;padding:1px 9px;
font-family:monospace;font-size:12px}
.gaveta:after{content:"";position:absolute;left:50%;bottom:8px;transform:translateX(-50%);
width:34px;height:8px;border:2px solid #c9973f;border-radius:6px}
.quadro{display:grid;grid-template-columns:1fr 1fr;gap:16px}
@media(max-width:720px){.quadro{grid-template-columns:1fr}.gavetas{grid-template-columns:repeat(3,1fr)}}
.cartao{background:#fffaf0;background-image:repeating-linear-gradient(180deg,transparent 0 27px,#e5d9b8 27px 28px);
border-radius:4px;padding:16px 18px;box-shadow:0 3px 8px rgba(0,0,0,.45);min-height:280px}
.cartao h2{margin:0 0 10px;font-size:18px;border-bottom:2px solid #b3541e;padding-bottom:5px}
.verbete{font-size:24px;font-variant:small-caps}
input{font-family:Georgia,serif;font-size:16px;padding:6px 9px;border:1.5px solid #8a7a55;
border-radius:4px;background:#fffdf4;width:62%}
button{background:#8a5a2b;color:#fff8ea;border:2px solid #5f3d1a;border-radius:16px;
padding:6px 16px;font-family:Georgia,serif;font-size:15px;cursor:pointer}
button:hover{background:#a06a33}
.vizinho{display:flex;align-items:center;gap:10px;margin:7px 0;font-size:17px}
.vizinho .nome{width:110px}
.barra{flex:1;height:14px;background:#efe3c2;border-radius:7px;overflow:hidden}
.barra i{display:block;height:100%;background:#8a5a2b;border-radius:7px}
.score{font-family:monospace;font-size:13px}
.sentido{border:1.5px solid #c9b078;border-radius:5px;padding:9px 12px;margin:9px 0;background:rgba(255,250,240,.75)}
.sentido.escolhido{border-color:#b3541e;background:#fdf0d8;box-shadow:0 0 0 2px #b3541e inset}
.sentido b{font-variant:small-caps}
.leitura{font-family:monospace;font-size:13px;color:#6b5322;white-space:pre-wrap}
.rodape{text-align:center;color:#c9b078;font-style:italic;margin-top:18px;font-size:14px}
</style></head><body><div class="fichario"><div class="movel">
<div class="placa"><h1>ARA 908 · SEMÂNTICA</h1>
<p>significado, contexto e linguagem profunda — no fichário da biblioteca</p></div>
<div class="aviso">modelo de BRINQUEDO: vetores de coocorrência num corpus local de 39 frases — sem LLM, sem "entendimento"</div>
<div class="gavetas">
<div class="gaveta"><span>A–C</span></div><div class="gaveta"><span>D–G</span></div>
<div class="gaveta"><span>H–L</span></div><div class="gaveta"><span>M–P</span></div>
<div class="gaveta"><span>Q–S</span></div><div class="gaveta"><span>T–Z</span></div>
</div>
<div class="quadro">
<section class="cartao"><h2>🗂️ Cartão de verbete — vizinhos</h2>
<p><input id="palavra" value="gato" aria-label="palavra">
<button id="buscar">consultar</button></p>
<p class="verbete" id="verbete">gato</p>
<div id="vizinhos"></div>
<p class="leitura" id="erroViz"></p></section>
<section class="cartao"><h2>🔀 Desambiguação por contexto</h2>
<p><input id="ambigua" value="banco" aria-label="palavra ambígua" style="width:34%">
<input id="contexto" value="sentou na praça para descansar" aria-label="contexto" style="width:58%"></p>
<p><button id="desambiguar">desambiguar</button>
<button id="trocar">testar: dinheiro e juros</button></p>
<div id="sentidos"></div>
<p class="leitura" id="erroDes"></p></section>
</div>
<p class="rodape">ARA 908 · local e privado · 127.0.0.1:9080 · nenhum cartão sai da biblioteca</p>
</div></div>
<script>
const D=__DADOS__, $=id=>document.getElementById(id);
function mostraVizinhos(palavra,lista){
  $('verbete').textContent=palavra;
  $('vizinhos').innerHTML=lista.map(v=>
   '<div class="vizinho"><span class="nome">'+v.palavra+'</span>'+
   '<span class="barra"><i style="width:'+Math.round(v.score*100)+'%"></i></span>'+
   '<span class="score">'+v.score.toFixed(3)+'</span></div>').join('');
}
mostraVizinhos(D.palavra,D.vizinhos);
$('buscar').onclick=()=>{
  const p=$('palavra').value.trim();
  fetch('/api/vizinhos?palavra='+encodeURIComponent(p)).then(async r=>{
    const d=await r.json();
    if(!r.ok){$('erroViz').textContent=d.erro;return;}
    $('erroViz').textContent=''; mostraVizinhos(d.palavra,d.vizinhos);
  });
};
function mostraSentidos(d){
  $('sentidos').innerHTML=d.sentidos.map((s,i)=>
   '<div class="sentido '+(i===d.escolhido?'escolhido':'')+'">'+
   '<b>sentido '+(i+1)+'</b> ('+s.ocorrencias+' ocorrências) — '+s.rotulo.join(' · ')+'<br>'+
   '<span class="score">cosseno com o contexto: '+d.scores[i].toFixed(3)+(i===d.escolhido?' ← escolhido':'')+'</span></div>').join('');
}
mostraSentidos(D.desambiguacao[0]);
function desambigua(){
  const p=$('ambigua').value.trim(), c=$('contexto').value.trim();
  fetch('/api/desambiguar?palavra='+encodeURIComponent(p)+'&contexto='+encodeURIComponent(c))
  .then(async r=>{const d=await r.json();
    if(!r.ok){$('erroDes').textContent=d.erro;return;}
    $('erroDes').textContent=''; mostraSentidos(d);});
}
$('desambiguar').onclick=desambigua;
$('trocar').onclick=()=>{$('contexto').value='depositou dinheiro e pagou os juros';desambigua();};
</script></body></html>`
