# 04-armazenamento-dolt-schema-e-ciclo-do-servidor

Épico dono: a criar (label `plano`).

## Objetivo e critério de pronto
Camada de storage, embedded x server, ciclo de vida do dolt sql-server e ownership, schema/migrações, backup, remotes/federação e recuperação. Pronto quando um servidor Dolt servir todos os stores com backup provado.

## Fila (P0/P1)
- (nenhuma P0/P1 exclusiva)

## Backlog (P2/P3)
- bd-tjt [P2] `bd init` embedded ~20s
- bd-0w6 [P2] Saturação de leitura no Dolt compartilhado (cross-ref 02)

## Dependências externas e decisões
- Evidência: internal/storage/ (dolt, embeddeddolt, schema, issueops, uow), internal/doltserver/, internal/proxiedopen/, internal/doltremote/, internal/migration/legacysqlite/, docs/architecture/, docs/recovery/.

## Histórico
| data | mudança |
| --- | --- |
| 2026-12-13 | criação a partir do mapa de componentes do repo |
