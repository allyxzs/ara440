# ARA 440 · Lupa

![Demonstração do ARA 440 Lupa](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 440 Lupa" width="140">
</p>

## Nenhuma pista escapa da lupa

O **Lupa** é um buscador **semântico local de código**, escrito em Go usando
somente a biblioteca padrão. Você pergunta em português — *"autenticação de
usuário"*, *"cobrança"*, *"cache e expiração"* — e ele devolve os arquivos do
projeto ranqueados por relevância, com o trecho mais revelador de cada um e os
termos relacionados que apareceram junto das pistas.

Por baixo da mesa de detetive há um **índice invertido** clássico (termo →
arquivos que o contêm), ranking **TF-IDF** com bônus para quem *define* o
termo, quebra de identificadores (`cobrarCartao` vira `cobrar` + `cartao`),
remoção de acentos e uma tabela curada de **sinônimos de domínio pt-BR ↔
código** — é ela que faz "cobrança" encontrar `cobrarCartao` e "banco"
encontrar `consulta SQL`. Os **termos relacionados** vêm da coocorrência nos
mesmos arquivos da consulta.

Faz parte da família **ARA 4xx** — ferramentas de desenvolvimento locais e
privadas, especialistas que rodam na sua máquina sem mandar código para a
nuvem.

![Mesa de detetive do Lupa com os resultados da demo](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## A interface: uma mesa de detetive

A página local não é um painel genérico: é a **mesa do detetive**. Sobre o
tampo de madeira escura, a **folha do dossiê** em papel envelhecido — levemente
torta, com margem vermelha, pauta, clipe de papel e anel de xícara de café —
traz o termo investigado sob uma **lupa** de latão, o formulário datilografado
com linhas pontilhadas e cada resultado como uma **ficha de índice**
alfinetada, alternando a inclinação, com relevância, linha e trecho em fonte
de máquina de escrever. Ao lado, o **quadro de cortiça** guarda as pistas
(termos relacionados) em bilhetes alfinetados ligados por **barbante
vermelho** — clicar numa pista segue aquela pista — e o inventário do índice.
No canto da folha, o **carimbo `CASO Nº 440`** em vermelho, rotacionado.
Tipografia serifada de documento com mono de máquina de escrever, só pilhas
do sistema: nenhum CDN, fonte ou imagem externa.

## Privacidade, sem letra miúda

- **Sem rede.** O programa não faz nenhuma requisição externa: não há modelo
  de embeddings remoto, telemetria nem verificação de atualização. O índice
  vive só na memória do processo.
- **Nunca executa o código analisado.** Ele apenas lê arquivos de texto.
- **Servidor só local.** A interface web escuta exclusivamente em
  `127.0.0.1:4400` — não é acessível de outras máquinas da rede.
- **Sem dependências próprias.** O `go.mod` não declara nenhum módulo
  externo; só a biblioteca padrão do Go.

## Como rodar

Pré-requisito: Go 1.22 ou mais novo no `PATH`.

```sh
bin/ara440 demo                       # investiga o exemplo embutido (examples/loja)
bin/ara440 scan <pasta>               # indexa a pasta e lista os termos mais frequentes
bin/ara440 scan <pasta> cobrança      # indexa e ranqueia os arquivos para a consulta
bin/ara440 serve                      # mesa de detetive em http://127.0.0.1:4400
bin/ara440 grafico                    # regenera assets/grafico.svg a partir da demo
bin/ara440 help                       # ajuda
```

Ou pelos atalhos do `Makefile`: `make test`, `make demo`, `make grafico`,
`make serve`.

## O exemplo embutido e os valores-âncora

`examples/loja/` é uma lojinha fictícia em 8 arquivos Go (autenticação,
sessão, pagamento, pedidos, cache, banco, notificação e relatório). A demo
roda três investigações fixas sobre ela, sempre com o mesmo resultado:

- índice: **8 arquivos · 129 termos únicos · 150 postagens · 418 ocorrências**
- `autenticação de usuário` → **autenticacao.go (25.678)**, sessao.go (9.726),
  notificacao.go (2.093); termo relacionado mais forte: `emitir` (2 arquivos)
- `cobrança` → **pagamento.go (18.182)**, pedidos.go (0.724) — a consulta nem
  aparece como identificador; quem encontra é a expansão por sinônimos
  (`cartao, cobrar, fatura, pagamento`)
- `cache e expiração` → **cache.go (17.854)**, sessao.go (5.433)

Esses números são travados nos testes (`lupa_test.go`) e o
`assets/grafico.svg` é gerado pelo próprio código e conferido **byte a byte**
nos testes e no CI. O `demo.gif`/`print.png` (820×460) são desenhados com
Pillow por `tools/make_gifs.py` a partir da saída real da demo.

## Como a relevância é calculada

Para cada termo casado num arquivo:

```
pontos = peso × idf × (1 + ln(tf))        [× 1,5 se o termo aparece numa
                                            linha de definição ou no nome
                                            do arquivo]
idf    = ln(1 + nº de arquivos / nº de arquivos com o termo)
peso   = 1 para termos da consulta · 0,45 para sinônimos expandidos
```

Antes de indexar, cada identificador é quebrado em palavras
(`AutenticarUsuario` → `autenticar`, `usuario`; `HTTPServer` → `http`,
`server`), acentos são removidos, palavras de ligação e palavras-chave
ubíquas (`func`, `return`, `de`, `the`…) ficam de fora e a linha `package …`
é ignorada. A expansão por sinônimos cobre vocabulário comum de domínio
(autenticação/login/token, cobrança/pagamento/cartão, banco/SQL/consulta,
cache/memória/expirar, e-mail/notificação, relatório/vendas, entre outros —
a tabela completa está em `index.go`).

São indexados arquivos de texto de código e documentação (`.go`, `.py`,
`.js`, `.ts`, `.rs`, `.java`, `.md`, `.json`, `.sql` e afins, até 512 KB
cada), descendo recursivamente e pulando `.git`, `node_modules`, `vendor`,
`dist`, `build`, `target`, pastas ocultas e `assets`.

## API JSON local

Com `bin/ara440 serve` no ar (tudo em `127.0.0.1:4400`):

| Rota | O que devolve |
|---|---|
| `GET /` | a mesa de detetive (HTML) |
| `GET /api/demo` | estatísticas do exemplo + as três investigações da demo |
| `GET /api/search?q=cobrança` | ranking para a consulta (`&dir=<pasta>` e `&limit=1..100` opcionais) |
| `GET /api/stats` | estatísticas do índice + termos mais frequentes (`&dir=` opcional) |
| `GET /api/related?term=autenticação` | termos relacionados e arquivos do termo |

Erros são JSON (`{"erro": "…"}`) com status honesto: **400** para consulta
ausente/sem termo buscável, `limit` inválido ou pasta inexistente; **404**
para rota desconhecida; **405** para método diferente de GET.

## Limitações honestas

- **Não é um modelo de linguagem nem embeddings.** A parte "semântica" é uma
  tabela curada de sinônimos pt-BR ↔ código mais TF-IDF: ela entende
  "cobrança → cobrarCartao", mas não entende paráfrases livres nem sinônimos
  fora da tabela.
- **Sem stemming.** `pedido` e `pedidos`, `expirar` e `expiração` são termos
  distintos, salvo quando a tabela de sinônimos os liga.
- **O índice é reconstruído a cada busca** (CLI e API) e vive só em memória:
  simples e privado, mas projetos gigantes pagam o custo de reler os arquivos
  a cada consulta. Arquivos acima de 512 KB e extensões fora da lista de
  texto ficam de fora.
- **Scores são relativos** ao projeto e à consulta: 25.678 num projeto não é
  comparável a 25.678 em outro.
- **Termos relacionados são coocorrência pura** nos mesmos arquivos — pista,
  não prova: termos frequentes do projeto podem aparecer mesmo sem relação
  causal com a consulta.
- O trecho exibido é a **melhor linha isolada** do arquivo, sem contexto ao
  redor.

## Estrutura

```
bin/ara440            lançador (compila e roda a partir do fonte local)
index.go              índice invertido, tokenização, sinônimos, TF-IDF, relacionados
main.go               CLI demo/scan/serve/grafico/help
server.go             API JSON + servidor só em 127.0.0.1:4400
ui.go                 a mesa de detetive (HTML/CSS/JS embutidos, sem CDN)
grafico.go            gera assets/grafico.svg a partir da demo
lupa_test.go          testes (âncoras, ranking, API 200/400/404/405, gráfico byte a byte)
examples/loja/        projeto de exemplo determinístico (8 arquivos)
assets/               logo.svg, demo.gif, print.png, grafico.svg
tools/make_gifs.py    gera demo.gif/print.png (820×460) da saída real, via Pillow
```

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
