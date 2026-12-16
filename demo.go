// demo.go — demonstração determinística e offline do ARA 112.
package main

import "fmt"

const mensagemDemo = "TypeError: Cannot read properties of undefined (reading 'nome') at mostrarPerfil (perfil.js:42)"
const contextoDemo = "acontece quando a busca do usuário não encontra nada e devolve vazio"

type demoDados struct {
	Agente         string      `json:"agente"`
	Nome           string      `json:"nome"`
	DataReferencia string      `json:"dataReferencia"`
	SimulacaoLocal bool        `json:"simulacaoLocal"`
	Diagnostico    diagnostico `json:"diagnostico"`
	Progresso      progresso   `json:"progresso"`
	Bisseccao      bisseccao   `json:"bisseccao"`
}

func executarDemo() demoDados {
	d, _ := diagnosticar(mensagemDemo, contextoDemo)
	b, _ := calcularBisseccao(128)
	return demoDados{
		Agente: "ara112", Nome: "Depuração Sem Medo",
		DataReferencia: dataReferencia, SimulacaoLocal: true,
		Diagnostico: d,
		Progresso:   avaliarProgresso(d.Passos, []string{"reproduzir", "ler", "isolar"}),
		Bisseccao:   b,
	}
}

func relatorioDemo(d demoDados) string {
	s := fmt.Sprintf("ARA 112 · Depuração Sem Medo — demo offline (referência %s)\n", d.DataReferencia)
	s += fmt.Sprintf("Erro: %s\n", d.Diagnostico.Mensagem)
	s += fmt.Sprintf("Contexto: %s\n\n", contextoDemo)
	s += fmt.Sprintf("Diagnóstico: %s\n", d.Diagnostico.Resumo)
	s += fmt.Sprintf("Local apontado: %s · confiança: %d padrão(ões) casaram\n\n",
		d.Diagnostico.Local, d.Diagnostico.Confianca)
	s += "Causas prováveis (ranqueadas pelo contexto):\n"
	for i, c := range d.Diagnostico.Causas {
		s += fmt.Sprintf("  %d. [%d pts] %s\n", i+1, c.Pontos, c.Texto)
	}
	s += "\nMétodo guiado:\n"
	for _, p := range d.Diagnostico.Passos {
		s += fmt.Sprintf("  %d. %s — %s\n", p.Ordem, p.Titulo, p.Detalhe)
	}
	s += fmt.Sprintf("\nProgresso do exemplo: %d/%d passos (%d%%); próximo: %s\n",
		d.Progresso.Feitos, d.Progresso.Total, d.Progresso.Percentual, d.Progresso.Proximo)
	s += fmt.Sprintf("Bissecção: entre %d candidatos, no máximo %d testes (meios: %v).\n",
		d.Bisseccao.Total, d.Bisseccao.PassosMax, d.Bisseccao.Sequencia)
	return s
}
