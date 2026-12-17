# ADR-003: MD5 per a ETags de cache

## Context

El handler de assets estàtics usa `crypto/md5` per generar ETags de validació
de cache del navegador.

## Decisió

Mantenir MD5 únicament per a ETags de cache. No s'usa per a cap finalitat
criptogràfica o de seguretat.

## Conseqüències

**Positives:**
- MD5 és ràpid i suficient per a detecció de canvis en cache
- Ús estàndard (ETags no són mecanisme de seguretat)

**Negatives:**
- MD5 està criptogràficament trencat (podria alarmar auditories automàtiques)

**Mitigació:** Substituïble per SHA-256 truncat si calgués, cost negligible.
