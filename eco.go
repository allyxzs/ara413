// ARA 413 Eco — analisador de logs local.
// Lê arquivos ou uma pasta de logs no próprio disco, mascara números,
// ids e tempos, e agrupa o que se repete por assinatura normalizada.
// Nada sai da máquina: sem rede, sem telemetria, sem executar o log.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const slogan = "O erro que volta, contado pelo eco"

const (
	maxFiles   = 200
	maxLineLen = 8192
	maxFileMB  = 64
)

// Severidades reconhecidas, da mais grave para a mais leve.
var severityOrder = []string{"FATAL", "ERROR", "WARN", "INFO", "DEBUG", "TRACE", "DESCONHECIDO"}

var severityAliases = map[string]string{
	"FATAL": "FATAL", "CRITICAL": "FATAL", "CRIT": "FATAL", "PANIC": "FATAL",
	"ERROR": "ERROR", "ERR": "ERROR", "ERRO": "ERROR",
	"WARN": "WARN", "WARNING": "WARN", "AVISO": "WARN",
	"INFO": "INFO", "INFORMATION": "INFO",
	"DEBUG": "DEBUG", "TRACE": "TRACE",
}

// Group é um conjunto de linhas com a mesma assinatura normalizada.
type Group struct {
	Signature string   `json:"signature"`
	Severity  string   `json:"severity"`
	Count     int      `json:"count"`
	First     string   `json:"first"`
	Last      string   `json:"last"`
	Example   string   `json:"example"` // exemplo já mascarado
	Files     []string `json:"files"`
}

// HourBucket é a contagem de linhas numa hora ("2026-12-14 09" ou "09h").
type HourBucket struct {
	Hour  string `json:"hour"`
	Count int    `json:"count"`
}

// Report é o resultado completo de uma varredura.
type Report struct {
	Source     string         `json:"source"`
	Files      []string       `json:"files"`
	TotalLines int            `json:"total_lines"`
	BlankLines int            `json:"blank_lines"`
	Groups     []Group        `json:"groups"`
	BySeverity map[string]int `json:"by_severity"`
	ByHour     []HourBucket   `json:"by_hour"`
	PeakHour   string         `json:"peak_hour"`
	PeakCount  int            `json:"peak_count"`
	Warnings   []string       `json:"warnings"`
}

var (
	reUUID     = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reEmail    = regexp.MustCompile(`(?i)\b[\w.+-]+@[\w-]+\.[\w.-]+\b`)
	reIPv4     = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	reISOTime  = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2}(?:[.,]\d+)?)?(?:Z|[+-]\d{2}:?\d{2})?\b`)
	reDate     = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b|\b\d{2}/\d{2}/\d{4}\b`)
	reClock    = regexp.MustCompile(`\b\d{2}:\d{2}(?::\d{2}(?:[.,]\d+)?)?\b`)
	reHexPref  = regexp.MustCompile(`(?i)\b0x[0-9a-f]+\b`)
	reHexLong  = regexp.MustCompile(`(?i)\b[0-9a-f]{12,}\b`)
	reIDAssign = regexp.MustCompile(`(?i)\b(id|uuid|token|chave|key|session|sessao|sessão|request|req|trace|span)([=:]\s*)[A-Za-z0-9._-]{4,}`)
	reNumber   = regexp.MustCompile(`\b\d+(?:[.,]\d+)?\b`)
	reSpaces   = regexp.MustCompile(`\s+`)
)

// maskSensitive troca valores que identificam ou variam por marcadores
// estáveis, na ordem do mais específico para o mais genérico.
func maskSensitive(s string) string {
	s = reUUID.ReplaceAllString(s, "<uuid>")
	s = reEmail.ReplaceAllString(s, "<email>")
	s = reISOTime.ReplaceAllString(s, "<tempo>")
	s = reDate.ReplaceAllString(s, "<data>")
	s = reClock.ReplaceAllString(s, "<hora>")
	s = reIPv4.ReplaceAllString(s, "<ip>")
	s = reHexPref.ReplaceAllString(s, "<hex>")
	s = reIDAssign.ReplaceAllString(s, "${1}${2}<id>")
	s = reHexLong.ReplaceAllString(s, "<hex>")
	s = reNumber.ReplaceAllString(s, "<n>")
	return s
}

// normalize devolve a assinatura: mensagem mascarada, minúsculas,
// espaços colapsados e teto de tamanho para não virar um parágrafo.
func normalize(msg string) string {
	s := strings.ToLower(maskSensitive(strings.TrimSpace(msg)))
	s = reSpaces.ReplaceAllString(s, " ")
	s = strings.Trim(s, " \t-–—|:")
	if r := []rune(s); len(r) > 160 {
		s = string(r[:160]) + "…"
	}
	if s == "" {
		s = "(linha vazia após a normalização)"
	}
	return s
}

var (
	// 2026-12-14T09:03:11Z ERROR msg · 2026-12-14 09:03:11 [WARN] msg
	reStamped = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})[T ](\d{2}):(\d{2})(?::(\d{2})(?:[.,]\d+)?)?(?:Z|[+-]\d{2}:?\d{2})?\s+[\[(]?([A-Za-z]+)[\])]?\s*[:|-]?\s*(.*)$`)
	// 09:03:11 WARN msg
	reClocked = regexp.MustCompile(`^(\d{2}):(\d{2})(?::(\d{2}))?\s+[\[(]?([A-Za-z]+)[\])]?\s*[:|-]?\s*(.*)$`)
	// ERROR msg · [error] msg
	reLeveled = regexp.MustCompile(`^[\[(]?([A-Za-z]+)[\])]?\s*[:|-]\s*(.*)$|^[\[(]([A-Za-z]+)[\])]\s+(.*)$`)
)

// parsedLine é uma linha já decomposta.
type parsedLine struct {
	When     string // carimbo legível, "" se a linha não traz um
	Hour     string // balde da hora, "sem hora" se não houver carimbo
	Severity string
	Message  string
}

func severityOf(word string) (string, bool) {
	sev, ok := severityAliases[strings.ToUpper(word)]
	return sev, ok
}

// parseLine reconhece os formatos comuns de log e, no pior caso,
// trata a linha inteira como mensagem sem nível nem carimbo.
func parseLine(line string) parsedLine {
	line = strings.TrimSpace(line)
	if m := reStamped.FindStringSubmatch(line); m != nil {
		if sev, ok := severityOf(m[5]); ok {
			sec := m[4]
			if sec == "" {
				sec = "00"
			}
			return parsedLine{
				When:     fmt.Sprintf("%s %s:%s:%s", m[1], m[2], m[3], sec),
				Hour:     m[1] + " " + m[2],
				Severity: sev, Message: m[6],
			}
		}
		// Carimbo sem nível reconhecido: fica o carimbo, some a palavra.
		sec := m[4]
		if sec == "" {
			sec = "00"
		}
		return parsedLine{
			When:     fmt.Sprintf("%s %s:%s:%s", m[1], m[2], m[3], sec),
			Hour:     m[1] + " " + m[2],
			Severity: "DESCONHECIDO", Message: strings.TrimSpace(m[5] + " " + m[6]),
		}
	}
	if m := reClocked.FindStringSubmatch(line); m != nil {
		if sev, ok := severityOf(m[4]); ok {
			sec := m[3]
			if sec == "" {
				sec = "00"
			}
			return parsedLine{
				When:     fmt.Sprintf("%s:%s:%s", m[1], m[2], sec),
				Hour:     m[1] + "h",
				Severity: sev, Message: m[5],
			}
		}
	}
	if m := reLeveled.FindStringSubmatch(line); m != nil {
		word, msg := m[1], m[2]
		if word == "" {
			word, msg = m[3], m[4]
		}
		if sev, ok := severityOf(word); ok {
			return parsedLine{Hour: "sem hora", Severity: sev, Message: msg}
		}
	}
	// "ERROR alguma coisa" sem separador.
	if fields := strings.Fields(line); len(fields) > 1 {
		if sev, ok := severityOf(fields[0]); ok {
			return parsedLine{Hour: "sem hora", Severity: sev,
				Message: strings.TrimSpace(strings.TrimPrefix(line, fields[0]))}
		}
	}
	return parsedLine{Hour: "sem hora", Severity: "DESCONHECIDO", Message: line}
}

func isLogName(name string) bool {
	lower := strings.ToLower(name)
	for _, ext := range []string{".log", ".txt", ".out", ".err"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return strings.HasSuffix(lower, ".log.1") || lower == "syslog" || lower == "messages"
}

// collectFiles resolve um arquivo ou uma pasta (recursiva) para a lista
// ordenada de arquivos de log a ler. Pastas ocultas e node_modules
// ficam de fora para a varredura não virar uma expedição.
func collectFiles(path string) (files []string, warnings []string, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("não consegui abrir %q: %w", path, err)
	}
	if !info.IsDir() {
		return []string{path}, nil, nil
	}
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			warnings = append(warnings, "pulei "+p+": "+walkErr.Error())
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if p != path && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if isLogName(d.Name()) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, warnings, err
	}
	sort.Strings(files)
	if len(files) > maxFiles {
		warnings = append(warnings, fmt.Sprintf("encontrei %d arquivos de log; li só os primeiros %d (ordem alfabética)", len(files), maxFiles))
		files = files[:maxFiles]
	}
	if len(files) == 0 {
		return nil, warnings, fmt.Errorf("nenhum arquivo .log/.txt/.out/.err encontrado em %q", path)
	}
	return files, warnings, nil
}

// scanPath analisa um arquivo ou pasta de logs e devolve o relatório.
// display é o nome mostrado na interface (para a demo não vazar caminho).
func scanPath(path, display string) (Report, error) {
	files, warnings, err := collectFiles(path)
	if err != nil {
		return Report{}, err
	}
	rep := Report{
		Source: display, BySeverity: map[string]int{},
		Groups: []Group{}, ByHour: []HourBucket{}, Warnings: warnings,
	}
	if rep.Warnings == nil {
		rep.Warnings = []string{}
	}
	type acc struct {
		group   Group
		fileSet map[string]bool
	}
	byKey := map[string]*acc{}
	hours := map[string]int{}

	for _, file := range files {
		base := filepath.Base(file)
		rep.Files = append(rep.Files, base)
		data, err := readLogFile(file)
		if err != nil {
			rep.Warnings = append(rep.Warnings, "pulei "+base+": "+err.Error())
			continue
		}
		if bytes.IndexByte(data, 0) >= 0 {
			rep.Warnings = append(rep.Warnings, "pulei "+base+": parece binário (byte nulo), não é log em texto")
			continue
		}
		scanner := bufio.NewScanner(bytes.NewReader(data))
		scanner.Buffer(make([]byte, 0, 64*1024), maxLineLen)
		for scanner.Scan() {
			raw := scanner.Text()
			if strings.TrimSpace(raw) == "" {
				rep.BlankLines++
				continue
			}
			rep.TotalLines++
			parsed := parseLine(raw)
			rep.BySeverity[parsed.Severity]++
			hours[parsed.Hour]++
			sig := normalize(parsed.Message)
			key := parsed.Severity + "\x00" + sig
			a, ok := byKey[key]
			if !ok {
				a = &acc{fileSet: map[string]bool{}, group: Group{
					Signature: sig, Severity: parsed.Severity,
					First: parsed.When, Last: parsed.When,
					Example: maskSensitive(strings.TrimSpace(raw)),
				}}
				byKey[key] = a
			}
			a.group.Count++
			if parsed.When != "" {
				if a.group.First == "" || parsed.When < a.group.First {
					a.group.First = parsed.When
				}
				if parsed.When > a.group.Last {
					a.group.Last = parsed.When
				}
			}
			a.fileSet[base] = true
		}
		if err := scanner.Err(); err != nil {
			rep.Warnings = append(rep.Warnings, "leitura de "+base+" interrompida: "+err.Error())
		}
	}

	for _, a := range byKey {
		for f := range a.fileSet {
			a.group.Files = append(a.group.Files, f)
		}
		sort.Strings(a.group.Files)
		if a.group.First == "" {
			a.group.First = "sem carimbo"
			a.group.Last = "sem carimbo"
		}
		rep.Groups = append(rep.Groups, a.group)
	}
	sort.Slice(rep.Groups, func(i, j int) bool {
		if rep.Groups[i].Count != rep.Groups[j].Count {
			return rep.Groups[i].Count > rep.Groups[j].Count
		}
		if rep.Groups[i].Severity != rep.Groups[j].Severity {
			return severityRank(rep.Groups[i].Severity) < severityRank(rep.Groups[j].Severity)
		}
		return rep.Groups[i].Signature < rep.Groups[j].Signature
	})
	for h, c := range hours {
		rep.ByHour = append(rep.ByHour, HourBucket{Hour: h, Count: c})
	}
	sort.Slice(rep.ByHour, func(i, j int) bool { return rep.ByHour[i].Hour < rep.ByHour[j].Hour })
	for _, b := range rep.ByHour {
		if b.Hour != "sem hora" && b.Count > rep.PeakCount {
			rep.PeakHour, rep.PeakCount = b.Hour, b.Count
		}
	}
	if rep.PeakHour == "" {
		rep.PeakHour = "sem hora"
	}
	sort.Strings(rep.Files)
	return rep, nil
}

func severityRank(sev string) int {
	for i, s := range severityOrder {
		if s == sev {
			return i
		}
	}
	return len(severityOrder)
}

func readLogFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxFileMB*1024*1024 {
		return nil, fmt.Errorf("arquivo com %d MB passa do teto de %d MB por arquivo", info.Size()/(1024*1024), maxFileMB)
	}
	return os.ReadFile(path)
}
