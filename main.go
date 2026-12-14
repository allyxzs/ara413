// ARA 413 Eco — ponto de entrada da CLI.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func projectRoot() string {
	if r := os.Getenv("ARA413_ROOT"); r != "" {
		return r
	}
	if _, err := os.Stat(filepath.Join("examples", "app.log")); err == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, cand := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(cand, "examples", "app.log")); err == nil {
				return cand
			}
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func resolveUserPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if cwd := os.Getenv("ARA413_CWD"); cwd != "" {
		cand := filepath.Join(cwd, p)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return p
}

func demoReport() (Report, error) {
	return scanPath(filepath.Join(projectRoot(), "examples"), "examples/")
}

func printReport(rep Report) {
	fmt.Printf("ARA 413 Eco — %s\n", slogan)
	fmt.Printf("Fonte: %s · arquivos: %s\n", rep.Source, strings.Join(rep.Files, ", "))
	fmt.Printf("Linhas analisadas: %d (%d em branco) · assinaturas distintas: %d\n",
		rep.TotalLines, rep.BlankLines, len(rep.Groups))

	parts := []string{}
	for _, sev := range severityOrder {
		if n := rep.BySeverity[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", sev, n))
		}
	}
	fmt.Printf("Por severidade: %s\n", strings.Join(parts, " "))

	hourParts := []string{}
	for _, b := range rep.ByHour {
		hourParts = append(hourParts, fmt.Sprintf("%s=%d", b.Hour, b.Count))
	}
	fmt.Printf("Por hora: %s\n", strings.Join(hourParts, " · "))
	fmt.Printf("Pico: %s com %d linhas\n", rep.PeakHour, rep.PeakCount)

	fmt.Println("\n[ecos — o que se repete, do mais ouvido para o menos]")
	for _, g := range rep.Groups {
		fmt.Printf("  %3d× [%s] %s\n", g.Count, g.Severity, g.Signature)
		fmt.Printf("       primeira: %s · última: %s · em %s\n",
			g.First, g.Last, strings.Join(g.Files, ", "))
		fmt.Printf("       exemplo mascarado: %s\n", g.Example)
	}
	for _, w := range rep.Warnings {
		fmt.Printf("\naviso: %s\n", w)
	}
	fmt.Println("\nAnálise 100% local: nenhum log saiu desta máquina e nenhum código foi executado.")
}

func usage() {
	fmt.Println("ARA 413 Eco — " + slogan)
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  bin/ara413 demo              analisa os logs de exemplo embutidos (examples/)")
	fmt.Println("  bin/ara413 scan <caminho>    analisa um arquivo ou pasta de logs do disco")
	fmt.Println("  bin/ara413 serve             sobe a central em http://127.0.0.1:4130")
	fmt.Println("  bin/ara413 grafico [arq]     gera assets/grafico.svg a partir da demo")
	fmt.Println("  bin/ara413 help              mostra esta ajuda")
}

func run(args []string) int {
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		rep, err := demoReport()
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		printReport(rep)
		return 0
	case "scan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo ou a pasta de logs: bin/ara413 scan <caminho>")
			return 2
		}
		path := resolveUserPath(args[1])
		rep, err := scanPath(path, args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		printReport(rep)
		return 0
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		return 0
	case "grafico":
		out := filepath.Join(projectRoot(), "assets", "grafico.svg")
		if len(args) > 1 {
			out = resolveUserPath(args[1])
		}
		rep, err := demoReport()
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		svg := generateGrafico(rep)
		if err := os.WriteFile(out, []byte(svg), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		fmt.Printf("gráfico gerado: %s (%d bytes)\n", out, len(svg))
		return 0
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "erro: comando desconhecido %q\n\n", cmd)
		usage()
		return 2
	}
}

func main() { os.Exit(run(os.Args[1:])) }
