# ADR-001: Un backend Go, múltiples clients

## Context

Gregal ha de donar servei a diversos clients (TUI, web, desktop Electron,
Android, Chrome, Telegram) amb la mateixa lògica d'agent, eines i permisos.

## Decisió

Un únic backend Go exposa una API HTTP (`docs/api-contract.md`) que tots els
clients comparteixen. El TUI usa les mateixes peces internament via paquets Go.

## Conseqüències

**Positives:**
- Una sola implementació de la lògica d'agent i eines
- Contracte API únic i versionat (`APIProtocol = "gregal.v1"`)

**Negatives:**
- El backend concentra molta responsabilitat
- Canvis a l'API afecten tots els clients
