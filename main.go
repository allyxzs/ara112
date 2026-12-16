// main.go — CLI do ARA 112 Depuração Sem Medo.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 112 · Depuração Sem Medo — ler erros, isolar causas, corrigir com método.

Uso:
  ./bin/ara112 demo                          demonstração offline
  ./bin/ara112 diagnosticar exemplo/erro.json
  ./bin/ara112 bisseccao 128                 achar o item ruim em log2 testes
  ./bin/ara112 grafico [arquivo.svg]         gráfico das categorias (SVG)
  ./bin/ara112 serve [--porta 1120]          interface em http://127.0.0.1:1120/
  ./bin/ara112 --version                     versão
  ./bin/ara112 help                          esta ajuda

Tudo local e privado: sem rede externa, sem dependências, sem telemetria.
`

func imprimirDiagnostico(d diagnostico, p progresso) {
	fmt.Printf("Erro: %s\n\n", d.Mensagem)
	fmt.Printf("Diagnóstico: %s\n", d.Resumo)
	if d.Local != "" {
		fmt.Printf("Local apontado: %s · ", d.Local)
	}
	fmt.Printf("confiança: %d padrão(ões) casaram\n\n", d.Confianca)
	fmt.Println("Causas prováveis (ranqueadas pelo contexto):")
	for i, c := range d.Causas {
		fmt.Printf("  %d. [%d pts] %s\n", i+1, c.Pontos, c.Texto)
	}
	fmt.Println("\nMétodo guiado:")
	for _, passo := range d.Passos {
		fmt.Printf("  %d. %s — %s\n", passo.Ordem, passo.Titulo, passo.Detalhe)
	}
	fmt.Printf("\nProgresso: %d/%d passos (%d%%)", p.Feitos, p.Total, p.Percentual)
	if p.Pronto {
		fmt.Println(" — método completo.")
	} else {
		fmt.Printf("; próximo: %s\n", p.Proximo)
	}
}

func main() {
	args := os.Args[1:]
	comando := "help"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "help", "--help", "-h":
		fmt.Print(ajuda)
	case "--version", "-v", "version":
		fmt.Printf("ara112 %s\n", versao)
	case "demo":
		fmt.Print(relatorioDemo(executarDemo()))
	case "diagnosticar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: uso: diagnosticar <arquivo.json>")
			os.Exit(1)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: não li %s: %v\n", args[1], err)
			os.Exit(1)
		}
		var pedido pedidoDiagnostico
		if err := json.Unmarshal(dados, &pedido); err != nil {
			fmt.Fprintf(os.Stderr, "erro: JSON inválido em %s: %v\n", args[1], err)
			os.Exit(1)
		}
		d, err := diagnosticar(pedido.Mensagem, pedido.Contexto)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			os.Exit(1)
		}
		imprimirDiagnostico(d, avaliarProgresso(d.Passos, pedido.PassosFeitos))
	case "bisseccao":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: uso: bisseccao <total de candidatos>")
			os.Exit(1)
		}
		total, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: total inválido: %s\n", args[1])
			os.Exit(1)
		}
		b, err := calcularBisseccao(total)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Bissecção entre %d candidatos: no máximo %d testes.\n", b.Total, b.PassosMax)
		fmt.Printf("Pontos do meio no pior caso: %v\n", b.Sequencia)
		fmt.Println("Teste o meio: se está bom, o defeito está depois; se está ruim, está antes (ou nele).")
	case "grafico":
		svg := gerarGrafico()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "erro: não gravei %s: %v\n", args[1], err)
				os.Exit(1)
			}
			fmt.Printf("gráfico em %s\n", args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		porta := portaPadrao
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 65535 {
					fmt.Fprintf(os.Stderr, "erro: porta inválida: %s\n", args[i+1])
					os.Exit(1)
				}
				porta = p
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", strings.Join(args, " "), ajuda)
		os.Exit(1)
	}
}
