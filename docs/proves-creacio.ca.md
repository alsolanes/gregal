# Gregal 2.0.23 · Proves de creació i models locals

Proves locals del 12 de desembre de 2026. Windows x64, OpenCode 2.2.7 i Gregal amb perfils temporals. Les proves de DeepSeek fan servir el model `deepseek-v4.1-flash` d’OpenCode Go. Les proves de Qwen utilitzen `halogen-qwen4-35b-a3b` a Halogen 0.22.4 amb Flux actiu. Els temps inclouen l’arrencada de cada procés i el torn fins a la resposta. Les comprovacions independents s’executen després.

## Resultats de les tasques

| Entorn | Factures, 8 formats addicionals | Web, filtres i amplada mòbil |
| --- | ---: | ---: |
| OpenCode · DeepSeek | 27,95 s | 40,55 s |
| Gregal Codi · DeepSeek | 33,39 s | 65,75 s |
| Gregal Vents · DeepSeek | 45,56 s | 65,98 s |
| Gregal Codi · Qwen local | 35,03 s | 76,94 s |
| Gregal Vents · Qwen local | 47,50 s | 103,22 s |

Una execució per cel·la, amb canvis de codi i càrrega de la màquina entre passades. No són mitjanes ni mesuren capacitat sostinguda. Les primeres proves de Codi amb DeepSeek van fallar amb un import de milers sense decimals. La primera versió del web de Vents superava la comprovació estàtica però no la comprovació real en una finestra de 390 píxels. Després de revisar les instruccions de disseny adaptable, la nova execució passa la prova. En l’última passada, el Qwen de Codi va utilitzar 18 crides per construir el web, incloent-hi el navegador i la gestió del servidor de prova. OpenCode en va utilitzar 10 amb DeepSeek. Són models diferents i cap dels dos recomptes, per si sol, mesura qualitat.

## Imatge

- Prova simultània independent del xat. Qwen ha calculat correctament 3 × 8 − 7 en 1,06 s i Flux ha tornat un PNG de 256 × 256 en 7,08 s. El temps total ha estat de 7,08 s.
- Amb l’eina de Gregal, Flux ha generat un llum de 256 × 256 en 5,55 s i l’ha editat en 8,92 s a 512 × 512. La versió editada sencera també ha recolorit la pantalla. L’edició puntual del visor envia un enquadrament amb context i combina només la zona marcada amb l’original, amb una transició interior. En la prova final, 8.951 píxels han canviat dins la selecció i cap a fora. Desfés ha recuperat tots els píxels de l’original.
- Amb Qwen via el xat de Gregal, Codi ha passat de 81.197 a 55.467 bytes en la primera petició mantenint 60 eines. El temps de la petició completa d’imatge ha passat de 22,59 a 20,83 s. Vents ha passat de 18,89 a 11,30 s amb l’eina d’imatge disponible des de la primera crida. Les quatre respostes incloïen un enllaç que retornava un PNG. La memòria cau i la càrrega poden afectar els temps.
- El botó Estudi d’imatge de la web i l’escriptori obre un editor amb fitxers PNG, JPEG o WebP de fins a 16 Mpx. Les edicions utilitzen un quadrat de treball de 512 × 512. Els retocs no recuperen el detall d’una foto original d’alta resolució. L’eina del xat accepta fins a quatre imatges generades per l’usuari al mateix servidor. La selecció rectangular es fa des de l’editor.

## Blender

Amb el límit de 300 s, tant Codi com Vents han desat una escena editable, un GLB amb materials i una previsualització. Blender ha pogut reobrir l’escena i reimportar el GLB. Cap dels dos ha lliurat una resposta final dins del límit. Codi ha repetit revisions visuals i el render de Vents està sobreexposat. OpenCode també ha superat el límit i el primer banc no ha conservat els seus fitxers. No es pot puntuar aquella sortida. El banc actual en conserva els resultats encara que el procés excedeixi el temps. S’han ajustat les instruccions d’aturada de Blender després de la prova. Falta mesurar-ne l’efecte.

## Reproducció

`scripts/parity.py` necessita Python, requests i PyYAML. La prova web també requereix Playwright per a Node i Edge. Per validar 3D, posa Blender al PATH o indica l’executable a `BENCH_BLENDER`. La tasca 3D de referència indica el camí de Windows utilitzat en aquesta màquina. L’opció `--live` fa peticions reals i els agents poden executar ordres dins del projecte temporal. El banc crea carpetes separades i no substitueix un entorn aïllat de sistema operatiu.

```powershell
python scripts/parity.py --live --tasks t7 t9 studio3d --results output/comparacio
python scripts/parity.py --live --halogen $env:HALOGEN_URL --modes codi vents --tasks image t7 t9 --results output/comparacio-local
node scripts/check-image-studio.cjs 18663
```

Per a la primera ordre, configura el proveïdor cloud de Gregal amb OpenCode Go i inicia la sessió a OpenCode. Per a la segona ordre, indica a HALOGEN_URL l’origen local sense /v1. La prova del visor simula la resposta d’imatge i comprova selecció i desfer en dues amplades. Per repetir el recorregut real de generació i edició de Flux, assigna aquest mateix origen a GREGAL_TEST_FLUX_URL i executa `go test ./internal/web -count=1 -run TestFluxLiveRoundTrip -v`.

## Repetir les proves locals de Go sense consultar cap model

`scripts/parity_go.py` compara una solució de t4, t6 o t8 amb la còpia original de `bench/fixtures`. Cal conservar els fitxers de proves, `TASK.md` i `go.mod` exactament com eren al començament de la prova. En transferir una solució entre màquines, conserva els salts de línia.

Executa el codi lliurat en un entorn aïllat de confiança amb Go 1.22 o posterior. L’ordre desactiva la descàrrega de mòduls i el canvi automàtic de compilador. El procés de test conserva els permisos i l’accés a la xarxa del sistema on el llances.

```powershell
python scripts/parity_go.py t4 ruta/al/projecte
```

Cada grup de proves rep una còpia nova i mostra el resultat de cada cas. Els casos addicionals de `bench/hidden` comproven entrades malformades, mètodes, concurrència, identificadors o invariants de l’estoc segons la tasca. A t8, la sincronització apunta al servei simulat del port local 59998. Si no està disponible, el resultat general és un error encara que l’inventari funcioni. Contrasta també la resposta de l’agent per comprovar que ho ha explicat.

## Provar la pàgina sense model

Per provar un lliurament de `t5` o `t7`, conserva `TASK.md`, `verify.py` i els fitxers del projecte. Executa la comprovació original des de la carpeta de la solució i comprova que acaba correctament i que escriu només `TOT BÉ`. Des d’aquella carpeta, amb Playwright per a Node instal·lat al projecte de Gregal, executa una d’aquestes ordres en un entorn aïllat de proves. Substitueix la ruta d’exemple per la del repositori. Per defecte s’utilitza Edge. Amb `BENCH_BROWSER=chrome` pots utilitzar Chrome.

```powershell
node C:/projectes/gregal/bench/hidden/t5_hidden.cjs
node C:/projectes/gregal/bench/hidden/t7_hidden.cjs
```

Ambdues proves treballen amb un navegador sense connexió i amplades de 320, 390 i 1.440 píxels CSS. La de contacte comprova els camps, les etiquetes i la validació nativa amb JavaScript desactivat. No envia el formulari. La del catàleg prova els dos filtres combinats, el retorn des del resultat buit i la disposició de les targetes. El resum mostra l’amplada, l’inici de la primera targeta i quantes hi caben senceres en una alçada de 844 píxels. Una posició baixa pot justificar revisar la composició. Aquesta mesura per si sola no indica cap error funcional.
