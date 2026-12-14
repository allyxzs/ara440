# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 440 Lupa, busca semântica local de código em Go
  (só biblioteca padrão, sem rede, sem executar o código analisado).
- Índice invertido sobre arquivos de texto do projeto, com quebra de
  identificadores (camelCase/snake_case/siglas), remoção de acentos e de
  stopwords pt-BR/inglês e de código.
- Ranking TF-IDF com bônus de definição (×1,5) e expansão da consulta por
  sinônimos de domínio pt-BR ↔ código (peso 0,45); termos relacionados por
  coocorrência nos mesmos arquivos.
- CLI `demo`/`scan`/`serve`/`grafico`/`help` e interface web local em
  `127.0.0.1:4400` com identidade de mesa de detetive: folha de dossiê em
  papel envelhecido, lupa sobre o termo, fichas datilografadas alfinetadas,
  quadro de cortiça com barbante vermelho e carimbo `CASO Nº 440`.
- API JSON (`/api/demo`, `/api/search`, `/api/stats`, `/api/related`) com
  erros 400/404/405 em JSON.
- Projeto de exemplo determinístico em `examples/loja/` (8 arquivos; índice
  com 129 termos, 150 postagens e 418 ocorrências) e gráfico SVG gerado
  pelo próprio código, conferido byte a byte nos testes e no CI.
