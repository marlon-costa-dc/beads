# 02-modelo-de-issues-e-grafo

Épico dono: a criar (label `plano`).

## Objetivo e critério de pronto
Modelo da issue (hash ID, status, labels, comentários, metadata), dependências e prontidão ready/blocked, claim/lease/heartbeat, histórico/eventos e papéis issueops/workapi. Pronto quando ready e dependency tree concordarem e o claim for justo sob latência.

## Fila (P0/P1)
- bd-khz [P0] Ready x dep tree divergem

## Backlog (P2/P3)
- bd-wvf [P2] `update --expected-version`
- bd-7qf [P2] `update --parent` lento
- bd-0w6 [P2] Janela de claim x latência de lookup

## Dependências externas e decisões
- Evidência: internal/storage/domain/, internal/storage/issueops/ (ready_work.go, blocked.go, claim.go, dependencies.go, journal.go), internal/workapi/, internal/storage/blocked_recomputer.go, docs/core-concepts/.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
