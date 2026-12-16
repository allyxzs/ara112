package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorHealthPaginaDemo(t *testing.T) {
	servidor := httptest.NewServer(criarHandler())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara112" || health["porta"] != float64(1120) {
		t.Errorf("health inesperado: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	pagina, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(pagina), "Depuração") ||
		!strings.Contains(string(pagina), "Método guiado") {
		t.Error("página sem o essencial")
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	demo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(demo), `"categoria":"nulo"`) {
		t.Errorf("demo inesperada: %.200s", demo)
	}
}

func TestServidorDiagnosticar(t *testing.T) {
	servidor := httptest.NewServer(criarHandler())
	defer servidor.Close()

	corpo := `{"mensagem":"IndexError: list index out of range","contexto":"lista vazia","passosFeitos":["reproduzir"]}`
	resp, err := http.Post(servidor.URL+"/api/diagnosticar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var dados struct {
		OK          bool        `json:"ok"`
		Diagnostico diagnostico `json:"diagnostico"`
		Progresso   progresso   `json:"progresso"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&dados); err != nil {
		t.Fatal(err)
	}
	if !dados.OK || dados.Diagnostico.Categoria != "indice" || dados.Progresso.Feitos != 1 {
		t.Errorf("diagnóstico inesperado: %+v", dados)
	}

	resp2, err := http.Post(servidor.URL+"/api/diagnosticar", "application/json",
		strings.NewReader(`{"mensagem":""}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Errorf("mensagem vazia deveria dar 400, deu %d", resp2.StatusCode)
	}
}
