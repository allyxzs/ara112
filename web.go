// web.go — HTTP local do ARA 112, só em 127.0.0.1:1120.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const portaPadrao = 1120

type pedidoDiagnostico struct {
	Mensagem     string   `json:"mensagem"`
	Contexto     string   `json:"contexto"`
	PassosFeitos []string `json:"passosFeitos"`
}

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func criarHandler() http.Handler {
	demo := executarDemo()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound, map[string]any{
				"ok": false, "erro": "rota não encontrada: " + r.URL.Path})
			return
		}
		if r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{
				"ok": false, "erro": "método não permitido"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, paginaHTML(demo))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara112", "nome": "Depuração Sem Medo",
			"versao": versao, "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "demo": demo})
	})
	mux.HandleFunc("/api/diagnosticar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{
				"ok": false, "erro": "use POST /api/diagnosticar"})
			return
		}
		var pedido pedidoDiagnostico
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024))
		if err := dec.Decode(&pedido); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{
				"ok": false, "erro": "corpo não é JSON válido"})
			return
		}
		d, err := diagnosticar(pedido.Mensagem, pedido.Contexto)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{
				"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "diagnostico": d,
			"progresso": avaliarProgresso(d.Passos, pedido.PassosFeitos)})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 112 · Depuração Sem Medo em http://%s/\n", endereco)
	fmt.Println("Cartão de erro e método guiado passo a passo. Ctrl+C para fechar.")
	return http.ListenAndServe(endereco, criarHandler())
}
