# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 413 Eco: analisador de logs 100% local em Go
  (só biblioteca padrão), porta 4130 apenas em `127.0.0.1`.
- Agrupamento por assinatura normalizada, com números, IPs, e-mails,
  UUIDs, chaves hexadecimais e tempos mascarados.
- Recorrência, severidades, picos por hora, primeira/última ocorrência
  e exemplo mascarado de cada eco.
- CLI `demo` / `scan <caminho>` / `serve` / `grafico` / `help` e API
  JSON (`/api/health`, `/api/demo`, `/api/scan`) com 200/400/404/405.
- Interface de central telefônica antiga: painel de baquelite, luzes
  piloto que piscam por severidade, cabos em SVG, etiquetas
  datilografadas e fita de papel de teletipo. Offline, sem CDN.
- Exemplo determinístico em `examples/` (43 linhas, 10 assinaturas),
  gráfico SVG gerado pelo código e conferido byte a byte nos testes.
