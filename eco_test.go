package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaskSensitive(t *testing.T) {
	casos := []struct{ in, want string }{
		{"conexão para 10.0.0.5:5432 após 120 ms", "conexão para <ip>:<n> após <n> ms"},
		{"usuário ana@exemplo.com negado", "usuário <email> negado"},
		{"sessão 3f6b2c1e-1234-4abc-9def-0123456789ab caiu", "sessão <uuid> caiu"},
		{"em 2026-12-14T09:03:11Z falhou", "em <tempo> falhou"},
		{"às 09:03:11 falhou", "às <hora> falhou"},
		{"chave a1b2c3d4e5f6a710 vista", "chave <hex> vista"},
		{"ponteiro 0xdeadbeef solto", "ponteiro <hex> solto"},
		{"request=abc123xyz demorou 1,5 s", "request=<id> demorou <n> s"},
		{"pedido 8841 confirmado", "pedido <n> confirmado"},
	}
	for _, c := range casos {
		if got := maskSensitive(c.in); got != c.want {
			t.Errorf("maskSensitive(%q) = %q, queria %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeAgrupaVariacoes(t *testing.T) {
	a := normalize("Conexão recusada para 10.0.0.5:5432 após 120 ms")
	b := normalize("conexão   recusada para 192.168.0.9:9999 após 987 ms")
	if a != b {
		t.Fatalf("assinaturas deveriam coincidir: %q vs %q", a, b)
	}
	if a != "conexão recusada para <ip>:<n> após <n> ms" {
		t.Fatalf("assinatura inesperada: %q", a)
	}
}

func TestParseLineFormatos(t *testing.T) {
	casos := []struct {
		line, sev, hour, when string
	}{
		{"2026-12-14T09:03:11Z ERROR caiu tudo", "ERROR", "2026-12-14 09", "2026-12-14 09:03:11"},
		{"2026-12-14 09:03:11 [WARN] fila lenta", "WARN", "2026-12-14 09", "2026-12-14 09:03:11"},
		{"09:03:11 INFO subiu", "INFO", "09h", "09:03:11"},
		{"[fatal] disco cheio", "FATAL", "sem hora", ""},
		{"ERROR: sem separador bonito", "ERROR", "sem hora", ""},
		{"WARNING certificado vencendo", "WARN", "sem hora", ""},
		{"linha solta qualquer", "DESCONHECIDO", "sem hora", ""},
	}
	for _, c := range casos {
		p := parseLine(c.line)
		if p.Severity != c.sev || p.Hour != c.hour || p.When != c.when {
			t.Errorf("parseLine(%q) = %+v, queria sev=%s hour=%s when=%s", c.line, p, c.sev, c.hour, c.when)
		}
	}
}

func TestDemoValoresAncora(t *testing.T) {
	rep, err := demoReport()
	if err != nil {
		t.Fatal(err)
	}
	if rep.TotalLines != 43 || len(rep.Groups) != 10 {
		t.Fatalf("demo: %d linhas, %d grupos; queria 43 e 10", rep.TotalLines, len(rep.Groups))
	}
	querSev := map[string]int{"ERROR": 18, "WARN": 10, "INFO": 7, "DEBUG": 4, "FATAL": 2, "DESCONHECIDO": 2}
	for sev, n := range querSev {
		if rep.BySeverity[sev] != n {
			t.Errorf("severidade %s = %d, queria %d", sev, rep.BySeverity[sev], n)
		}
	}
	if rep.PeakHour != "2026-12-14 09" || rep.PeakCount != 19 {
		t.Fatalf("pico = %s/%d, queria 2026-12-14 09/19", rep.PeakHour, rep.PeakCount)
	}
	topo := rep.Groups[0]
	if topo.Count != 9 || topo.Severity != "ERROR" ||
		topo.Signature != "conexão recusada para <ip>:<n> após <n> ms (tentativa <n>)" {
		t.Fatalf("grupo do topo inesperado: %+v", topo)
	}
	if topo.First != "2026-12-14 08:14:38" || topo.Last != "2026-12-14 10:32:44" {
		t.Fatalf("primeira/última do topo: %s → %s", topo.First, topo.Last)
	}
	if !strings.Contains(topo.Example, "<ip>") || strings.Contains(topo.Example, "10.0.0") {
		t.Fatalf("exemplo deveria estar mascarado: %q", topo.Example)
	}
	horas := map[string]int{}
	for _, b := range rep.ByHour {
		horas[b.Hour] = b.Count
	}
	for hora, n := range map[string]int{
		"2026-12-14 08": 6, "2026-12-14 09": 19, "2026-12-14 10": 10,
		"2026-12-14 11": 6, "sem hora": 2,
	} {
		if horas[hora] != n {
			t.Errorf("hora %s = %d, queria %d", hora, horas[hora], n)
		}
	}
	if len(rep.Files) != 2 || rep.Files[0] != "app.log" || rep.Files[1] != "worker.log" {
		t.Fatalf("arquivos da demo: %v", rep.Files)
	}
}

func TestScanPastaEArquivo(t *testing.T) {
	dir := t.TempDir()
	conteudo := "2026-12-14T09:00:00Z ERROR falhou 1 vez\n" +
		"2026-12-14T09:05:00Z ERROR falhou 2 vez\n\n" +
		"2026-12-14T10:00:00Z INFO voltou\n"
	if err := os.WriteFile(filepath.Join(dir, "a.log"), []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignora.md"), []byte("ERROR não conta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := scanPath(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.TotalLines != 3 || rep.BlankLines != 1 || len(rep.Groups) != 2 {
		t.Fatalf("scan pasta: %+v", rep)
	}
	if rep.Groups[0].Count != 2 || rep.Groups[0].Signature != "falhou <n> vez" {
		t.Fatalf("grupo repetido: %+v", rep.Groups[0])
	}
	rep, err = scanPath(filepath.Join(dir, "a.log"), "a.log")
	if err != nil || rep.TotalLines != 3 {
		t.Fatalf("scan arquivo: rep=%+v err=%v", rep, err)
	}
	if _, err := scanPath(filepath.Join(dir, "nao-existe"), "x"); err == nil {
		t.Fatal("caminho inexistente deveria dar erro")
	}
	vazia := t.TempDir()
	if _, err := scanPath(vazia, vazia); err == nil {
		t.Fatal("pasta sem logs deveria dar erro")
	}
}

func TestScanBinarioViraAviso(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bin.log"), []byte("ok\x00binario\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bom.log"), []byte("INFO tudo certo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := scanPath(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.TotalLines != 1 || len(rep.Warnings) != 1 || !strings.Contains(rep.Warnings[0], "binário") {
		t.Fatalf("binário deveria virar aviso: %+v", rep)
	}
}

func pedir(t *testing.T, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, url, strings.NewReader(body))
	} else {
		req = httptest.NewRequest(method, url, nil)
	}
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)
	return rec
}

func TestAPI(t *testing.T) {
	if rec := pedir(t, "GET", "/", ""); rec.Code != 200 ||
		!strings.Contains(rec.Body.String(), "ECO · 413") ||
		!strings.Contains(rec.Body.String(), "FITA DO TELETIPO") {
		t.Fatalf("GET / = %d", rec.Code)
	}
	if strings.Contains(indexHTML, "http://") && !strings.Contains(indexHTML, "127.0.0.1") {
		t.Fatal("UI não deveria referenciar recursos externos")
	}
	for _, proibido := range []string{"cdn", "googleapis", "unpkg"} {
		if strings.Contains(strings.ToLower(indexHTML), proibido) {
			t.Fatalf("UI referencia %q: deveria ser offline", proibido)
		}
	}
	rec := pedir(t, "GET", "/api/health", "")
	var health map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &health) != nil ||
		health["bind"] != "127.0.0.1" || health["offline"] != true {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "GET", "/api/demo", "")
	var rep Report
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rep) != nil || rep.TotalLines != 43 {
		t.Fatalf("demo API = %d total=%d", rec.Code, rep.TotalLines)
	}
	if rec := pedir(t, "POST", "/api/scan", `{"path":"examples"}`); rec.Code != 200 {
		t.Fatalf("scan POST = %d %s", rec.Code, rec.Body.String())
	}
	if rec := pedir(t, "GET", "/api/scan?path=examples/app.log", ""); rec.Code != 200 {
		t.Fatalf("scan GET = %d %s", rec.Code, rec.Body.String())
	}
	if rec := pedir(t, "GET", "/api/scan", ""); rec.Code != 400 {
		t.Fatalf("scan sem path = %d, queria 400", rec.Code)
	}
	if rec := pedir(t, "POST", "/api/scan", "{quebrado"); rec.Code != 400 {
		t.Fatalf("scan JSON quebrado = %d, queria 400", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/scan?path=/nao/existe/mesmo", ""); rec.Code != 400 {
		t.Fatalf("scan caminho ruim = %d, queria 400", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/nada", ""); rec.Code != 404 {
		t.Fatalf("rota desconhecida = %d, queria 404", rec.Code)
	}
	if rec := pedir(t, "DELETE", "/api/demo", ""); rec.Code != 405 {
		t.Fatalf("DELETE demo = %d, queria 405", rec.Code)
	}
	if rec := pedir(t, "PUT", "/api/scan", ""); rec.Code != 405 {
		t.Fatalf("PUT scan = %d, queria 405", rec.Code)
	}
	if rec := pedir(t, "POST", "/", ""); rec.Code != 405 {
		t.Fatalf("POST / = %d, queria 405", rec.Code)
	}
}

func TestGraficoByteAByte(t *testing.T) {
	rep, err := demoReport()
	if err != nil {
		t.Fatal(err)
	}
	gerado := generateGrafico(rep)
	if gerado != generateGrafico(rep) {
		t.Fatal("gráfico não é determinístico")
	}
	comitado, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if gerado != string(comitado) {
		t.Fatal("assets/grafico.svg difere do gerado: rode bin/ara413 grafico")
	}
	for _, trecho := range []string{"ECO · 413", "43 linhas · 10 assinaturas", "pico 2026-12-14 09 = 19", "9× [ERROR]"} {
		if !strings.Contains(gerado, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestCLIHelpEDesconhecido(t *testing.T) {
	if code := run([]string{"help"}); code != 0 {
		t.Fatalf("help = %d", code)
	}
	if code := run([]string{"comando-que-nao-existe"}); code != 2 {
		t.Fatalf("desconhecido = %d, queria 2", code)
	}
	if code := run([]string{"scan"}); code != 2 {
		t.Fatalf("scan sem caminho = %d, queria 2", code)
	}
	if code := run([]string{"demo"}); code != 0 {
		t.Fatalf("demo = %d", code)
	}
}
