![ARA 112 Depuração Sem Medo em ação](assets/demo.gif)

# ARA 112 · Depuração Sem Medo

<img src="assets/logo.svg" width="96" alt="Logo do ARA 112">

**Ler erros, isolar causas e corrigir com método — sem pânico e sem chute.**

Parte da família ARA de agentes locais e privados. O 112 roda só na sua
máquina (`127.0.0.1:1120`), sem CDN, sem telemetria e sem dependências:
Go só com a biblioteca padrão.

![Interface do ARA 112](assets/print.png)

## O que ele faz

- **Classifica o erro** em 9 categorias (valor nulo, índice fora da
  lista, sintaxe, módulo não encontrado, rede, permissão, tipo
  inesperado, teste falhando, memória/recursão) a partir dos padrões
  da mensagem, com severidade de 1 a 5 e o local `arquivo:linha`
  extraído do rastro.
- **Ranqueia causas prováveis** pelas palavras da mensagem e do
  contexto que você descreve ("acontece quando a lista vem vazia…").
- **Diagnóstico guiado em 6 passos**: reproduzir, ler a mensagem,
  isolar, uma hipótese por vez, corrigir a causa e travar com um
  teste — com checklist, barra de progresso e próximo passo.
- **Bissecção**: entre N candidatos (commits, itens, versões), quantos
  testes no máximo para achar o primeiro ruim, cortando pela metade.

## Exemplo conferido (demo offline)

Saída real de `./bin/ara112 demo` (dados fixos, referência 2026-12-16):

```text
ARA 112 · Depuração Sem Medo — demo offline (referência 2026-12-16)
Erro: TypeError: Cannot read properties of undefined (reading 'nome') at mostrarPerfil (perfil.js:42)
Contexto: acontece quando a busca do usuário não encontra nada e devolve vazio

Diagnóstico: Valor nulo ou indefinido (severidade médio). Causa mais provável: A busca não encontrou nada e devolveu vazio (null/None).
Local apontado: perfil.js:42 · confiança: 1 padrão(ões) casaram

Causas prováveis (ranqueadas pelo contexto):
  1. [2 pts] A busca não encontrou nada e devolveu vazio (null/None)
  2. [1 pts] A variável ainda não recebeu valor quando foi usada
  3. [0 pts] A ordem das operações mudou e o valor chega depois do uso

Método guiado:
  1. Reproduzir sem medo — Rode de novo e confirme que quebra sempre do mesmo jeito. Erro que reproduz é erro que se corrige.
  2. Ler a mensagem inteira — Leia o ponto apontado: perfil.js:42. A mensagem quase sempre diz o quê; falta descobrir o porquê.
  3. Isolar a causa — Reduza ao menor exemplo que ainda quebra. Se há muitos candidatos (commits, itens), use bissecção: metade de cada vez.
  4. Uma hipótese por vez — Escolha a causa mais provável da lista (Valor nulo ou indefinido) e teste só ela, com um print ou teste pequeno.
  5. Corrigir a causa, não o sintoma — A correção deve explicar por que o erro acontecia. Esconder com try/catch vazio só adia o susto.
  6. Travar com um teste — Escreva um teste que falhava antes e passa agora. É o alarme para esse bug nunca voltar em silêncio.

Progresso do exemplo: 3/6 passos (50%); próximo: Uma hipótese por vez
Bissecção: entre 128 candidatos, no máximo 7 testes (meios: [64 96 112 120 124 126 127]).
```

![Severidade por categoria](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Nada para instalar.

```sh
./bin/ara112 demo                           # demonstração offline
./bin/ara112 diagnosticar exemplo/erro.json # diagnostica um erro do arquivo
./bin/ara112 bisseccao 128                  # achar o item ruim em log2 testes
./bin/ara112 grafico assets/grafico.svg     # regenera o gráfico
./bin/ara112 serve                          # http://127.0.0.1:1120/
make check                                  # testes + gráfico byte a byte
```

O arquivo do `diagnosticar` é um JSON com `mensagem`, `contexto` e
`passosFeitos` — veja [`exemplo/erro.json`](exemplo/erro.json).

## API local

| Rota | O que faz |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara112","porta":1120,...}` |
| `GET /api/demo` | demo determinística completa em JSON |
| `POST /api/diagnosticar` | corpo `{"mensagem":...,"contexto":...,"passosFeitos":[...]}`; devolve diagnóstico e progresso |

## Testes

```sh
go vet ./... && go test ./... -count=1   # 7 testes: núcleo e servidor
```

## Privacidade

Tudo local: o servidor escuta só em `127.0.0.1:1120`, nenhuma fonte,
imagem ou script vem da rede, e a mensagem de erro que você cola
nunca sai da máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
