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
| Esborrar fora del projecte o tot el projecte (`rm -rf .`, `*`), `git push`, instal·lacions globals o al sistema, baixades, serveis del sistema, obrir un PR | Pregunta, també en autònom (portes dures) |
| `git reset --hard`, aturar processos i la resta del que en Actua pregunta | Pregunta en Actua; en autònom passa |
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

Les portes dures de l'autònom són `agent.Policy.hardGate` (Codi) i
`windRisky` (vents en «treballa sol»), totes dues sobre `tools.Risky`. Una
regla `allow` explícita de `permissions.rules` pot pre-autoritzar una ordre de
risc concreta (per exemple un `git push` o un `gh release upload`), però els
secrets, esborrar el projecte sencer i les denegacions dures continuen
bloquejats. Les colles no poden preguntar: una porta dura hi queda sense fer i
el model ho sap.

Amb `-v` totes dues escriuen la taula sencera (cas → passa / pregunta /
denega, amb el motiu). Un cas nou és una fila més a la taula del test.
