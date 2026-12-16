// grafico.go — SVG determinístico gerado pelo próprio código:
// severidade típica de cada categoria de erro conhecida.
package main

import "fmt"

func gerarGrafico() string {
	largura, altura, base, topo := 980, 500, 430, 100
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
<rect width="%d" height="%d" rx="24" fill="#1c0a0a"/>
<text x="48" y="52" font-family="sans-serif" font-size="26" font-weight="bold" fill="#fee2e2">Depuração Sem Medo — severidade por categoria</text>
<text x="48" y="80" font-family="sans-serif" font-size="15" fill="#fca5a5">%d categorias conhecidas · escala de 1 (leve) a 5 (crítico)</text>
<line x1="56" y1="%d" x2="%d" y2="%d" stroke="#ef4444" stroke-width="2"/>
`, largura, altura, largura, altura, largura, altura, len(categorias), base, largura-40, base)
	passo := float64(largura-140) / float64(len(categorias))
	cores := []string{"#f87171", "#ef4444", "#dc2626", "#b91c1c", "#991b1b"}
	for i, cat := range categorias {
		h := (base - topo) * cat.Severidade / 5
		x := int(70 + float64(i)*passo)
		s += fmt.Sprintf(`<rect x="%d" y="%d" width="64" height="%d" rx="12" fill="%s"/>
<text x="%d" y="%d" text-anchor="middle" font-size="20" font-weight="bold" fill="#fee2e2">%d</text>
<text x="%d" y="%d" text-anchor="middle" font-size="12" fill="#fca5a5">%s</text>
`, x, base-h, h, cores[cat.Severidade-1], x+32, base-h-10, cat.Severidade, x+32, base+24, cat.ID)
	}
	s += "</svg>\n"
	return s
}
