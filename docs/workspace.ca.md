# Gregal a l’escriptori

[English](workspace.md) · [Manual](manual.ca.md) · [Models locals](local-models.ca.md) · [Servidor compartit](server.ca.md)

A la barra lateral pots obrir **Codi**, **Vents**, **Estudi**, **Docs**, **Notícies** i **Persistent**. Pots començar un cartell, escriure un document o editar codi sense demanar cap resposta al model.

## Posa’l en marxa en un altre ordinador

1. A Windows x64 tria `Gregal-Setup-…-x64.exe` per instal·lar l’aplicació o `Gregal-Portable-…-x64.exe` per executar-la sense instal·lador. Tots dos inclouen el servidor de Gregal. El servidor d’inferència i els pesos dels models es gestionen a part. La versió portable també utilitza el perfil de l’usuari.
2. Al primer inici tria **Servidor propi**. Si ja hi ha un model, entra a les preferències i prem **Canvia de proveïdor** amb un compte administrador. Si l’equip rep un fitxer `.gregal-local.json`, prem **Obre un fitxer de connexió** i revisa l’adreça abans de continuar.
3. Tria Halogen, Ollama, llama.cpp, LM Studio o un servei compatible. Indica una adreça HTTP o HTTPS amb `localhost` o una IP privada, el port i `/v1`. Per a Halogen al mateix ordinador, prova `http://127.0.0.1:8731/v1`. En una altra màquina, posa la IP privada del servidor. Una adreça `127.0.0.1` sempre apunta a l’equip que està executant el servei de Gregal.
4. Prem **Comprova els models**. Tria un model de conversa i, si escau, un d’imatge. **Prova les eines** fa dues peticions de prova quan el cicle funciona. Comprova que el model demana una eina simulada i sap incorporar-ne la resposta. No executa cap ordre ni envia els teus fitxers. Un model de conversa que falla aquesta prova pot servir per redactar.
5. Prem **Descarrega la connexió** si vols repetir la configuració, i **Fes servir aquests models** per activar-la. Comparteix només el fitxer de connexió dins l’equip. Conté l’adreça, el tipus de servei i els noms dels models. No inclou claus, preferències, converses ni documents.

La detecció local està pensada per a serveis de confiança sense clau i sense redireccions. Una connexió HTTP no xifra els missatges. Per a un servei autenticat, configura el proveïdor per separat. No distribueixis `config.yaml`, la carpeta del perfil ni les credencials amb l’instal·lador. Per a DeepSeek o un intermediari, tria l’identificador disponible al teu proveïdor. No cal canviar els noms amb què serveixes els models.

### Des del terminal

Els exemples fan servir `gregal` al PATH. A PowerShell, si tens el binari al directori actual, fes servir `.\gregal.exe`. Executa la primera ordre per saber quins identificadors accepta el servidor. Substitueix l’adreça i els identificadors pels teus. Elimina `--image` si no tens cap model d’imatge.

```sh
gregal config local --url http://127.0.0.1:8731/v1
gregal config local --url http://127.0.0.1:8731/v1 --model halogen-qwen3.8-flash-next --image flux2-klein-4b --export equip.gregal-local.json
gregal config local --profile equip.gregal-local.json --probe
```

En un ordinador nou, **abans del primer inici**, pots crear la configuració directament amb el fitxer. El catàleg es torna a comprovar. Si el fitxer de configuració ja existeix, Gregal el conserva i s’atura.

```sh
gregal config local --profile equip.gregal-local.json --lang ca
gregal --check-config
```

Per provar-ho a banda, afegeix `--config prova.yaml` a totes dues ordres. Per a un desplegament des del codi font consulta els [primers passos](getting-started.ca.md). Si et connectes a un Gregal remot, instal·la també el servidor actualitzat. Les funcions depenen de la versió que serveix la interfície i l’API.

## Dona una tasca llarga a Persistent

1. Prem **Nova tasca**. A **Redacció** el model elabora un text sense eines de projecte. A **Inspecció** llegeix i cerca al projecte. **Codi** hi afegeix edicions i ordres amb confirmació.
2. Escriu un objectiu i fins a sis criteris que puguis comprovar. Per exemple, demana que corregeixi l’arrodoniment d’una factura, afegeixi una prova per a imports negatius i indiqui el fitxer i la línia del canvi.
3. Tria el model de treball i el de revisió. Pots consultar el catàleg dels serveis locals configurats i triar el mateix model per als dos passos. Cada revisió parteix d’una conversa nova. Les seleccions no canvien el model habitual del xat.
4. A **Terminal i verificació**, desactiva el terminal o fixa una prova com `go test -count=1 ./...`. Si marques **Verifica sense eines d’edició**, el model pot llegir i demanar només l’ordre triada. Les proves executen codi del projecte i poden escriure fitxers. Revisa-les abans d’autoritzar-les.
5. Fixa les rondes i els minuts. Gregal aplica també els límits de passos i cost configurats. Prem el botó d’inici. Pots afegir indicacions, posar en pausa, reprendre o aturar la feina.

Cada ronda conserva els resultats i les observacions del revisor. La tasca només es dona per feta amb un veredicte explícit i fragments de prova que corresponguin als criteris. Si hi ha una prova obligatòria, ha d’haver passat després de l’última edició. Revisa les cites i els resultats. Un veredicte d’un model pot ser erroni.

- Obre **Activitat** per veure les operacions recents i l’hora del proper intent si el model tarda a respondre. Aquest registre temporal no conté les sortides de les eines ni el text de les ordres. En acabar queden el resultat, les revisions i les evidències.
- Si una aprovació queda pendent, revisa el canvi o l’ordre exactes. Cada autorització val una vegada. Les prohibicions de seguretat es mantenen.
- Si no hi ha progrés, manca informació, el revisor no aporta proves o s’arriba al límit, llegeix el motiu. Afegeix una indicació o ajusta el pressupost abans de reprendre. Una tasca sense eines d’edició conserva aquesta restricció.
- Pots tancar el panell. La feina necessita el servidor en marxa. Minimitza l’aplicació si és qui l’executa. Després de reiniciar el servidor, reprèn manualment la tasca des del punt desat. Les aprovacions antigues no es reutilitzen.

## Codi i Vents

A **Codi**, obre els fitxers del projecte. `Ctrl+P` cerca per ruta, `Ctrl+G` salta a una línia, `Ctrl+F` cerca text i `Ctrl+Enter` porta la selecció al xat. Revisa les diferències i confirma el desament. Si un altre editor ha modificat el fitxer, pots copiar l’esborrany, tornar a carregar o combinar canvis en línies separades. Torna a revisar el resultat. L’editor directe admet fitxers de text UTF-8 de fins a 2 MiB i respecta els permisos del projecte. A l’explorador, prem **Fitxer nou** i tria una ruta dins d’una carpeta existent. Revisa i confirma el desament amb `Ctrl+S`. Si algú ha creat el fitxer mentrestant, fes servir **Canvia la ruta** per conservar l’esborrany. La creació requereix un sistema de fitxers compatible amb enllaços durs.

A **Vents**, prova `/redacta Convida les famílies al taller del dissabte 23 a Can Font. Preu de 19 €.` El flux de redacció treballa amb l’encàrrec i les revisions recents del mateix esborrany. Comprova dates, xifres i noms. Pots enviar el text a Docs, adaptar-lo com a cartell o obrir una tasca de revisió a Persistent. Revisa el formulari abans d’iniciar-la.

**Colles amb fitxers assignats.** Cada membre treballa en una còpia del projecte. Quan el servidor Linux té Bubblewrap, s’hi poden executar ordres dins l’entorn aïllat. Sense aquest aïllament, la colla pot fer operacions bàsiques amb fitxers de la còpia. En un equip interactiu de Codi, executar processos a l’ordinador requereix permís per a cada ordre, que pot tenir efectes fora de la còpia. Les colles automàtiques de Vents amb fitxers assignats no poden donar aquest permís. Per comprovar el projecte integrat, tria una prova a Persistent i revisa-la abans d’autoritzar-la.

## Estudi

**Crea amb IA** transforma un encàrrec en quatre propostes editables. Per exemple, prova «Cartell per a la fira del llibre *Lletres al riu*, Girona, 18 de maig a les 11 h. Entrada lliure» i afegeix «Gravat japonès amb llibres flotants i accents vermells» a l’estil.

1. Tria una pàgina o un carrusel de fins a vuit. Pots escriure la mida a l’encàrrec, per exemple «Cartell A4», «Targeta de 9 × 5 cm» o «Banner 1200 × 628 px». L’Estudi converteix les mides del paper a 300 ppp. Si tries un format a mà, es manté la teva tria. El model de xat que es mostra rep l’encàrrec, l’estil i les pistes visuals. Proposa els textos, les tintes i el tipus de gràfica. Una segona petició li demana dues maquetes amb la posició i l’estil de cada peça de la portada. L’Estudi comprova l’encaix i el contrast, completa les variants i substitueix les maquetes que fallen per composicions locals.
2. Amb **Si cal · ho tria la IA**, Gregal pot encarregar una imatge per a la portada al model d’imatge indicat. També pots triar **Sempre** o **Sense generar imatges**. Per fer servir una foto pròpia, enganxa-la o arrossega-la i marca **Inclou la meva foto al disseny**. El model rep la paleta i indicacions de composició. La foto es processa al dispositiu. **Cerca cartells** envia la cerca a Wikimedia Commons i permet consultar la font i inspirar-te en els colors.
3. Amb **Afina**, descriu un canvi i, si la proposta té una maqueta de la IA, bloca posicions, tipografia o colors. **Revisa el text** permet modificar cada pàgina o demanar una correcció. Comprova sempre els noms, els horaris i els preus. En cartes i programes d’una pàgina es poden separar fins a dotze entrades en capes editables.
4. **Desa plantilla** afegeix una còpia amb totes les pàgines i les fotos al perfil. Obre **Les meves plantilles** per cercar-la i començar un disseny nou. L’original queda intacte. La biblioteca té espai propi per a 512 plantilles o 256 MiB. Pots baixar fitxers editables i tornar-los a obrir.

**Sorprèn-me** crea combinacions locals sense consultar cap model. També pots triar un clàssic o començar amb una pàgina buida.

### Edició i exportació

- Arrossega una àrea buida o mantén premuda la tecla Maj mentre tries capes. Alinea-les, distribueix-les o canvia’n la mida en grup. `Ctrl+D` duplica, les fletxes mouen i `Ctrl+Z` desfà.
- Fes doble clic en una foto per ajustar el retall, la rotació, la màscara i el color. Compara el resultat amb l’original abans d’aplicar-lo.
- A **Adapta els textos** pots editar cada camp o demanar una proposta al model que s’indica. S’envien l’encàrrec i els camps de text editables. Pots enviar fins a 32 camps. A **Canvis** veuràs cada text modificat i l’original. Prem **Recupera** per conservar un camp concret o **Restaura** per tornar al disseny inicial.
- Obre **Projectes** i desa el disseny al perfil per tornar a editar-lo en un altre equip amb el mateix servidor i usuari. Les fotos també es desen al servidor. Pots activar el desament automàtic per al projecte obert. S’atura quan el tanques o canvies de projecte. Si dues finestres modifiquen la mateixa versió, desa la segona com a còpia abans de tornar a obrir l’original.
- A **Pàgines**, afegeix, duplica o reordena fins a 64 pàgines i presenta-les a pantalla completa. Pots copiar capes entre pàgines, repetir-les a tot el projecte i afegir formes, màscares, degradats, ombres i contorns des de l’editor.
- Amb **Crea en sèrie**, importa un full de Gregal Docs o enganxa dades CSV o TSV. Enllaça cada columna a un text o insereix-hi marques com `{{Nom}}`. Revisa les previsualitzacions abans de generar un disseny per fila.
- Exporta cada pàgina en PNG dins d’un ZIP o tria PowerPoint. La versió editable conserva els textos i les formes bàsiques. Algunes fonts i efectes poden canviar segons el visor. La versió com a imatge fixa l’aspecte de cada pàgina.
- Prem `Ctrl+P` per preparar una pàgina o tot el projecte en PDF. Pots adaptar les capes a una altra mida de paper sense modificar l’original. Revisa el text i la resolució de les fotos a la previsualització. Tria 150 o 300 ppi i, si la impremta ho demana, 3 mm de sagnat i marques de tall. El PDF és una imatge plana RGB.
- Per treballar només al dispositiu, prem `Ctrl+S` per baixar el fitxer editable `.gregal-design.json` amb les imatges. Un PNG o JPEG és una imatge plana. Quan l’obres des de Docs, **Insereix a Docs** hi posa una còpia del resultat. Conserva el projecte per retocar-lo.

## Gregal Docs

Obre **Docs** i tria una plantilla, un fitxer nou o `Ctrl+O`. També pots deixar anar fitxers a l’inici. Els originals es conserven. Organitza les còpies de Gregal en carpetes, marca preferits i recupera fitxers de la paperera. Comprova si treballes a l’espai personal o al projecte compartit.

| Tipus | Edició | Intercanvi |
| --- | --- | --- |
| Document | Estils, índex, tipografia, llistes, taules, enllaços, imatges, capçaleres, peus i numeració | DOCX, ODT, Markdown, TXT |
| Full de càlcul | Diversos fulls, fórmules, formats de nombre, filtres, ordenació, gràfics, amplades i files o columnes noves | XLSX, ODS, CSV i TSV |
| Presentació | Diapositives, notes, imatges, gràfics, taules i presentació amb `F5` | PPTX, ODP |

`Ctrl+S` força el desament, `Ctrl+Maj+S` desa una còpia i `Ctrl+P` imprimeix. L’escriptori també permet desar PDF. El text s’edita de manera contínua. Consulta el PDF o la vista d’impressió per veure els salts reals de pàgina. En presentar, `N` mostra les notes a la mateixa pantalla, `B` la posa en negre i `L` activa el punter.

- Al full de càlcul, **Taula resum** agrupa per una o dues dimensions i calcula sumes, mitjanes o recomptes. Tria si hi vols un gràfic. Amb fórmules, el resum s’actualitza en editar les dades. Si el conjunt és massa gran, hi ha filtres o el criteri seria ambigu, la vista prèvia indica que s’inseriran valors fixos.
- L’exportació de presentacions conserva gràfics editables amb les seves dades tant en PPTX com en ODP. Per als gràfics compatibles amb Impress pots fer servir fins a vuit sèries i 500 categories. Els de sectors i anell admeten una sèrie. En ODP els casos fora d’aquests límits es desen com a taula.
- A **Revisió**, selecciona text i prem `Ctrl+Alt+M` per comentar o `Ctrl+Alt+J` per proposar una substitució de fins a 480 caràcters seleccionats amb el mateix format. **Reescriu amb Gregal** envia només aquest fragment al model indicat. L’alternativa es pot editar. Cal desar la proposta i acceptar-la per canviar el document. Si el paràgraf canvia, torna a seleccionar-lo.
- A **Historial**, posa nom a una versió. Compara-la amb l’actual i recupera fragments, cel·les o diapositives sense substituir la resta. La interfície desa un punt de recuperació abans d’aplicar la selecció.
- El xat de l’**assistent de Docs** pot rebre el contingut del document. Tria entre consulta i edició. Quan permets editar, revisa el resultat i desfés el torn si cal. La cerca de fotos és opcional.
- Comprova la **compatibilitat** amb una còpia dels teus fitxers reals abans de migrar. Les macros, fórmules especialitzades, objectes incrustats, revisions d’altres programes i maquetacions complexes poden perdre’s. CSV i TSV exporten dades del full triat. Els filtres de la vista no eliminen files del llibre. Els gràfics poden canviar d’aspecte i les notes de presentació no s’inclouen al PDF.

## Notícies

Escriu `/noticies Girona` o «Crea una secció de notícies sobre Girona» a Codi o Vents. Revisa el tema, l’edició, la il·lustració i l’interval. Confirma la creació de la secció.

- Les edicions de cerca consulten serveis RSS externs de Google News i Bing News amb el tema. **Mitjans catalans · filtre local** baixa les portades de l’ARA i VilaWeb i filtra al servidor de Gregal. Les il·lustracions es dibuixen a l’aplicació. Les imatges externes són opcionals i obrir un article et porta a la font.
- Pots seguir fins a 12 seccions. El servidor comprova les que toca actualitzar mentre està en marxa, fins i tot amb el panell tancat. Tria un interval entre 15 minuts i un dia, posa en pausa o actualitza manualment. Si una font falla, comprova la data i l’avís de disponibilitat.
- Desa fins a 160 enllaços, filtra els titulars pendents o prem **Recull a Docs** per crear un document editable amb la teva selecció de titulars, dates, fonts i enllaços. El recull no necessita cap model.
