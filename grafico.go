package main

import (
	"fmt"
	"html"
	"strings"
)

var severityColors = map[string]string{
	"FATAL": "#e5484d", "ERROR": "#f76b15", "WARN": "#ffb224",
	"INFO": "#46a758", "DEBUG": "#3e9bdc", "TRACE": "#8e8ea0",
	"DESCONHECIDO": "#a79b8a",
}

// generateGrafico desenha o painel de baquelite da central: luzes piloto
// por severidade, fita de teletipo com os ecos mais repetidos e os
// conectores com cabos. Sem carimbo de tempo: o SVG comitado confere
// byte a byte com o gerado.
func generateGrafico(rep Report) string {
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Gráfico do ARA 413 Eco">` + "\n")
	// Parede e painel de baquelite.
	sb.WriteString(`<rect width="820" height="460" fill="#2b2118"/>` + "\n")
	sb.WriteString(`<rect x="24" y="20" width="772" height="420" rx="18" fill="#171310" stroke="#4a3a2a" stroke-width="3"/>` + "\n")
	sb.WriteString(`<rect x="36" y="32" width="748" height="396" rx="12" fill="none" stroke="#33291e"/>` + "\n")
	// Parafusos dos cantos.
	for _, p := range [][2]int{{52, 48}, {768, 48}, {52, 412}, {768, 412}} {
		fmt.Fprintf(&sb, `<circle cx="%d" cy="%d" r="7" fill="#6b5a44" stroke="#2e2418"/><line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#2e2418" stroke-width="2"/>`+"\n",
			p[0], p[1], p[0]-5, p[1], p[0]+5, p[1])
	}
	// Placa de latão datilografada.
	sb.WriteString(`<rect x="76" y="48" width="330" height="64" rx="6" fill="#8a6d3b" stroke="#5c4630" stroke-width="2"/>` + "\n")
	sb.WriteString(`<text x="94" y="82" font-family="Courier New, monospace" font-size="30" letter-spacing="4" fill="#241a0e">ECO · 413</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="94" y="102" font-family="Courier New, monospace" font-size="12" fill="#3a2c16">%s</text>`+"\n", html.EscapeString(slogan))
	fmt.Fprintf(&sb, `<text x="744" y="74" text-anchor="end" font-family="Courier New, monospace" font-size="14" fill="#cbbd97">%d linhas · %d assinaturas</text>`+"\n",
		rep.TotalLines, len(rep.Groups))
	fmt.Fprintf(&sb, `<text x="744" y="96" text-anchor="end" font-family="Courier New, monospace" font-size="14" fill="#ffb224">pico %s = %d</text>`+"\n",
		html.EscapeString(rep.PeakHour), rep.PeakCount)

	// Luzes piloto por severidade, com etiqueta datilografada embaixo.
	x := 92
	for _, sev := range severityOrder {
		n := rep.BySeverity[sev]
		if n == 0 && sev == "TRACE" {
			continue
		}
		color := severityColors[sev]
		opacity := "0.25"
		if n > 0 {
			opacity = "1"
		}
		fmt.Fprintf(&sb, `<circle cx="%d" cy="150" r="17" fill="#241c14" stroke="#5c4630" stroke-width="2"/>`+"\n", x)
		fmt.Fprintf(&sb, `<circle cx="%d" cy="150" r="11" fill="%s" fill-opacity="%s"/>`+"\n", x, color, opacity)
		fmt.Fprintf(&sb, `<circle cx="%d" cy="146" r="3.5" fill="#ffffff" fill-opacity="0.55"/>`+"\n", x-4)
		fmt.Fprintf(&sb, `<rect x="%d" y="176" width="84" height="30" fill="#e8dcc0"/>`+"\n", x-42)
		fmt.Fprintf(&sb, `<text x="%d" y="189" text-anchor="middle" font-family="Courier New, monospace" font-size="10" fill="#3a2f22">%s</text>`+"\n", x, sev)
		fmt.Fprintf(&sb, `<text x="%d" y="202" text-anchor="middle" font-family="Courier New, monospace" font-size="12" font-weight="bold" fill="#3a2f22">%d</text>`+"\n", x, n)
		x += 104
	}

	// Fita de papel de teletipo com os ecos mais repetidos.
	sb.WriteString(`<rect x="76" y="228" width="668" height="140" fill="#f2e8cf"/>` + "\n")
	for px := 88; px < 740; px += 18 {
		fmt.Fprintf(&sb, `<circle cx="%d" cy="238" r="3" fill="#cbbd97"/><circle cx="%d" cy="358" r="3" fill="#cbbd97"/>`+"\n", px, px)
	}
	sb.WriteString(`<text x="96" y="258" font-family="Courier New, monospace" font-size="12" letter-spacing="2" fill="#6b5a44">FITA DO TELETIPO — ECOS MAIS OUVIDOS</text>` + "\n")
	max := 1
	for _, g := range rep.Groups {
		if g.Count > max {
			max = g.Count
		}
	}
	y := 284
	for i, g := range rep.Groups {
		if i >= 4 {
			break
		}
		w := g.Count * 210 / max
		sig := g.Signature
		if r := []rune(sig); len(r) > 44 {
			sig = string(r[:44]) + "…"
		}
		fmt.Fprintf(&sb, `<text x="96" y="%d" font-family="Courier New, monospace" font-size="13" fill="#33302a">%d× [%s] %s</text>`+"\n",
			y, g.Count, g.Severity, html.EscapeString(sig))
		fmt.Fprintf(&sb, `<rect x="96" y="%d" width="%d" height="7" fill="%s"/>`+"\n", y+5, w, severityColors[g.Severity])
		y += 24
	}

	// Conectores e cabos pendurados na base do painel.
	for i, cx := range []int{130, 250, 370, 490, 610, 710} {
		color := []string{"#e5484d", "#f76b15", "#ffb224", "#46a758", "#3e9bdc", "#a79b8a"}[i]
		fmt.Fprintf(&sb, `<circle cx="%d" cy="392" r="13" fill="#0e0b08" stroke="#8a6d3b" stroke-width="3"/><circle cx="%d" cy="392" r="4.5" fill="#cbbd97"/>`+"\n", cx, cx)
		fmt.Fprintf(&sb, `<path d="M %d 405 C %d 436, %d 436, %d 408" fill="none" stroke="%s" stroke-width="4" stroke-linecap="round"/>`+"\n",
			cx, cx-6, cx+52, cx+58, color)
	}
	sb.WriteString(`<text x="410" y="452" text-anchor="middle" font-family="Courier New, monospace" font-size="11" fill="#8a7a5f">central local · 127.0.0.1:4130 · nenhum log sai desta máquina</text>` + "\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
