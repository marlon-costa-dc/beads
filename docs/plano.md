# bd: plano único do beads

> Índice do plano único do Beads (`~/beads`, rig bd, lane dc-use). Fila e backlog vivem nos componentes; cada item cita sua bead dona. Rodada de coordenação: `bd-f7i`. Precedente: `~/gc/docs/plano.md` e `~/gascity-wip-gct-zlo0q/docs/plano.md`.
> Premissa (2026-12-13): cada repo da frota tem seu plano único no próprio tracker; este é o do Beads.

## Decisões vigentes do operador
- 2026-12-13: rodadas correlacionadas ao gc: gct (`~/gascity`), bd (`~/beads`), gcp (`~/gascity-packs`), uma por repo.
- 2026-12-13: comunicação com outras sessões por `gc mail human`.
- 2026-12-13: Notion, Google Drive, Jira e Gmail indisponíveis nesta rodada; revisitar depois.
- Aceite: protocolo FLEXT SOP done (`~/flext/docs/standards/engineering-sop.md`); nunca presumir que erro/warning se resolve sozinho.

## Regra de prioridade e tipo (das beads)
- P0 bloqueia o marco crítico atual; P1 fila do plano; P2 dependência externa ou decisão pendente; P3 backlog.
- `bug` = bugfix; label `hotfix` = correção emergencial na tip; `feature` = funcionalidade nova; `task` = etapa.
- Um épico por arquivo de plano (label `plano`); filha com ponto fica sob o pai; tipos nativos preservados.

## Componentes
| arquivo | escopo |
| --- | --- |
| 01-cli-e-comandos.md | árvore cobra do bd, saída texto/--json, variantes proxied-server, exit codes, setup de agentes |
| 02-modelo-de-issues-e-grafo.md | modelo da issue, dependências, ready/blocked, claim/lease, histórico e issueops |
| 03-workflows-formulas-molecules-e-gates.md | fórmulas, cook, mol pour/wisp, stepper, gates e wisps |
| 04-armazenamento-dolt-schema-e-ciclo-do-servidor.md | storage, embedded x server, ciclo do dolt sql-server, schema/migrações, backup, remotes |
| 05-api-http-serve-e-bdp.md | bd serve, auth, OpenAPI/cliente gerado, backend http e protocolo BDP |
| 06-integracoes-distribuicao-e-mcp.md | trackers externos (GitHub, GitLab, Jira, Linear, ADO, Notion), MCP, plugin Claude, npm/winget |
| 07-doctor-manutencao-e-saude.md | bd doctor, duplicates, compact/gc/prune, telemetria e reparos de epics/moléculas |
| 08-build-testes-ci-e-governanca-de-fork.md | gates Bazel/Make, workflows CI, release e lanes do fork, docs Mintlify+engdocs |

## Dependências externas
- Notion, GDrive, Jira, Gmail: indisponíveis nesta rodada.
- Mapa bead bd-id -> id do dono: aguardando retorno dos donos por mail.

## Histórico
| data | revisão | mudança |
| --- | --- | --- |
| 2026-12-13 | 1 | criação: premissa, decisões, regra de prioridade e 8 componentes mapeados do repo |
