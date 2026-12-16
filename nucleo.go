// nucleo.go — núcleo do ARA 112 Depuração Sem Medo.
// Classifica a mensagem de erro, ranqueia causas prováveis pelas
// palavras do contexto, monta o diagnóstico guiado passo a passo
// e calcula a bissecção (achar onde quebrou em log2 passos).
package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

const versao = "1.0.0"
const dataReferencia = "2026-12-16"

type causa struct {
	Texto    string   `json:"texto"`
	Palavras []string `json:"-"`
	Pontos   int      `json:"pontos"`
}

type categoria struct {
	ID         string
	Nome       string
	Severidade int // 1 (leve) a 5 (grave)
	Padroes    []string
	Causas     []causa
}

var categorias = []categoria{
	{ID: "nulo", Nome: "Valor nulo ou indefinido", Severidade: 3,
		Padroes: []string{"cannot read properties of undefined", "cannot read properties of null",
			"nonetype", "nil pointer", "nullreference", "null pointer", "undefined is not"},
		Causas: []causa{
			{Texto: "A variável ainda não recebeu valor quando foi usada", Palavras: []string{"undefined", "inicializ", "antes"}},
			{Texto: "A busca não encontrou nada e devolveu vazio (null/None)", Palavras: []string{"busca", "não encontrou", "vazio", "find", "query"}},
			{Texto: "A ordem das operações mudou e o valor chega depois do uso", Palavras: []string{"ordem", "depois", "async", "await"}},
		}},
	{ID: "indice", Nome: "Índice fora da lista", Severidade: 3,
		Padroes: []string{"index out of range", "list index", "out of bounds", "indexerror"},
		Causas: []causa{
			{Texto: "A lista está vazia e o código pede o primeiro item", Palavras: []string{"vazia", "vazio", "primeiro"}},
			{Texto: "O índice começa em 0: o último é tamanho-1, não tamanho", Palavras: []string{"último", "tamanho", "length", "len"}},
			{Texto: "O laço passa um a mais (<= em vez de <)", Palavras: []string{"laço", "for", "loop", "<="}},
		}},
	{ID: "sintaxe", Nome: "Erro de sintaxe", Severidade: 2,
		Padroes: []string{"syntaxerror", "unexpected token", "unexpected indent", "expected ';'", "parse error"},
		Causas: []causa{
			{Texto: "Parêntese, chave ou aspas sem fechar na linha anterior", Palavras: []string{"parêntese", "chave", "aspas", "fechar"}},
			{Texto: "Vírgula faltando entre itens ou argumentos", Palavras: []string{"vírgula", "argumento"}},
			{Texto: "Indentação misturada (espaços e tabulações)", Palavras: []string{"indent", "espaço", "tab"}},
		}},
	{ID: "modulo", Nome: "Módulo ou arquivo não encontrado", Severidade: 2,
		Padroes: []string{"module not found", "no module named", "cannot find module",
			"importerror", "modulenotfounderror", "no such file"},
		Causas: []causa{
			{Texto: "A dependência não foi instalada neste ambiente", Palavras: []string{"instala", "ambiente", "venv", "node_modules"}},
			{Texto: "O caminho/nome do arquivo está digitado diferente", Palavras: []string{"caminho", "nome", "pasta", "renome"}},
			{Texto: "O programa foi chamado de outra pasta e o caminho relativo quebrou", Palavras: []string{"pasta", "relativo", "diretório"}},
		}},
	{ID: "rede", Nome: "Rede ou serviço indisponível", Severidade: 4,
		Padroes: []string{"timeout", "econnrefused", "fetch failed", "connection refused",
			"404", "502", "503", "network"},
		Causas: []causa{
			{Texto: "O serviço do outro lado está fora do ar ou na porta errada", Palavras: []string{"porta", "serviço", "servidor", "fora do ar"}},
			{Texto: "A URL/rota mudou e o endereço antigo não existe mais", Palavras: []string{"url", "rota", "endereço", "404"}},
			{Texto: "Sem conexão ou DNS não resolve neste momento", Palavras: []string{"dns", "conexão", "internet", "offline"}},
		}},
	{ID: "permissao", Nome: "Permissão negada", Severidade: 4,
		Padroes: []string{"permission denied", "eacces", "403", "forbidden", "access denied"},
		Causas: []causa{
			{Texto: "O arquivo/pasta pertence a outro usuário ou está só-leitura", Palavras: []string{"arquivo", "pasta", "leitura", "dono"}},
			{Texto: "Falta autenticação ou o token expirou", Palavras: []string{"token", "login", "autentica", "expirou"}},
			{Texto: "O executável perdeu o bit de execução (+x)", Palavras: []string{"executável", "+x", "chmod"}},
		}},
	{ID: "tipo", Nome: "Tipo de valor inesperado", Severidade: 3,
		Padroes: []string{"typeerror", "cannot convert", "invalid argument", "is not a function",
			"unsupported operand", "valueerror"},
		Causas: []causa{
			{Texto: "Veio texto onde o código esperava número (ou o contrário)", Palavras: []string{"texto", "número", "string", "parse"}},
			{Texto: "A função foi chamada com argumentos na ordem errada", Palavras: []string{"ordem", "argumento", "parâmetro"}},
			{Texto: "O formato do dado mudou (JSON/campo novo ou removido)", Palavras: []string{"json", "campo", "formato", "api"}},
		}},
	{ID: "teste", Nome: "Teste ou asserção falhando", Severidade: 2,
		Padroes: []string{"assertion", "assert", "expected", "test failed", "failing"},
		Causas: []causa{
			{Texto: "O comportamento mudou de verdade e o teste pegou a regressão", Palavras: []string{"mudou", "regressão", "antes passava"}},
			{Texto: "O teste espera um valor desatualizado (regra nova, teste velho)", Palavras: []string{"desatualiz", "regra", "esperado"}},
			{Texto: "O teste depende de ordem, relógio ou rede (instável)", Palavras: []string{"ordem", "relógio", "rede", "instável", "flaky"}},
		}},
	{ID: "memoria", Nome: "Memória ou recursão estourada", Severidade: 5,
		Padroes: []string{"out of memory", "stack overflow", "maximum call stack", "recursionerror"},
		Causas: []causa{
			{Texto: "Recursão sem caso de parada (ou parada nunca alcançada)", Palavras: []string{"recurs", "parada", "base"}},
			{Texto: "Laço acumulando itens sem liberar (lista cresce sem fim)", Palavras: []string{"laço", "acumul", "cresce", "lista"}},
			{Texto: "Arquivo ou resposta grande demais carregado inteiro na memória", Palavras: []string{"arquivo", "grande", "resposta", "download"}},
		}},
}

var categoriaDesconhecida = categoria{
	ID: "desconhecido", Nome: "Erro ainda não classificado", Severidade: 3,
	Causas: []causa{
		{Texto: "Copie a primeira linha do erro e procure as palavras-chave dela", Palavras: nil},
		{Texto: "Veja o que mudou por último (código, dado ou ambiente)", Palavras: []string{"mudou", "último", "ambiente"}},
		{Texto: "Reduza ao menor exemplo que ainda quebra", Palavras: []string{"exemplo", "menor"}},
	},
}

type passo struct {
	ID      string `json:"id"`
	Ordem   int    `json:"ordem"`
	Titulo  string `json:"titulo"`
	Detalhe string `json:"detalhe"`
}

func passosDoMetodo(cat categoria, local string) []passo {
	onde := "a primeira linha da mensagem e a linha do seu código no rastro (stack trace)"
	if local != "" {
		onde = "o ponto apontado: " + local
	}
	return []passo{
		{ID: "reproduzir", Ordem: 1, Titulo: "Reproduzir sem medo",
			Detalhe: "Rode de novo e confirme que quebra sempre do mesmo jeito. Erro que reproduz é erro que se corrige."},
		{ID: "ler", Ordem: 2, Titulo: "Ler a mensagem inteira",
			Detalhe: "Leia " + onde + ". A mensagem quase sempre diz o quê; falta descobrir o porquê."},
		{ID: "isolar", Ordem: 3, Titulo: "Isolar a causa",
			Detalhe: "Reduza ao menor exemplo que ainda quebra. Se há muitos candidatos (commits, itens), use bissecção: metade de cada vez."},
		{ID: "hipotese", Ordem: 4, Titulo: "Uma hipótese por vez",
			Detalhe: "Escolha a causa mais provável da lista (" + cat.Nome + ") e teste só ela, com um print ou teste pequeno."},
		{ID: "corrigir", Ordem: 5, Titulo: "Corrigir a causa, não o sintoma",
			Detalhe: "A correção deve explicar por que o erro acontecia. Esconder com try/catch vazio só adia o susto."},
		{ID: "regressao", Ordem: 6, Titulo: "Travar com um teste",
			Detalhe: "Escreva um teste que falhava antes e passa agora. É o alarme para esse bug nunca voltar em silêncio."},
	}
}

var reLocal = regexp.MustCompile(`([\w./\\-]+\.[A-Za-z]{1,5}):(\d+)`)

// ExtrairLocal acha "arquivo.ext:linha" na mensagem, se houver.
func extrairLocal(mensagem string) string {
	m := reLocal.FindStringSubmatch(mensagem)
	if m == nil {
		return ""
	}
	return m[1] + ":" + m[2]
}

type diagnostico struct {
	Mensagem    string  `json:"mensagem"`
	Categoria   string  `json:"categoria"`
	Nome        string  `json:"nome"`
	Severidade  int     `json:"severidade"`
	Rotulo      string  `json:"rotuloSeveridade"`
	Confianca   int     `json:"confianca"` // padrões da categoria que casaram
	Local       string  `json:"local,omitempty"`
	Causas      []causa `json:"causas"`
	Passos      []passo `json:"passos"`
	Resumo      string  `json:"resumo"`
}

func rotuloSeveridade(s int) string {
	switch s {
	case 1:
		return "leve"
	case 2:
		return "baixo"
	case 3:
		return "médio"
	case 4:
		return "alto"
	default:
		return "crítico"
	}
}

// Diagnosticar classifica a mensagem e ranqueia as causas pelas
// palavras presentes na mensagem + contexto.
func diagnosticar(mensagem, contexto string) (diagnostico, error) {
	mensagem = strings.TrimSpace(mensagem)
	if mensagem == "" {
		return diagnostico{}, fmt.Errorf("cole a mensagem de erro primeiro")
	}
	if len(mensagem) > 4000 {
		return diagnostico{}, fmt.Errorf("mensagem longa demais (máx. 4000 caracteres)")
	}
	baixo := strings.ToLower(mensagem + " " + contexto)
	melhor := categoriaDesconhecida
	confianca := 0
	for _, cat := range categorias {
		casaram := 0
		for _, padrao := range cat.Padroes {
			if strings.Contains(baixo, padrao) {
				casaram++
			}
		}
		if casaram > confianca {
			confianca = casaram
			melhor = cat
		}
	}
	causas := make([]causa, len(melhor.Causas))
	copy(causas, melhor.Causas)
	for i := range causas {
		for _, palavra := range causas[i].Palavras {
			if palavra != "" && strings.Contains(baixo, palavra) {
				causas[i].Pontos++
			}
		}
	}
	sort.SliceStable(causas, func(i, j int) bool { return causas[i].Pontos > causas[j].Pontos })
	local := extrairLocal(mensagem)
	return diagnostico{
		Mensagem: mensagem, Categoria: melhor.ID, Nome: melhor.Nome,
		Severidade: melhor.Severidade, Rotulo: rotuloSeveridade(melhor.Severidade),
		Confianca: confianca, Local: local, Causas: causas,
		Passos: passosDoMetodo(melhor, local),
		Resumo: fmt.Sprintf("%s (severidade %s). Causa mais provável: %s.",
			melhor.Nome, rotuloSeveridade(melhor.Severidade), causas[0].Texto),
	}, nil
}

type progresso struct {
	Feitos     int    `json:"feitos"`
	Total      int    `json:"total"`
	Percentual int    `json:"percentual"`
	Proximo    string `json:"proximo,omitempty"`
	Pronto     bool   `json:"pronto"`
}

// AvaliarProgresso diz em que passo do método a pessoa está.
func avaliarProgresso(passos []passo, feitos []string) progresso {
	conjunto := map[string]bool{}
	for _, f := range feitos {
		conjunto[f] = true
	}
	feitosValidos := 0
	proximo := ""
	for _, p := range passos {
		if conjunto[p.ID] {
			feitosValidos++
		} else if proximo == "" {
			proximo = p.Titulo
		}
	}
	percentual := 0
	if len(passos) > 0 {
		percentual = feitosValidos * 100 / len(passos)
	}
	return progresso{
		Feitos: feitosValidos, Total: len(passos), Percentual: percentual,
		Proximo: proximo, Pronto: feitosValidos == len(passos) && len(passos) > 0,
	}
}

type bisseccao struct {
	Total     int   `json:"total"`
	PassosMax int   `json:"passosMax"`
	Sequencia []int `json:"sequencia"` // pontos do meio, se o defeito estiver no fim
}

// Bisseccao: em quantos testes você acha o primeiro item ruim
// entre `total` candidatos, cortando pela metade (log2).
func calcularBisseccao(total int) (bisseccao, error) {
	if total < 1 {
		return bisseccao{}, fmt.Errorf("total de candidatos precisa ser pelo menos 1")
	}
	if total > 1_000_000_000 {
		return bisseccao{}, fmt.Errorf("total grande demais para a demonstração")
	}
	passosMax := int(math.Ceil(math.Log2(float64(total))))
	sequencia := []int{}
	lo, hi := 1, total // primeiro ruim está em (lo..hi]; simula o pior caso (no fim)
	for lo < hi {
		meio := (lo + hi) / 2
		sequencia = append(sequencia, meio)
		lo = meio + 1 // meio estava bom; o ruim está depois
	}
	return bisseccao{Total: total, PassosMax: passosMax, Sequencia: sequencia}, nil
}
