package main

import (
	"strings"
	"testing"
)

func TestClassificacaoPorCategoria(t *testing.T) {
	casos := []struct{ mensagem, categoria string }{
		{"TypeError: Cannot read properties of undefined (reading 'nome')", "nulo"},
		{"panic: runtime error: index out of range [3] with length 3", "indice"},
		{"SyntaxError: unexpected token }", "sintaxe"},
		{"ModuleNotFoundError: No module named 'requests'", "modulo"},
		{"fetch failed: connect ECONNREFUSED 127.0.0.1:3000", "rede"},
		{"Permission denied: /etc/segredo", "permissao"},
		{"AssertionError: expected 4 to equal 5", "teste"},
		{"RangeError: Maximum call stack size exceeded", "memoria"},
		{"algo estranho aconteceu aqui", "desconhecido"},
	}
	for _, c := range casos {
		d, err := diagnosticar(c.mensagem, "")
		if err != nil {
			t.Fatalf("%q: %v", c.mensagem, err)
		}
		if d.Categoria != c.categoria {
			t.Errorf("%q: categoria %s, esperava %s", c.mensagem, d.Categoria, c.categoria)
		}
		if len(d.Passos) != 6 || len(d.Causas) == 0 {
			t.Errorf("%q: diagnóstico incompleto", c.mensagem)
		}
	}
}

func TestDemoValoresConferidos(t *testing.T) {
	d := executarDemo()
	if d.Diagnostico.Categoria != "nulo" {
		t.Errorf("categoria da demo: %s", d.Diagnostico.Categoria)
	}
	if d.Diagnostico.Local != "perfil.js:42" {
		t.Errorf("local da demo: %q", d.Diagnostico.Local)
	}
	// O contexto fala de busca vazia: essa causa deve liderar.
	if !strings.Contains(d.Diagnostico.Causas[0].Texto, "busca") {
		t.Errorf("causa líder inesperada: %s", d.Diagnostico.Causas[0].Texto)
	}
	if d.Progresso.Feitos != 3 || d.Progresso.Percentual != 50 {
		t.Errorf("progresso da demo: %+v", d.Progresso)
	}
	if d.Bisseccao.PassosMax != 7 {
		t.Errorf("bissecção de 128: %d passos", d.Bisseccao.PassosMax)
	}
	if relatorioDemo(d) != relatorioDemo(executarDemo()) {
		t.Error("demo não é determinística")
	}
}

func TestBisseccao(t *testing.T) {
	for total, esperado := range map[int]int{1: 0, 2: 1, 3: 2, 128: 7, 1000: 10} {
		b, err := calcularBisseccao(total)
		if err != nil || b.PassosMax != esperado {
			t.Errorf("bisseccao(%d) = %+v, %v; esperava %d", total, b, err, esperado)
		}
	}
	if _, err := calcularBisseccao(0); err == nil {
		t.Error("bisseccao(0) deveria falhar")
	}
}

func TestProgressoEMensagemVazia(t *testing.T) {
	d, _ := diagnosticar("SyntaxError: unexpected token", "")
	p := avaliarProgresso(d.Passos, []string{"reproduzir", "ler", "isolar", "hipotese", "corrigir", "regressao"})
	if !p.Pronto || p.Percentual != 100 {
		t.Errorf("progresso completo: %+v", p)
	}
	if _, err := diagnosticar("   ", ""); err == nil {
		t.Error("mensagem vazia deveria falhar")
	}
	if extrairLocal("sem local aqui") != "" {
		t.Error("local inventado")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := gerarGrafico()
	if g != gerarGrafico() {
		t.Error("gráfico não determinístico")
	}
	if !strings.Contains(g, "9 categorias") || !strings.Contains(g, "memoria") {
		t.Errorf("gráfico sem categorias: %.200s", g)
	}
}
