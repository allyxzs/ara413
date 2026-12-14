![ARA 413 Eco em ação: painel de baquelite com luzes piloto e fita de teletipo](assets/demo.gif)

# ARA 413 Eco

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 413 Eco" width="150">
</p>

## O erro que volta, contado pelo eco

O **ARA 413 Eco** é um analisador de logs **100% local**: ele lê arquivos
ou uma pasta de logs no seu próprio disco, mascara o que varia de linha
para linha (números, IPs, e-mails, UUIDs, chaves, tempos) e agrupa o
que se repete por **assinatura normalizada**. Em vez de rolar dez mil
linhas iguais, você vê o eco: *este erro voltou 9 vezes, entre 08:14 e
10:32, com pico às 09h*.

A interface é uma **central telefônica antiga**: painel escuro de
baquelite com parafusos e placa de latão, **luzes piloto que acendem e
piscam por severidade** (vermelho e laranja piscam, âmbar respira),
conectores com cabos desenhados em SVG, etiquetas datilografadas e os
ecos impressos numa **fita de papel de teletipo** perfurada. Nada de
cabeçalho genérico com cartões: é um objeto só, e ele trabalha.

![Print da central do Eco com os valores da demo](assets/print.png)

## O que ele faz

- **Lê do disco**: um arquivo ou uma pasta (recursiva) de logs
  `.log`, `.txt`, `.out`, `.err` — pastas ocultas e `node_modules`
  ficam de fora, com teto de 200 arquivos e 64 MB por arquivo.
- **Reconhece formatos comuns**: `2026-12-14T09:03:11Z ERROR ...`,
  `2026-12-14 09:03:11 [WARN] ...`, `09:03:11 INFO ...`,
  `[fatal] ...`, `ERROR: ...` e linhas soltas sem carimbo nem nível.
- **Mascara antes de agrupar**: números viram `<n>`, IPs `<ip>`,
  e-mails `<email>`, UUIDs `<uuid>`, hexadecimais longos e `0x...`
  viram `<hex>`, `request=...`/`token=...` viram `<id>`, tempos e
  datas viram `<tempo>`/`<data>`/`<hora>`. Assim, `conexão recusada
  para 10.0.0.5:5432 após 120 ms` e a mesma linha com outro IP, outra
  porta e outro tempo caem na **mesma assinatura**.
- **Conta o eco**: recorrência de cada assinatura, totais por
  severidade (FATAL, ERROR, WARN, INFO, DEBUG, TRACE, DESCONHECIDO),
  linhas por hora e o **pico**, primeira e última ocorrência, arquivos
  onde apareceu e um **exemplo já mascarado** de cada grupo.
- **Avisa em vez de quebrar**: arquivo binário, grande demais ou
  ilegível vira aviso no relatório; o resto da varredura continua.

## Valores-âncora da demo

O exemplo embutido em `examples/` (`app.log` + `worker.log`) é
determinístico. Rodando `bin/ara413 demo`, o resultado é sempre este:

| Medida | Valor |
| --- | --- |
| Linhas analisadas | **43** |
| Assinaturas distintas | **10** |
| Por severidade | FATAL=2 · ERROR=18 · WARN=10 · INFO=7 · DEBUG=4 · DESCONHECIDO=2 |
| Por hora | 08h=6 · **09h=19** · 10h=10 · 11h=6 · sem hora=2 |
| Pico | **2026-12-14 09, com 19 linhas** |
| Eco mais ouvido | **9×** `[ERROR] conexão recusada para <ip>:<n> após <n> ms (tentativa <n>)` |
| Primeira → última desse eco | 2026-12-14 08:14:38 → 2026-12-14 10:32:44 |
| Segundo eco | **7×** `[WARN] fila de e-mails lenta: <n> itens aguardando há <n> s` |

![Gráfico do Eco: painel de baquelite gerado pelo próprio código](assets/grafico.svg)

O gráfico acima (`assets/grafico.svg`) é gerado pelo código a partir da
demo e conferido **byte a byte** nos testes e no CI.

## Como rodar

Requer apenas **Go 1.22+** — só biblioteca padrão, zero dependências.

```sh
# a demo embutida, direto no terminal
bin/ara413 demo

# os seus logs: um arquivo ou uma pasta
bin/ara413 scan /var/log/meu-app
bin/ara413 scan ~/projeto/app.log

# a central telefônica no navegador (somente esta máquina)
bin/ara413 serve
# abra http://127.0.0.1:4130

# regenerar o gráfico a partir da demo
bin/ara413 grafico

# testes
go test ./...
# ou: make test · make demo · make serve · make grafico
```

Na central, digite o caminho do arquivo ou da pasta e aperte
**“Ligar a linha”**; as luzes piloto acendem conforme as severidades
encontradas e a fita do teletipo imprime os ecos, do mais ouvido para
o menos, com o movimento hora a hora embaixo.

## API JSON

| Rota | Método | O que devolve |
| --- | --- | --- |
| `/` | GET | a central (HTML offline, fontes do sistema, sem CDN) |
| `/api/health` | GET | `{"status":"ok","app":"ARA 413 Eco","port":4130,"bind":"127.0.0.1","offline":true,...}` |
| `/api/demo` | GET | relatório completo da demo embutida |
| `/api/scan?path=<caminho>` | GET | relatório do arquivo ou pasta indicado |
| `/api/scan` com `{"path":"<caminho>"}` | POST | idem, com o caminho no corpo |

Códigos: `200` sucesso · `400` caminho ausente, inválido ou JSON
quebrado · `404` rota desconhecida · `405` método não permitido
(com cabeçalho `Allow`).

## Privacidade

- **Nada sai da máquina.** O Eco não faz nenhuma requisição de rede,
  não tem telemetria, não carrega fontes nem scripts externos.
- O servidor escuta **somente em `127.0.0.1:4130`** — não é acessível
  de outros aparelhos da rede.
- Ele **lê** os logs que você indicar e nunca executa código contido
  neles. Os exemplos exibidos já vão mascarados (IP, e-mail, UUID,
  chave e números trocados por marcadores).
- Sem contas, sem nuvem, sem chave de API: é uma ferramenta de bancada
  para a sua máquina, na família ARA 4xx de ferramentas locais e
  privadas.

## Limitações honestas

- A normalização é heurística: mensagens que diferem em palavras (não
  só em números/ids) viram assinaturas diferentes, e stack traces de
  várias linhas são tratadas linha a linha, não como um bloco só.
- Só texto: arquivos comprimidos (`.gz`) e binários não são lidos —
  binário vira aviso. Tetos de 200 arquivos, 64 MB por arquivo e
  linhas de até 8 KB protegem a varredura de virar uma expedição.
- Horas sem data (`09:03:11`) agrupam por `09h`; linhas sem carimbo
  caem em “sem hora” e não disputam o pico.
- O mascaramento cobre os padrões comuns (IP, e-mail, UUID, hex,
  `id=`/`token=` etc.), mas não é uma garantia de anonimização para
  publicar logs: confira antes de compartilhar qualquer trecho.

## Estrutura

```text
ara413/
├── bin/ara413              lançador (compila e roda do código-fonte)
├── eco.go                  núcleo: parse, mascaramento, assinaturas, scan
├── main.go                 CLI demo/scan/serve/grafico/help
├── server.go               API JSON em 127.0.0.1:4130
├── ui.go                   a central de baquelite (HTML/CSS/JS offline)
├── grafico.go              gera assets/grafico.svg (determinístico)
├── eco_test.go             testes do núcleo, da API e do gráfico
├── examples/               app.log + worker.log (demo determinística)
├── assets/                 logo.svg · demo.gif · print.png · grafico.svg
├── tools/make_gifs.py      gera demo.gif/print.png (820×460, PIL)
├── Makefile                test · demo · grafico · serve
└── .github/workflows/ci.yml
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
