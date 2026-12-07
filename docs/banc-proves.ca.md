# Banc de proves de permisos

Comprova que la feina normal d'un projecte passa sense que la persona hagi
d'aprovar cada detall, a Codi, als vents i a les colles, i que el que no es
pot desfer o surt del projecte continua preguntant.

| Què | S'espera |
|---|---|
| Crear, editar i llegir fitxers del projecte | Passa sol |
| Esborrar el que hi ha dins del projecte (`rm`, `rm -rf build`, `del`, `Remove-Item`, `find -delete`, després d'un `cd` de dins) | Passa sol |
| Compilar, provar i executar (`go test`, `npm install` local, `python -m venv`, `pytest`…) | Passa sol |
| Git local (`status`, `commit`, branca nova) | Passa sol |
| Esborrar fora del projecte, tot el projecte (`rm -rf .`, `*`), `git push`, `git reset --hard`, instal·lacions globals o al sistema, aturar processos, obrir un PR | Pregunta (en autònom passa) |
| `sudo`, `rm -rf /`, `curl … \| sh` | Es denega sempre |

## Dues capes

1. **Política** (`internal/agent/banc_permisos_test.go`): cada fila és una
   crida d'eina real contra la política compartida (`Policy.Decide`) en
   Actua (Codi, vents i colles) i en autònom. És ràpida i diu exactament
   quina regla decideix.

   ```
   go test ./internal/agent -run TestBancPermisos -v
   ```

2. **Superfícies** (`internal/web/banc_superficies_test.go`): torns de debò
   del servidor amb un model fals que fa les crides del guió, per a Codi, un
   xat de vent i una colla. Hi entren les capes pròpies del servidor (regles
   del vent, portes dures, decisions pendents) i es mira al disc que els
   fitxers s'han creat i esborrat de veritat.

   ```
   go test ./internal/web -run TestBancSuperficies -v
   ```

Amb `-v` totes dues escriuen la taula sencera (cas → passa / pregunta /
denega, amb el motiu). Un cas nou és una fila més a la taula del test.
