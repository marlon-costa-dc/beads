# 05-api-http-serve-e-bdp

Épico dono: a criar (label `plano`).

## Objetivo e critério de pronto
Superfície HTTP de `bd serve` (rotas, auth, OpenAPI/spec, cliente gerado), cliente HTTP, backend `http` e protocolo BDP. Pronto quando a API for projeção fiel do modelo e o cliente gerado acompanhar o spec.

## Fila (P0/P1)
- (nenhuma exclusiva)

## Backlog (P2/P3)
- (bd-wvf [P2] cita teste de rota proxied; principal em 02)

## Dependências externas e decisões
- Evidência: internal/httpapi/ (routes.go, handlers.go, spec/, apigen/), internal/httpclient/, backend/http/, cmd/bd/protocol/, third_party/bdp/, engdocs/design/ (bd-serve-v0.md, bdp.md), engdocs/SERVE_RUNBOOK.md.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
