package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPagina(t *testing.T) {
	html := pagina()
	for _, trecho := range []string{"fichário", "BRINQUEDO", "127.0.0.1:9080", "cachorro"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestRotasJSON(t *testing.T) {
	servidor := httptest.NewServer(manipulador())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health: %v %v", resp, err)
	}
	var saude map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&saude); err != nil || saude["ok"] != true {
		t.Fatalf("health inválido: %v %v", saude, err)
	}
	resp.Body.Close()

	resp, err = http.Get(servidor.URL + "/api/vizinhos?palavra=gato&top=3")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("vizinhos: %v %v", resp, err)
	}
	var vizinhos struct {
		Vizinhos []Vizinho `json:"vizinhos"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&vizinhos); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(vizinhos.Vizinhos) != 3 || vizinhos.Vizinhos[0].Palavra != "cachorro" {
		t.Fatalf("vizinhos inesperados: %+v", vizinhos)
	}

	resp, err = http.Get(servidor.URL + "/api/desambiguar?palavra=banco&contexto=dinheiro+juros")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("desambiguar: %v %v", resp, err)
	}
	var resultado ResultadoDesambiguacao
	if err := json.NewDecoder(resp.Body).Decode(&resultado); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resultado.Scores[resultado.Escolhido] <= 0 {
		t.Fatalf("desambiguação sem score positivo: %+v", resultado)
	}

	resp, err = http.Get(servidor.URL + "/api/vizinhos?palavra=xilofone")
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("palavra ausente deveria dar 400: %v %v", resp, err)
	}
	resp.Body.Close()
}
