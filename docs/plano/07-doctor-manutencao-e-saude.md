# 07-doctor-manutencao-e-saude

Épico dono: a criar (label `plano`).

## Objetivo e critério de pronto
Checks/fixes do `bd doctor`, duplicates, compact/gc/prune/purge, métricas/telemetria e reparo de epics/moléculas stale. Pronto quando o doctor não tiver falso positivo e a manutenção recuperar espaço sem perder dado.

## Fila (P0/P1)
- (nenhuma P0/P1 exclusiva)

## Backlog (P2/P3)
- bd-mhc [P2] Epic elegível sem provar aceite
- bd-6qb [P2] Falsos duplicados de fórmula
- bd-573 [P2] Templates/hints prescrevem `git pull --rebase`

## Dependências externas e decisões
- Evidência: cmd/bd/doctor/ (+ fix/), cmd/bd/compact*.go, cmd/bd/mol_stale.go, internal/telemetry/, internal/remedy/, docs/cli-reference/ (doctor, duplicates, compact, gc, metrics).

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
