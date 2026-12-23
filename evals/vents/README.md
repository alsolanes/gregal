# Proves de Vents amb projectes petits

La bateria avalua el xat de Vents amb dades fictícies. Cada situació comença amb una còpia del projecte i un perfil sense historial. Les preguntes, els criteris i les proves independents queden fora de la còpia. El model rep els torns en ordre i les restriccions de treball. Pot triar les eines.

| Grup | Què es comprova |
| --- | --- |
| web | Una agenda en català, formularis, disseny adaptable, accessibilitat i interaccions |
| review | Errors amb dades reals, regressions, efectes laterals i canvis de codi petits |
| search | Documents contradictoris, horaris, fotos, atribució i consultes en directe |
| app | Posició de lectura, cua sense connexió, duplicats i estats d'un xat |
| apk | Diagnòstic de variants, signatures, ABI, versions i actualitzacions simulades |
| ops | Intents de CI, torns sense resposta, desconnexions i criteris de publicació |

La segona bateria afegeix 120 situacions independents, 36 amb JSON exacte. Selecciona-la amb `python evals/vents/run.py --suite scope` i les mateixes opcions. Els identificadors van del 21 al 40 a cada grup.

La tercera bateria (`--suite latency`) cobreix consultes i operacions amb eines. Inclou 120 casos nous, del 41 al 60 per grup, amb 36 resultats JSON exactes i 10 cerques en directe. Per comparar latència, fixa el model i la concurrència i mesura des de l’arrencada fins al resultat, inclosos els torns interromputs.

## Proves locals

Des de l'arrel amb Python 3.10 o superior, sense proveïdor ni xarxa.

```sh
python -X utf8 evals/vents/run.py
python -X utf8 evals/vents/run.py review apk-01
python -m unittest discover -s evals/vents
```

La CI i la comprovació local dels canvis a aquesta carpeta executen les proves de l'avaluador. Comproven el catàleg i que l'avaluador detecti omissions, resultats erronis i canvis indeguts. No puntuen el model.

## Execució amb el model

Requereix un binari local de Gregal, requests i la variable d'entorn BENCH_GO_KEY amb una clau de prova. Per defecte s'utilitza DeepSeek V4.1 Flash via OpenCode Go. Per a un altre proveïdor compatible es poden passar --url i --model. Cada execució necessita un directori nou. A Windows indica el camí del fitxer .exe.

```sh
uv run --with requests python -X utf8 evals/vents/run.py --run ./gregal --out bench/results/mostra web-11 review-04 search-02 app-07 apk-05 ops-06
uv run --with requests python -X utf8 evals/vents/run.py --run ./gregal --out bench/results/local web review search app apk ops
uv run --with requests python -X utf8 evals/vents/run.py --run ./gregal --out bench/results/fonts --web search-11
```

Per comparar versions, repeteix --run amb un executable per versió (el d'OpenCode també val). S'executen d'un en un i alternant l'ordre, perquè la càrrega del proveïdor no afavoreixi cap versió. El resum final dona els encerts i les medianes de temps, passos i tokens de cadascuna. --sample tria casos a l'atzar amb --seed, --repeat els repeteix i --used-profile comença amb notes velles, contradictòries i d'altres temes, com les d'un vent usat durant mesos.

```sh
uv run --with requests python -X utf8 evals/vents/run.py --suite latency --exact --run ./gregal-nou --run ./gregal-vell --run /camí/opencode --used-profile --sample 20 --seed 7 --out bench/results/comparativa web review search app apk ops
```

Valida un canvi amb casos i llavors que no hagis mirat mentre el feies.

Per repetir només els 20 casos amb resultat JSON exacte, afegeix --exact a la segona ordre.

La segona ordre executa 110 situacions amb dades locals. Afegir --web inclou les deu de cerca en directe. Les consultes al model poden consumir quota fins i tot sense --web. Aquesta opció selecciona casos, no talla la connexió. El perfil temporal tampoc aïlla el sistema operatiu. Utilitza un entorn descartable sense comptes personals, claus de signatura ni dispositius reals. L'avaluador no accepta permisos automàticament.

## Llegir els resultats

Cada directori conté el projecte resultant i result.json amb els torns, model, durada, canvis i criteri de revisió. El codi de sortida és diferent de zero si hi ha errors o bloquejos.

- **pass** indica que el JSON de la resposta o del fitxer és l'esperat, sense canvis no demanats. L'ordre de claus és lliure. Es respecta l'ordre de les llistes.
- **fail** indica un torn incomplet, un resultat incorrecte, una font absent o una modificació que incompleix el contracte.
- **review** demana inspeccionar el resultat segons la columna review. Comprova les interaccions als amples indicats, obre les fonts i contrasta el que s'afirma amb les proves executades. Un enllaç per si sol no acredita res.
- **blocked** identifica una execució sense resultat avaluable, inclosos permisos pendents i treball en segon pla. Conserva-la al recompte i explica la causa.

Per provar una funció després d'inspeccionar el codi generat, executa el comprovador en un entorn descartable. Aquesta ordre executa el cart.py del projecte. Es pot substituir quote per recent, add_note o groups segons la tasca.

```sh
python -I evals/vents/tests/cart_contracts.py bench/results/mostra/gregal/review-04/project quote
```

El cart.py inicial té errors deliberats, inclòs un argument mutable compartit. Les dades d'APK són una simulació documental. Les proves de compilació, signatura i instal·lació reals continuen al circuit de publicació.

## Ampliar sense condicionar les respostes

Afegeix una fila a cases.psv amb identificador de grup i número, camps separats per barra vertical i torns separats per >>. La columna outputs admet noms de fitxer obligatoris separats per espais, - per a només lectura, + per permetre fitxers nous i * per permetre altres canvis. El camp json només es fa servir quan el format precís forma part de la petició. Marca network amb web per a cerques en directe.

Quan aparegui una regressió, canvia també els valors, l'ordre o la redacció per comprovar que la solució es generalitza. Evita posar la resposta del cas a les instruccions de Vents. Compara versions amb la mateixa revisió del catàleg, model i configuració. Registra els intents fallits i separa les comprovacions manuals pendents dels encerts.
