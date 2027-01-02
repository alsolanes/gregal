# Changelog

## Unreleased

## v2.1.121 - 2027-01-02 - Millores del motor agent

- El motor conserva lectures numerades legítimes, evita bucles falsos en consultes al catàleg integrat i distingeix les ordres reals de les referències a fitxers o URL.
- En podar el context es preserven les fallades d'eina i els vincles amb processos en segon pla.
- Els avisos sobre proves superades contrasten l'última execució real, els reintents i les edicions posteriors, i no compten exemples dins de comentaris o textos impresos.

## v2.1.120 - 2027-01-01 - Xat més compacte i millores de Codi per a projectes diversos

- A Android, els controls del xat comparteixen una sola fila. Toca la icona del mode o dels permisos per obrir el selector.
- A Codi, la petició i les dependències del projecte determinen l’abast del canvi. Si tornes a intentar una tasca al mateix xat, Gregal recupera l’objectiu i comprova què queda pendent.
- El motor escurça les cerques llargues, conserva els diagnòstics durant la reducció anticipada del context i demana comandes més curtes si el model esgota un límit de sortida alt.

## v2.1.119 - 2027-01-01 - Torns de Codi més àgils i represa des del resum

- A Codi, Gregal prioritza el client des d’on demanes un canvi si no indiques la plataforma i evita repetir lectures que ja té al context.
- Si un torn queda a mitges, Android mostra el motiu, els passos i les crides d’eina. Pots continuar des del resum sense començar de zero.
- El servidor registra els torns interromputs per repeticions com a parcials i aprofita les imatges generades per les proves d’Android.

## v2.1.118 - 2027-01-01 - Gregal per a Android amb motor local opcional

- A Android, Gregal manté les dades i el motor de Gregal Vents quan actualitzes des de l’app. Les instal·lacions noves poden connectar-se al servidor i descarregar el motor més endavant.
- El motor local torna a arrencar encara que una aturada sobtada hagi deixat buit el fitxer de bloqueig.
- Gregal prepara les actualitzacions en xarxes sense límit de dades. Android demana confirmació per instal·lar-les.

## v2.1.117 - 2027-01-01 - Vents amb notícies verificades i un xat més clar

- Els vents contrasten la data de la font i la del fet per als avisos de notícies. Eviten repetir articles, descarten resums antics i retiren els esdeveniments passats d’Avui.
- El xat conserva el final dels missatges llargs i respecta millor les correccions, l’idioma i el format demanat.
- Android Vents simplifica el menú lateral, l’inici i els controls del xat.

## v2.1.116 - 2027-01-01 - Xats Android més fluids i Vents Mistral més ràpid

- **Teclat i capçalera als xats d'Android.** Arrossegar un fil amaga el teclat i el focus. A Codi i als xats directes i de grup dels Vents, el text passa per sota la capçalera translúcida amb difuminat en lloc de tallar-se abans d'arribar-hi.
- **Vents més ràpids amb Mistral Nano local.** Els torns amb Mistral Nano local deixen de raonar per defecte (`think: no`), perquè a Crucible `low` gastava pràcticament el mateix que el mode per defecte, i l'historial compacte es limita a uns 16.000 caràcters recents.

## v2.1.115 - 2026-12-31 - Vents amb Mistral Nano local: harness compacte

- **Vents amb Mistral Nano local.** Quan un vent fa servir Mistral Nano local, també rep el harness compacte: menys eines actives (la resta darrere de `load_tool`), descripcions escurçades, el bloc de documents només quan cal i raonament `low` per defecte si el rol no en fixa cap. La identitat, l’ofici, les targetes i les regles dels vents es mantenen.

## v2.1.114 - 2026-12-31 - Mistral Nano local amb harness compacte

- **Mistral 5 Nano local amb el harness compacte.** Gregal reconeix `mistral-5-nano-local` i li aplica automàticament el perfil compacte (prompt curt i eines bàsiques), tret que el rol digui `prompt: full`; també usa el mostreig de Crucible (temp 1, top_p 1, min_p 0,005) en lloc del 0,15 genèric de Mistral. Al banc local, el perfil compacte va passar 5/5, va estalviar un 73% de tokens de prompt i va reduir molt el temps. El rol `reviewer` del config local passa a `think: low`.

## v2.1.113 - 2026-12-31 - Permisos més àgils amb regles allow explícites

- **Menys confirmacions en feines habituals.** Una regla `allow` explícita a `permissions.rules` (per exemple `git push origin main`, `git push origin v*` o `gh release upload *`) compta com a consentiment previ i salta la confirmació de risc, també en autonomia total. Els secrets, esborrar el projecte sencer i les denegacions dures continuen bloquejats. El config local ja porta les regles per al flux de release.

## v2.1.112 - 2026-12-31 - Menys context fix i eines documentals només quan cal

- **Menys context fix a cada crida.** Codi només envia al model les eines de documents (Office, PDF, notebook i documents vius) quan la conversa en parla, i les descripcions d'eines i regles del prompt són més curtes. En una tasca de codi normal el prompt fix baixa gairebé a la meitat sense treure la verificació visual ni la seguretat.

## v2.1.111 - 2026-12-31 - Respostes de Codi més clares i completes

- **Respostes finals més clares.** En acabar una feina, Codi dona el resultat, els canvis rellevants per fitxer o símbol, la verificació feta i els pendents o supòsits; en canvis petits pot ser una sola frase. També inclou detalls estàndard directament relacionats amb la tasca (codis HTTP, capçaleres com `Allow`, validació) sense afegir funcions no demanades.

## v2.1.110 - 2026-12-31 - Navegació de Codi i release més ràpid

- **Navegació de Codi més fàcil.** La píndola del projecte obre un full amb la Portada de Codi, Tots els xats (cerca i canvi de projecte), els xats del projecte —amb la conversa actual sempre inclosa, també mentre la llista carrega— i altres projectes amb la seva icona. Tocar un altre projecte canvia de projecte.
- **Release més ràpid.** `build.sh` compila els sis binaris Go en paral·lel, la CI guarda les eines d’electron-builder entre versions i `release.cjs apk` es pot començar a compilar just després del tag perquè espera el draft mentre corre el workflow.

## v2.1.109 - 2026-12-31 - Icones del mode als Vents

### Android
- **Icona del mode als Vents i a Codi.** El selector Normal / Persistent / Objectiu deixa de mostrar l'etiqueta de text i passa a una icona per estat, amb el nom i la explicació del mode actiu al nom accessible. Tocar-la segueix passant per Normal → Persistent → Objectiu → Normal.

### Vents
- **Icona del mode al compositor.** El botó de mode del peu del compositor mostra una icona diferent per a Normal, Persistent i Objectiu, amb l'estat actiu marcat per color i fons i el nom complet al tooltip. A Codi el menú de modes també porta icones.

## v2.1.108 - 2026-12-31 - Icones de projecte: marea-kotlin i rutes web

- **Icona de projectes Android dins subcarpeta i rutes web amb `?v=…`.** El detector troba el manifest d’una app a `app-android/app/src/main/AndroidManifest.xml` i resol les icones dels manifests i enllaços web amb query string. Els subprojectes dins carpetes com `jocs/` ja no substitueixen la icona del projecte pare: `marea-kotlin` torna a ensenyar la seva icona i no la vella de Flutter.

## v2.1.107 - 2026-12-31 - Cerca genèrica d'icones de projecte

- **Cerca genèrica de la icona del projecte.** El detector ja no depèn de rutes concretes: recorre el projecte en amplada (amb profunditat i nombre d’entrades limitats, sense `node_modules`, `build`, `.git` ni worktrees) buscant `index.html`, manifests web i noms d’icona convencionals, i en tria la més adequada. Segueix passant tot per `os.Root` i rebutjant SVG, enllaços que surten del projecte i referències externes.

## v2.1.106 - 2026-12-31 - Icona de gregal-live

- **Icona del projecte gregal-live.** El detector també mira `internal/web/index.html` i, si hi ha diversos enllaços, tria la icona més gran (`apple-touch-icon` o `sizes`). Així la barra lateral, el selector i l’app Android ensenyen la icona de Gregal en lloc de la carpeta.

## v2.1.105 - 2026-12-31 - Compositor de Codi renovat

- **Compositor de Codi renovat.** La targeta del camp d’escriure creix fins a vuit línies i s’estira amb el text i els adjunts, que ara es veuen en miniatura a dins. La X esborra el camp d’un toc, els controls s’adapten a l’amplada del mòbil sense quedar tallats i el botó d’enviar i el micròfon fan servir l’accent de l’app.
- **Editor a pantalla completa.** Amb textos llargs apareix el botó d’ampliar, que obre l’editor a pantalla completa per escriure i enviar des d’allà mateix.

## v2.1.104 - 2026-12-31 - Icones de projecte i mode Normal dins el compositor

- **Icones reals de projecte a Codi d’Android.** La portada de Codi i la llista de xats mostren la icona de cada projecte (la de l’app Android o el favicon del web) al lloc de la carpeta; si no n’hi ha cap, queda la carpeta de sempre.
- **Selector de mode dins el compositor.** El botó Normal, Persistent o Objectiu ja no sura damunt de la llista de projectes: és dins la targeta del camp d’escriptura.
- **Conversa nova neta.** El botó + i «Nova conversa» de Codi buiden el camp d’escriptura i els adjunts pendents; el text escrit no s’executa sol i s’envia amb el botó d’enviar.

## v2.1.103 - 2026-12-31 - Capçalera flotant al mode Codi d’Android

- **Capçalera flotant al mode Codi d’Android.** La conversa de Codi ja no porta la fletxa enrere de navegador ni la barra amb filet: té la mateixa capçalera flotant que els vents. El botó ☰ obre el calaix amb Vents | Codi, la píndola del projecte obre la Portada de Codi, els xats del projecte i el commutador de mode, i + i ⋯ guarden les accions de conversa.

## v2.1.102 - 2026-12-31 - Noms de models del proveidor

- **Noms dels models.** El selector i els xats fan servir el camp `name` que retorna `/models` del proveïdor; si no hi és, el catàleg models.dev o l’id. Així surten noms com Hy4.1 Flash i la cerca els troba.

## v2.1.101 - 2026-12-31 - Context net i conversa nova mentre Codi treballa

- **Finestra de context del model triat.** Una finestra vella del `config` ja no tanca els models remots que el catàleg sap més grans: DeepSeek V4.1 Flash torna a tenir 1.000.000 de tokens en lloc de 122.880.
- **Compactació amb marge.** En compactar, Codi conserva només la cua recent que hi cap amb marge per sota del llindar i ja no torna a compactar a cada eina.
- **Botó + amb una tasca en marxa.** A Android atura el torn actual i obre una conversa nova; l’anterior queda desada a Converses i ja no surt l’error 409 «aquesta sessió encara té una tasca en marxa».

## v2.1.100 - 2026-12-31 - Vents amb seguiment visual de Codi i icones de projecte

- A Gregal Vents, Codi mostra les imatges generades i les captures de les proves mentre treballa. El visor permet revisar-les durant el torn.
- Codi pot generar recursos amb el servei d'imatges configurat, comprovar webs i apps Android i conservar les captures anteriors per revisar les correccions.
- El web i el desktop mostren la icona dels projectes Android i web quan en troben una de compatible. Milloren les comprovacions de formularis, jocs i serveis JSON.

## v2.1.99 - 2026-12-30 - Codi amb pla tècnic, revisió independent i un escriptori més fiable

- A Codi, els encàrrecs de desenvolupament complexos poden començar amb un pla tècnic. El model conserva l’objectiu quan es resumeix el fil i revisa les proves per separat abans de lliurar. Persistent permet fins a tres revisions amb canvis nous i respecta el límit de minuts configurat.
- En crear jocs, Codi demana provar els controls reals i revisar les captures, la càmera i les animacions. El navegador informa dels recursos que fallen i de les proves que han quedat a mitges.
- A l’escriptori, els esborranys, els adjunts, les cues i les confirmacions es mantenen al fil corresponent. La reconnexió recupera l’estat de la feina i els resultats de les ordres. Hi ha millores de teclat i de rendiment amb molts canvis a Git.
- La revisió de Git mostra els fitxers seleccionats abans de fer un commit o enviar una proposta. Si han canviat, demana tornar-los a revisar.
- Al web i a Android, els títols dels xats resumeixen l’encàrrec i el temps de feina diferencia les esperes de permisos. Pots obrir les previsualitzacions privades des del xat.
- Els vents que segueixen versions a GitHub distingeixen les publicacions estables noves dels canvis en pàgines antigues.

## v2.1.98 - 2026-12-29 - Persistent al fil i Objectiu en segon pla

- Al web, a l’escriptori i a Android, el selector del xat permet triar Normal, Persistent o Objectiu. Amb /persistent, Codi i els vents en converses privades mantenen el context, les eines i els permisos del fil i poden revisar la resposta abans de mostrar-la. Amb /normal tornes al mode habitual.
- Amb /objectiu o /goal, cada encàrrec es treballa en segon pla amb una revisió per rondes. Gregal té en compte el temps restant i detecta quan les rondes es repeteixen sense aportar proves noves.
- Després d’un reinici, les redaccions d’Objectiu sense eines ni límit de cost es poden reprendre una vegada si encara queden temps i rondes. Les feines amb eines requereixen una represa manual.

## v2.1.97 - 2026-12-29 - Privacitat als xats compartits i selector de model a Android

- Els xats compartits de Vents separen les instruccions i el rol privats del perfil públic. El cap de gabinet fa servir la identitat del grup. Una salutació senzilla ja no reprèn temes anteriors i les opcions suggerides pels vents queden fora del context de la conversa.
- A Android, el selector de model apareix quan actives el camp d’escriptura i s’amaga en tancar el teclat o enviar el missatge. El xat conserva el model triat.

## v2.1.96 - 2026-12-29 - Avisos més clars i més espai per als xats de Vents

- A Gregal Vents, els avisos automàtics porten una etiqueta que en diu l’origen. Les rutines i els avisos de calendari prioritzen les novetats i els passos útils. Es filtren els marcadors interns sense contingut.
- A Android, el títol i el cercador de Xats es recullen en baixar i tornen en pujar. La pastilla del rol mostra «Assistent» en lloc d’un article.

- **Fitxers llargs amb Mistral, sencers.** Quan el límit de sortida talla el fitxer que s'està escrivint, Codi i els vents el tornen a demanar sencer. Abans podia quedar sense el principi, i la crida a mitges sortia al xat.
- **Codi, feines llargues sense interrupcions.** Mentre hi hagi avenços, Codi continua fins que acaba i ja no s'atura cada pocs passos a decidir si segueix. Tampoc no deixa la feina a mitges per falta de marge ni dona per esgotada una feina enllestida.
- **Codi, cerques llargues quan calen.** El límit de 15 segons es pot ampliar si la cerca demana més temps.
- **Els servidors de prova es mantenen oberts.** Si Codi demana una captura i no apareix cap finestra, el programa que ha engegat continua en marxa.
- **Els clics arriben al botó.** A les pàgines amb desplaçament suau, l'agent podia clicar abans d'arribar-hi i pensar-se que el formulari no funcionava.

## v2.1.95 - 2026-12-29 - Nou xat de Gregal Vents per a Android

- Gregal Vents per a Android estrena una capçalera centrada amb el rol del vent i un camp d’escriptura flotant amb selector de model. Els missatges s’esvaeixen sota els controls durant el desplaçament.
- El tema fosc combina verd petroli i menta. Les icones del fil indiquen què fa el vent sense anells giratoris ni partícules sobre l’avatar.

## v2.1.94 - 2026-12-29 - Bibliotecari i avatars de Vents

- El Bibliotecari compara notes de diferents revisions i pot conservar la versió més completa encara que sigui més breu. Els duplicats arxivats es poden recuperar durant 30 dies.
- Els avatars de la capçalera del xat es mostren sense anells ni insígnies superposades. Als grups es veuen fins a tres retrats de costat.

## v2.1.93 - 2026-12-28 - Vents amb recursos d’Hermes

- Vents pot consultar les plantilles i referències de les skills importades amb gregal-skill-pack. Millora la cerca per nom, els termes locals i la visibilitat dels catàlegs grans.

## v2.1.92 - 2026-12-28 - Gregal Sans Cala 1.1

- **Gregal Sans Cala 1.1.** Al web, a Android i a l’escriptori, les lletres són més amples i menys altes. Hem ajustat els espais entre caràcters i l’amplada de les xifres per facilitar la lectura en pantalles petites.

## v2.1.91 - 2026-12-28 - Progrés a Codi i calaix de les rutines

- **Codi.** Les dates ja no es confonen amb carpetes quan es reparteix una investigació. Les cerques eviten còpies Git internes i les exploracions llargues informen del progrés abans de demanar més passos.
- **Rutines.** Cada vent pot actualitzar el seu calaix durant una rutina programada. Els fitxers personals continuen en mode de només lectura.

## v2.1.90 - 2026-12-28 - Gregal Sans Cala al web i a Android

- **Gregal Sans Cala al web i a Android.** Els menús, les converses i els formularis fan servir els mateixos quatre pesos que a l’escriptori. El codi i les fórmules mantenen la lletra monoespaiada.

## v2.1.89 - 2026-12-28 - Gregal Sans Cala a l’escriptori

- **Gregal Sans Cala a l’escriptori.** Codi, Vents, els menús i les finestres auxiliars estrenen una lletra pròpia amb quatre pesos i accents ajustats per a la lectura en pantalla. El codi conserva la lletra monoespaiada i es respecten les preferències de tipografia.

## v2.1.88 - 2026-12-28 - Android i escriptori més coherents

- **Android, cerca igual a tot arreu.** Desat, Notes, Converses, la biblioteca i les skills fan servir el mateix camp de cerca que Xats.
- **Android, l'equip es llegeix sencer.** L'ofici de cada vent ja no queda tallat a la llista, i els títols i botons de crear, editar i perfil segueixen l'estil de la resta de l'app.
- **Escriptori, equip i importació més endreçats.** Els botons d'Equip, Biblioteca i importació tenen la mateixa forma, i la targeta d'importar un agent ocupa tota l'amplada.

## v2.1.87 - 2026-12-28 - Codi prova el que fa i les webs porten fotos

- **Codi prova el que fa.** Quan treballa sol, Codi obre al navegador les pàgines locals que crea, hi clica i hi escriu, i pot mantenir una tecla premuda per provar un joc. Només pot obrir pàgines del mateix ordinador i no toca el teu Chrome.
- **Webs amb fotos de debò.** En planificar una web, Codi busca fotos i tipografies lliures en comptes de deixar-hi dibuixos provisionals. El contingut provisional queda per al que només saps tu.
- **Respostes finals senceres i en el teu idioma.** Quan un avís intern demana revisar el resultat, la resposta torna a explicar tota la feina i no canvia a l'anglès. L'avís tampoc no surt a la conversa com si l'haguessis escrit tu.
- **La tecla espai arriba bé a les pàgines** quan l'agent fa servir el navegador.
- **Escriptori.** El botó de conversa nova queda alineat amb la cerca, i els errors dels documents es llegeixen sense text tècnic.

## v2.1.86 - 2026-12-28 - Vents amb skills d’Hermes, memòria més precisa i converses que pots redirigir

- **Importa un agent.** Al costat de «Crea un vent», pots triar entre els perfils d’Hermes detectats al servidor per al teu compte. Revisa les skills i la personalitat abans de crear un vent o ampliar-ne un d’existent.
- **Skills a la conversa.** Cada vent selecciona les guies que li calen i mostra quines ha consultat. Pots escriure una skill, definir una frase d’activació, provar-la al xat i revisar qualsevol proposta de canvi abans de desar-la.
- **Converses i encàrrecs.** «Redirigeix ara» permet canviar una instrucció mentre el vent espera permís. S’han limitat els intents repetits sense progrés i s’ha millorat la recuperació de tasques interrompudes. Escriu `/persistent` per activar o desactivar el mode a la conversa.
- **Memòria.** Ja no apareix «Memòria guardada None» quan no hi ha res a recordar. Les notes vàlides es conserven.
- **Web i Android.** Inici, equip i biblioteca reorganitzats, animacions més lleugeres i esborranys separats per conversa. A Android pots revisar els permisos amb el teclat obert.

## v2.1.85 - 2026-12-28 - Perfils i automatitzacions més nets

- **Android, perfil del vent més net.** L'ofici va en una sola targeta i els botons porten el color del vent; els diàlegs dels projectes diuen què fan.
- **Escriptori, Automatitzacions més neta.** Els botons segueixen el mateix estil que la resta de Feina i cada rutina mostra només l'acció principal fins que hi passes per sobre.
- **Escriptori, errors llegibles.** Quan una acció dels vents falla, es veu el motiu i no el text tècnic de la resposta.

## v2.1.84 - 2026-12-28 - Menús més ordenats al web, a l’escriptori i a Android

- **Web i escriptori.** El selector d’espais mostra una llista amb icones, descripcions i una marca a l’espai actiu. Al menú de conversa de Codi, la vista i l’exportació van abans de les eines avançades i Desfés queda al final. Pots recórrer les opcions amb les fletxes.
- **Android.** Nova conversa i Xats tenen accessos diferents. Projectes obre els projectes web des del menú lateral. Les eines queden agrupades i Configuració continua fixa al peu. Al menú del xat, Permisos apareix abans de l’autonomia.

## v2.1.83 - 2026-12-28 - Codi crea apps que funcionen de seguida i pantalles més polides

- **Codi fa apps que funcionen de seguida.** En començar un projecte nou ja no tria serveis que demanen un compte o una clau que ningú li ha donat, tret que li ho demanis.
- **Escriptori, «Importa un agent» refet.** Primer tries per a qui és i després les skills, en una sola llista i amb el botó sempre a la vista.
- **Escriptori, detalls polits.** El quadre d'escriure queda endreçat amb el panell obert, la graella de l'equip no deixa caselles soltes i la configuració d'habilitats té el botó d'importar al seu lloc.
- **Codi, panells estables.** Fitxers, Canvis, Terminal i la resta fan la mateixa amplada: canviar de pestanya ja no mou el xat.
- **Android, formes coherents.** Els camps, els botons i les targetes tenen la mateixa forma a totes les pantalles, i les files del calaix queden alineades.
- **Android, menú de model de Codi.** S'obre des de baix com la resta de menús, i «Per defecte» diu quin nivell de raonament s'aplica ara.
- **Android, «Importa un agent» refet.** Agents, skills i destinacions en targetes, amb files que es marquen tocant-les senceres i un resum clar abans d'importar.

## v2.1.82 - 2026-12-28 - Menys permisos i menús més clars

- **Menys permisos en netejar.** Gregal ja pot esborrar els fitxers temporals que ell mateix acaba de crear sense demanar permís. En canvi, ara sí que revisa les ordres que esborren en acabar (`trap`), que se li escapaven.
- **Respostes finals senceres.** Quan el loop fa continuar una feina a mitges, la resposta final torna a explicar-ho tot i no només l'últim pas. Els avisos interns del loop ja no surten a les converses exportades.
- **Canvis, només els del projecte.** Si el projecte és una subcarpeta d'un repositori, el panell Canvis ja no barreja els de la resta del repositori, i Obre i Descarta van al fitxer correcte. El missatge de commit suggerit també es basa només en aquests canvis.
- **Bibliotecari dels vents, més clar.** Les notes, els esborranys i els suggeriments de skills tenen espai i jerarquia, les dates van en una sola línia i ja no surten identificadors interns. Un diàleg obert sobre un altre ja no enfosqueix tota la pantalla. Al mòbil, cada nota té la seva targeta.
- **Codi, menús més clars.** El menú de raonament diu quin nivell s'aplica ara i ja no queda enganxat a la vora, i el selector de model no deixa un gran buit quan no n'hi ha cap de disponible.
- **Memòria del projecte** explica com s'omple quan encara és buida.

## v2.1.81 - 2026-12-27 - Vents i Codi bé en finestres mitjanes

- **Codi en finestres mitjanes.** Amb la barra lateral plegada, Fitxers, Canvis, Terminal i Navegador s'obren al costat del xat i ja no el tapen. Fitxers tampoc no trepitja la barra lateral.
- **Vents en finestres mitjanes.** En amagar la barra lateral, el botó per tornar-la a obrir quedava fora de la pantalla. Ara es queda al seu lloc. El panell de l'ordinador comença just sota la barra i tapa menys conversa.
- **Codi, sense interrupcions a mitja feina.** Ja no s'atura cada vint passos perquè un segon model revisi una feina incompleta. Les comprovacions que hagis configurat a `agent.autonomous.verify` es continuen passant, i `review_every` ja no fa res.
- **Android:** les fites de Codi diuen quina comprovació ha passat i quina ha fallat, i les tasques llargues tenen les mateixes targetes que la resta.
- **Retro:** el diàleg s'ajusta al contingut quan encara no hi ha conversa.

## v2.1.80 - 2026-12-27 - Aprenentatge dels vents i detecció automàtica d’Hermes

- «Importa un agent» detecta automàticament els perfils d’Hermes accessibles des del web i Android, inclosos els que només tenen instruccions de personalitat. Pots revisar la selecció abans de crear el vent.

- Al Bibliotecari del web i d’Android pots activar els esborranys automàtics per vent, revisar propostes, valorar cada versió i copiar una skill a un altre vent del compte.
- La cerca combina text i historial de qualitat amb cerca semàntica opcional. La revisió nocturna resumeix l’activitat i proposa consolidar duplicats o reforçar temes.

## v2.1.79 - 2026-12-27 - Codi acaba abans

- **Codi acaba abans.** Ja no demana una crítica del seu propi pla abans de començar, i la tria de tecnologia només es fa en projectes que encara no tenen codi. En deu proves amb un model local, el temps mitjà ha baixat de 638 a 431 segons. Quan demanes tu un pla, la crítica es manté.
- **Targetes iguals a tot el mòbil.** Notes, Automatitzacions, Activitat, Desat i Feina fan servir les mateixes targetes que la resta de pantalles, en clar i en fosc.
- **La portada dels Vents en finestres mitjanes** manté els botons del missatge en una sola fila mentre hi càpiguen.

## v2.1.78 - 2026-12-27 - Els vents aprenen procediments i importen agents

- Després de resoldre una tasca complexa, el vent pot proposar convertir el procediment en una skill. Pots revisar el resum, generar un esborrany i decidir si el deses.
- Vents proposa importar perfils autoritzats del servidor i permet revisar les instruccions de personalitat abans de copiar-les. El Bibliotecari pot preparar esborranys de skills i revisions que la persona confirma abans de desar.
- «Importa un agent» al costat de «Crea un vent», també a Android. Escriu `/persistent` al xat per activar o desactivar el mode per a aquest fil.
- Els vents consulten les fitxes de Gregal quan els preguntes per funcions com el Bibliotecari. La cerca de skills arriba també a les que no caben a l’índex.
- A Biblioteca pots importar instruccions de perfils d’Hermes, Claude Code, Codex i carpetes pròpies. Revisa-les abans de crear un vent o afegir-les al teu compte.
- El Bibliotecari proposa consolidar skills duplicades i detecta peticions repetides i preguntes de Gregal sense fitxa específica.

## v2.1.77 - 2026-12-27 - Vigilàncies actives i estudis a mida dels Vents

- **Vigilàncies dels vents.** El perfil mostra quines opcions ja tens activades a Android i al web. Si tornes a activar una rutina en pausa, es reprèn amb les instruccions que hi havies desat.
- **Fes-lo més expert.** A Android pots escriure un tema o triar una proposta de l’ofici. Pots seguir el progrés, tornar al perfil mentre el vent estudia i veure què ha après o per què no ha pogut acabar.
- **Estudis més pràctics.** El vent revisa el que ja sap, compara fonts i prepara exemples. Els manuals conserven el format dels blocs de codi.

## v2.1.76 - 2026-12-27 - Un reinici del model ja no deixa la feina a mitges

- **Un reinici del model ja no deixa la feina a mitges.** Si el servidor del model s'atura mentre respon, Gregal ho torna a demanar i continua on era, en lloc de tancar el torn dient que no ho ha pogut fer. Fallava amb els models locals i els proveïdors compatibles amb OpenAI.
- **Els vents ja no enganxen fotos fora de lloc.** Una regla antiga n'afegia si el missatge deia «foto» i en treia si deia «preu» o «quan». Ara ho decideix el vent.
- **Menús del mòbil iguals a tot arreu:** projectes de les notes, proveïdors, mode persistent i carpetes noves surten de baix, i un ✓ marca l'opció triada. Totes les opcions dels menús principals porten icona.
- **Codi en finestres petites:** la pàgina Equip no ensenya cap objectiu buit, els camps dels grafs es llegeixen sencers i el tauler lateral es distingeix del que té a sota.

## v2.1.75 - 2026-12-27 - El Bibliotecari dels Vents

- **El Bibliotecari dels Vents.** Revisa per lots el coneixement acumulat i les notes noves. Conserva els fets duradors, agrupa apunts relacionats, retira previsions caducades i assenyala contradiccions. La memòria personal es manté separada.
- **Revisió automàtica.** El servidor comprova les caducitats cada mitja hora i repassa de matinada el que toca revisar. Per cercar novetats fa servir els interessos que has autoritzat com a públics.
- **Tu tens el control.** Al perfil del vent, a Android i al web, pots revisar, editar, fixar i arxivar coneixements. Tens 30 dies per recuperar-los i un registre per veure què ha canviat.

## v2.1.74 - 2026-12-27 - Esborrar sempre pregunta, i portades que apareixen fetes

- **Esborrar sempre pregunta abans.** Al mòbil, xats, maletes, fluxos i feines programades; a l'escriptori, els encàrrecs dels vents i els fluxos desats. El botó és vermell a tot arreu.
- **Diàlegs del mòbil més clars:** els textos ja no surten tallats, els camps ocupen tot l'ample, les opcions diuen què trien i «Cancel·la» s'escriu amb lletres en lloc d'una creu.
- **A l'escriptori, les dreceres de teclat s'obren per la primera,** no a mitja llista.
- **Els vents no fan una llista de passos per a feines petites.** Decideixen ells quan cal; a les llargues la continuen fent servir.
- **En obrir els Vents al navegador ja no es veu un instant la portada de Codi,** en anglès. La de Codi tampoc no ensenya textos de farciment mentre carrega.
- **Detalls de l'escriptori:** el botó vermell d'esborrar es llegeix bé amb el tema fosc, i a les portades la salutació no queda tallada ni el dibuix trepitja el text.

## v2.1.73 - 2026-12-27 - Respostes més àgils i cua dels models locals

- **Cua dels models locals.** El xat mostra la posició a la cua quan el servidor ho admet. Gregal adapta els subagents a la capacitat disponible i dona prioritat a les peticions interactives.
- **Respostes llargues.** El web i Android processen el Markdown amb menys feina repetida. L'escriptori llegeix els recursos locals de manera asíncrona i limita la memòria cau.
- **Motor i Vents.** Es redueixen les còpies en preparar historials, compactar converses i reconstruir les crides a eines durant la resposta.

## v2.1.72 - 2026-12-27 - Tornar enrere sempre, i diàlegs d'una sola peça

- **«Torna-ho com estava» també funciona quan el vent canvia fitxers amb un script,** com una llista llarga de preus o moltes notes alhora, encara que la carpeta no tingui git. Ja no busca l'original per tot l'ordinador.
- **Esborrar es veu.** A l'escriptori, les confirmacions que esborren tenen un botó vermell que diu què farà, en lloc d'un «D'acord» com els altres.
- **Diàlegs de l'escriptori d'una sola peça:** mateix fons a tot arreu, «Fitxer nou» amb la mida justa i botons amb la mateixa forma. Escape també tanca Permisos i Comparteix, que ja no tapa la barra lateral.

## v2.1.71 - 2026-12-27 - Els Vents saben tornar enrere

- **«Torna-ho com estava» ara funciona als Vents.** Abans de canviar un fitxer, el vent en guarda una còpia durant uns dies. Pot recuperar l'original o explicar què ha canviat sense refiar-se de la memòria. Els fitxers amb claus no es copien mai.
- **Quan fa una web, el vent la veu sencera en mida de mòbil,** també la part de baix, sense repetir la mateixa captura.
- **Al mòbil, amb la lletra gran,** Avui, Projectes, Fons del xat, Paleta i Explora ja no tallen ni parteixen els textos.
- **Connexions més endreçades al mòbil:** a Calendari, Gmail i Resum del matí els botons ja no toquen els camps i es veu quin és el principal.

## v2.1.70 - 2026-12-27 - Els Vents ho diuen clar a l'escriptori

- **Als Vents de l'escriptori, si una pàgina no es pot carregar ho diu igual a tot arreu,** amb un botó per tornar-ho a provar. Automatitzacions ja no diu que el resum del matí està desactivat quan no ho sap.
- **Grafs i GitHub, més endreçats a l'escriptori:** els camps i els botons ja no queden partits ni tallats.
- **En instal·lacions noves, cada model fa servir la seva temperatura.** Gregal ja no n'imposa cap per al xat ni per al codi. La configuració que ja tens no canvia.

## v2.1.69 - 2026-12-26 - Menys passos perduts i pàgines que diuen què passa

- **Menys passos en les feines llargues.** L'agent actualitza la llista de tasques alhora que continua treballant, en lloc de gastar-hi un pas sencer.
- **A l'escriptori, sense connexió, cada pàgina ho diu.** Agents, Memòria, Canvis, Coneixement, Backlog, Kanban i Documents ja no es queden a mig carregar ni semblen buits.
- **Al mòbil, Feines i Projectes** ensenyen els errors de càrrega com la resta de pantalles, amb un botó per tornar-ho a provar.

## v2.1.68 - 2026-12-26 - Vents amb el mateix nom i aspectes diferents

- **Vents amb el mateix nom.** A Android i al web pots crear dos vents que es diguin igual. Cada vent conserva el seu color, la seva forma i les seves converses quan edites l’altre.
- **Aspecte al web.** Tria el color i la forma des del perfil i mira com queda el Pelut abans de desar els canvis.

## v2.1.67 - 2026-12-26 - Sense connexió, tot al seu lloc

- **Al mòbil, sense connexió ja no sembla que ho hagis perdut tot.** Xats, Vents, Converses, Notes, Desat, Docs i Projectes diuen que no s'arriba al servidor en lloc de «Encara no tens…», i es tornen a carregar sols quan torna.
- **Els errors de xarxa surten en català clar** a Activitat i Automatitzacions, sense adreces ni missatges tècnics.
- **A l'escriptori, «Avui» ja no es queda en blanc** ni Notes a «Carregant…» si falla la connexió: ho diuen i hi ha un botó per tornar-ho a provar.
- **Al mòbil, la salutació és la mateixa** a l'inici i a «Avui».

## v2.1.66 - 2026-12-26 - El Pelut canvia de color i es mou amb més naturalitat

- **Gregal Vents per a Android.** Ara el color escollit tenyeix el pelatge del minairó. Les sis formes i les opcions d’ulls i boca es distingeixen a l’editor, al perfil i al xat. Les cares personalitzades es dibuixen amb textura de pèl.
- **Moviments més suaus.** El Pelut respira i fa pauses entre gestos. Quan treballa, assenteix suaument. Les cares personalitzades mouen la boca de forma gradual quan parlen.

## v2.1.65 - 2026-12-26 - Feines que acaben i menys permisos

- **Una feina acabada ja no es queda bloquejada per una prova antiga.** Si una prova falla i després passa, compta encara que l'ordre estigui escrita diferent. Si no ha tornat a passar, el vent rep un sol avís i la seva resposta t'arriba.
- **Menys permisos per netejar.** Si un vent esborra la seva carpeta de proves i l'escriu en una variable, ja no pregunta. Si no es pot saber què s'esborrarà, continua preguntant.
- **Un forat tancat:** `rm -rf "$tmp"/…` amb una variable buida ja no es confon amb la carpeta temporal i demana permís.
- **Les cerques tornen camins que s'obren** quan busquen fora de la carpeta de treball.
- **Els vents veuen les subcarpetes del projecte** quan comencen, i ja no donen per fet que els fitxers de l'arrel són tots.
- **A Windows, els vents saben que les ordres van amb Git Bash** i no proven sintaxi de cmd.
- **Els interessos dels vents es llegeixen millor** a «Ajusta Avui»: plegats al final, cada tema en una targeta i amb botons clars, a l'escriptori i al mòbil.
- **La previsió del temps, més clara:** cada dia en una fila amb la seva icona, les hores sense fons i la pluja només quan n'hi pot haver.

## v2.1.64 - 2026-12-26 - Vents amb iniciativa i previsió del temps ampliada

- **Els vents et coneixen millor.** A partir de les converses poden fer una pregunta puntual, seguir interessos i escriure quan hi ha una novetat útil amb font. A Avui pots editar o oblidar temes, ampliar la cerca i limitar els missatges entre tots els vents o desactivar-los.
- **El temps a Avui.** Desplega les pròximes dotze hores i set dies amb sensació tèrmica, pluja, vent, ratxes i índex UV.

## v2.1.63 - 2026-12-26 - Els vents recorden el que fan

- **Els vents recorden què han fet.** En el missatge següent ja saben quins fitxers han canviat i què hi deia abans: «torna-ho a deixar com estava» funciona sense tornar-ho a buscar tot.
- **La resposta del vent arriba tal com l'ha escrita.** Ja no se substitueix una feina acabada per «encara falta comprovar el canvi». «No publiquis» i «només en local» es continuen respectant.
- **Buscar fitxers ja no es queda penjat.** Una cerca massa gran s'atura als 30 segons i ho diu.
- **A Windows, els programes que escriu l'agent troben els fitxers.** Gregal canviava els camins `C:/…` dins del codi i el feia fallar a la primera.
- **L'escriptori cap en una finestra petita:** Models, Biblioteca, Agents i Grafs, i el tauler lateral ja no estreny la pantalla.
- **La cerca (Ctrl+K) dels Vents troba converses,** i ja no hi surt cap conversa en blanc.

## v2.1.62 - 2026-12-26 - Ajunta vents encara que tinguin la memòria plena

- **Posa ordre** permet ajuntar dos vents encara que la suma de les seves notes superi la capacitat de memòria o de coneixement. Elimina les notes repetides i prioritza les més recents de tots dos vents quan falta espai.
- La biblioteca conserva els dos originals sencers. El web i Gregal Vents per a Android expliquen la compactació abans de confirmar la fusió.

## v2.1.61 - 2026-12-26 - Cada pantalla, repassada

- **Avui, al mòbil:** cada targeta torna a dir quin vent parla i des de quan espera; un ofici llarg ja no ho tapa.
- **«A prop teu», més curt a l'escriptori:** primer et demana on ets i la resta d'opcions surten després.
- **Pantalles repassades una per una:** Agents, Equip, Coneixement, Biblioteca i Configuració a l'escriptori; Activitat i Configuració al mòbil. Sense etiquetes buides, textos repetits ni icones que no toquen.
- **Una ordre dins d'una altra demana el mateix permís.** Aturar processos o reiniciar amb `xargs`, `$(…)` o dins d'un `if` ja no passa sense preguntar; les consultes continuen sense demanar res.
- **L'actualitzador del servidor Linux** ja no descarta una versió bona si la comprova just quan el procés arrenca.

## v2.1.60 - 2026-12-25 - La reserva entra quan s'acaba el saldo

- **El model de reserva també entra quan s'acaba el saldo.** Si el compte del proveïdor es queda sense saldo o quota i la reserva és d'un altre compte, el torn continua amb la reserva. Si no n'hi ha, el missatge diu què passa i, al mòbil, on canviar de model.

## v2.1.59 - 2026-12-25 - Consultar no demana permís

- **Menys permisos falsos.** Buscar paraules com «restart» o «shutdown» en un registre, o consultar l'estat d'un servei, ja no demana permís: només es llegeix. Reiniciar, aturar o esborrar continua demanant-lo.

## v2.1.58 - 2026-12-25 - Provar una web ja no t'obre el correu

- **Un vent que prova una web ja no t'obre el correu.** Si un formulari o un enllaç de la web crida una altra app (correu, telèfon…), el navegador de l'agent no la llança i el vent sap què hauria passat.
- **Pantalles més netes a Android:** Automatitzacions, Tasques programades, Backlog, Office, Grafs i Retro, sense comptadors a zero ni títols repetits.
- **Escriptori alineat:** Agents no es mou en canviar de pestanya, la barra de Grafs cap en una línia i Drassana i GitHub segueixen la mateixa graella.

## v2.1.57 - 2026-12-25 - Les apps que et fan els vents desen de debò

- **Les apps publicades desen de debò.** El que hi escrius es queda al teu dispositiu i hi és quan tornes, tant a l’enllaç publicat com a la vista prèvia. La web continua aïllada de Gregal i cada visitant només veu les seves dades.
- **Persistent encerta més quan ha acabat.** El revisor veu el resultat de les proves que fa el treballador, i una captura esborrada ja no li fa repetir la feina.
- **El perfil d'un vent, més net** a l'ordinador i al mòbil: el que ha fet és en una sola pestanya, amb les icones de l'app, i la finestra no canvia de mida.
- La versió de Gregal Vents puja sola amb cada release i es comprova.

## v2.1.56 - 2026-12-25 - Vents més nets, Codi per projectes i Persistent que millora sol

- Persistent: quan la feina ja compleix el que has demanat, la continua millorant mentre els canvis es notin. Compara cada intent amb la millor versió, es queda la bona i acaba quan dos retocs seguits no aporten res.
- Persistent: el formulari demana què vols, sobre què i quanta estona. La resta és a «Més opcions», també a Android.
- Persistent fa servir el nivell de permisos que tens triat i espera si el model es reinicia a mitja feina.
- Escriptori: Programat, Agents, Equip, Backlog, Kanban, Connectors, GitHub, Grafs, Coneixement, Memòria i els panells de Canvis i Navegador, més nets, amb textos clars i sense res tallat en finestres estretes.
- Android: tots els menús d'opcions surten de baix, curts i amb la mateixa forma.
- Android, mode Codi: la portada és la llista de projectes amb els seus xats, i el que escrius a baix comença una conversa nova al projecte obert. El menú lateral només hi porta converses, projectes i GitHub.
- Android: la portada dels Vents ensenya només el que cal ara: la pregunta que t'espera, qui treballa i el dia en tres línies.
- Android: Xats comença per qui t'espera i qui treballa. La barra de baix passa a tres llocs (Gregal, Xats i Vents) i les feines queden al menú lateral.
- Android: Projectes, Automatitzacions, Notes, Docs i la configuració, més nets i amb els mateixos colors.
- Escriptori: les Automatitzacions i les Comparticions s’obren dins dels Vents, les icones de Docs es veuen bé amb el tema fosc i la guia «Què pot fer Gregal» fa servir les icones de l’app.
- Android: la configuració té una sola alineació, sense títols repetits ni pàgines a les quals no s’arribava. La guia fa servir les icones de l’app i una nota oberta diu el títol un sol cop.
- Persistent ja no s’encalla perquè un script d’un sol ús falli, a l’ordinador li falti una eina o l’última ordre no fos una lectura. Les proves del projecte sí que han de passar.
- Persistent, en un projecte, acaba quan la feina està bé: no hi afegeix més proves, opcions o documentació de les que has demanat.
- Persistent no dona per bona una pàgina amb dades inventades d’un negoci real, com un horari o una altitud.
- Un vent recorda tota la conversa quan el model hi té lloc. Abans només en llegia els últims 24 missatges.
- Dues tasques programades al mateix segon ja no es sobreescriuen, i una de diària acabada de crear espera la seva hora en comptes de córrer de seguida.

## v2.1.55 - 2026-12-25 - Webs, apps i jocs més acabats

- Webs, apps i jocs: els vents pensen la feina abans de fer-la, l’obren amb contingut d’exemple que diuen que és inventat i hi posen fotos lliures que trien ells.
- Demanar «fes-me un minigolf» o «una calculadora d’hipoteques» rep el mateix tracte que demanar un joc o una app. Abans depenia de les paraules del missatge.
- Una carpeta acabada de crear ja no es confon amb un projecte existent, i el vent hi construeix de zero en lloc de canviar-hi el mínim.
- Si el model escriu malament una crida d’eina, el vent la repeteix. Abans s’aturava a mitja feina i ensenyava codi intern com a resposta.
- Les captures d’ordinador diuen quant queda fora de la pantalla, com ja feien les de mòbil, i el vent en té unes quantes a la vista alhora.
- Els vents segueixen el nivell de raonament que tries a l’app.
- Un sol model per als vents: el que tries fa també la feina de fons (ofertes, records, suggeriments, notes i documents). Abans aquesta part feia servir el model de Codi.
- Els vents tornen a tenir iniciativa: programen ells mateixos el seguiment de les coses importants amb data i avisen d’un xoc d’horaris, un termini o un error encara que no ho preguntis.
- Cada conversa porta un títol que diu de què va, també a Codi. Abans era la primera frase que escrivies, retallada: «Hola» o mitja petició.
- Les fotos que envies es veuen en miniatura, sense el camí del fitxer: ni al xat, ni al títol de la conversa, ni al camp d’escriure del web.
- Els avisos d’una conversa de Codi es veuen a la seva fila i a «No llegits», i desapareixen en obrir-la o esborrar-la. Abans comptaven com a missatges de Gregal i no es podien trobar.
- Quan un vent prova la web o l’app que acaba de fer en aquella feina, ja no demana permís per clicar «Elimina» o «Llista de la compra». A la resta de llocs ho continua demanant.
- Un vent amb un model lent ja no es talla als 15 minuts si continua avançant. Abans podia entregar un joc o una app a mitges.
- Cercar imatges ja no falla com si l’eina no existís, i les feines que passen a segon pla conserven els passos fets.

## v2.1.54 - 2026-12-24 - Un sol model per a tota la feina

- Un sol model: el que tries fa tota la feina. El revisor, el raonament, els subagents, els resums i el model de reserva ja no n’activen cap altre. Les imatges i la veu conserven el seu.
- El selector de model és més senzill: desapareixen els rols a la web, a l’escriptori i a Android. Triar un model substitueix les tries que hi havia per a altres rols.
- Si el model triat deixa d’estar disponible, Gregal ho diu i s’atura, en lloc de respondre amb un altre.
- També a Telegram, al terminal i amb `--model`. Al terminal, triar un model des del menú el desa a tots els rols de text de la configuració.
- Encàrrecs: aturar o eliminar una tasca que esperava un permís retira la petició. Abans continuava a la llista i aprovar-la no feia res.
- Encàrrecs: reprendre i eliminar la mateixa tasca des de dos aparells alhora ja no la fa reaparèixer ni n’esborra una que treballa.
- Android: si no es pot eliminar un encàrrec per falta de connexió, la targeta torna al moment. Un d’eliminat ja no reapareix uns segons.

## v2.1.53 - 2026-12-23 - Elimina els encàrrecs que no vols reprendre

- Android: els encàrrecs que ja no treballen (aturats, en pausa o fallits) es poden eliminar per sempre amb la × de la targeta, al costat de «Reprèn». Un que encara treballa s’atura primer. La conversa i els fitxers es conserven.

## v2.1.52 - 2026-12-23 - Els vents recorden millor i mantenen el caràcter

- Els vents poden corregir la seva memòria: si els dius que alguna cosa ha canviat o que l’oblidin, ho fan al moment i t’ho confirmen.
- Una dada nova substitueix totes les que contradiu o repeteix. Si dues notes no quadren i importa, el vent t’ho pregunta.
- Quan la memòria creix, s’endreça sola en segon pla: fusiona repeticions, treu el que ja ha passat i en guarda la versió anterior. Abans es perdien les notes més antigues.
- Es tornen a recordar els fets curts, com un nom o «té dos gats», que abans es descartaven.
- Els vents recuperen veu pròpia: caràcter, criteri i més tacte quan expliques com estàs.
- Les feines llargues del xat tornen a tenir marge per acabar. Si no s’acaben, el vent diu què ha fet i què falta.

## v2.1.51 - 2026-12-23 - Vents respon directament i amb menys passos

- La resposta del model arriba tal com s’escriu. Desapareixen els revisors automàtics de cites i xifres que la retenien o la canviaven, i les regles que forçaven respostes com «Desconegut».
- La memòria i les notes d’un vent es presenten com a dades del passat que poden haver caducat. Quan aprèn una dada nova, substitueix la que contradiu.
- Els encàrrecs ja no repeteixen comprovacions per sistema: només hi tornen si una prova ha fallat i encara no passa. Si escrius mentre un vent treballa, et respon al moment.
- Menys permisos per a comprovacions inofensives, com un script curt de Node o Python.
- Vents llegeix directament els fitxers rellevants del projecte i agrupa lectures independents. Una carpeta amb fitxers ja no es presenta com a buida.
- Escriptori: capçalera a la mateixa alçada a tots els espais i sense noms repetits, cares alineades amb el nom, targetes de Feina a tota l’amplada i un sol estil de botó d’enviar.
- El banc de proves de Vents compara versions i OpenCode en les mateixes condicions, amb casos triats a l’atzar i perfils amb memòria antiga.

## v2.1.50 - 2026-12-23 - Vents respecta millor l’abast de la feina

- Vents distingeix millor les consultes dels canvis demanats i aprofita el projecte existent encara que sigui a la carpeta principal.
- Els encàrrecs prioritzen comprovacions proporcionals amb les eines disponibles. Es mantenen els permisos per instal·lar i publicar.
- 120 escenaris nous per comprovar el format de la resposta, els canvis als fitxers i el seguiment d’instruccions.

## v2.1.49 - 2026-12-23 - Vents amb torns acotats i verificació compartida

- El xat tanca el torn amb una resposta parcial quan esgota el pressupost. La conversa no es converteix en un encàrrec per haver consumit els passos.
- Les esperes al xat retornen el control sense matar el procés. Es detecten consultes repetides sense novetats i es conserva el progrés dels encàrrecs.
- Una sola oportunitat per corregir afirmacions sense prou evidència. Els avisos pendents passen a l’historial de progrés quan arriba el resultat.

## v2.1.48 - 2026-12-23 - Vents amb més autonomia i menys regles específiques

- Vents interpreta les peticions amb instruccions comunes i conserva el context en traduccions i correccions.
- El model tria les eines disponibles. La comprovació de fonts parteix de les cerques i les pàgines llegides, sense regles per tema o organisme.
- Els esborranys mantenen les instruccions originals de l’usuari sense afegir límits arbitraris de llargada.

## v2.1.47 - 2026-12-23 - Vents manté el fil i verifica millor les tasques

- Vents manté millor el fil quan corregeixes dades o canvies les instruccions i respecta millor el format demanat.
- Reconeix comprovacions de fitxers i proves silencioses de Python i JavaScript, i recorda les proves que encara fallen.
- Millora les cerques en webs oficials i evita repetir fotos quan en mostra els crèdits.

## v2.1.46 - 2026-12-22 - Vents respon millor les preguntes quotidianes

- Vents separa l’idioma dels exemples del de la conversa, concreta l’estalvi en comparar ofertes i centra les consultes de partits en el rival i l’horari.
- El verificador reconeix les dates amb punts dels calendaris esportius.
- La comprovació prèvia a la pujada revisa el conjunt dels canvis del PR.

## v2.1.45 - 2026-12-22 - Vents amb gestos i recuperació del xat

- Vents permet canviar entre Inici, Vents, Xats i Feines lliscant el dit. Llisca cap a la dreta dins d’una conversa per tornar enrere.
- Els missatges pendents es tornen a intentar en obrir l’app o escriure. També pots tornar-ho a provar des del xat.
- Gregal distingeix millor les ordres llargues, torna a revisar proves fallides i conserva la feina pendent de verificació. El servidor dona temps als torns actius per acabar abans de reiniciar-se.

## v2.1.44 - 2026-12-22 - Vents manté l’idioma i tria imatges més pertinents

- Vents manté l’idioma de l’app en les respostes curtes, les cerques i els grups. Si demanes un altre idioma, el recorda dins del fil.
- Les fotos del xat es busquen en més fonts, prioritzant les oficials i especialitzades. Quan el model admet visió, comprova la imatge. Si no és prou rellevant, el xat la descarta.

## v2.1.43 - 2026-12-22 - Vents recupera respostes tardanes i verifica millor les citacions

- Si es talla la connexió, Vents torna a buscar la resposta quan obres el xat individual. Amb «Torna a comprovar-ho» pots consultar el fil sense reenviar el missatge.
- En verificar una dada, Gregal distingeix el número de la citació de les xifres de la resposta quan la referència coincideix amb l’enllaç de la font.

## v2.1.42 - 2026-12-22 - Vents amb pastilles opaques i el fons del xat visible

- A l’inici i al xat de Vents, les pastilles de dalt i de baix són opaques. Al voltant de l’avatar i del camp d’escriptura es veu el fons que has triat, tant en tema clar com en fosc.

## v2.1.41 - 2026-12-22 - Vents reprèn la lectura del xat

- En obrir un xat de Vents o un grup, pots reprendre la lectura on la vas deixar. Si eres al final, veuràs el començament de l’última resposta.
- Quan toques una notificació amb un missatge concret, el xat t’hi porta directament, fins i tot si forma part d’un debat plegat.

## v2.1.40 - 2026-12-22 - Vents amb Dots, activitat integrada i debat en equip

- Vents estrena una òrbita animada per triar assistent, controls translúcids i el tema Dots en clar i fosc.
- Al xat, cada intervenció mostra qui parla. L’activitat indica què fa el vent i permet desplegar els passos sense sortir del fil.
- Quan demanes un debat, els vents llegeixen les aportacions anteriors abans de respondre. Les consultes habituals mantenen el treball en paral·lel.

## v2.1.39 - 2026-12-21 - Vents amb nova navegació, xats i seguiment de feines

- **Portada i navegació.** La pestanya activa es distingeix amb un fons arrodonit. La portada identifica qui treballa i dona prioritat a les peticions que esperen resposta.
- **Feines.** Desplega una feina per veure els participants, el detall disponible, els fitxers i el fil. Les transicions respecten la preferència de moviment reduït.
- **Xats.** Més contrast en mode fosc, botons de resposta més fàcils de tocar i cerca per títol o detall a les converses de cada vent.
- **Raonament.** Mantén premuda la bombeta per triar els nivells que vols recórrer amb cada toc. Cada conversa recorda el nivell de cada model.
- **Distribució.** Actualització de la dependència de compilació `plist` de l’aplicació d’escriptori. Aquesta versió inclou els canvis de la 2.1.38, que no es va arribar a publicar.

## v2.1.38 - 2026-12-21 - Vents amb nova navegació, xats i seguiment de feines

- **Portada i navegació.** La pestanya activa es distingeix amb un fons arrodonit. La portada identifica qui treballa i dona prioritat a les peticions que esperen resposta.
- **Feines.** Desplega una feina per veure els participants, el detall disponible, els fitxers i el fil. Les transicions respecten la preferència de moviment reduït.
- **Xats.** Més contrast en mode fosc, botons de resposta més fàcils de tocar i cerca per títol o detall a les converses de cada vent.
- **Raonament.** Mantén premuda la bombeta per triar els nivells que vols recórrer amb cada toc. Cada conversa recorda el nivell de cada model.

## v2.1.37 - 2026-12-21 - Vents amb control de raonament en un toc

- **Raonament amb un toc.** La bombeta del xat de Vents ara és un botó sense text fix. Cada toc passa al següent nivell admès pel model i en mostra el nom un instant. La bombeta s’omple progressivament i torna al primer nivell després de l’últim.

## v2.1.36 - 2026-12-21 - Vents amb bombeta de raonament progressiva

- **Raonament a Vents per a Android.** La bombeta del xat mostra més llum i més raigs quan apuges el nivell de raonament. Toca-la per triar entre els nivells que admet el model.

## v2.1.35 - 2026-12-20 - Nova icona i fons continu a la portada de Vents

- **Nova icona de Vents a Android.** El símbol blau destaca sobre un degradat fosc de color indi.
- **Portada sense franges.** La capçalera i el contingut d’Inici comparteixen el mateix fons, tant amb el tema clar com amb el fosc.

## v2.1.34 - 2026-12-20 - Vents amb selector de raonament i camp d’escriptura flotant

- **Raonament per conversa.** Quan escrius en un xat individual de Vents, al costat del model pots triar el nivell de raonament que admet. El mòbil recorda la tria per compte i conversa. Amb «Per defecte» es recupera la selecció automàtica del model. Cal tenir el servidor actualitzat.
- **Camp d’escriptura flotant.** Als xats individuals i de grup, els missatges passen per sota del camp quan desplaces el fil. En arribar al final, l’últim missatge queda per damunt del camp.

## v2.1.33 - 2026-12-20 - Vents amb controls flotants i activitat al xat

- **Més espai al xat d’Android.** Quan desplaces la conversa, els missatges passen per sota dels controls flotants. Amb el teclat obert, la benvinguda ocupa menys espai.
- **Portada de Vents.** El llapis obre una conversa nova. Pots reprendre els xats recents, consultar la feina en curs i començar amb una de les idees suggerides. El visor de l’ordinador continua al menú del xat.
- **Passos i resultats.** Desplega l’activitat per veure què s’ha completat, què està en curs i què ha fallat. Les comparatives donen més espai a les descripcions i permeten consultar les fonts pel nom i el domini.

## v2.1.32 - 2026-12-20 - Elimina converses de Vents des del mòbil

- **Elimina converses des del mòbil.** A Vents pots eliminar un fil del servidor, també si és l’actiu. Abans d’esborrar-lo, l’app et mostra quina conversa has triat i demana confirmació. Si el vent encara respon, cal esperar que acabi.

## v2.1.31 - 2026-12-20 - Vents amb torns recuperables i permisos més precisos

- **El xat de l’avís.** Android aprofita la descàrrega en curs quan toques una notificació de seguida. Si la resposta arriba en directe amb l’app en segon pla, desa una vista prèvia del fil. En obrir-la, pots llegir-la mentre es connecta al servidor.
- **Torns recuperables.** Quan es talla la connexió, Vents comprova si el servidor ja ha desat la resposta abans de proposar un altre enviament. Pots redirigir una espera i reprendre una feina des del darrer punt segur.
- **Menys repeticions.** Si es repeteixen els mateixos passos amb els mateixos resultats, el vent prova de canviar d’estratègia i, si continua encallat, deixa l’encàrrec en pausa. Comprova els passos disponibles abans de fer més peticions al model.
- **Permisos concrets.** Cada aprovació queda vinculada a l’acció, el compte i el fil corresponents. Quan hi ha més d’una decisió pendent, el vent conserva les respostes anteriors i torna a comprovar els permisos abans d’actuar.
- **Feina al web i al mòbil.** El tauler distingeix una pausa d’un error, explica si s’ha arribat al límit o si cal una decisió i obre la conversa de l’encàrrec.

## v2.1.30 - 2026-12-20 - Un inici més clar i permisos més entenedors a Vents

- **Inici de Vents.** Les peticions pendents apareixen sota la salutació. Continua mostra fins a dues converses i Idees i especialistes agrupa les dreceres quan hi ha activitat.
- **Permisos i activitat.** Botons específics per eliminar, instal·lar, baixar i publicar. El menú diferencia el manteniment puntual de l’autonomia de cada Vent. Resums de passos més breus i indicador mentre es recupera el missatge d’un avís.

## v2.1.29 - 2026-12-20 - Xats a punt en obrir els avisos de Vents

- **Avisos de Vents a Android.** Quan arriba un avís amb el fil i el missatge identificats, el mòbil prova de descarregar els missatges recents en segon pla. Si ja els té quan toques l’avís, els mostra mentre actualitza la conversa. La còpia temporal queda separada per compte i fil.
- **Processos en segon pla.** Si un procés continua en marxa després de l’espera, Gregal rep indicacions per comprovar si el servei ja respon o si la feina s’ha encallat abans de tornar a esperar.

## v2.1.28 - 2026-12-19 - Gregal Vents, xats i manteniment del PC

- Gregal Vents obre el xat principal i agrupa la navegació en Gregal, Vents, Xats i Feines. Projectes continua al menú.
- El xat mostra el Vent i el seu estat a la capçalera. Pots consultar un especialista i tornar la proposta a Gregal com a esborrany.
- Les decisions transmeses no es tornen a demanar en refrescar la llista. En tocar un avís, primer es carreguen els missatges recents i es reintenta la lectura si falta la resposta. Els avisos respecten el fil de la conversa i els bloquejats es poden reprendre des de Feines durant la sessió.
- Els administradors amb poders de servidor poden autoritzar un encàrrec de manteniment del PC des del xat. Les operacions sensibles conserven les seves confirmacions.

## v2.1.27 - 2026-12-19 - Vents que diuen què fan

### Vents que diuen què fan i a qui cal preguntar

- **«X en sap més de…» té sentit:** ara qui ho faria millor ho decideix el model del vent llegint la conversa, amb la mateixa caché que el torn següent i una sola pregunta al final. Abans hi bastava una paraula en comú: sota un pa de fajol amb ou sortia «Lluerna en sap més d'estadística i regressions» perquè «estaria» començava com «estadística». Si el model falla, es torna a la tria per paraules, que ja no confon arrels curtes.
- **En passar a segon pla, el vent diu què farà:** el pas en marxa i els següents del seu checklist («Ara: compilar l'APK. Després: provar-la a l'emulador i enviar-te-la»), o el que deia que feia. Abans era sempre «Pots tancar l'app, segueixo treballant-hi en segon pla».

### Figures de notebook

- **Estil de la casa:** els kernels que engega el Gregal fan servir un `matplotlibrc` propi: figures 16:9 a mida de diapositiva, marc i graella discrets i una paleta categòrica en un ordre que es distingeix amb daltonisme. Si ja tens un `matplotlibrc` (o `MATPLOTLIBRC`), es respecta; un a la carpeta del notebook o `plt.style.use` guanyen.
- **Regles de figures** a la skill `data-science` i a l'eina: títol amb la conclusió, unitats, incertesa, el mateix color per a la mateixa entitat, etiquetes directes, cap eix doble.

## v2.1.26 - 2026-12-19 - Escriptori més lleuger

### Escriptori més lleuger: canviar de Codi a Vents i saber on ets

- **Canviar de Codi a Vents és immediat:** la pàgina nova surt tan bon punt pinta, amb un fos curt. Abans la pantalla vella es quedava quieta fins a mig segon i després lliscava.
- **Un sol selector Vents | Codi,** al mateix lloc de la capçalera als dos espais. Fora les sis rajoles de la barra lateral; Estudi, Docs, Notícies i Persistent són al botó d'espais.
- **On treballes, sempre a la vista:** al costat del selector, «Aquest ordinador» o el nom del servidor; amb un clic hi canvies o connectes un servidor nou. Abans només era a Configuració.
- **Barra esquerra i lateral dret, sempre a mà:** a Vents el botó del lateral dret hi és a totes les pàgines (sense res obert encara, obre l'ordinador de Gregal).
- **Connectat a un servidor,** l'escriptori llegeix la seva còpia de la web un sol cop en lloc de tornar-la a llegir del disc a cada canvi d'espai.

## v2.1.25 - 2026-12-19 - Notebooks de Jupyter

### Notebooks de Jupyter

- **Eina `notebook`:** l'agent crea, edita i executa notebooks `.ipynb` cel·la a cel·la sobre un kernel viu que conserva les variables. Veu les figures que genera, rep els errors sense colors de terminal i els outputs llargs retallats, i una cel·la que falla atura les següents com «Run All».
- **El mateix kernel que VS Code:** el Gregal engega un Jupyter Server per projecte amb uv (només a 127.0.0.1, token aleatori) o es connecta al de `jupyter.url`. `op: server` diu on és el token per connectar-hi VS Code («Existing Jupyter Server») i compartir el kernel del mateix fitxer. Amb `pyproject.toml` el kernel fa servir l'entorn del projecte; sense, porta pandas, numpy, scipy i matplotlib.
- **Sense trepitjar ningú:** el notebook es desa com el desa Jupyter (un fitxer sense canvis queda idèntic), passa pel journal de `/rewind`, i si VS Code el desa mentre corren les cel·les, els outputs nous només van a les cel·les que no han canviat.
- **Permisos:** llegir passa sol; editar és com `edit`; executar és com una ordre de shell i pregunta (fora del mode autònom o de `permissions.tools.notebook: allow`). Amb el sandbox de la shell actiu no s'executen cel·les.
- `read` d'un `.ipynb` torna les cel·les i els outputs resumits en lloc del JSON, i `write`, `edit` i `patch` refusen editar notebooks com a text.

## v2.1.24 - 2026-12-18 - Menú lateral i configuració més senzills al mòbil

### Menú lateral i configuració més senzills al mòbil

- **Menú lateral:** «Nova conversa» és un botó; a la vista només el que es fa servir cada dia (Inici, Avui, Feina, Automatitzacions, Desat), i la resta (Docs, Notes, Webs, Explora, Codi, enviar-te un fitxer, GitHub) sota «Més», plegat.
- **Tasca persistent a la vista:** una targeta al menú obre directament la feina persistent (feina llarga al servidor, per rondes, fins que està feta); abans només era al menú «+» del compositor.
- **Tu i la configuració, en una fila** al peu del menú, i l'interruptor «Treballa sol» passa a Configuració, on hi ha la resta de preferències de Gregal.

## v2.1.23 - 2026-12-18 - Converses més netes a l'escriptori i al mòbil

### Converses més netes a l'escriptori, al web i al mòbil

- **Text més tranquil:** les respostes es veuen en gris clar a 15 px en lloc de blanc gairebé pur a 16 px, amb línies més curtes (unes 70 lletres) i el negre una mica més clar que el text perquè destaqui.
- **Codi dins el text** més discret, sense el requadre que cridava.
- **Copia, desa i comparteix** surten sota la resposta, i només sota l'últim missatge de cada torn; abans es posaven damunt de les primeres paraules.
- **Permisos:** quan arriba la resposta, l'avís «Espero el teu permís…» es plega com a nota de seguiment i el resum de la feina passa a la resposta; abans es llegia com si fos l'inici de la resposta.
- **Mòbil, targetes:** totes les targetes (recepta, pla, comparació, xifres) tenen el mateix marc i, a dalt, de quin tipus són amb una icona; els títols, a la mateixa mida.
- **Mòbil, esborranys:** quan el vent t'escriu un correu o un missatge, surt en una targeta «Correu» o «Missatge» amb el destinatari i l'assumpte a part, i Copia i Comparteix a dalt.
- **Mòbil, la teva bombolla** amb un to suau del blau de la marca en lloc del gris.

## v2.1.22 - 2026-12-18 - Vents més fiables i converses més netes

### Vents: respostes més fiables i converses més netes

- **Correu i calendari:** un vent ja no pot dir què tens a la bústia o a l'agenda sense haver-ho mirat en aquell mateix torn. Si ho intenta, ho torna a fer mirant-ho; si no pot, diu que no ho ha comprovat.
- **Preguntes, no encàrrecs:** «És possible…?» es contesta al xat en lloc d'engegar una feina en segon pla. Una pregunta enviada mentre el vent treballa rep una resposta honesta i la feina la contesta primer.
- **Errors entenedors:** quan un encàrrec falla es diu per què en una frase, sense adreces ni JSON del proveïdor. Es corregeix el 400 («missing field content») que tombava encàrrecs llargs amb alguns servidors.
- **Sense text que no toca:** fora els «Ho busco.» enganxats al davant de les respostes, les marques «(res)» i «(no res)», l'etiqueta «Prep: …» dels avisos de cites, l'avís de límit repetit i els informes que començaven en minúscula.
- **Memòria:** el vent només recorda el que tu li dius de tu i que duri, no un resum de cada conversa ni el que ell mateix havia dit.
- **Fotos:** ja no surt la foto d'una altra cosa amb el mateix nom (un míssil per a un model d'IA).
- **Mòbil:** el vent dona enllaços en lloc de camins del servidor o ordres per executar.
- **Com es veuen les converses:** les notes de seguiment es pleguen en una línia també a l'escriptori i al web; les opcions de resposta surten bé encara que el model les escrigui en JSON, amb enllaços o entre claudàtors; les propostes de desar en diverses línies i les targetes trencades ja no es veuen en cru a l'app.

## v2.1.21 - 2026-12-18 - Estudi de disseny, molt més complet

### Estudi de disseny, més a prop d'un editor complet

- **Contorn i ombra** a formes i fotos, i formes només amb contorn. Surten igual al PNG, al PDF i al PowerPoint.
- **Text:** subratllat, majúscules i fons de color darrere de cada línia.
- **Guies intel·ligents:** en moure un element s'alinea amb les vores i el centre dels altres, no només amb la pàgina.
- **Agrupar** (Ctrl+G) i desagrupar (Ctrl+Maj+G): un clic selecciona tot el grup, doble clic n'edita un membre.
- **Copiar l'estil** d'un element i enganxar-lo a un altre (Ctrl+Alt+C / Ctrl+Alt+V).
- **Text en corba:** una línia que segueix un arc, cap amunt o cap avall; el marc creix sol perquè la lletra no s'encongeixi.
- **Codis QR** fets a l'ordinador mateix, sense enviar res enlloc (fins a 213 caràcters).
- **Fotos:** desenfocament. **Contorns** amb línia discontínua.
- **Els meus colors:** desa els colors que fas servir i els tens a mà a cada tria de color.
- **Taules i gràfics** (barres i circular) a partir de files escrites o enganxades d'un full de càlcul: es creen amb textos i formes normals, agrupats i editables.
- **Mirall** horitzontal i vertical per a formes, il·lustracions i fotos.
- **Guies de composició:** terços i marges sobre el paper, que no surten a l'exportació.
- **Alt i arrossega** per endur-te una còpia d'un element o d'una selecció; Ctrl mentre arrossegues desactiva l'imant.
- **Text:** alineació a dalt, al mig o a baix del marc, i llistes amb punts.
- **Tipografies del teu ordinador:** a més de les incloses, pots triar qualsevol família instal·lada (a l'app d'escriptori i als navegadors que ho permeten). Si el disseny s'obre on no hi és, es veu amb la tipografia inclosa més propera.
- **Comptagotes:** agafa un color de qualsevol punt de la pantalla (als navegadors que ho permeten i a l'app d'escriptori).
- **21 formes noves** (polígons, fletxa doble, vist, aspa, etiqueta, bandera, corona, casa, sobre, persona, muntanya, flama…) i **estils ràpids de text**: net, ombra, contorn i relleu amb un clic.
- **Dreceres:** T, R, C i L afegeixen text, rectangle, cercle i línia, i la tecla ? (o el botó del teclat) obre la llista de totes les dreceres.

- **Estudi de disseny:** una nansa sobre l'element seleccionat per girar-lo arrossegant; s'atura sola als quarts de volta i amb Maj va de 15° en 15°.

## v2.1.20 - 2026-12-18 - Els documents exportats, en el seu idioma

- **Word i PowerPoint:** un document escrit en anglès o en castellà ja no surt marcat com a català; el corrector d'Office no el subratlla tot. L'idioma es dedueix del text.
- Fora les últimes declaracions que no llegia ningú (Android i web). Cap canvi de comportament.

## v2.1.19 - 2026-12-18 - Docs i Estudi més complets, i el codi endreçat

### Docs i Estudi de disseny

- **Estudi:** cinc formats nous (A5, miniatura de vídeo, imatge d'enllaç, capçalera, targeta de visita), capa al davant o al fons de tot d'un sol gest (Ctrl+Maj+] / [), Ctrl+B i Ctrl+I al text, i un missatge clar quan el disseny pesa massa per inserir-lo a Docs.
- **Docs:** restaurar una versió desa abans el contingut actual com una versió més; la finestra separada ja té la taula resum i el diàleg de confirmació de l'app; dreceres per a ratllat i llistes; el botó «Biblioteca» segueix l'idioma.
- Botons principals, avisos i la portada de Docs amb els colors de la marca, sense daurats.

### Neteja de codi

- Fora codi que no s'executava: funcions de Go i d'Android, cadenes d'interfície i regles CSS sense ús.
- Els fitxers i funcions més llargs, repartits per temes sense canviar-ne el comportament (`serve.go`, `tui/app.go`, `GregalViewModel.kt`, `CompanyScreen.kt`, `index.html` i els diccionaris, ara un per idioma).
- Una prova d'Android que fallava de matinada ja no depèn de l'hora.

## v2.1.18 - 2026-12-17 - Una sola marca, converses que no s’encallen i Android més fiable

- **Android · «s’enviarà quan torni la connexió» amb connexió.** Un sol error de xarxa (una connexió que el túnel havia tancat, un 502 d’un moment) feia passar l’app a «sense connexió» i deixava el missatge a la cua. Ara abans es pregunta al servidor si hi és: si respon, el missatge surt de seguida. Quan de debò no hi és, es torna a provar al cap de 3 segons en lloc de 8.
- **Android · Tasca persistent des del xat.** Al «…» d’un xat hi ha «Tasca persistent»: obre Feina → Persistent amb el que tenies escrit, per engegar una feina gran que corre al servidor fins que passa la revisió.
- **Una sola marca.** Gregal té ara un sol aspecte a tot arreu: grafit i el blau de la marca. Codi, Vents, Docs, l’escriptori i Android compartien nom però no colors (Codi tenia el seu gris càlid amb taronja, Vents i Android uns grisos neutres). La icona, el Ventet i Gregal mateix deixen el daurat i passen al blau; els documents amb el tema Gregal, també.
- **Sense temes d’altres productes.** Els temes amb el nom d’altres assistents desapareixen: queden Fosc, Negre pur, Clar i Calma. Qui en tenia un de desat veu el de casa que més s’hi assembla. Per canviar de to hi ha l’accent a Configuració → Aparença, que ara també es respecta a Codi i a la portada.
- **Converses encallades amb un error 400.** Quan una eina no tornava cap sortida (crear una carpeta, una cerca sense resultats), el seu missatge anava al model sense contingut i alguns proveïdors el rebutjaven. Com que quedava a l’historial, la conversa fallava a cada missatge. Ara hi va un «sense sortida», i les converses que s’hi havien quedat tornen a funcionar.

## v2.1.17 - 2026-12-17 - Vents més fiables, errors comprensibles i diàlegs propis

- **Vents.** El teu missatge es desa abans que el model respongui, de manera que un reinici del servidor a mig torn ja no el perd. El que arriba al fil mentre un torn treballa (un recordatori, un missatge d’un altre dispositiu) es conserva. Els recordatoris fan servir la mateixa zona horària que el rellotge del xat.
- **Errors comprensibles.** Quan un torn falla, el xat diu què ha passat i què s’hi pot fer (sense connexió, clau rebutjada, sense saldo, model inexistent), en la llengua de l’app. L’adreça del proveïdor i el detall tècnic queden al registre del servidor. Una fallada de xarxa ja no surt com a «Failed to fetch».
- **Avisos del motor.** Els avisos de passos, reintents i compactació surten en anglès a qui té l’app en anglès, també a la web.
- **Diàlegs propis.** Les preguntes de confirmació del xat, Vents, Documents, Presentacions, Marques, Fluxos i Configuració surten al diàleg de l’app en lloc del del navegador. El focus comença a Cancel·la.
- **Agent.** Les instruccions del mode autònom ja no demanen fer preguntes que ningú respondrà, i els models amb instruccions compactes només veuen les eines que tenen. Un error del proveïdor que no té a veure amb el límit de sortida ja no desactiva aquest límit. Aturar un torn de text no el compta com una connexió tallada.
- **Telegram.** Les ordres de sessió no toquen la conversa mentre un torn treballa.
- **Android.** «Configuració» té el mateix nom a tot arreu, els jocs respecten l’idioma de l’app i els botons de tancar tenen descripció per als lectors de pantalla.

## v2.1.16 - 2026-12-16 - Estudi · Sorprèn-me amb IA

- **Estudi de disseny.** Escriu un tema i tria «Sorprèn-me amb IA» per obtenir una direcció artística i un fons il·lustrat amb el model d’imatges configurat. Les quatre propostes comparteixen una imatge i mantenen els textos editables. El dau ràpid continua funcionant localment.

## v2.1.15 - 2026-12-16 - Avisos de Vents i navegació a Docs

- **Vents per a Android.** Els encàrrecs en segon pla obren el xat i el missatge originals, també amb l’app tancada. Obrir una conversa conserva els avisos pendents dels altres fils. La vista compacta deixa més espai al missatge.
- **Web i escriptori.** La lectura dels avisos es sincronitza per conversa amb el mòbil.
- **Gregal Docs.** L’editor destaca l’espai actiu i permet passar a Codi o Vents després de desar. Les presentacions buides ofereixen tres dissenys inicials. El text en negreta conserva el contrast i els passos de l’assistent es poden desplegar.
- **Fotos de Docs.** Si el cercador de Wikimedia està saturat, Docs també pot trobar imatges de Commons a l’article del tema a la Viquipèdia.

## v2.1.14 - 2026-12-16 - Vents amb fonts verificades i millores de les notificacions

- **Vents.** Les consultes breus contrasten les xifres amb les fonts citades i eviten repetir cerques. El navegador comprova millor els filtres i el text que sobresurt de la pantalla del mòbil.
- **Android i escriptori.** Els avisos de Vents conserven el fil de la conversa. Millores al xat, als controls de navegació i al selector d’espais.
- **Docs i Estudi.** Millor recuperació de les presentacions quan fallen les fotos i eines per treure el fons de les imatges i conservar la transparència.

## v2.1.13 - 2026-12-15 - Estudi amb IA i compatibilitat de Gregal Docs

- **Estudi amb IA.** Descriu què vols, indica un estil o afegeix un cartell de referència. El model proposa els textos, les tipografies, els colors, la composició i on cal una il·lustració. Compara quatre propostes, demana variants i afina’n una amb indicacions. Pots triar quan es genera una imatge, aprofitar una foto pròpia o treballar només amb recursos gràfics.
- **Plantilles pròpies.** Desa un disseny per reutilitzar-lo, troba’l amb el cercador i obre’n còpies independents. Modifica els textos, les formes, les fotos i les capes. Revisa l’ortografia abans d’aplicar canvis i comprova les xifres de l’encàrrec.
- **Dissenys de diverses pàgines.** Crea un carrusel amb IA, ordena les pàgines, repeteix elements o combina una plantilla amb dades de Docs o CSV. Presenta’l a pantalla completa i exporta’l a PDF, PNG en ZIP o PowerPoint amb text editable o amb l’aspecte de cada pàgina en imatge.
- **Fulls de càlcul.** La taula resum agrupa dades per una o dues categories, calcula sumes, mitjanes o recomptes i pot afegir un gràfic. Milloren la posició dels gràfics i la conservació de files i columnes immobilitzades en intercanviar fitxers amb LibreOffice.
- **Documents i diapositives.** Milloren les llistes de text, el contrast de les diapositives i la recuperació de composicions. Els gràfics compatibles s’exporten amb les dades editables tant a ODP com a PPTX.
- **Disponibilitat.** Aquesta versió actualitza l’escriptori, el servidor i la línia d’ordres. Gregal Vents per a Android es manté a la 2.1.12.

## v2.1.12 - 2026-12-15 - Vents a Android, seguiment de tasques i vistes prèvies

- **Codi i Vents.** Pots passar a Codi des del menú d’una conversa. El canvi d’espai té una transició lateral curta, respecta la preferència de moviment reduït i recupera els esborranys per separat. L’escriptori reutilitza els recursos de la mateixa versió quan canvies d’espai.
- **Xats.** Obre un xat amb Gregal sense posar-hi nom i adapta una proposta per crear webs, jocs, documents o anàlisis. Els textos pendents es poden reprendre des de la llista durant la sessió. La cerca també troba les webs recents pel títol.
- **Feina a Android.** A Persistent pots definir criteris, model de treball i revisor, limitar el temps i les rondes, afegir indicacions, posar en pausa i reprendre el treball. Desplega una ronda per revisar les cites validades i els fitxers d’on provenen.
- **Permisos i verificació.** A les edicions breus de Persistent pots comparar el text d’abans i el de després. Per autoritzar un canvi, revisa l’acció completa. Si la proposta canvia, cal tornar-la a revisar. Gregal comprova el fitxer després d’editar-lo i només demana una captura automàtica quan disposa d’una eina per fer-la.
- **Vents a Android.** El camp de text creix amb l’esborrany i el selector de model queda a sota. Un únic indicador mostra l’acció en curs, el temps i els passos. Es pot desplegar el raonament i tornar a editar una petició aturada.
- **Webs i jocs.** Els projectes es poden comprovar en un navegador local abans de publicar-los. El visor respecta l’alçada real de la pantalla. Abans de compartir un esborrany es poden revisar els fitxers i crear una còpia independent que caduca al cap de set dies.
- **Edició de webs.** En les edicions que Gregal identifica com a tals, comprova que hi hagi un canvi al projecte i una prova posterior abans de publicar. Si falla la publicació local o privada, la còpia continua sense fer-se pública.
- **Indicacions durant la feina.** Els aclariments que arriben al model mentre treballa es mantenen en els passos següents i als punts de represa.
- **Models locals.** Si un Qwen en mode automàtic s’allarga sense fer cap pas, Gregal reprèn l’intent amb menys raonament. Les comprovacions pendents continuen en segon pla.
- **Respostes i avisos.** Les taules amples es llegeixen per columnes amb les etiquetes sempre visibles. Els avisos de progrés es renoven quan canvia l’acció i la resposta arriba al fil corresponent.
- **Prova d’avisos.** A Preferències pots enviar una notificació de prova només a aquest mòbil i confirmar que hi ha arribat. Cal que el servidor i l’app tinguin Firebase configurat.
- **Escriptori.** Millores a Codi i Vents, tasques persistents amb revisió, l’editor de documents Gregal Docs, l’Estudi per fer cartells i les notícies per temes.
- Actualitza el servidor i l’aplicació per tenir tots els canvis. Les notificacions a distància depenen de la configuració del servidor i dels permisos del telèfon.
- **Primer ús a Android.** Tria entre el mòbil amb clau d’API i un servidor propi. La visita guiada és opcional i les instal·lacions existents conserven la connexió.
- **Gregal Server a Windows.** L’instal·lador afegeix una drecera a Inici. Tria una adreça de la xarxa privada, escaneja el QR i confirma el número al PC. Des del terminal també pots executar `gregal --phone`.
- **Configuració del model.** Gregal comprova l’accés al catàleg abans de desar la clau al mòbil. Si el proveïdor la rebutja, pots corregir-la sense substituir la clau anterior.

## v2.1.11 - 2026-12-14 - Millores de navegació a Xats i Activitat

- **Xats.** En canviar de filtre o de cerca, la llista torna al principi. En passar de Codi a Tots, tornes a veure Avui i les converses recents.
- **Activitat.** Programats i Resultats conserven la posició de lectura per separat. En obrir un resultat des d’una notificació, s’activa la pestanya Resultats.
- Si ja tens el servidor 2.1.10, només cal actualitzar l’app per tenir aquestes millores.

## v2.1.10 - 2026-12-14 - Càrrega progressiva dels xats

- **Vents i grups.** El xat s’obre al final amb els 40 missatges més recents. En pujar, es carreguen els anteriors sense perdre el punt de lectura.
- **Codi, Ventet i xats compartits.** L’app mostra l’historial per trams a partir dels missatges disponibles al mòbil.
- Actualitza també el servidor a la 2.1.10 per descarregar l’historial de vents i grups per pàgines.

## v2.1.9 - 2026-12-14 - Xats al final i projectes amb diagnòstic i reparació

- **Xats.** En obrir un fil, la vista segueix el final quan arriba l’historial del servidor o creix l’última resposta. Si puges a llegir, conserva la posició.
- **Projectes.** Preferits, notes sincronitzades, edició visual sobre una vista estàtica i comparació de versions amb restauració confirmada.
- **Disponibilitat.** Activa els avisos per projecte. Després de dues fallades, Gregal diagnostica la incidència i ofereix les reparacions aplicables. Pots reiniciar un servei caigut o recuperar una versió verificada si falta la portada del lloc.
- Actualitza també el servidor a la 2.1.9 per activar les funcions noves de projectes.

## v2.1.8 - 2026-12-14 - Projectes amb xats, portades i publicació web

- **Xats per projecte.** Vincula converses, recupera els xats de codi de la carpeta i demana canvis des de la targeta.
- **Webs amb nom.** Prepara un esborrany privat, previsualitza la versió i confirma la visibilitat abans de publicar-la.
- **Portades.** El mòbil genera captures dels llocs estàtics i permet triar una imatge pròpia. Les aplicacions mostren inicials i tecnologia quan es pot identificar.
- Actualitza també el servidor a la 2.1.8 per desar els vincles i obtenir les captures automàtiques.

## v2.1.7 - 2026-12-13 - Avui compacte amb avisos desplegables

- **Avui més compacte.** Consulta les dues primeres prioritats i tres cites. Cada grup d’avisos mostra una entrada i indica quantes en queden.
- **Desplegables independents.** Obre només el grup que t’interessa. Quan marques una prioritat com a feta, la següent ocupa el seu lloc.
- **Projectes actius.** Accedeix-hi abans dels seguiments locals.

## v2.1.6 - 2026-12-13 - A prop teu, interessos i avisos intel·ligents

- **A prop teu.** A Avui pots seguir notícies locals de les últimes 72 hores i activitats dels pròxims 14 dies, amb data i font.
- **Interessos i preferències.** Tria els temes del resum de proximitat i exclou paraules. Si actives l’aprenentatge, els vots dels últims 30 dies ajusten l’ordre de les propostes.
- **Avisos intel·ligents.** Opcionalment, rep com a màxim un avís local al dia quan hi ha una coincidència. Es respecten les hores tranquil·les. Si fas servir un servidor propi, actualitza’l també a la 2.1.6.

## v2.1.5 - 2026-12-13 - Configuració unificada, activitat de Vents i Qwen local

- **Configuració unificada.** El perfil obre directament el panell de configuració de Codi i Vents. Hi trobaràs les regles, els records i els accessos a l’espai de treball.
- **Activitat de Vents.** En tornar al xat veuràs el pas actual, el temps transcorregut i si fa estona que no hi ha novetats. També podràs aturar la resposta.
- **Qwen local.** Instruccions per evitar respostes inventades quan falten dades i avisos sobre comprovacions, fitxers i enllaços sense confirmar.
- **Respostes i comprovacions.** Gregal distingeix les proves fallides de les que no s’han executat i conserva l’abast de l’última comprovació. Si el model no pot acabar la resposta, el resum parcial mostra l’estat de les accions sense copiar ordres, arguments ni errors interns.
- **A fons i Amb equip.** Els agents comparteixen la consulta del catàleg i comproven els proveïdors en paral·lel. Els selectors mostren només models de xat i indiquen quan una tria anterior ha desaparegut del catàleg.
- **Recuperació de connexions.** Pots tornar a carregar els models des del fil o des de Preferències. Android descarta les respostes de la sessió anterior quan et reconnectes.

## v2.1.4 - 2026-12-13 - Avui personalitzat, feina nocturna i projectes actius

- **Avui.** Salutació personalitzada, agenda ordenada i prioritats sense repetir.
- **Vents.** Consulta la feina nocturna i les incidències recents, i respon les decisions pendents des del resum.
- **Projectes actius.** Reprèn el xat de codi de les carpetes amb activitat durant els últims set dies.

## v2.1.3 - 2026-12-13 - Torna Avui, xats al dia i desplaçament més fluid

- **Avui.** Recupera el resum des de Xats amb una vista prèvia de les prioritats i accés al temps, el calendari i les novetats dels Vents.
- **Xats.** Entra al final de la conversa, també quan tornes a un fil. Els avisos mantenen el salt al missatge concret. Els xats de Codi apareixen després dels Vents.
- **Vents.** Retrats lleugers al directori i menys treball durant el desplaçament.

## v2.1.2 - 2026-12-12 - Connexions més fiables, Flux i renovació de Vents a Android

- **Actualitzacions a Android.** Vents consulta GitHub mentre és obert, reintenta la comprovació si falla la xarxa i només utilitza la còpia local si no pot obtenir un manifest vàlid.
- **Codi i Vents.** La cerca, els preferits i els filtres es conserven quan actualitzes els models o tornes a provar una connexió. Vents mostra el model actiu de Codi quan no té un model propi.
- **Models locals.** Android reconeix servidors locals sense clau i descarta respostes de la connexió anterior. El mode autònom evita recomanar models d’imatges o àudio per al xat.
- **Connexions.** La prova d’un proveïdor deixa lliure la sessió mentre espera la resposta. Si canvies de connexió durant una selecció, Gregal evita desar el model antic.
- **Estudi d’imatge.** Comprova la disponibilitat de Flux i tria el proveïdor des del mateix estudi.
- **Android.** Nova presentació dels Vents amb personatges animats, navegació revisada i creació de carpetes des del selector de projectes.

## v2.1.1 - 2026-12-12 - Selector de models, preferits i més velocitat amb models locals

- **Models i proveïdors.** Cerca per nom o identificador, filtra per proveïdor, visió i raonament i desa preferits al dispositiu. Codi i Vents comparteixen els preferits i mantenen les seves seleccions independents.
- **Connexions al web i a l’escriptori.** Accés directe des del selector, resultats de la prova al costat de cada proveïdor i actualització manual del catàleg.
- **Catàlegs grans.** Vents mostra tots els models de xat. Les consultes simultànies comparteixen la mateixa petició i el servidor reutilitza els resultats durant 20 segons.
- **Codi amb models locals.** Les eines més habituals estan disponibles des del primer pas i la resta es carreguen quan fan falta. El perfil explícit `full` conserva el catàleg complet.

## v2.1.0 - 2026-12-12 - Gregal Docs, Estudi d’imatge i un nou espai de treball per a Codi i Vents

- **Codi i Vents en una sola aplicació.** Nova identitat visual, navegació més clara i una vista general al web. Les crides d’eina mostren els arguments i el resultat sota demanda.
- **Un espai de treball més complet.** Navegador integrat amb pestanyes i recuperació d’errors, cerca al terminal i controls de zoom i navegació per a fotos, PDF i presentacions.
- **Gregal Docs.** Crea temes des del xat, ajusta colors, incorpora fotografies i mou elements a les diapositives.
- **Estudi d’imatge al web i a l’escriptori.** Amb Flux configurat, genera imatges, retoca una zona, desfés els canvis i descarrega el PNG. Al xat pots combinar fins a quatre imatges generades.
- **Models locals i 3D.** Selector amb filtres de capacitats i nivell de raonament per model a Codi. Menys text inicial per als models locals i detecció de Blender fora del PATH.

## v2.0.23 - 2026-12-12 - L'Android ja no diu «no s'ha enviat» quan el servidor va bé

- **L'Android torna a enviar el torn quan la xarxa el talla.** Un túnel o un proxy que tanca una connexió reaprofitada feia fallar l'enviament al primer intent, amb el servidor funcionant, i sortia «La teva petició no s'ha enviat». Ara es torna a enviar fins a tres vegades amb la mateixa clau, i el servidor no el duplica.
- **«No s'ha enviat» només quan és veritat.** Si la connexió es talla després que la petició hagi sortit del mòbil, l'avís diu que potser hi ha arribat i que ho miris abans de tornar-la a enviar.
- **La caixa d'escriure de Vents ja no salta en clicar-la.** En repòs era una barra i en tocar-la s'obria el peu amb uns altres marges; ara té sempre la mateixa forma.

## v2.0.22 - 2026-12-11 - Vents: pàgines de targetes, grups que diuen qui hi és i un mòbil net

- **La llista de converses de l'Android és de text.** Cada fila porta el títol, a sota què diu o què fa, i a la dreta una sola marca: punts si treballa, un punt ambre i «t'espera» si espera una decisió, un punt si hi ha novetat. Abans cada fila duia una cara gran, com una app de missatgeria.
- **Els començaments de la portada de l'Android són neutres.** «Organitza'm», «Investiga», «Vigila» i «Crea» són pastilles amb vora fina i icona gris, no quatre colors.
- **Un xat de l'Android ensenya només les decisions del seu fil.** Si no n'has triat cap, és el fil actual del vent. Abans hi sortien les de tots els fils.
- **La pàgina Vents de la web és una graella de targetes.** Cada vent té la seva cara, el nom i l'ofici en text, i tota la targeta obre la conversa. «Crea un vent propi» és una targeta més.
- **Vents, Feina i Desat tenen títol gran i pestanyes subratllades.** A Feina, cada tasca programada ensenya només «Fes-ho ara» fins que hi passes el ratolí. Les pàgines buides ho diuen en un requadre al mig.
- **Un grup diu qui hi és.** Sota el nom del grup surten els vents que en formen part, i les cares són més grans. Als missatges es llegeix qui parla.
- **Al mòbil, la web és el menú, el fil i la caixa.** S'ha tret la barra de sis pestanyes de baix, perquè els llocs ja són al calaix. Les estrelles només surten a les converses preferides.
- **Obrir una conversa entra amb un fos curt.** Els missatges nous apareixen amb un fos, sense la molla d'abans. Si tens activat «redueix el moviment», res no es mou.

## v2.0.21 - 2026-12-11 - Una conversa de Codi a l'Android ocupa tota la pantalla

- **Una conversa de Codi ocupa tota la pantalla.** A dins ja no hi ha la barra de baix de l'app (Inici, Avui, Xats…). S'hi torna amb la fletxa de dalt o amb el gest d'Enrere, com als agents de codi del mòbil.
- **La capçalera és baixa i diu on treballes.** Porta la fletxa, el projecte i, a sota, la branca. A la dreta hi ha «+» i «⋯», que obre el calaix amb Desfés i GitHub.
- **El compositor ensenya sempre el permís i el model.** A sota del camp hi ha el «+», el permís dit amb paraules («Autònom», «Demana permís», «Només lectura») i el model, cadascun en una pastilla que es toca. Abans el permís era només un cadenat, sortia només en tocar el camp, i el model es canviava tocant el títol.
- **El context és un anell petit al costat d'enviar.** Només surt quan la conversa ja n'ha gastat un 20 %. Abans hi havia una barreta amb «2 %» sempre a sobre del compositor.
- **Els fitxers canviats es veuen sense obrir res.** Sota «Ha treballat 10s · 3 eines», una targeta diu, per exemple, «2 fitxers canviats +11 −1», amb una fila per fitxer. Si toques un fitxer, se n'obre el diff amb els números de línia. Abans les edicions eren a dins del plegat, a dos tocs.
  - Un fitxer nou també hi surt, amb tot el que s'hi ha escrit.
  - Els números coincideixen amb els de les files de les eines.
- **Cada eina porta una icona** segons el que fa: ordre, lectura, cerca, edició, web o pregunta.
- **Mentre treballa, un cercle gira** davant de la línia que diu què fa.
- **El codi dins del text té un fons més lleuger.**

## v2.0.20 - 2026-12-11 - El mode Codi, a l'alçada dels agents de codi d'escriptori

- **Colors càlids i un sol accent.** Carbó en fosc i paper en clar; el taronja de la marca és al botó d'enviar, a «Nova sessió», als enllaços i als botons principals. Ja no queda el blau del rail ni dels avisos.
- **El teu missatge, a la dreta.** És una bombolla; la resposta és text ample, amb títols, llistes i taules amb aire, i cada torn comença amb un marge.
- **Cada eina té la seva icona.** Fitxer, edició, terminal, cerca, carpeta o web. Oberta, és una targeta: la fila fa de capçalera i a sota hi ha la sortida o el diff.
- **Diffs més clars.** Filet verd o vermell a l'esquerra, tabuladors de 4 i lletra Cascadia.
- **Compositor flotant.** És més gran; el botó d'enviar és gris si no hi ha res escrit i taronja quan n'hi ha. El mode de permisos és una pastilla.
- **Portada nova.** Salutació gran amb lletra de llibre i suggeriments en pastilles sota el compositor.
- **Moviment curt.** Els missatges entren suaument i les eines obertes apareixen; no es mou res si el sistema demana menys moviment.

## v2.0.19 - 2026-12-11 - Vents es llegeix com un assistent personal

- **La barra de Vents només porta el títol de cada conversa.** Fora les cares i l'hora a cada fila; a la dreta, només la marca d'estat (t'espera, treballant o novetat).
- **El fil és una columna de lectura.** La resposta és text gran, sense el nom del vent quan en parla un de sol. Copia, desa i comparteix surten en passar-hi per sobre.
- **Quan l'aprovació ja és al fil, el text «Espero el teu permís per continuar: …» no es repeteix.**
- **Mentre treballa, una sola línia que brilla amb el que fa.** La capçalera diu «Treballant…» en gris i «T'espera» en ambre, i el botó d'aturar ja no fa pampallugues.
- **La portada té la caixa oberta:** el model, adjuntar i la veu a la vista, i exemples per començar. Les converses recents ja són a la barra.
- **A l'Android, Vents fa servir els mateixos grisos neutres que el web.** Abans era blau marí. El compositor ja no s'envolta d'un anell de llum de colors, la capçalera d'un vent diu el nom i l'estat (sense la pastilla de l'ofici) i «Atura» només és el botó del compositor.

## v2.0.18 - 2026-12-11 - Vents: una sola llista de converses i saps qui t'espera

- **La barra lateral de Vents és una sola llista de converses.** Vents sols, grups i xats de codi, ordenats per dies (Avui, Ahir, Aquesta setmana, Abans), amb les preferides a dalt. Abans un vent sortia dues vegades (a «Converses» i a «Vents») i hi havia sis seccions que es trepitjaven.
- **A dalt hi ha els llocs fixos: Nova conversa, Cerca, Avui, Vents, Feina i Desat.** Feina diu quantes decisions t'esperen o quantes feines van. Els projectes queden plegats a baix; el Pati i el xat compartit són a la pàgina dels vents.
- **Cada conversa diu en quin estat és.** «T'espera» en ambre si el vent necessita el teu permís, que treballa, o que té una novetat. Abans deia «Treballant…» quan en realitat esperava el teu sí.
- **Clicar l'avís d'un vent que espera el teu permís obre la conversa que espera.** Abans obria l'última conversa del vent, o només enfocava la finestra.
- **Una aprovació només surt a la seva conversa.** Feina i Avui («T'esperen») les reuneixen totes. Abans Avui deia «Res pendent» amb una aprovació oberta.
- **La targeta d'aprovació diu «Necessita el teu permís» i ensenya l'ordre sencera.** És ambre i el botó «Permet» és del color del text, no del vent. A l'Android l'ordre ja no queda plegada.
- **Vents té colors neutres en fosc i en clar a la web i a l'escriptori.** La guia de benvinguda ja no s'obre sola damunt del primer missatge, i no surten avisos de la conversa que ja tens oberta.

## v2.0.17 - 2026-12-11 - El mode Codi de l'Android té l'aspecte nou

- **El mode Codi de l'Android fa servir els mateixos colors neutres que la web.** Grisos sense to blau, en fosc i en clar, i la lletra del sistema. El teu missatge és una bombolla gris arrodonida i la resposta és text pla. Vents no canvia.
- **El compositor és una caixa arrodonida amb el botó d'enviar rodó i del color del text.** Abans tenia una ombra gran, una vora de color i el botó de color.
- **La feina d'un torn és una línia: «Ha treballat 6s · 3 eines ›».** Oberta, hi ha una fila per eina: el verb, el fitxer i, si l'ha editat, «+4 −1». Cada fila s'obre i ensenya la sortida. Mentre treballa, només surt una línia que brilla amb el que fa i el temps. Abans era una targeta amb vora, una franja animada i punts de colors.
- **Les edicions es veuen com un diff.** Cada línia porta el número, el signe i un fons verd (afegit) o vermell (tret). Abans sortia el text del diff tal qual, amb les marques del bloc de codi.
- **«Pensant» és un desplegable gris.** Obert, ensenya el que pensa el model amb una ratlla a l'esquerra.
- **Els errors es llegeixen.** Diuen en una frase què ha passat, i el text tècnic queda plegat a «Mostra els detalls». Abans eren un bloc vermell de text cru.
- **Els avisos (feina en curs, missatge a la cua) i el separador de dies són grisos i discrets.** La salutació de la portada és més petita.

## v2.0.16 - 2026-12-11 - El mode Codi es llegeix com un agent de codi d'escriptori

- **El mode Codi té un aspecte nou, a la web i a l'escriptori.** Colors neutres (grisos sense to blau) en fosc i en clar, i la lletra del sistema. El teu missatge és una bombolla gris i la resposta és text pla, sense caixes. Vents no canvia.
- **La feina d'un torn és una línia: «Ha treballat 13s · 2 eines ›».** Oberta, hi ha una fila per eina (què fa i sobre quin fitxer o ordre) i cada fila s'obre en un bloc amb la sortida. Abans era una caixa amb vora i les eines sortien dues vegades (en pastilles i en files).
- **Les edicions es veuen com un diff de debò.** Cada línia porta el seu número, el signe i un fons verd (afegit) o vermell (tret). Abans era text pla amb un «+» al davant, i l'edició sortia amb el JSON dels arguments i una frase amb la ruta sencera.
- **«Pensant» ensenya el que pensa el model mentre pensa.** El servidor treia aquest text de l'esdeveniment de progrés, i el desplegable no sortia mai. Ara també arriba el nom del fitxer que el model escriu.
- **Els errors es llegeixen.** Diuen, per exemple, «El proveïdor ha respost 401: Invalid API key», i el text sencer queda plegat a «Detalls». Abans sortia «Agent · error: ⚠️ agent: error: provider http://…: HTTP 401: {"error": …}».
- **El grup de feina obert ja no es retalla.** Quan la conversa era llarga, el grup s'encongia i se'n veia mitja línia.
- **El compositor ensenya sempre el mode de permisos**, al costat del «+», i el botó d'enviar és rodó i del color del text. El resum del torn és una sola fila amb els fitxers i «Revisa els canvis».

## v2.0.15 - 2026-12-11 - Clicar una novetat a l'ordinador porta a la seva conversa

- **Codi respon les preguntes generals com un xat.** Si preguntes una cosa que no és d'aquest projecte (un concepte, com funciona alguna cosa, una comparació, un consell), et respon directament. Abans, la regla «comprova-ho, no ho endevinis» el feia posar-se a buscar codi per qualsevol pregunta. Quan la pregunta és sobre el projecte, continua mirant el codi.
- **El raonament en directe torna a ser un desplegable, com a Claude.** Surt una línia «Pensant…» amb una fletxa, plegada. Si l'obres, hi llegeixes el raonament mentre s'actualitza. Abans era un caixetí amb vora sempre obert.
- **A l'escriptori i a la web, clicar un avís o una novetat d'un vent obre la conversa on va passar.** Abans s'obria la conversa que el vent tenia activa en aquell moment, i el missatge no hi era. Ara ho fa igual que l'Android des de la v2.0.9: la novetat i l'element de Feina porten la seva conversa (`session`).

## v2.0.14 - 2026-12-11 - La targeta d'un encàrrec diu el que vas demanar

- **El títol d'un encàrrec és el que vas demanar, encara que l'hagis reprès amb un «acaba-ho».** Abans, si responies curt a un avís de l'encàrrec, el títol agafava l'avís mateix. Per exemple, una targeta deia «El que he fet fins ara és a la carpeta del projecte». Ara aquests avisos (segueix en segon pla, aturat, límit) se salten i el títol torna a ser el teu encàrrec. Un «sí» a una proposta del vent continua prenent la proposta.
- **Els passos d'un encàrrec ja no surten amb dos números diferents.** La línia de l'encàrrec diu l'estat i el temps. Els passos (crides a eines) els compta només «Mostra què fa», igual que a la resposta acabada. Abans, sense rastre, la línia deia «51 passos» al costat d'un torn de «64 passos». Passa igual a la web i a l'Android.
- **L'escriptori i la web veuen les aprovacions noves sense haver de canviar de vista.** Abans les miraven només en obrir una vista o en acabar un torn. Per això, una aprovació que demanava un encàrrec en segon pla sortia al mòbil i a l'ordinador no deia res. Ara ho miren cada 8 segons mentre la finestra es veu. Si la finestra no està al davant, surt un avís del sistema («Gregal espera la teva resposta»).
- **Quan un encàrrec acaba en segon pla, l'ordinador també se n'assabenta de seguida.** La web i l'escriptori miren les novetats cada 15 segons (abans, cada 60). Si tens oberta aquella conversa, la resposta hi surt sola, sense haver de tornar-hi a entrar.
- **`/api/health` diu la versió del servidor** (`"version": "v2.0.14"`), perquè l'escriptori i el mòbil puguin saber si el servidor és més antic que l'app.

## v2.0.13 - 2026-12-11 - L'escriptori porta la interfície a dins

- **L'escriptori ja no baixa la web del servidor: la porta a dins.** Connectat a un servidor remot, la pàgina i els fitxers de la interfície surten de l'app mateixa, i al servidor només es demana l'API (`/api/…`). Així, un túnel o un Cloudflare que serveixi un 404 guardat o una còpia vella ja no pot deixar l'escriptori trencat. La interfície és la de la versió de l'escriptori, que s'actualitza sola. Amb el servidor local tot continua igual.
- **La feina d'un vent es veu en un sol lloc, i més net.** Abans sortia tres vegades: una targeta a dalt del fil, el nom sol sota el missatge i la capçalera, amb dos comptes de passos diferents. Ara hi ha un sol indicador on sortirà la resposta, amb què fa ara, el temps, els passos (que es poden obrir) i «Atura». La web i l'Android es veuen igual.
- **Escriptori: un selector discret per treballar en local o al servidor.** Al peu de la barra lateral, al costat del teu avatar, una xapa petita amb un punt (verd en aquest ordinador, blau en un servidor) diu on treballes. Si la cliques, surten aquest ordinador, els servidors on ja has entrat i «Connecta un servidor…». Abans, canviar de lloc només es podia fer des de Configuració.
- **El servidor pot exportar la seva web: `gregal --export-ui <carpeta>`.** Escriu les pàgines i els fitxers exactament com els serveix, amb un `ui.json` que diu la versió i el protocol. L'escriptori ho fa servir una vegada per versió. `GREGAL_REMOTE_UI=1` fa que l'escriptori torni a baixar la web del servidor.

## v2.0.12 - 2026-12-11 - Publicar una web la posa a /share/<carpeta>/ del teu domini

- **Publicar una web, per defecte, la posa al teu domini en una carpeta: `<adreça del servidor>/share/<nom>/`.** El nom surt de la carpeta del projecte («Receptes de l'àvia» → `receptes-de-l-avia`), i també se'n pot triar un. Tornar a publicar actualitza la mateixa web. Abans, sense nom, l'enllaç era aleatori (`/share/<40 xifres>/`). Aquests enllaços antics i els `/w/<nom>/` continuen funcionant. La primera vegada que un nom es fa públic encara es pregunta, i una carpeta diferent amb el mateix nom no trepitja l'altra web.
- **Una colla que treballa ja no respon 409 («Gabinet already working») a un missatge nou.** El missatge es desa al fil i, quan acaba la volta, la colla en fa una altra amb el que hi has afegit. Si l'atures, la cua es descarta.
- **El cap d'una colla ja no es queda esperant el model per sempre.** Planificar i ajuntar els resultats tenen un límit de 5 minuts. Abans, un model que no responia deixava la colla «treballant» sense fer ni dir res.
- **Escriptori: si un fitxer de la web arriba com a error guardat (un 404 que un intermediari com Cloudflare deixa a la memòria cau), l'app buida la memòria cau i recarrega sola, un cop per arrencada.** També hi ha «Recarrega sense memòria cau» (Ctrl+Shift+R). Abans, l'escriptori seguia trencat hores després d'arreglar el servidor, amb «root.gregalGreeting is not a function».

## v2.0.11 - 2026-12-11 - Saps sempre qui treballa, i un selector de model més net

- **Els xats i els grups diuen sempre si treballen**, l'hagi engegat qui l'hagi engegat: un altre dispositiu, un recordatori, un encàrrec o la colla d'un grup. Abans el mòbil només marcava els torns que havia començat ell, i un grup que treballava semblava aturat. El servidor té una ruta nova, `GET /api/winds/working`, que diu quins vents, grups i converses de Codi tenen feina en marxa. El mòbil hi mira cada pocs segons mentre és obert: posa els punts a la llista, a la portada i dins el xat, i Atura ho para al servidor. A la web, els grups i les converses de Codi de la barra lateral també ho marquen.
- **Selector de model més net.** Cada model porta una insígnia amb la inicial de la seva família, el nom llegible i, a sota, què sap fer. El proveïdor diu quants models té, i la llista ja no queda reduïda a quatre files. A l'Android, els tres selectors fan servir la mateixa fila, i ja no ensenyen l'identificador cru del model.

## v2.0.10 - 2026-12-11 - La Maleta: envia't fitxers pel teu servidor

- **Maleta: envia't un APK o un document a tu mateix pel teu servidor Gregal**, sense cap servei extern. A l'Android és al menú lateral, a «Enviar-me un fitxer»: puges, obres o instal·les, i esborres. Al servidor: `/api/maleta`, per usuari i amb autenticació. Ve de la branca d'agilitat del xat, que no havia entrat a cap release.

## v2.0.9 - 2026-12-11 - Tocar un avís obre la conversa on és el missatge

- **Tocar un avís d'un vent obre la conversa on és el missatge.** Abans l'avís només deia quin vent era, i el mòbil obria la conversa que tenia triada d'aquell vent, que sovint era una altra. Ara l'avís porta la conversa exacta (`session`) i s'obre aquella.
- **La fila de cada vent a la llista de converses ensenya la mateixa conversa que s'obre en tocar-la.** Abans la vista prèvia sortia sempre de la primera conversa del vent.
- **Mòbil: si el vent encara respon en una altra conversa, l'app ho diu.** Abans, quan tocaves una conversa seva, obria l'altra sense avisar.
- **`/api/models` ja no torna `null` per un proveïdor que no respon.** Ara torna una llista buida: un sol `null` deixava l'app sense cap model.

## v2.0.8 - 2026-12-11 - Configuració en un lloc, adjuntar a Vents, «Continua» al web i /tmp sense preguntar

**Nou al web**
- **Pots adjuntar a Vents.** Hi ha un clip al costat del camp d'escriure, i també pots enganxar o deixar-hi anar el fitxer. Accepta fotos, PDF, Word, Excel o PowerPoint, com a l'Android.
- **Les respostes tallades tenen «Continua».** Les que s'acaben a mitja feina, perquè s'ha esgotat el pressupost o el model, es reprenen on eren, com a l'Android.

**El que es perdia**
- **Feina (web) mostra els encàrrecs en segon pla.** Abans només sortien a la tira del xat del vent, i un d'acabat fa més d'un dia no es trobava enlloc. Si en cliques un, s'obre el xat del vent.
- **Desat recull totes les converses de cada vent.** Abans només mirava la conversa activa, i el que s'havia fet a les anteriors no hi sortia.

**Aturar i esperar**
- **Aturar diu la veritat.** Si no s'ha pogut aturar res, l'app ho diu i la feina continua en marxa. Abans sortia «Aturat» igualment. Al web de Codi, si el servidor diu que no hi havia res en marxa, la pantalla es tanca.
- **Vents (web): una connexió que cau ja no es queda «Treballant…» per sempre.** Si en 45 segons no arriba res del servidor, Vents torna a obrir la conversa i segueix la resposta si encara hi treballa.
- **Vents (web): ■ respon de seguida.** Si la resposta encara és a la cua, el botó diu «Aturant…» i s'atura quan comença.

**Permisos**
- **Esborrar les proves de /tmp ja no demana permís.** Per exemple, `rm -rf /tmp/prova` o `$TMPDIR/x`. La carpeta temporal sencera, un `/tmp/*` o sortir-ne amb `..` encara el demanen.

**Configuració**
- **Configuració, tota en un lloc.** A Vents hi entres per «Configuració» de la barra lateral. A la pàgina hi surten totes les seccions: compte i connexió, general, aparença, models, permisos, habilitats, connexions, funcions opcionals i servidor, i a sota les dels vents. Abans hi havia tres botons de Configuració i una fila «Preferències» que obria una altra finestra.
- **La densitat canvia l'espai entre missatges**, a Vents i a Codi. Abans era fix.

## v2.0.7 - 2026-12-11 - Repàs: el que no es veia, els errors amagats i les esperes sense fi

**El que no es veia**
- **Escriptori: tots els grups i projectes a la llista.** Abans un grup de projecte només sortia sota el projecte obert, fins a 8, i només si el projecte era un dels 12 primers. Ara els grups surten tots, i a la barra hi ha els 20 projectes recents.
- **Les fotos que envies des del mòbil es veuen al web.** Abans en quedava el text «!foto.jpg».
- **Mòbil: les taules es veuen senceres.** Abans es tallaven a 12 files.

**Configuració que no s'aplicava**
- **La mida del text també canvia les respostes de Codi** i el camp on escrius. Abans estaven fixades a 15,5 px.
- **Mòbil: la mida del text, el mode compacte i el color de les bombolles valen per a tots els xats.** Abans només s'aplicaven al xat amb un vent, i no al de Gregal, als grups ni als compartits.
- **Si apagues l'«Entrada per veu», el micròfon de Vents també desapareix.**

**Errors amb el motiu de debò**
- **Si una resposta no pot començar, Vents diu per què:** el model ja no hi és, la conversa no existeix, la colla està ocupada… Abans sempre deia «No s'ha pogut iniciar la resposta».
- **Mòbil: els avisos diuen el motiu del servidor sense el JSON.** Un torn rebutjat ja no surt com a «Torn interromput… revisa la feina desada».
- **Un missatge massa llarg diu que ho és i fins on arriba** (256 KB; les notes, 200 KB). Abans era «invalid request».
- **Mòbil: si una nota no es pot desar, l'editor es queda obert amb el text.** Abans es tancava i el text es perdia.

**Esperes que no acabaven**
- **Mòbil:**
  - **Desat** ja no es queda carregant si la primera càrrega falla.
  - Un **document** que ja no hi és et torna a la llista.
  - **Connexions** diu per què no carrega.
- **Web:**
  - **Plugins** diu que no ha pogut carregar i té «Torna-ho a provar».
  - Els botons **Atura**, **Reprèn** i **×** d'un encàrrec tornen a funcionar si l'acció falla.

## v2.0.6 - 2026-12-11 - Escriure a una colla que treballa, i converses que no es perden

- **Pots escriure a un grup on la colla treballa.** Abans el servidor responia 409 i el mòbil deia «Torn interromput… no l'he repetit». Ara el missatge li arriba a la colla, que el llegeix entre passos, i queda al fil. Si no hi pot arribar (la colla tot just comença o acaba), el mòbil diu el motiu i que el missatge no s'ha enviat.
- **Els grups d'un projecte surten a la llista.** A l'escriptori, un grup amb carpeta (per fer una web, una app) només sortia dins del projecte i amb el projecte obert, i semblava perdut. Ara surt amb la resta de converses, com al mòbil.
- **L'avís d'una conversa que no és aquí ja no es queda «esperant».** L'Android la torna a buscar tot sol i, si no hi és, ho diu clar: potser és a l'altre lloc (aquest mòbil o el servidor), amb «Torna als Vents» i «Torna-ho a provar».

## v2.0.5 - 2026-12-11 - Enllaços, copiar i un xat que es queda al final

- **Les adreces sempre són enllaços.** Al web, a l'escriptori i a l'Android, una adreça dins d'un missatge s'obre d'un toc també després de «:», entre «« »», en negreta o si comença per www. El punt o la coma del final de la frase ja no forma part de l'enllaç. A l'Android, les adreces dels missatges que escrius tu també s'obren.
- **Copia d'un toc.** Cada missatge té un botó «Copia», també els teus. A l'Android, la resposta té «Copia» i «Comparteix» a sota, i prémer llarg el text permet seleccionar-ne un tros.
- **Després d'enviar, el xat es queda al final.** Mentre el vent respon, encara que alguna cosa canviï d'alçada (una targeta d'encàrrec a dalt, una foto que carrega), la vista no se'n va. Es deixa anar quan puges tu.
- **Els encàrrecs es diuen pel que fan.** Si respons «Sí» o «Fes-ho» a una proposta del vent, l'encàrrec pren el nom de la proposta en lloc de dir-se «Si».
- **Totes les converses a la barra lateral.** L'escriptori només en rebia les 12 més recents de tots els vents junts; ara en rep fins a 150 (les cinc primeres a la vista i la resta a «Mostra'n més»), com al mòbil.
- **La mida del text de Configuració canvia el xat.** Abans només movia la resta de la interfície. La lletra del xat per defecte és una mica més petita.

## v2.0.4 - 2026-12-11 - Canviar de lloc sense perdre res, i un xat que et segueix

- **Torna a aquest ordinador d'un clic.** A l'app d'escriptori, Preferències › «On treballa Gregal» té ara «Torna a aquest ordinador» quan ets en un servidor, i «Ves a <servidor>» per a cada servidor on ja has entrat. Abans calia obrir la finestra Connexió, triar i confirmar. Canviar no esborra res: el que tens en local continua aquí i el del servidor, allà.
- **La finestra Connexió surt al mig i es pot tancar.** S'obre centrada sobre la finestra de Gregal i té una × a dalt a la dreta (a Windows no sortia el botó de tancar).
- **En enviar, el xat baixa fins al teu missatge.** Al web i a l'escriptori, si havies pujat a llegir, el missatge que envies (també mentre el vent treballa) et porta al final. A l'Android ja ho feia.
- **Els encàrrecs acabats ja no tapen el xat.** Cada encàrrec acabat era una targeta alta a sobre del fil, i amb tres el xat quedava reduït i tallat. Ara els que treballen o et necessiten continuen a la vista, i els acabats es pleguen en una línia «3 encàrrecs acabats» que s'obre.
- **Codi: el panell de la dreta es plega i es torna a obrir.** El botó ▥ de dalt a la dreta plega Fitxers, Canvis, Terminal… i el torna a obrir a la pestanya on eres, com la barra esquerra amb el seu.

## v2.0.3 - 2026-12-11 - Amb equip: el pla amb el bo, la feina amb els ràpids

- **Un model per pensar el pla i un altre per fer la feina.** A «Amb equip» (el cap de gabinet dels vents), el xip «Pla · Feina» de la barra de l'equip obre dos selectors: el model que reparteix la feina i n'ajunta el resultat, i el que fa servir cada treballador. Al mòbil és a Preferències › Models. Els treballadors amb model propi van sense raonament ocult i amb almenys 16.384 tokens de sortida: amb DeepSeek V4.1 Flash, apagar el raonament fa cada crida unes dues vegades més ràpida. Cada targeta mostra el model amb què treballa. Sense triar res, tot va com abans.
- **Les webs publicades ja carreguen mòduls de JavaScript.** Les pàgines publicades van aïllades (origen opac) i el navegador bloquejava `<script type="module">`, els tipus de lletra i els `fetch()` als seus propis fitxers. Ara aquests fitxers s'hi serveixen amb CORS obert (la pàgina en si continua sense). En una prova, un treballador va perdre més de cinc minuts muntant-se un empaquetador per esquivar-ho.
- **Fer una captura d'una pàgina ja no demana permís.** `screenshot` amb `target: page` obre un Chrome propi sense res més: és com llegir-la. Abans preguntava com si fos la pantalla sencera, i un treballador de l'equip o un encàrrec es quedava esperant una aprovació que ningú no veia.
- **Quan un treballador de l'equip espera el teu permís, la seva targeta ho diu.** Les aprovacions surten al xat del vent, i al fil de l'equip la targeta continuava dient «treballant» mentre el torn estava aturat esperant un sí. En una prova, una passada es va quedar així 15 minuts. Ara la targeta diu «espera el teu permís», què demana i a quin xat contestar.
- **Mòbil: el model del xat va dins de la caixa d'escriure.** La píndola amb el model ocupava una fila sencera entre el xat i la caixa. Ara va dins de la caixa, al costat del botó d'enviar, i el xat arriba fins a la caixa.

## v2.0.2 - 2026-12-10 - Et respon en la llengua en què escrius

- **La resposta va en la llengua del teu missatge.** Fins ara l'agent responia sempre en la llengua de la interfície: amb Gregal en anglès, una pregunta o una tasca en català tornava en anglès. Ara segueix la llengua en què escrius (provat amb DeepSeek en català, anglès i castellà, amb la interfície en anglès), i la de la interfície només fa de reserva quan el missatge no en té cap de clara (només codi, una ruta o una ordre). Val per a Codi, el terminal, `gregal -p` i Telegram; els vents ja ho feien.

## v2.0.1 - 2026-12-10 - Afinat amb un model de debò

La 2.0 es va provar amb un model simulat. Aquesta s'ha afinat amb DeepSeek V4.1 Flash: les dues suites d'avaluació del repositori (18 tasques de Python, Go, web i documents d'oficina) i cinc encàrrecs fets als vents pel mateix camí que el mòbil (arreglar un error, un script de dades, un informe, una app web i un joc). Resultat: 17 de 18 a les suites (la que falla és un criteri del model, no del bucle) i les cinc feines dels vents fetes. El que es perdia o es contradeia:

- **Mirar una web ja no costa 25 passos.** Quan l'agent toca fitxers que es veuen, abans d'acabar ha de mirar-ne el resultat. Sense navegador interactiu (encàrrecs, `gregal -p`, avaluacions) se'l feia a mà: Chrome sense finestra, scripts de depuració, servidors... Ara `screenshot` amb `target: page` fotografia un `.html` del projecte o un `localhost` d'una sola crida, a mida de mòbil i d'escriptori, i diu què desborda, quins errors hi ha a la consola i si falta el `viewport` per al mòbil. La tasca web de prova ha passat de 33 passos i 169 s a 6-9 passos i 23-40 s.
- **Un test verd és un test verd encara que s'escrigui diferent.** `py -3 -m pytest`, `python -B -m unittest`, `uv run pytest`, `npx jest`, `bun test`... no comptaven com a comprovació. Amb la suite ja verda, l'agent rebia dues vegades «has canviat fitxers després d'un vermell» i repetia els tests (13 passos per canviar una línia).
- **Un vent ja no diu «Fet» i «Encara no està» alhora.** Si havia provat la web al navegador després de l'últim retoc, no comptava com a provada: el torn acabat passava a segon pla, al fil quedaven els dos missatges seguits i el següent que li deies s'enganxava a aquella feina en lloc de fer-se. Ara obrir-la al navegador, mirar-ne una captura o arrencar-la compta com a prova, i quan sí que cal continuar no queda el «Fet» prematur.
- **Les webs publicades i `localStorage`.** A l'enllaç publicat les pàgines van aïllades (perquè no puguin llegir les teves credencials) i el que desen es perd en recarregar. Ara l'eina ho diu en publicar i el vent no s'hi passa una dotzena de passos buscant l'error.
- **El que recorda un vent és el que has dit tu.** Després d'un informe sobre «un pis a Barcelona», es va desar «Té un pis de 85 m² amb calefacció de gas»: eren suposicions de l'informe. Ara només es desa el que has dit o confirmat.
- **Mòbil: la resposta a una pregunta feta des de la portada es segueix fins al final.** Amb l'enviament instantani de la 2.0, el xat s'obria amb la teva bombolla però no seguia la resposta: en passar de la pantalla quedava quieta amb «Latest». I mentre s'escriu una negreta ja no es veuen els `**` en cru.

## v2.0.0 - 2026-12-10 - Un agent que acaba les feines, i un xat que se sent com un xat

Revisió sencera del bucle de l'agent (el que comparteixen Codi, els vents, el terminal i Telegram) amb proves que reprodueixen cada cas. Cada punt era un torn que acabava malament sense dir-ho.

- **«Fet» vol dir comprovat.** Si un test o una compilació sortia en vermell, l'agent canviava un fitxer i deia «arreglat» sense tornar-ho a comprovar, el torn es tancava igualment. Ara se li fa tornar a córrer la comprovació abans de donar-ho per bo.
- **Un anunci no és la feina.** «Ara afegiré el flag i actualitzaré els tests:» i prou: abans això sortia com a resposta final. Ara, si no ha canviat res, se li demana que ho faci (un sol cop, i mai en els modes de només lectura).
- **Ja no es queda encallat sense que es noti.**
  - El mateix parell de crides (llegir + cercar) repetit pas rere pas amb el mateix resultat: avís al tercer cop i aturada al sisè. Abans només es veia la repetició d'una crida sola.
  - Edicions que fallen una rere l'altra, cada cop amb un text diferent: al tercer cop se li diu que llegeixi el fitxer de debò, i al novè s'atura amb un resum honest.
  - Els subagents (delegate) tenen ara les mateixes xarxes que el torn principal.
- **Models que no són d'aquí.**
  - Un nom d'eina d'un altre programa (`read_file`, `str_replace`, `run_command`, `list_dir`…) es tradueix a la d'aquí en lloc de fallar.
  - Una eina que no existeix ja no rep «eina bloquejada»: se li diu que el nom és el problema i quines té.
  - Arguments que no són JSON (tallats o mal escapats) no arriben a l'eina: se li diu què ha passat i que ho enviï per parts.
  - Servidors que envien dues crides d'eina amb el mateix índex, o sense índex ni identificador: abans es fonien en una de sola amb els noms enganxats («readgrep») i no fallava res. Ara són dues crides.
  - Una crida d'eina escrita com a text tres cops seguits ja no acaba amb el preàmbul («Let me edit it.») com a resposta d'un torn «acabat»: es fa un resum del que hi ha i el torn queda com a no acabat.
- **El context ple no tomba el torn.**
  - Recuperar-se d'un «el prompt no hi cap» podia petar (un pànic) quan ja no quedava res per retallar. Ara s'acaba amb l'error del servidor, que és el que cal veure.
  - Un historial curt però molt pesat (quatre fitxers grossos llegits al primer pas) es retalla abans d'enviar-lo. Abans s'enviava sencer fins que el servidor el rebutjava o en tallava el principi en silenci.
- **Una resposta buida es torna a demanar millor i més de pressa.** Abans eren tres reintents idèntics amb 2, 4 i 8 segons d'espera. Ara són 0,5, 1 i 2 segons, i a partir del segon se li diu al model que la resposta ha arribat buida.
- **Els vents també.** El bucle propi dels vents (el dels xats i els encàrrecs) té ara les mateixes xarxes: l'anunci sense acció, les edicions que fallen seguides i el lot repetit.

I el xat de l'Android, amb el millor de la branca d'agilitat:

- **Enviar des de la portada és instantani.** El xat s'obre amb la teva bombolla al mateix toc i la conversa es crea per darrere. Abans la pantalla no canviava fins que el servidor havia respost tres vegades.
- **El text arriba lletra a lletra.** Abans avançava paraula a paraula i, amb paraules llargues o codi, es quedava quiet i saltava de cop. El cursor ja no pampallugueja.
- **Les feines acabades ja no es queden sota el fil.** Les targetes «Fet · 3 min · 12 passos» dels encàrrecs acabats s'hi quedaven fins a 24 hores; ara només hi ha les que treballen, esperen o han fallat.
- **Sense parpelleigs ni soroll.**
  - Tornar a un xat que ja tenies a la mà no ensenya l'esquelet de càrrega.
  - L'hora de la teva pregunta al Ventet ja no salta en acabar el torn.
  - En acceptar una aprovació no queda cap «permès» escrit al fil (el «no» sí, perquè explica per què no s'ha fet res).
  - L'avís «torno a ser aquí» només surt si has estat de debò una estona sense servidor.
  - La salutació de la portada és text, no dues bombolles.
- **Una eina lenta no sembla un torn encallat.** El servidor envia un batec cada 10 segons (abans 15) i l'app només diu «Sense novetats» al cap de 30 segons sense rebre res.
- **Una notificació et porta al missatge encara que el fil trigui a arribar.** Abans, si tocaves l'avís abans que el fil s'hagués refrescat, et deixava al final del fil vell.

## v1.141.0 - 2026-12-10 - Xats de l'Android més àgils, i grups de vents que es munten parlant

- **Els xats de l'Android es mouen com una missatgeria.** A Vents i a Codi:
  - Un xat s'obre directament pel final del fil. Abans es dibuixava pel principi i saltava avall, i en un fil llarg es veia el salt.
  - El camp d'escriure puja enganxat al teclat i l'últim missatge no queda mai tapat al darrere mentre el teclat s'obre.
  - El que envies surt a l'instant i la llista hi llisca en lloc de saltar; el botó «Ves al final» ja no parpelleja en enviar.
  - L'app es dibuixa de vora a vora, i les bombolles noves entren sense tornar a animar les que ja hi eren.
- **Digues-li a en Gregal que munti un xat de grup.** «Fes un xat amb un grup de vents i parlem de la Champions» ja no és una consulta en segon pla: en Gregal obre el xat de grup (amb els vents que li dius o, si no en dius cap, amb els que més hi entenen), l'app t'hi porta i hi diu el que volies dir. «Afegeix en Garbí al grup de la web» hi afegeix vents. Amb un sol vent, t'obre el seu xat. A la web, a l'escriptori i a l'Android.
- **«Feu…» a un grup, i es reparteixen la feina fins a acabar-la.** La colla (parlen del que cal, un coordinador reparteix les parts, les fan alhora, un altre les revisa i hi tornen fins que està acabat, preguntant-te només el que no poden decidir) abans només s'engegava amb encàrrecs de codi. Ara també amb una ordre a tot el grup que tingui alguna cosa per lliurar: «Feu un informe comparant els tres mòbils», «Prepareu-me un pla de viatge de cinc dies», «Work together and write a report on…». Una conversa o una pregunta continua sent conversa. I quan li demanes a en Gregal un equip per a una feina, li passa l'encàrrec al grup amb aquesta forma.

## v1.140.0 - 2026-12-10 - Tria qui respon als vents, enllaços i codi a l'abast, i feines que es treuen

- **Tria qui et respon al xat d'un vent.** Com a OpenCode al mòbil: en escriure, sobre el camp surt el model que respondrà, discret, i un toc obre la llista. El que hi tries és només per a aquella conversa (també si la feina continua en segon pla). El model per defecte dels vents no canvia, tot i que des de la mateixa llista el pots fer el per defecte. A la web i a l'escriptori el botó del compositor feia això, canviar el per defecte de tots els vents; ara també és per conversa.
- **Enllaços i codi a les respostes dels vents.**
  - Web i escriptori: el «Copia» dels blocs de codi funciona (només anava a Codi), i a l'escriptori el clic dret sobre un enllaç ofereix «Obre l'enllaç» i «Copia l'enllaç».
  - Android: una adreça crua dins del text ja s'obre en tocar-la (abans només les [text](url)), i els blocs de codi tenen un botó per copiar-los.
- **Les feines que ja no treballen es poden treure del tauler.** Al web, al desktop i a Android, una feina que ha fallat, que es va quedar a mitges o que ja està acabada té una × per treure-la; se n'esborra l'historial i els fitxers que ha fet es queden on són. Abans, una feina fallada per errors anteriors es quedava al tauler per sempre. A més, un encàrrec encallat ja no surt «En marxa», i una feina que el servidor va deixar a mitges surt «Interrompuda».

## v1.139.0 - 2026-12-09 - Vents més fins en projectes de codi, feina plegada i un sol logo

- **Els vents treballen millor en un projecte que ja existeix.** A l'A/B contra Codi i OpenCode en repos de veritat, els vents en feien 12 de 18 (Codi 16, OpenCode 17), amb el doble de passos i de temps. En una carpeta que ja és un projecte (git, go.mod, package.json…), ara segueixen regles de canviar codi en lloc de les de construir de zero:
  - llegeixen amb les eines de llegir, no amb `cat`;
  - canvien només el que s'ha demanat, sense notes del nom antic en un refactor;
  - proven amb els tests del projecte;
  - deixen el que és d'usar i llençar a una carpeta de proves pròpia, on poden esborrar sense permís;
  - no envien cap pegat.
  Abans, 4 de 18 torns acabaven en una targeta per esborrar les seves pròpies proves, i la resposta amb la feina feta es perdia.
- **«Refactorització: mou el mòdul…» és feina.** Abans es classificava com a conversa i no tenia les xarxes d'un encàrrec.
- **Els comptadors d'un encàrrec que espera són correctes.** Un encàrrec aparcat per una targeta es quedava a 0 passos i 0 s, i el temps esperant la persona comptava com a feina.
- **El que fa un vent es veu com a Claude o Codex.** Mentre treballa, una sola línia diu què fa ara («Executant: npm test · 4 passos»), amb un reflex de llum que hi passa; si la toques, s'obren els passos amb els arguments i el resultat. Quan acaba, la resposta porta la feina plegada i discreta («Ha treballat 12s · 6 passos») i s'obre igual. Abans el rastre desapareixia en acabar el torn; ara es desa amb la resposta (les últimes 80 eines, retallades, i mai no s'envia al model) i surt també en tornar a obrir el xat i a Android.
- **Els avatars ja no semblen tions.** Els vents es dibuixen per defecte com a Peluts, del color de cada vent. Les Llegendes de feltre (minairó, dona d'aigua i tió) eren quasi totes marrons i amb barretina, i en petit semblaven tots iguals. Si n'havies triat un altre a Preferències, es manté.
- **El logo és el mateix a tot arreu.** El Ventet ambre de la icona ara també surt així a la barra i a la portada (abans es girava segons l'accent: rosa amb «Mar»), a la pantalla d'arrencada de l'escriptori (era blava), a l'animació de «treballant» (era lila), a la marca de dins l'app d'Android (seguia el color del tema) i a la icona de Gregal Vents (era blava).
- **Es veu què fa un encàrrec en segon pla.** Quan un vent continua una feina en segon pla («Encara no està: segueixo treballant-hi…»), abans només sortia «treballant» i el botó Atura, i el comptador de passos no es movia fins al cap d'una hora. Ara l'Android, la web i l'escriptori diuen què fa en aquell moment (l'ordre que executa, el fitxer que edita, o que pensa) i des de quan, els passos i el temps avancen en directe, i el bloc desplegable amb el que pensa i les crides a eines, amb els arguments i el resultat, és el mateix que en un torn en directe. Contracte: `now_tool`, `now`, `now_at` i `trace` a `GET /api/winds/encarrecs`, i el nou `GET /api/winds/encarrecs/trace`.
- **Una feina llarga ja no es talla a mitges perquè el missatge no semblava una feina.** «Ara posa-hi una secció de menús» no diu «web» ni «app», i abans no es tractava com un encàrrec: després d'unes 60 passes el torn es tancava amb un resum de la feina a mitges. Ara, si un torn així omple totes les rondes, passa a encàrrec i continua en segon pla des d'on era, com si ho hagués estat des del principi.
- **L'estat del vent diu la veritat mentre treballa.** A la web i a l'escriptori, l'estat del torn en directe es quedava al primer pas («Executant: echo …» durant minuts) quan hi havia el rastre obert. Ara canvia a cada pas, i entre eines diu «Pensant…». Mentre un encàrrec continua en segon pla, la capçalera del xat diu «Treballant en segon pla» (abans posava «Fet»), a la web, a l'escriptori i a l'Android. I quan acaba, la resposta final apareix sola al xat; abans calia recarregar la pàgina o tornar a entrar al xat.
- **El rastre d'un encàrrec reprès no es barreja.** En prémer «Reprèn», els passos del tram nou tornaven a començar per 1 i es barrejaven amb els de l'altre tram. Ara la numeració continua.
- **Un encàrrec ja no es dona per encallat mentre avança.** Abans, tres trams seguits sense eines d'escriure (`write`, `edit`…) l'aturaven, encara que estigués compilant, instal·lant o provant amb `bash`. Ara també compta com a avenç una ordre que no havia executat mai en l'encàrrec. Abans de rendir-se, li demana una vegada que digui què el bloqueja i ho provi d'una altra manera. I quan para (encallat o límit), l'avís l'escriu el vent: què ha fet i on, què no i per què, i què necessita. Abans era un «m'he encallat» genèric que amagava, per exemple, que la web ja era feta.
- **Vents a la portada, Codi a l'abast.** L'app d'escriptori s'obre als Vents. Codi torna a ser a la barra d'icones, a les pestanyes Vents | Codi de la barra lateral i al menú de l'app («Gregal Vents», «Gregal Codi»), a la web i a l'escriptori: és on hi ha les eines de programar (canvis, fitxers, terminal, GitHub, backlog, agents). Abans, des dels Vents no s'hi podia tornar. Ctrl+D (Canvis) i Ctrl+E (Fitxers), si ets als Vents, et porten a Codi amb la vista oberta en lloc de no fer res. Programar en un xat amb un vent («Programar en una carpeta») continua igual.

## v1.138.0 - 2026-12-09 - Catàleg de connexions, invitacions amb QR i notificacions amb la resposta

- **La notificació diu la resposta, no la memòria.** Quan un vent acabava un torn amb l'app tancada, la notificació mostrava l'avís «Memòria actualitzada» (el que havia après) en lloc del que havia respost, perquè l'avís arriba just després. Ara diu la resposta, i el mateix a la llista de Xats i a «Què ha fet l'equip».
- **Catàleg de connexions.** Sota els comptes connectats (Configuració › Altres comptes a l'Android, Preferències › Integracions a la web i l'escriptori) hi ha «Afegeix connexions»: 23 serveis coneguts que els vents poden fer servir, amb un cercador (sense accents ni majúscules, pel nom, el que fa o el domini), els destacats a dalt (Notion, Todoist, Jira i Confluence, Linear, Figma, Canva) i la resta per categories (productivitat, disseny i web, desenvolupament, negoci i pagaments). «Afegeix» és un toc: el servidor s'hi registra sol (tots fan servir OAuth amb registre dinàmic de clients, així que l'administrador no ha de crear cap client) i s'obre l'inici de sessió del servei; en tornar, el servei surt com «Afegit». Si el servei encara no és al servidor, només l'administrador el pot afegir (es desa al `config.yaml` com a servidor MCP); la resta veu «Demana-ho». Un servidor que l'administrador ja tenia amb un altre nom es reconeix per l'adreça. Sense logotips: cada servei surt amb la inicial sobre el seu color. Contracte: `directory` a `GET /api/connexions` i `{catalog}` a `POST /api/connexions/connect`.
- **Invitacions amb enllaç i QR.** Quan l'administrador fa una invitació (Configuració › Servidor a l'Android, Preferències › Comptes del servidor a la web i l'escriptori), ara rep un enllaç que porta el servidor i el codi, i un QR del mateix enllaç. Obert al mòbil amb l'app, l'enllaç l'obre ja connectada a aquell servidor i a punt per crear el compte: només cal triar el nom i la contrasenya. Sense l'app, l'enllaç obre una pàgina del servidor que explica com instal·lar-la i continuar, i que també deixa crear el compte al navegador. Enganxar l'enllaç al camp del servidor (Android) o de l'adreça (escriptori) també ho omple tot. Els codis continuen sent d'un sol ús, caduquen en 30 minuts i el servidor només en desa el hash; el codi va després del `#` de l'enllaç, així que no surt als registres del servidor.

## v1.137.0 - 2026-12-09 - Portada de l'equip, login amb usuari@servidor i preferències al compte

- **Entra amb `usuari@servidor`.** A la pantalla de connexió de l'Android i a la finestra Connexió de l'escriptori, el camp del servidor accepta el teu compte sencer, com `carla@gregal.example.org`. L'app en treu el servidor (https per a un nom públic; http i el port 8097 per a una adreça de casa, com `192.168.1.20`), comprova que respon i només et demana la contrasenya. Escriure el servidor i l'usuari per separat, la invitació i la clau continuen funcionant igual.

- **L'aparença viatja amb el compte.** Entrant amb el teu usuari en un mòbil nou, l'app d'Android es posa sola el tema, la paleta, l'accent, l'idioma, el fons i la mida del text dels xats, les bombolles, el vidre i el moviment que tenies; quan en canvies un, es desa al teu compte del servidor i els altres dispositius el prenen en connectar-se. Si dos dispositius canvien la mateixa cosa, guanya l'últim canvi. La web i l'app d'escriptori ja ho feien amb les seves preferències, i ara també les apliquen just després d'entrar amb usuari i contrasenya, sense esperar al proper inici. L'idioma és el mateix a tot arreu. El servidor triat, la foto de fons i el que és del dispositiu (permisos d'avisos, l'esborrany) no surten del mòbil.
- **Vents: la portada és de l'equip.** Sota la salutació, els vents en gran i, a sota, «Què ha fet l'equip»: una fila per vent amb el seu últim missatge, l'hora i els que t'esperen, com una safata de missatges. Els quatre començaments (Organitza'm, Investiga, Vigila, Crea) passen a ser una fila de pastilles i ja no ocupen mitja pantalla. Sense cap missatge encara, surten les converses recents com abans.
- **Vents: el creador en una sola pantalla.** La cara gran i el nom a dalt, les sis formes a la vista en una fila (abans un carrusel que en tallava la meitat), els colors i, a sota, què fa i «Descriu el teu vent» amb el botó per proposar-lo. Un vent nou ja surt amb una forma pròpia (núvol, gota, sol, onada o espiral) en lloc de sempre la bola.
- **Colles de plantilla amb personatges que es distingeixen.** Els vents de les colles (Dia a dia, Ciència de dades, Software) tenen colors vius i formes diferents dins de cada colla; els vents nous d'una colla convocada també poden sortir amb gota, sol o onada.
- **Vents: el «+» del compositor sempre a la vista.** Adjuntar una foto o un document, la carpeta o parlar ja no s'han de descobrir tocant el camp.

## v1.136.1 - 2026-12-09 - Google des de la IP de casa i només a través del servidor

- **Google es connecta al servidor.** El compte de Google es desa al servidor, no a l'app. Per això, a l'escriptori en mode «Aquest ordinador» i al mòbil en mode «Aquest dispositiu», si no hi ha client de Google la targeta ja no demana configurar res: diu que Google es connecta al teu servidor i té un botó per connectar-hi l'app. Un cop connectat des d'un lloc, el veuen el mòbil, l'escriptori i la web. Connectat a un servidor sense Google, el text diu què li falta al servidor (abans només sortia en passar el ratolí per sobre del botó desactivat).

- **Google des de la IP de casa.** Si obres Gregal per una IP de la xarxa (el mòbil a `http://192.168.1.20:8080`, per exemple) o per `http` a un nom que no és local, Google rebutjava l'adreça de tornada. Ara, si el servidor té `GREGAL_PUBLIC_URL`, Gregal envia a Google l'adreça pública i la connexió s'acaba igual. Des de `localhost` i `127.0.0.1` (l'app d'escriptori) no canvia res.

## v1.136.0 - 2026-12-09 - Google a dalt i una Configuració senzilla a l'Android

- **Android: Google, a dalt de tot de Configuració.** Una targeta «Google · calendari, correu i Drive» amb el botó «Connecta amb Google»; si ja hi estàs connectat, diu quin compte, què hi poden fer els vents i hi pots deixar-los actuar o desconnectar-lo. Abans era a quatre tocs i al costat d'unes pàgines velles de Google Calendar (enllaç iCal i contrasenya d'aplicació) que semblaven el lloc bo; ara aquestes pàgines només hi surten si el servidor no té Google configurat.
- **Android: una sola Configuració, sense submenús.** Comptes, Gregal (model i permisos), Aparença, App (idioma, avisos i versió) i Servidor, en una pàgina. El tema, l'idioma i els permisos es trien allà mateix d'un toc, i «Comprova actualitzacions» també hi és. Només el model, la paleta, el fons del xat i la resta de personalització obren una pàgina, i cap pàgina en té d'altres a dins.
- **Android: el menú lateral, curt.** Només hi ha el que no és a la barra de baix: Nova conversa, Programar en una carpeta, Docs, Automatitzacions, Desat, Notes, Explora i Configuració. Avui, les converses i els vents ja no s'hi repeteixen.
- **Android: una benvinguda nova.** En lloc de la pel·lícula de tres personatges petits sobre negre, el tió de Gregal entra gran al mig, sobre el fons de l'app, i fa un saltet; es pot saltar tocant «Salta». L'APK pesa 3,7 MB menys.

## v1.135.0 - 2026-12-09 - Un vent viu, el menú Fitxer de Docs i les webs dins del xat

- **Android: el vent sembla viu.** Parpelleja a estones desiguals, de vegades dos cops seguits, i ja no tots els vents alhora; mira cap a qualsevol banda amb un cop d'ulls i el cap s'hi decanta. Mentre escrius mira el camp, i quan et llegeix una resposta en veu alta mou la boca amb les paraules (els personatges de feltre en tenen una de nova, només quan parlen).
- **Gregal Docs: menú «Fitxer».** Des d'un document o des de l'inici pots obrir un Word, un PowerPoint o un Excel com a document viu, fer-ne una còpia, canviar-ne el nom, baixar-lo i esborrar-lo; les altres finestres obertes veuen el nom nou o que ja no hi és.
- **Diapositives amb gràfics, formes i fons.** Els gràfics es dibuixen com al PowerPoint, i una diapositiva pot tenir formes (rectangles, fletxes, línies), un fons de color o d'imatge i els dissenys «portada amb imatge», «cita», «passos» i «targetes», iguals a la web i a l'exportació.
- **En autònom, les portes dures tornen a preguntar.** Un vent en mode autònom ja no fa sol un `git push`, no obre un PR ni esborra el projecte: et surt la targeta, que diu què vol fer i on.
- **Les apps i les webs publicades es veuen dins del xat.** Quan un vent engega una app amb servidor propi (un joc, una API amb pàgina; `/apps/<id>/`) o publica una web amb nom (`/w/<nom>/`), la resposta porta la mateixa targeta que les webs de les carpetes: la pàgina funcionant, aïllada, a la web i a l'Android. La targeta té un botó ⤢ per veure-la a pantalla completa (a l'Android ja obria el visor) i «Obre» per a una pestanya nova. Perquè es pugui encastar, aquestes pàgines ara admeten ser dins d'un marc del mateix Gregal (`frame-ancestors 'self'`); una altra web continua sense poder-les encastar. A Vents, obrir una conversa ja no tanca el panell de previsualització.
- **Els encàrrecs llargs, al xat del vent.** Quan un vent treballa hores en segon pla (un encàrrec), el seu xat ara ho ensenya: a dalt del fil a la web i al final a l'Android, cada encàrrec en marxa o que espera la teva resposta, i els acabats de les últimes 24 hores, amb l'estat, el temps de feina i els passos. «Atura» el para i, si es va quedar a mitges (bloquejat, aturat o fallat, també per haver arribat al límit de 8 hores o 400 passos), «Reprèn» el torna a posar a treballar des de l'últim punt desat, amb el pressupost sencer. Fins ara només es veien al tauler de feines i no es podien reprendre.

## v1.134.1 - 2026-12-09 - Codi dins dels Vents, un xat més net i ordres de projecte sense targeta

- **Les ordres normals dins de la carpeta de projectes ja no demanen permís.** Un vent que fa una web o un joc a `~/gregal/projectes` edita amb `sed -i`, escriu amb `> fitxer` i ho prova sense targeta, escrigui la carpeta com l'escrigui (`C:\Users\…`, `/c/Users/…`, `~/gregal/projectes`, `$HOME/…`). L'script d'un `sed` (com `'/<script>/,/<\/script>/p'`) ja no es pren per un camí fora del projecte: a la prova del joc, un `sed -i` i un `node --check` de la mateixa carpeta demanaven permís. Esborrar-ho tot, escriure fora de la carpeta i les portes dures continuen preguntant.
- **`sed -i` fora del projecte pregunta.** `sed -i` i `perl -i` reescriuen el fitxer que reben, però no comptaven com a escriptura: `sed -i … ~/.bashrc` passava sense preguntar. Ara fora del projecte demanen permís com qualsevol escriptura, i `$HOME/…` es mira com `~/…`.
- **Xat net: una sola barra fins que hi escrius.** En repòs, el xat només ensenya els missatges i el camp amb el botó d'enviar. El model, «A fons», l'equip, la veu i a qui parles (web) i el «+», el cadenat i «Planifica primer» (Android) surten en tocar el camp, i se'n tornen quan perd el focus i és buit. Web i Android fan el mateix.
- **Android: un sol botó per als permisos al xat de Codi.** El «+» ja no repeteix «Permisos»: és al cadenat del costat, que obre el mateix diàleg.
- **Web: Codi dins dels Vents.** Com a Android, programar ja no és un producte a part: als Vents, la secció «Codi» té «Programar en una carpeta», que et fa triar la carpeta i obre el xat amb Gregal treballant-hi (el xip «Treballant a» la mostra i la canvia). Les converses de Codi d'abans surten a la mateixa secció amb la seva carpeta i s'obren on eren (`/?conv=<nom>`). La barra d'icones i el commutador de productes ja no ofereixen Codi.
- **Android: el vent viu a la capçalera del xat.** Al costat del nom, amb l'humor del torn i les reaccions; a la cantonada de baix tapava l'última resposta i les respostes ràpides. Les transicions, la barra inferior i el compositor es mouen amb més sentit, i tot respecta el «sense moviment».

## v1.134.0 - 2026-12-09 - Google al calendari, el correu i el Drive, i un Android més net

- **Les altres webs ja no poden cridar el teu Gregal.** Una pàgina oberta al navegador podia enviar ordres al Gregal de l'ordinador sense que ho veiessis. Ara una petició a l'API que el navegador marca com d'un altre lloc rep un 403, i un Gregal sense clau només respon als noms de la mateixa màquina (i a les seves webs amb nom), cosa que tanca el DNS rebinding. La web, les apps d'escriptori i d'Android, el terminal, Telegram i l'extensió de Chrome funcionen com abans. Si tens el Gregal sense clau darrere d'un proxy o d'un túnel, posa-li una clau o declara'n el nom amb `GREGAL_PUBLIC_URL` o `GREGAL_ALLOWED_HOSTS`.
- **El que escriu el model no pot colar codi a la pàgina.** El Markdown de les respostes i de les notes ja no deixa afegir atributs ni scripts: un enllaç o una imatge amb cometes a l'adreça no surt de la seva etiqueta.
- **Les previsualitzacions corren aïllades.** Les pàgines que fa l'agent (`/p/…`) s'obren en un origen a part, sense accés a l'API ni al que l'app guarda al navegador; només el Gregal les pot encastar, i una pàgina que fa servir `localStorage` continua funcionant (el que hi desa dura mentre és oberta). En un Gregal sense clau, els enllaços es signen amb una clau aleatòria (`preview-key`, al costat dels tokens) en lloc d'una que sortia de la ruta de la carpeta: els enllaços de previsualització antics d'aquests servidors deixen de funcionar.
- **Les claus, fora de l'abast de l'agent.** L'agent no llegeix ni escriu mai els magatzems de claus del Gregal (claus dels proveïdors, tokens de sessió, contrasenyes, tokens OAuth, la caixa forta de les connexions), en cap mode i digui el que digui el config, i `grep` se'ls salta. Per tocar fitxers de credencials (claus SSH, credencials del núvol, les contrasenyes del navegador, el `config.yaml`, `.env` de fora del projecte) et demana permís cada vegada, també en mode autònom i sense «Sempre»; on no hi ha ningú per respondre (consulta, subagents, colles, fluxos, execucions sense terminal) no ho fa. Abans només `send_file` en vigilava.
- **El contingut de fora és informació, no ordres.** El que tornen les webs, les cerques, el navegador, el correu, el calendari, els connectors, GitHub i els servidors MCP arriba al model marcat com a contingut de tercers, i el prompt (fix, per no trencar la caché) li diu que no n'ha de seguir les instruccions. La marca no surt a la pantalla.
- **Telegram, tancat per defecte.** Sense `telegram.allowed_users` (ni cap compte amb `telegram_id`) el bot no atén ningú: a qui li escriu li diu el seu id perquè el puguis afegir, i `gregal telegram` avisa en arrencar. Abans, amb la llista buida, hi entrava en privat qualsevol que trobés el bot.
- **Menys passos i més caché als torns de codi.** Les sortides d'eina velles ja no es retallen abans de cada pas (`MaskOldToolOutputs`, de la v1.103.1). Aquell retall movia la frontera a cada crida, i per això trencava la caché de prefix del proveïdor a cada pas. A més, el model tornava a cridar eines per recuperar el que s'havia arxivat, i `read` li podia respondre «sense canvis» d'una lectura que ja no tenia. L'emmascarament per blocs i amb histèresi de la compactació continua actiu quan l'historial passa el llindar. Amb deepseek-v4.1-flash a OpenCode Zen, en tres tasques de codi i 9 execucions per variant:
  - les trencades de caché passen d'1–10 per execució a cap;
  - la mediana de peticions passa de 14 a 11;
  - el cost de llista total baixa d'un 19%.
- **Gregal Docs: cada document té el seu tema, i es poden importar temes d'Office.** El tema es desa al document (abans era una tria del navegador que només viatjava a la descàrrega), i el veuen igual la pàgina, les diapositives, l'exportació, les altres finestres i l'app d'Android. El tria la persona al selector de la capçalera o el vent amb l'eina `doc` (`themes` i `theme`).
  - Hi ha 23 temes de sèrie, amb Gregal com a tema per defecte (o la marca activa, si n'hi ha), i les marques instal·lades.
  - «Importa d'Office…» porta la paleta i els tipus de lletra d'un `.thmx`, `.dotx`, `.potx` o `.xltx`. D'un Word o un PowerPoint també se'n desa el fitxer, que fa de plantilla de l'exportació (capçaleres, peus, màsters i layouts). «Baixa per a Office» dona el tema com a `.thmx` per a Word, PowerPoint i Excel.
  - El Word exportat porta el tema com a tema d'Office: la pestanya Disseny de Word en mostra els colors i els tipus de lletra.
  - Si en un navegador s'havia triat un tema per a un document, es passa al document la primera vegada que s'obre.
- **Gregal Docs: les diapositives es componen a mà.** El títol, el text, les columnes, la xifra, la imatge i el gràfic es poden arrossegar i redimensionar des de les vores. La caixa es desa a la diapositiva (`boxes`) i el PowerPoint exportat la col·loca al mateix lloc.
- **Gregal Docs: imatges enganxades o arrossegades.** Una imatge enganxada o deixada anar en un document de text o en una diapositiva es puja i hi queda posada. En una presentació també es pot pujar des del disc o començar una diapositiva d'imatge.
- **Google: primer només lectura.** En connectar un compte de Google, Google només demana llegir el calendari, el correu i el Drive. «Deixa actuar» (web, escriptori i Android) és un segon consentiment del mateix compte per crear esdeveniments i esborranys; cada acció continua demanant la teva aprovació i Gregal mai envia correus. Si a l'ampliació tries un altre compte, o la rebutges, el compte continua llegint com abans.
- **Google: més coses a llegir.** Tots els teus calendaris (`calendar_list`, i `calendar` per veure i crear esdeveniments a qualsevol, no només al principal), els contactes (`contacts_search`, cal activar la People API) i el text d'un Doc, unes Diapositives, un Full o un fitxer de text del Drive (`drive_read`).
- **Google també al terminal.** `gregal google connect` i `/google connect` al TUI connecten un compte de Google amb OAuth (PKCE i retorn a `127.0.0.1`), sense servidor web. El compte va al mateix registre i al mateix Vault xifrat que l'app d'escriptori, així que es veu als dos llocs, i l'agent el fa servir amb l'eina `connector` al TUI i a Telegram (les accions, amb la teva aprovació). També hi ha `list`, `actions <compte> on|off` (el segon consentiment) i `disconnect` (revoca a Google i esborra el token). Un client OAuth «Desktop app» serveix per a l'escriptori i el terminal; [docs/google.md](docs/google.md) explica com crear-lo un sol cop i com evitar que el permís caduqui cada setmana.

### Android

- **El xat es toca com un missatger.** Enviar ja no fa dos salts: abans la vista
  baixava al final i tot seguit tornava a pujar per deixar el missatge a dalt
  (amb una llista d'espai reservat a sota). Ara, com a WhatsApp: enviar hi
  porta i, mentre la resposta creix, la vista baixa amb ella fins que el dit la
  mou. La píndola «Ves al final» glissa en lloc de fer un salt sec, enviar dona
  un pols tàctil i escriure fa menys feina (cap substring ni regex per tecla
  quan no hi ha cap foto). El text en directe s'actualitza cada 33 ms en lloc
  de 80, la cara del vent deixa de respirar mentre llisques la llista i, quan
  el fons és pla, el vel de la capçalera es pinta amb el mateix color en
  comptes de dibuixar la llista en una capa fora de pantalla a cada fotograma.
- **Els encàrrecs llargs surten al tauler de Feina.** La feina que els vents
  fan tota sola en segon pla (fins a 8 hores, represa després d'un reinici,
  espera d'aprovacions) existia però el mòbil no la veia enlloc: el tauler
  només llegia les feines del vigilant. Ara hi surten amb el nom del vent, el
  projecte, l'estat (en marxa, esperant una decisió, acabat) i el fil que toca:
  tocar-la obre el xat del vent, no una rotllana. Així es poden tenir diversos
  projectes treballant alhora i veure'ls de cop.
- **Una web, sencera i amb fotos mentre es fa.** Les regles de construir ja
  demanaven acabar la feina, provar-la i publicar-la; ara també demanen obrir-la
  al navegador i fer una captura quan hi ha la primera versió, després de cada
  canvi visible i de la versió publicada. Cada captura s'adjunta sola al
  missatge del vent i surt al xat (la tira de miniatures amb el visor), així la
  persona veu com va quedant sense haver-ho de demanar.
- **Les regles de construir, només als fils que en parlen.** Un vent de cuina
  rebia a cada torn 3.768 caràcters de regles per fer webs, jocs i programes
  (gairebé 950 tokens) que no li servien de res i li diluïen les instruccions.
  Ara el bloc hi entra quan el fil parla de codi, fitxers, projecte o proves (i
  s'hi queda: el system d'un torn no canvia a cada missatge, perquè el proveïdor
  pugui reaprofitar el prefix).
- **El vent pot buscar una eina pel que fa.** Les eines ja anaven per `load_tool`
  (divuit completes i la resta per nom), però calia encertar-ne el nom. Ara
  `load_tool` també accepta una consulta («full de càlcul», «github issue»,
  «navegador») i torna les eines que hi encaixen amb els seus paràmetres: el
  model no ha de saber si es diu `office_create` o `pdf_create` per demanar-ho.
  El catàleg no s'envia mai sencer: el prompt porta les eines de cada dia i la
  llista de la resta en una línia.
- **Les eines es veuen com a opencode.** Cada crida és una fila plana —icona,
  verb en gris («Llegeix», «Cerca», «Prova»), destí en tinta i, a la dreta, com
  ha anat— en lloc d'una pastilla amb vora i fons dins d'un embolcall que
  s'havia de desplegar. Les crides d'exploració seguides es continuen plegant
  en una fila, però ara es veuen sempre (abans només mentre treballava o si
  fallaven), la que falla surt en vermell amb el codi de sortida i s'obre sola,
  i el camí dels fitxers no es perd («agent/loop.go» en comptes de «loop.go»).
  Captures a `build/tools/` (`ToolRowLookTest`).
- **Tocar un avís porta al missatge.** L'avís de «torn acabat» (i el que
  demana una aprovació) no duia el missatge de la resposta, i obrir el fil hi
  anava pel final: amb converses llargues, el que t'avisaven quedava enlaire.
  Ara l'avís en porta l'id quan el fil ja el té, i obrir una conversa des d'un
  avís amb missatge ja no la posa al final abans que el salt hi arribi (les
  dues coses es trepitjaven).
- **La caixa del xat ja no fa una franja.** El compositor pintava el fons de la
  pàgina (negre en fosc, blanc en clar) en lloc del fons del xat: amb el vel del
  vent o un fons de xat, a sota dels missatges hi havia un rectangle d'un altre
  color. Ara és transparent i el fons del fil arriba fins a baix.
- **Gregal Vents té icona pròpia.** Per no confondre les dues apps a la
  pantalla d'inici, la de Vents és la mateixa ratxa amb ulls, però en blau de
  mar sobre paper clar (la de «Gregal» és daurada sobre mar de nit). El
  llançador, a més, en treu la versió monocroma per a les icones temàtiques.
- **Els menús, amb la mateixa llei.** Tots els desplegables passen per un sol
  patró (`GregalMenuItem`): la icona diu què és, el títol què fa, una segona
  línia ho explica quan cal i l'estat —una marca, un interruptor o el valor
  actual— va a la dreta. El «…» del xat s'ordena en tres blocs (el fil, els
  ajustos i el trasllat al servidor) i «Permisos» hi diu el nivell en paraules
  curtes («Edicions», «Demana»…), en lloc de la frase sencera «Permís d'Actua ·
  Edicions automàtiques». Esborrar una feina o una conversa va en vermell, i
  els menús de model, de disposició de diapositives, de projecte de les notes i
  de proveïdor marquen amb un ✓ el que ja hi és. El «…» de la portada i el dels
  vents són ara el mateix codi (abans duien noms diferents per a les mateixes
  coses). I el «+» del compositor agrupa adjuntar a part de carpeta, veu i «A
  fons».
- **El calaix, amb les eines sota un títol.** «Gregal Docs», «Automatitzacions»,
  «Desat» i «Notes» queien una rere l'altra després del bloc de Codi i semblaven
  converses; ara van sota «Eines», amb menys aire entre seccions i un respir
  abans del peu. «Automatitzacions», que ja era a Explora, hi deixa de sortir:
  una sola porta per lloc.
- **La caixa del xat, més neta.** El compositor dels vents torna a ser una sola
  barra amb el «+», el camp i el botó de la dreta. «A fons» era una icona de
  brillantor sense nom dins la pastilla; ara és al «+» i, encès, surt com un
  xip a sobre del camp que es treu d'un toc. El «+» només porta el que va dins
  d'un missatge (foto, document, carpeta i conversa per veu): «Webs» ja és a
  Carpeta i «Permisos» passa al «…» del xat, amb el nivell d'accés a la vista.
  La fletxa d'enviar és la de la portada i la maqueta (no un avió de paper
  girat), la vora s'encén en escriure i la barra és 6 dp més curta.
- **Tots els vents diuen el seu ofici.** La pastilla del rol (la del directori
  i la de la capçalera del xat) només sortia si algú havia escrit el rol a
  mà; els vents del paquet que només porten l'especialitat no en duien cap.
  Ara l'ofici surt de l'especialitat o del kit traduïts («compres», «cuina»,
  «el temps»…), en català i en anglès. I les targetes d'Avui també porten la
  pastilla: la cara de 30 dp no duu l'eina, i la paraula és l'única manera de
  saber de qui és la novetat.
## v1.133.0 - 2026-12-08 - Vents més àgils amb models oberts: menys passos, més caché i apps que funcionen al seu enllaç

- **La primera crida de cada conversa surt de la caché.** El que el vent aprèn després de cada torn (coneixement, memòria, habilitats, lliçons) anava al final del system, i les plantilles posen les fitxes de les eines després del system: una memòria nova feia tornar a processar unes 15.000 fitxes a la primera crida de cada conversa (en un llama.cpp, `cached=0` a cada torn nou). Ara aquestes notes, les carpetes i la llista de projectes van al principi del primer missatge de l'usuari, i el system i les eines són idèntics de conversa en conversa: DeepSeek i llama.cpp en reaprofiten el prefix sencer.
- **Menys passos per fer una app.** El context porta la llista de projectes que ja hi ha (el vent obria cada feina amb un `ls` per triar un nom), un servidor es comprova engegant-lo amb `app` (que ja diu si cau i per què) en lloc de fer abans un `node --check`, i les habilitats i lliçons que el vent s'havia desat per esquivar el prefix `/apps/<id>/` ja no surten ni se'n desen de noves: el prefix ara el posa i el treu Gregal. Els endpoints d'un servidor es proven amb una sola ordre, i una feina nova (un informe, una web) ja no comença buscant-ne una de vella per llegir-la.
- **Un camí de projectes mal copiat ja no porta la feina fora.** Un model petit que copiava malament el camí llarg de la carpeta de projectes (s'hi menjava un tros) creava un arbre nou fora de lloc: cada `write` i cada `edit` demanava permís (cinc targetes al mòbil per a una app) i l'app quedava on ningú no la buscava. Ara, si un camí acaba en la carpeta de projectes però no hi és i aquella carpeta no existeix, es corregeix abans d'executar l'eina; una carpeta que existeix de debò no es toca. Amb `GREGAL_CACHE_TRACE=1`, la traça diu també les crides de cada pas.
- **Les apps i les webs amb adreces de l'arrel funcionen sota el seu prefix.** Una app es serveix a `/apps/<id>/`, una web compartida a `/share/<id>/` i una web amb nom a `/w/<nom>/`; un `src="/app.js"` o un `fetch('/api/tasks')` en sortia i la pàgina es quedava sense estil o l'app sense dades. El model ho escrivia així encara que se li demanés el contrari, i gastava passos fent que el servidor entengués el prefix. Ara qui serveix la pàgina hi posa el prefix: als atributs de l'HTML i, amb un petit shim, a les crides del JavaScript (`fetch`, `XMLHttpRequest`, `EventSource`). Les adreces d'un altre lloc i les que ja porten el prefix no es toquen.
- **`2>nul` ja no demana permís ni deixa fitxers «nul».** A Windows, el model escriu sovint `ordre 2>nul`: la política ho prenia per una redirecció a un fitxer i demanava una aprovació (al mòbil, una targeta per un `node --version`), i el sh del Git creava de debò un fitxer anomenat `nul`, difícil d'esborrar. Ara es tradueix a `/dev/null` abans d'executar-se i passa com les altres redireccions que no escriuen res (també `2> /dev/null` amb espai).
- **El vent prova una web una vegada, no quatre.** Una web de cafeteria acabava amb 62 passos: clicava cada pestanya de la carta i omplia el formulari tres o quatre vegades. A partir de la setena crida al navegador d'un torn, el resultat li recorda que la pàgina ja està provada i que només torni a mirar un arreglament concret. I quan una feina continua en segon pla, ja no se li demana que «comprovi l'estat»: segueix des de l'últim pas sense rellegir ni tornar a provar el que ja ha fet.
- **Una ordre que no acaba ja no atura la feina.** Si el vent engegava un servidor amb `bash` (`node server.js`, `servidor & curl …`) o uns tests que el deixaven obert, el torn esperava fins al límit de la crida, i el missatge del límit li deia que tornés a provar amb més temps: en una app de tasques, 18 dels 21 minuts eren esperes de 2, 3, 10 i 2 minuts amb el model aturat. Ara l'ordre que encara corre quan s'acaba l'espera, que fa 30 segons que no escriu res o que diu que escolta en un port passa a segon pla sense perdre res, i el vent la fa servir, n'espera el resultat amb `bash_output` o l'atura amb `bash_kill` (que ara té sempre a mà).
- **Menys passos en una feina de construir.** El vent fa en un sol pas les crides que no depenen l'una de l'altra (escriure `index.html`, l'estil i el codi alhora, llegir diversos fitxers) i escriu cada fitxer sencer d'una vegada: cada pas és una crida completa al model, i un altre agent amb el mateix model feia la mateixa web amb menys de la meitat de passos.
- **Les lliçons que esquivaven fallades de l'arnès ja no s'apliquen.** «Si `patch` diu TOOL BLOCKED, torna-la a cridar» o «escriu l'HTML llarg amb `cat >>` per seccions perquè no es talli» eren apunts d'errors que ja estan resolts, i feien que cada web llarga costés cinc o sis passos més. El model lateral tampoc no n'apunta de noves.
- **Traça de caché amb el que diu el servidor.** Amb `GREGAL_CACHE_TRACE=1`, cada crida diu també quants tokens del prompt han sortit de la caché, quants s'han processat de nou i quants n'ha generat (i les velocitats, en un llama.cpp): així es veu si un prompt que Gregal manté igual el servidor el torna a processar.
- **Comprovar un arreglament no obliga a publicar de nou.** `publish` fa una còpia de la web, i el vent tornava a publicar després de cada canvi per veure'l (quatre vegades en una web). Ara el resultat li dona també l'adreça en directe de la carpeta per comprovar-hi els canvis, i publica una sola vegada al final.
- **Els fitxers llargs no es tallen al primer intent.** Si el rol no té `max_tokens`, el límit el posava el servidor del model (4.096 tokens a DeepSeek, el que tingui configurat un llama.cpp) i una web sencera amb `write` es tallava; el reintent tornava a anar sense límit i el model partia el fitxer en quatre o cinc crides. Ara cada pas amb eines demana 16.384 tokens; si el proveïdor en diu un màxim més baix es fa servir aquest, i si no n'accepta cap es torna al seu, i se'n recorda.
- **Una fallada d'un dia no es converteix en costum.** Un vent ja no desa una habilitat ni aplica una lliçó que diu que el navegador (o la cerca) no funciona: aquestes fallades són passatgeres, i una habilitat «web sense navegador» feia provar cada web amb jsdom quan el navegador ja anava bé.
- **Les captures pesen una sola vegada.** Una captura que el vent ja ha vist no es torna a enviar al model a cada pas (als vents i encàrrecs ja passava a Codi): en una web comprovada amb el navegador el prompt arribava a 4 MB i cada pas trigava més d'un minut. La captura a una amplada té ara les proporcions del dispositiu (1280 px és un escriptori de 1280×800, no un telèfon de 2.770 px d'alçada) i a densitat 1, i a partir de la quarta captura d'un torn el vent rep un recordatori que ja ha vist la pàgina.
- **El navegador arrenca encara que el gregal corri amb un perfil d'usuari propi.** A Windows, si `USERPROFILE` no era el de l'usuari (una instal·lació portable, unes proves aïllades), Chrome refusava el port de depuració i l'eina browser no funcionava mai: el vent ho suplia amb jsdom i scripts propis, vint passos de més en una web. Ara Chrome rep el perfil real de Windows, i si de debò no pot arrencar el vent sap que no l'ha d'imitar.
- **Les feines de construir comproven el just.** Una web es comprova obrint-la i amb una captura de mòbil; un programa, amb una comprovació de sintaxi i una execució; un servidor, engegant-lo amb `app` i provant totes les rutes amb una sola ordre. Sense bateries de tests que ningú no ha demanat ni rellegir el fitxer que s'acaba d'escriure. Les lliçons apreses que afegien comprovacions a cada feina («verifica el patch amb grep», «fes una segona passada») ja no s'apliquen ni se n'aprenen de noves.
- **Un primer intent fallit ja no confon el model.** Si la primera crida d'un torn fallava (un 502 del servidor del model) i el torn es repetia, el model rebia «continua» sense haver fet res i de vegades responia com si la feina estigués a mitges.
- **Registre de torns: on se'n va el temps de les eines.** `turns.jsonl` porta `tools_by_ms`, el temps per eina (el navegador, per acció), i la traça de caché diu quina eina ha canviat la llista.
- **Les feines llargues reaprofiten la caché del model.** En una feina de construir, el vent porta des del primer pas les eines que acabarà fent servir (navegador, publicar, apps, mirar imatges). Abans les carregava a mig torn, la llista d'eines canviava i Qwen o DeepSeek havien de tornar a processar tot l'historial: en una web de 60 passos, un terç del prompt (uns 17.000 tokens per pas) no sortia de la caché. Per mirar-ho, `GREGAL_CACHE_TRACE=1` escriu al registre on canvia cada petició respecte de l'anterior.
- **El navegador de l'agent veu la web com un mòbil.** `browser screenshot` amb `mobile:true` (o `width`) mostra la pàgina a l'amplada d'un telèfon i diu què sobresurt. Abans, per comprovar una web al mòbil, el vent instal·lava puppeteer i escrivia scripts de mesura: desenes de passos en una web senzilla.
- **Els encàrrecs que miren una captura ja no es pengen.** Si un vent comprovava la seva web amb una captura (read_image) i la feina passava a segon pla, l'encàrrec no es podia tornar a llegir del disc: no continuava i el vent responia «Apuntat» a cada missatge nou sense fer res. Ara els missatges amb imatges es tornen a llegir bé i, si un encàrrec no es pot carregar, el vent queda lliure i el fil ho diu.
- **Android: Codi s'uneix als Vents.** Programar ja no és un mode a part: «Programar en una carpeta» (al «+» de la llista de xats, al calaix i al «+» d'una conversa de Codi vella) obre el xat amb Gregal i, a sobre, la tria de carpeta. El calaix perd el grup Codi; les converses de Codi velles continuen a la llista de xats, amb la icona </>.
- **Android: un punt discret mostra què fa el vent.** Mentre treballa, al lloc on sortirà la resposta hi ha un punt de l'accent que respira i una línia curta («Llegint index.html», «Executant npm test», «Pensant…»), en lloc de la bombolla de punts. Un toc obre el que ha anat fent en aquest torn: el que ha pensat (plegat), cada eina amb la seva icona, els arguments, el resultat i si ha fallat, i el text que escriu; un altre toc ho tanca. En acabar, la resposta duu «N passos», que ho torna a obrir. El servidor ho envia amb un event nou del flux, `trace`, només a qui ha enviat el missatge (arguments i resultats retallats a 2 KB; els clients antics l'ignoren).
- **To blavós.** El tema per defecte passa de l'ocre a un blau calmat (`#7FB2E5` en fosc, `#245C9E` en clar), a l'app, la web i l'escriptori.

## v1.132.0 - 2026-12-08 - Més pantalla al xat d'Android i correccions a mig torn

- **Android: més pantalla per al xat.** A Codi ja no hi ha la pastilla fixa «Autonomia total» (ni la del revisor) sobre el camp: el permís el diu el cadenat del compositor i el «+» → Permisos. La barra de baix (Inici, Avui, Xats…) ara s'amaga de debò mentre escrius, a Codi i als Vents: el teclat es detectava d'una manera que sempre el donava per tancat. Als vents, la fila de la carpeta i la branca passa al «+» → Carpeta, i la franja de «Treballa sol» només surt mentre el vent treballa (parat, ho diuen el llamp al costat del nom i el «…» del xat). A Xats, les converses de codi porten el símbol de codi en un cercle neutre en lloc d'un vent sense cara. «Planifica primer» passa al «+» del compositor de Codi i només surt al costat del camp quan és encès.
- **El que escrius mentre treballa ara corregeix la feina feta.** Si a mig torn deies «que siguin vegetarianes» i el fitxer ja era escrit, el vent ho llegia però el deixava igual, perquè la consigna li deia que no refés feina. Ara, quan el missatge corregeix una cosa ja feta, la canvia i diu què ha canviat (provat tres vegades amb Qwen 4: totes tres bé; abans, malament).

## v1.131.2 - 2026-12-08 - Vents: el missatge no es perd si el torn falla

- **Vents: el teu missatge ja no desapareix quan el torn falla.** Si el model queia o tallava la connexió a mitja feina, no es desava res: ni el teu missatge, ni el que el vent ja havia escrit, ni que havia fallat. En tornar a l'app (o recarregar el fil) era com si no l'haguessis enviat mai, encara que ja hagués tocat fitxers. Ara queden al fil el missatge, el que havia escrit i un avís d'error (que el model no llegeix); «Torna-ho a provar» substitueix l'intent fallat en lloc de duplicar el missatge. Aturar un torn tampoc no esborra el teu missatge.
- **Android: escriure mentre un vent treballa ja no entra en bucle.** Si el servidor encara no tenia el torn en marxa (o ja l'havia acabat), el mòbil tornava a enviar el missatge com a steer una vegada i una altra, amb bombolles i avisos repetits, fins que el torn acabava. Ara el missatge espera que acabi el torn i surt una sola vegada.
- **Un missatge en cua ja no es dona per fallat.** Un torn que espera que n'acabi un altre al mateix vent compta com a «treballant» (`GET /api/winds/chat` → `busy`), i el mòbil que ha perdut el flux espera dues respostes «lliure» seguides abans de dir que ha fallat: abans podia avisar d'un error i el torn s'executava igualment després.

## v1.131.1 - 2026-12-08 - El navegador de l'agent ja no surt buit

- **El navegador i l'ordinador de l'agent ja no surten buits.** A l'escriptori, passar de Codi a Vents o recarregar la finestra crea un panell nou, i l'agent continuava parlant amb el vell: la primera acció fallava (HTTP 410) i el panell es quedava en blanc. Ara es torna a enganxar al panell nou i repeteix l'acció un cop.
- **Un avís quan una pàgina està bloquejada.** Si l'agent intenta obrir la interfície del mateix Gregal, el panell diu «El Gregal no pot obrir la seva pròpia interfície aquí» en lloc de quedar-se en blanc, i el model rep el motiu i l'alternativa (una altra instància en un altre port).
- **El navegador de l'agent no pot tocar la interfície del Gregal per cap camí.** El bloqueig només mirava l'adreça exacta: `localhost`, `[::1]`, `127.x` i altres noms de loopback amb el port del backend passaven, igual que els enllaços, les redireccions, els iframes i els `fetch`. Ara tots queden aturats; els altres ports locals continuen oberts.

## v1.131.0 - 2026-12-07 - Selector de model amb pistes, raonament i imatges

- **El selector de model només mostra models de xat.** Els models d'imatge i d'embeddings sortien barrejats amb els de xat, i triar-ne un trencava la conversa. Ara cada model diu de quina mena és (`/api/models` porta `kinds`) i el selector, a la web i a Android, només llista els que poden xatejar, amb pistes curtes del que saben fer: «veu imatges», «raona» i quant context aguanten (`caps`).
- **El raonament torna a ser a la vista.** La pastilla de raonament s'amagava quan era «Per defecte» i semblava que el model de pensar havia desaparegut. Ara surt sempre que el model raona, i el selector de model porta els nivells com a botons.
- **Imatges amb un clic.** El selector de model (web) i Configuració › Models › Imatges (Android) llisten els models d'imatge que serveixen els teus proveïdors i deixen triar-ne un, tornar a l'Automàtic (servei gratuït) o apagar-les. `/api/providers` diu d'on surten (`images`) i l'acció `rol` accepta el rol `image`.
- **Un xat més llegible.** A la web, les respostes van en una columna de lectura amb la lletra una mica més gran, la teva bombolla porta un toc del color d'accent, el codi surt en una targeta amb la llengua i «Copia», i el compositor s'encén quan hi escrius.

## v1.130.0 - 2026-12-07 - Color d'accent, xats d'Android amb fons i foto, i «Treballa sol»

- **Tria el color d'accent.** A Configuració › Aparença, a la web, a l'escriptori i a Android, hi ha un selector de color, a part del tema: «Del tema» o un de vuit (Escuma, Mar, Ambre, Argila, Sàlvia, Pervinca, Os i Rosa antic). Pinta els botons, els enllaços i el que està actiu, amb una tinta per als temes foscos i una de més fosca per als clars. Tots passen el contrast AA damunt de cada tema i del botó d'enviar.
- **Calma, ara amb verd d'aigua.** L'accent del tema Calma era ambre i es confonia amb els avisos. Ara és verd d'aigua (Mar), amb el blau cel com a segon color, igual a la web i a Android.
- **Android: xats dels vents més bonics i més teus.** Cada xat pot tenir fons de pantalla: cinc de predefinits (marea, alba, posta, nit i sorra) o una foto teva, amb un vel perquè el text es llegeixi. Les bombolles s'agrupen per ratxes i es poden pintar del color del vent, i la mida del text es pot triar (Aparença › Xats o el «…» del xat). Pots posar una foto a cada vent: es retalla quadrada i surt a tot arreu on surt el vent (`/api/winds/photo`).
- **Android: «Treballa sol».** Des del «…» del xat, un vent pot fer tot un projecte sense que l'hagis d'aprovar a cada pas: no et fa preguntes, tria ell i t'ho diu al final. Una franja ho indica i té un botó «Atura». Les portes dures (esborrar fora del projecte, publicar, els túnels i les teves regles «Mai» i «Pregunta'm») continuen preguntant. `POST /api/winds/chat` accepta `autonomous`.
- **Edicions automàtiques vol dir automàtiques.** Amb l'opció activada, escriure o editar un fitxer dins del projecte (també documents d'Office i PDF) ja no obre la finestra d'aprovació. El que surt del projecte continua preguntant. En mode autònom, un `Remove-Item` de PowerShell sobre tot el projecte es tracta com un `rm -rf .`.
- **Vents: sense l'enllaç a Gregal Docs.** A Vents, Gregal Docs ja és a la barra lateral, i el botó repetit de la barra de dalt i de l'inici ha desaparegut.
- **Vents: la barra de desplaçament, a la vora.** El fil ocupa tota l'amplada i la barra de desplaçament queda a la dreta de la finestra, no enganxada a la columna de text.
- **TUI: compositor i entrada nous.** El compositor diu el mode, el context, els permisos i el vent, i la barra d'estat queda mínima. Mentre treballa, una cresta de vent llisca per l'horitzó. En terminals amples, l'entrada té una rosa dels vents.
- **Per dins.** Hi ha un banc de proves de permisos (`docs/banc-proves.ca.md`) que comprova a Codi, als vents i a les colles que la feina normal d'un projecte passa sola i que el que no es pot desfer continua preguntant.

## v1.129.1 - 2026-12-07 - Barra lateral redimensionable

- **La barra lateral es pot fer més ampla o més estreta.** A la web i a l'escriptori, arrossega la vora dreta de la barra (o fes-hi focus i fes servir les fletxes); l'amplada es recorda i un doble clic torna a la del tema.

## v1.129.0 - 2026-12-07 - Tasques llargues que acaben, servidors d'un sol slot i progrés de les colles

- **Les tasques llargues dels vents ja no es queden a mitges.** Quan el stream del model es tallava, una crida d'eina quedava tallada pel límit de sortida o el servidor queia uns segons, el vent donava la feina per acabada o s'aturava amb un error. Ara torna a demanar el pas (fins a dues vegades, amb la consigna de partir la crida si era massa llarga), espera que el servidor torni, i quan reprèn una feina ho fa en silenci, sense tornar a explorar el projecte.
- **Servidors propis d'un sol slot: sense cues de subagents.** Amb un model local (llama.cpp, Ollama, LM Studio o qualsevol servidor compatible a la xarxa local), la investigació d'inici de torn i els subagents feien cua darrere del mateix agent i el torn semblava penjat. Ara hi ha una sola regla: tants subagents alhora com slots diu el servidor (`/props`), o un si no se sap. Si la tasca ja diu el fitxer no hi ha investigació prèvia, i el temps de l'investigador compta des que té lloc, no mentre fa cua. `agent.parallel_subagents` continua manant si hi és.
- **Colles: es veu què fan mentre treballen.** Fins ara una colla no deia res fins que acabava o fallava. Ara el fil diu la volta, el temps que fa que treballa, quant fa de l'últim senyal, què fa cada membre (l'eina i el fitxer) i els fitxers tocats, a la web i a Android, també si has tancat l'app o s'ha tallat la connexió i hi tornes. `GET /api/winds/crew/status` porta aquests camps.
- **Colles: no es tallen per «encallades» quan el model pensa.** El gos guardià només veia les eines, i un membre que escrivia una resposta llarga més de 8 minuts es tallava. Ara el text que arriba del model també compta com a senyal de vida.
- **Colles: la còpia privada del projecte ja no s'emporta les dependències.** `node_modules`, els entorns virtuals de Python i les cachés no es copien, i la còpia té un sostre de 2 GiB: amb projectes grans la colla trigava minuts a començar o omplia el disc.
- **Models que no deixen apagar el raonament.** Un proveïdor que respon 400 «Thinking cannot be disabled» feia fallar el torn sencer; ara es torna a provar sense el camp i es recorda per a les crides següents.
- **Vents: un torn en curs ja no bloqueja enviar a altres vents.** Mentre un vent respon, pots escriure a un altre fil.
- **Per dins.** El bucle de l'agent (`loop.go`, 1.800 línies) queda partit en especificacions d'eines, política de permisos, execució i conductor, i la web, el TUI, Telegram i el mode sense interfície condueixen el torn amb el mateix codi. Un torn aparcat esperant la teva resposta surt com a «waiting» al registre de torns, no com a fallat.

## v1.128.0 - 2026-12-06 - Cap de gabinet, una sola app d'Android, Gregal Docs i skills de Hermes

- **Vents: el cap de gabinet.** Amb el botó «Amb equip» de la portada, o tot sol amb un encàrrec gran (una llista de tres coses o més, o més de 120 paraules), Gregal fa de cap de gabinet. Respon sol el que és ràpid, fa una sola pregunta si li falta una dada que ho canvia tot, o tria de 2 a 4 oficis per a la feina (un vent teu que fa aquell ofici s'hi apunta amb la seva memòria). Els treballadors fan la seva part en paral·lel, per onades, sense preguntar-te cada pas, i el cap ho ajunta en una resposta. A dalt del fil, la barra de l'equip ensenya cada treballador amb la seva cara, l'ofici, l'estat i l'eina que fa servir; tocar-ne un escriu `@nom` per parlar-hi directament. Qualsevol fil amb vents pot afegir o treure el cap (`POST /api/winds/gabinet`), i com que el fil és una rotllana, web, escriptori i Android ja el veuen.
- **Xat compartit: les persones parlen entre elles, i també sense vents.** Un xat compartit es pot crear sense cap vent, i és un xat entre persones; el propietari hi afegeix o en treu vents quan vol. Un missatge per a una persona (`@carla`, «Carla, …» o respondre-li) no fa parlar cap vent, tret que se n'esmenti un. El propietari també hi pot posar el cap de gabinet, que fa treballar l'equip per al grup. Rotllanes, xats compartits i el cap fan servir ara una sola regla de qui respon.
- **Android: una sola app.** Ja no hi ha modes Codi i Vents. La portada és l'única arrel i hi ha un sol calaix, amb la carpeta de treball a la vista, les converses, els vents i un grup «Programar». Xats mostra totes les converses, també les de Codi amb la seva carpeta. Feina és una destinació de la barra de baix (Inici · Avui · Xats · Feina · Vents), en directe i amb insígnia. La Configuració és en un sol lloc, amb el servidor i les connexions, i a partir de 600 dp les destinacions van en una barra d'icones a l'esquerra. Amb l'app tancada, avisa quan una feina llarga acaba, falla o et necessita. El mode Codi manté la barra de baix i el mateix aspecte «Instrument» que la resta.
- **Gregal Docs, una suite d'oficina.** El botó d'ampliar obre Gregal Docs a pantalla completa, amb una portada per demanar el document a Gregal, començar en blanc o partir d'una de sis plantilles (informe, proposta, acta, presentació, revisió i pressupost), i els recents amb cerca. Al costat del document, un assistent el llegeix i el canvia mentre el veus (`POST /api/docs/{id}/ask`), també només la selecció. Nou tema **Gregal** per a Word i PowerPoint, i el tema es tria per document.
- **Skills de Hermes.** Gregal llegeix les skills en carpeta (`nom/SKILL.md` amb `references/` i `templates/`), com Hermes Agent, i l'eina `skill` n'obre els fitxers. `gregal skills import` porta les que Hermes ha après sol i les que hi has instal·lat; les que venen amb Hermes, només amb `--all`. Ensenya què farà i demana confirmació abans d'escriure, i no toca res de Hermes. L'agent també desa el que aprèn: després d'una tasca difícil, escriu una skill (`created_by: agent`) i la pot corregir, però no toca les teves ni les integrades. Els vents veuen les teves skills personals.
- **Menys permisos per res.** El text d'un heretext que va a un programa que no l'executa ja no bloqueja l'ordre. `.venv`, `node_modules` i les altres carpetes de dependències no compten per a l'ús de disc ni per a les fotos de la carpeta. `~`, els camins amb espais i les majúscules a Windows es tracten com ho fa l'eina, i «Sempre» en una carpeta cobreix les subcarpetes. La pregunta diu què es vol fer i per què.
- **Vents: amb l'Autonomia total fan la feina sense preguntar cada pas.** Els vents continuen preguntant les portes dures: esborrar fora del projecte, instal·lar, publicar, enviar un fitxer de fora, el navegador i les teves regles «Pregunta'm». En un torn de només lectura, les ordres que només llegeixen ja no demanen res.
- **La carpeta, a la vista.** A Codi (també a l'inici) i als Vents, un xip sota el camp diu a quina carpeta es treballa, i fent-hi clic es canvia.
- **Colla: diu per què no s'ha fet una cosa.** Cada negativa porta el motiu (la regla, els fitxers assignats, el que ha dit el revisor, o que l'aprovació no ha arribat a temps), i el model no torna a intentar el mateix. Un membre que treballa ja no es talla per inactivitat.
- **Vents: la conversa nova surt a la barra de seguida, treballant.** En enviar, la conversa hi surt amb la cara del vent i el missatge de títol, i diu que treballa fins que arriba la resposta.
- **Vents: la foto de la resposta és del que parla, i no surten capses buides.** La imatge s'escull pel títol i el nom del fitxer, no per trossos de paraula, i la Viquipèdia ja no torna errors 429 als vents.

## v1.127.0 - 2026-12-05 - Identitat «Instrument» i un navegador que diu què aproves

- **Identitat pròpia: «Instrument».** El tema de casa deixa el negre fred amb pervinca i llum ambiental, que és l'aspecte per defecte de les eines d'IA, i passa a grafit (`#0D1417`) amb un sol accent ocre (`#E0A458`); en clar, blanc net amb ocre fosc. La lletra és IBM Plex Sans i Plex Mono, que van amb l'app. Radis més petits, els passos d'un torn en una caixa amb capçalera i files en mono, el codi en línia en pastilla i un punt ocre a la fila activa. Tot el text continua passant AA. Els temes inspirats (GPT, Claude, OpenCode…) no canvien.
- **Barra d'icones a la web i a l'escriptori.** Una barra de 52 px a l'esquerra porta a Codi, Vents, Docs, Notes, Navegador (a Codi) i Configuració, i substitueix les pestanyes Codi|Vents a partir de 761 px d'amplada. L'escriptori arrenca amb la mateixa paleta i les icones són noves (rajola grafit amb la ratxa ocre). A Android, el tema per defecte torna a ser «Gregal», amb els mateixos colors.
- **El permís del navegador diu què aproves.** La targeta deia «navegador: actua sobre la pàgina (click)» amb només una referència interna (`e142`). Ara diu l'acció, l'element pel seu nom visible i el lloc: «Clic a «Accepta les galetes» (botó) a exemple.com», «Escriure «auriculars» a «Cerca» i prémer Enter», «Executar JavaScript a exemple.com: …». Si l'element no es reconeix, ho diu («un element desconegut de exemple.com») en lloc d'ensenyar l'id, i un lot de passos els resumeix tots.
- **Vents: el teu missatge ja no desapareix mentre el vent respon.** Si sorties del fil i hi tornaves, o recarregaves l'escriptori, mentre el vent treballava, el fil es tornava a llegir del servidor, que encara no tenia el missatge (es desa amb la resposta), i només quedava «Cercant informació · 1m 20s». Ara el servidor hi afegeix el missatge del torn en curs i el que hi has afegit mentre treballava (`inflight: true` a `/api/winds/chat`, `/api/winds/rotllana` i `/api/winds/session/open`), i en obrir el fil torna a sortir «Treballant…» fins que arriba la resposta. Si el que afegeixes arriba quan el model ja ha acabat i ningú no escolta el torn (has recarregat), es desa al fil en lloc de perdre's.
- **Vents: el que el vent diu abans de les eines es queda a la vista.** «Buscaré els millors auriculars…» sortia un instant i desapareixia quan el vent cridava una eina; fins al final només es veia que pensava o cercava. Ara es queda damunt dels passos, en gris i més petit, i en acabar el torn ja es desava al fil.

## v1.126.0 - 2026-12-05 - Android amb portada nova, memòria estructurada i targetes que no es trenquen

- **Targetes tallades: ja no surten com a JSON.** Quan una resposta es tallava per `max_tokens` a mig bloc (una comparació `gregal-compare`, per exemple), alguns models (GLM) començaven la continuació amb una tanca nova (```` ``` ````). Enganxada al tros d'abans, aquella tanca tancava el bloc a mitja paraula: sortia un bloc de codi amb mig JSON i la resta com a text («mica més de pes…»). Ara la continuació s'enganxa sense la tanca, i la consigna de continuar demana no obrir cap bloc nou.
- **Una targeta trencada, un avís net.** A la web i a l'escriptori, una targeta amb el JSON tallat es repara (es tanquen la cadena, les llistes i els objectes que han quedat oberts); si tot i així no arriba al mínim, surt «Aquesta targeta no s'ha pogut mostrar», i mentre encara arriba, «Preparant la targeta…». Mai el JSON cru. Una comparació sense títol es pinta igual, i una targeta escrita tota en una línia (```` ```gregal-plan {…}``` ````) ja no s'empassa el text que ve després.
- **El lateral de l'ordinador dels vents ja es pot tancar a l'escriptori.** A l'app d'escriptori (Windows i Linux) els botons de minimitzar, maximitzar i tancar de la finestra es dibuixen a la cantonada de dalt a la dreta, i als vents tapaven la creu del lateral de l'ordinador (i també «Més opcions» i «Notes» de la capçalera del xat): un cop obert, l'ordinador no es podia tancar. Ara la capçalera que toca la vora dreta (la del xat o la del lateral: ordinador, document, navegador o vista prèvia) els deixa lloc. A més, quan obres l'ordinador des del menú, el botó del lateral de la capçalera apareix i l'obre i el tanca, i Esc el tanca si hi tens el focus. Un cop el tanques, un torn següent que fa servir l'ordinador ja no el torna a obrir sol: el botó hi posa un punt. A la web no hi canvia res de lloc.
- **Les converses del calaix d'Android i de la barra web ja no surten en blanc.** Un títol buit o que començava per un salt de línia deixava la fila sense text (a Android, d'una sola línia; a la web, la fila buida). Ara es mostra la primera línia amb text, o el nom, o «Conversa sense títol». A més, el calaix de Codi d'Android deixa de llistar les converses d'una carpeta que ja no existeix (el servidor ja les marcava com a `missing`): obrir-les només donava un error.
- **El fosc de casa deixa el negre pur i hi ha «Negre pur» a Preferències.** El fons passa a una nit de pissarra (`#0B0D12`, superfícies un graó més clares) amb una llum ambiental suau a dalt de la conversa (l'accent i, a Vents, el color del vent amb qui parles; només a Fosc, Calma i OpenCode). Qui vulgui el negre d'abans (AMOLED) tria el tema `negre` a Preferències → Aparença o amb `theme: negre` al TUI.
- **Android: portada nova, barra de baix i tema Atmosfera per defecte.** La portada dels Vents és ara com un assistent: salutació, «Què fem avui?», quatre començaments (Organitza'm, Investiga, Vigila, Crea) que omplen el camp, el teu equip i l'activitat recent amb «Veure tot». Una barra de baix (Inici, Avui, Xats, Vents, Codi), també a la portada de Codi, substitueix les pestanyes de dalt: canviar de mode i arribar a l'equip és un toc. Qui no ha triat tema rep *Atmosfera*, un fosc/clar lleugerament blavós (`docs/identitat.md`).
- **Memòria estructurada: notes amb tipus, sense duplicats ni contradiccions.** Els fitxers de memòria passen al format v2 en escriure-hi (la lectura continua acceptant l'antic): cada nota té tipus i es compara amb les que ja hi ha abans de desar-la, així no es dupliquen i les contradiccions es marquen. L'agent té l'eina `memory` per mantenir les notes del projecte, i una revisió periòdica fusiona duplicats, marca obsolets i refà l'índex per tipus.
- **Models locals: el mostreig de la model card arriba de debò al servidor.** Amb un servidor local (llama.cpp, Ollama per `/v1`, LM Studio, vLLM), Gregal ja calculava el mostreig recomanat de cada família (per a Qwen3.8: temperatura 1, top_p 0,95, top_k 20, min_p 0), però només la temperatura sortia a la petició: top_p, top_k, min_p i les penalitzacions es perdien pel camí i manaven els valors del servidor. Ara hi arriben. En un banc de nou tasques curtes amb comprovació automàtica contra Qwen3.8-Flash-Next en un servidor d'un sol slot, els mateixos resultats (24 de 24 tirades) amb un 10% menys de tokens de sortida; el temps es mou dins del soroll entre tirades. Als proveïdors allotjats no s'hi envia res de nou.
- **`local: true` per al teu servidor amb domini.** Un llama-server propi publicat com `https://llm.exemple.cat` no semblava local i no rebia el perfil de models locals. `local: true` al proveïdor el hi dona (mostreig, un subagent cada vegada) i `local: false` el treu a un proxy remot amb adreça de la LAN.
- **Els subagents de `delegate` fan servir la finestra real del servidor.** El pressupost del fill es calculava en preparar `delegate`, abans de sondejar el servidor; amb un servidor de la LAN la finestra encara no se sabia i quedava a 32k. El fill compactava cada pocs passos i cada resum de traspàs eren més d'un minut a un model local (al banc, un cada sis minuts). Ara la finestra es resol a cada crida.
- **`gregal doctor` diu quin perfil rep cada rol local** (el mostreig que s'envia) i avisa de tres valors que al banc local van anar pitjor al rol `code`: `think: no` (més ràpid però va fallar tasques de lectura i es va quedar sense passos), `think: auto` (no va ser més ràpid i va rellegir més prompt: la caché va baixar del 95% al 88%) i `prompt: compact` amb un model gran (sense `bash_background`, engegar un servidor bloquejava; 59 min contra 34). Els resultats, el mètode i la recomanació són a `docs/local-models.md` i `docs/research/local-models-bench.md`.

## v1.125.0 - 2026-12-04 - Un equip d'agents que treballa com una empresa

- **Un equip d'agents que treballa com una empresa.** `gregal equip "objectiu"` (o la vista web «Equip») fa que el coordinador escrigui un contracte: criteris d'acceptació, comprovacions i un lot per rol (backend, docs, seguretat…), cadascun amb la seva zona del codi. Cada cap de rol pot objectar abans de començar, treballa a la seva branca (`gregal/eq-<id>-<rol>`) i pot delegar en subagents; el que edita fora de la seva zona es desfà. Un integrador ho fusiona a `gregal/eq-<id>` i passa les comprovacions, un altre rol revisa cada diff i l'equip continua mentre quedin criteris oberts i pressupost. La teva branca no es toca mai, i l'objectiu es pot reprendre.
- **L'equip et crida quan et necessita.** Una decisió, una revisió o una menció `@persona` (en un xat de vents, en un comentari de codi o a GitHub) és una crida que et surt a les novetats i a la vista «Equip». Una decisió es respon amb una raó. Només s'atura el lot que t'espera; la resta segueix. Des de la web, una ordre que demana permís també arriba com a crida «Permet / Denega».
- **Pressupost que atura.** `team.budget` (per dia, per rol i per objectiu) atura l'equip quan s'arriba al límit, i hi ha un interruptor per aturar-ho tot.
- **Automanteniment amb GitHub.** Les issues que una persona etiqueta amb `gregal` les treballa l'equip i n'obre una PR en esborrany perquè la revisis. Mai fusiona ni empeny a `main`, té un màxim de PR obertes i el text de la issue es tracta com a dada. Opcionalment, cada rol proposa una millora per setmana. Webhook de GitHub signat i passada periòdica.
- **El projecte continua sent teu.** Abans d'una bifurcació de disseny l'agent et presenta les opcions (eina `decide`); tries amb una raó i queda escrit a `.gregal/decisions/`. Explicació del diff, preguntes de defensa espaiades i el mapa de qui ha escrit cada part (`/perque` i `/mapa` al terminal, vista «Equip» a la web). Al nivell `full`, preguntes automàtiques quan l'equip acaba.
- **Colles i rotllanes que no es queden esperant.** La colla ja no s'atura per cada suposició (les apunta a «Hem suposat»), el revisor veu què havia de fer cada part i com era abans, cada membre té el seu estat i a les rotllanes qui no porta el fil pot passar.
- **Una escriptura gran tallada per max_tokens ja no fa perdre minuts.** Amb un model local lent (Halogen, ~30 tokens/s, límit 8192), un `write` gegant es tallava, el reintent el tornava a demanar amb el límit doblat (16384, uns 8 minuts) i es tornava a tallar, fins a tres cops. Ara el límit només es dobla si l'intent tallat ha estat ràpid (menys de 60 s); una crida que es torna a tallar després de la consigna de partir-la no es reintenta més i el torn acaba amb una nota; i la consigna demana trossos de ~3.000 tokens (uns 150 línies) en lloc de 8.000.
- **Subagents per model, amb límits per a servidors lents.** `agent.subagents` del `config.yaml` defineix tipus amb nom (explora, implementa, revisa…), cadascun amb el seu rol o model (qualsevol proveïdor compatible amb OpenAI, també local de context curt), eines, mode, passos i `timeout_s`; l'agent els tria amb `agent: <nom>` a `delegate`, i un fitxer de `.gregal/agents/` amb el mateix nom els substitueix. A la tirada de benchmark amb el model local, dues tasques delegades van trigar 1.099 s i el pare esperava sense cap avís. Ara, amb un servidor local, cada subagent s'atura als 240 s amb el que ha reunit, una tasca genèrica sola es rebutja perquè el pare la fa més de pressa («fes-ho tu»), i un subagent que triga més de 90 s fa que el pare vegi una nota `[SLOW]`. Amb proveïdors remots, 480 s i res més. Es canvia amb `agent.subagent_timeout_s`, `agent.subagent_warn_s` i `agent.subagent_single`. Vegeu `docs/manual.md` i `docs/local-models.md`.

## v1.124.0 - 2026-12-04 - Gregal acaba tasques llargues, decideix abans de començar i mira les apps que fa

- **Mirar una app d'escriptori en una sola crida.** Quan Gregal construeix una app amb finestra (egui, Tauri, Electron…), per veure com queda havia de tancar la instància vella, engegar-la, esperar i fer la captura: tres o quatre passos cada vegada. En una tasca llarga mesurada (un IDE en Rust) això era gairebé la meitat del temps: 45 captures i 29 llançaments de 334 crides. Ara `bash_background` accepta `capture` amb part del títol de la finestra: engega l'ordre, espera la finestra nova (no una instància que ja hi fos), n'adjunta la captura i tanca l'app (`keep: true` la deixa oberta). Si l'app peta abans d'obrir la finestra, la mateixa crida torna el que ha escrit. Com que és una ordre, hi passen els mateixos permisos que a qualsevol altra.
- **Decidir abans de començar.** En una tasca autònoma sobre un projecte nou, Gregal triava l'stack sol al primer minut i ningú no ho revisava. Mesurat amb «fes un IDE en Rust» tres vegades: sempre una interfície nativa feta a mà, raonant des d'un sol requisit («ràpid»), i després desenes de lectures del codi font de la llibreria. Ara, abans d'escriure codi, el rol `think` (o el reviewer, si no n'hi ha) numera els requisits, compara dues o tres opcions contra tots, en tria una i diu què cal provar primer. La decisió es veu al començament de la tirada i s'afegeix a la tasca. Només passa en mode autònom i en un projecte nou (cinc fitxers o menys); si la tasca ja diu amb què s'ha de fer, no s'hi afegeix res. És una sola crida i `plan.decision: off` l'apaga.
- **Una paraula prohibida dins d'un argument ja no tanca una tasca llarga.** En una tasca autònoma de dues hores, Gregal va provar un script seu amb `printf '{"op":"shutdown"}' | python helper.py --force-plain`. El filtre d'ordres perilloses la va bloquejar per la paraula «shutdown», el model ho va tornar a provar d'una altra manera, també bloquejada, i la tasca es va tancar al minut 15 amb la feina a mitges. Eren tres errors. Una opció llarga d'un script (`--force-plain`) feia tractar tota la comanda com a codi dins d'una cadena, on es mira paraula per paraula: ara només ho fan les opcions que de debò porten codi (`-c`, `-e`, `--eval`…). Quan la paraula sí que és dins de codi en una cadena (`python -c`), el motiu ara diu què passa i com continuar (posar el codi o les dades en un fitxer). I dues ordres diferents bloquejades ja no tanquen la tasca: en calen quatre de seguides; les ordres repetides continuen tancant-la a la segona. L'ordre `shutdown` de debò continua denegada sempre.
- **Captures de pantalla amb deepseek i altres proveïdors estrictes.** Quan una eina tornava una imatge (una captura, una pàgina d'un PDF), el pas següent fallava amb un HTTP 422 a opencode Go («tool.content: Input should be a valid string»): l'especificació de Chat Completions només admet text als resultats d'eina. Ara la imatge va en un missatge d'usuari just després dels resultats, com ja es feia amb l'API Responses, i una tasca que verifica la seva interfície amb captures ja no queda tallada.
- **Icones en lloc d'emoji per adjuntar.** El menú del clip de l'escriptori i la web (imatges, document, carpeta, carpeta externa, canvia de projecte) feia servir emoji, que canvien de forma i de color a cada sistema i quedaven en una línia a part. Ara són icones de traç del mateix joc que la resta de l'app, al costat del text. A Android, el «+» de Codi porta les mateixes icones que el de Vents.
- **«Ves al final» arriba al final i s'hi queda.** A l'escriptori, la web i Android, el botó feia un desplaçament fins a on era el final en el moment de tocar-lo: si la resposta continuava escrivint-se, s'aturava a mig camí o feia un salt. Ara hi va de cop i la conversa queda enganxada al final mentre creix (text en viu, imatges que carreguen tard, blocs que es pinten després) fins que tu tornes a pujar amb la roda, el dit o les tecles.
- **Android: el calaix ja no s'obre sol.** Qualsevol lliscament de costat sobre la pantalla (un bloc de codi o una taula al límit, una fila de xips, un desplaçament una mica en diagonal) obria el calaix a sobre del xat, i a la vora esquerra es barallava amb el gest d'enrere del sistema. Ara s'obre amb ☰ i es tanca lliscant.
- **Escriptori i web: un compositor amb quatre controls.** Abans n'hi havia set sempre a la vista, i dos no s'entenien (una ≡ per «Planifica primer» i un punt de color per al permís). Ara hi ha el «+» a l'esquerra i, a la dreta, el model, el micròfon i enviar. El «+» porta el que adjuntes i, a sota, «Com treballa»: Planifica primer, Permisos i Raonament. Cadascun surt al compositor com a xapa amb el seu nom només quan no és el de sempre: el pla activat, «Autonomia total» o «Només lectura», o un raonament que no sigui «Per defecte».
- **Icones en lloc d'emoji per adjuntar.** El menú del clip de l'escriptori i la web (imatges, document, carpeta, carpeta externa, canvia de projecte) feia servir emoji, que canvien de forma i de color a cada sistema i quedaven en una línia a part. Ara són icones de traç del mateix joc que la resta de l'app, al costat del text. A Android, el «+» de Codi porta les mateixes icones que el de Vents.
- **Escriptori i web: la barra lateral, més neta.** A dalt, «Nova conversa» i la cerca; al mig, una sola llista de converses (les fixades a dalt, després els projectes i «Altres»); a baix, «Espais», plegable, amb Programat, Docs, Backlog, Memòria i Coneixement, i «Més eines» per a la resta; al peu, només el perfil, amb Preferències i les dreceres al seu menú. «Nova conversa» porta al xat des de qualsevol vista, i Memòria, Backlog i Drassana tenen icona pròpia.
- **Android: el calaix de Codi, com el de Vents.** La conversa nova, les cinc converses recents del projecte i «Totes les converses»; «Feina» (encarregar, Backlog, Automatitzacions) i «Eines» (Carpeta, Notes, Docs, GitHub), plegables; i al peu l’avatar, que obre «Nom i foto», Preferències, el canvi de servidor i Surt.
- **Vents: els encàrrecs continuen sols fins que acaben.** Demanes a un vent «fes-me una app» o «fes-me una web», tanques l'app i hi continua treballant. Si la feina no hi cap en un torn, ja no tanca amb una resposta a mitges i «Continua»: diu que segueix en segon pla i hi treballa fins a 8 hores (o 400 passos), es desa a cada pas i, si el servidor es reinicia, continua des d'on era sense repetir a cegues el que estava fent. Quan acaba, o si et necessita, t'avisa al mòbil al mateix fil. Si s'encalla (tres tandes sense canviar cap fitxer), para i t'ho diu. Mentrestant, el que li escrius li arriba al moment i «Atura» el para.
- **Vents: les eines per construir, abans de començar.** En un encàrrec, el vent sap quines eines té la màquina (JDK, Gradle, SDK d'Android, Node, Python…) i què li cal per fer i lliurar un APK, encara que no tingui poders de servidor. Si li falta alguna cosa, demana totes les instal·lacions d'una vegada, al principi, i no a mitja feina.
- **Vents: el resultat t'arriba al mòbil.** Si un encàrrec ha construït un APK (o un altre instal·lable) i no te l'ha enviat, el servidor te l'envia sol amb l'enllaç a la resposta. Els fitxers que un vent t'envia surten al seu prestatge.
- **Vents: un encàrrec no acaba sense provar-ho, i pregunta una sola vegada.** Si el vent vol acabar després de canviar fitxers sense haver-ho construït ni provat, torna a la feina a provar-ho i arreglar el que falli abans de lliurar-ho. Quan aproves una instal·lació o una baixada, la resta de les del mateix encàrrec ja no et pregunten; esborrar o treure paquets sí. En segon pla, un build llarg o un model local lent ja no es tallen cada 15 minuts, i amb models d'1M de context l'encàrrec es manté per sota de 240k tokens.
- **Android: baixades sense omplir la memòria, i l'APK s'instal·la.** Els documents i els fitxers que t'envia un vent es baixen a trossos, no sencers a la memòria. Un APK obre directament l'instal·lador d'Android.
- **Drassana: Gregal treballa sol un projecte a GitHub o Gitea, peça a peça, durant hores o dies.** Un model bo escriu un pla (format a `docs/drassana.md`); cada peça passa per issue, branca, model treballador (pot ser un de local), comprovacions, revisió independent, PR, CI i fusió a una branca d'integració (`drassana`), que fusiones a `main` quan vulguis. El codi porta tota la comptabilitat: mai fusiona en vermell ni un commit diferent del comprovat, no fa força-push, té límits d'intents, camins protegits i mida màxima, i una peça encallada queda bloquejada amb el motiu a la issue mentre continua amb la següent. Sobreviu reinicis (estat a disc, `LOG.md` llegible), un explorador obre issues noves quan la cua és buida (amb límit diari), i les releases obren la seva PR i aturen el recorregut. Panell **Drassana** a la web i l'escriptori (peces, selector d'issues obertes per atacar-les, registre, pla nou amb assaig sense empènyer res) i `gregal drassana validate|run|status` al terminal. Configuració a `drassana:`.
- **Eines de fitxers: els camins /c/… de Git Bash van a C:/… a Windows.** Quan el model escrivia `/c/dev/projecte/Cargo.toml` (com a Git Bash), Windows ho llegia com a `C:\c\dev\projecte\Cargo.toml`: el fitxer anava a parar fora del projecte, el write deia «escrit» i el model perdia passos buscant-lo. Ara `write`, `read`, `edit`, `patch`, `grep`, `glob` i la resta d'eines de fitxers hi entenen `C:/dev/projecte/Cargo.toml`, i el permís mira aquest mateix camí (dins del projecte passa sol). `/mnt/c/…` i els camins de Linux i macOS no canvien.
- **Android: la revisió visual, primera part (superfícies i talls).** La portada de Codi duu la salutació en la tinta del tema i cap lluïssor, i els compositors marquen el focus només amb la vora d'accent. A Avui, les targetes són planes i els botons, discrets. Amb el mòbil estret i la lletra gran ja no es tallen els botons de Feina, les rajoles de Gregal Docs, el títol d'Automatitzacions ni els filtres del Backlog, i l'adreça del servidor de Preferències › General no es parteix en tres trossos. Preferències té una sola vora i capçaleres d'un sol estil, i «Canvia de servidor» del calaix ja no sembla desactivat.
- **Android: errors de connexió en paraules.** Si el servidor no respon, l'avís diu «No arribo al servidor» en lloc de l'excepció de xarxa, i un missatge de Codi que no ha sortit torna al camp perquè no l'hagis de tornar a escriure. Si el servidor ja no accepta la clau, la pantalla de connexió ho diu i s'obre a la pestanya «Clau», sense la benvinguda de primer cop. Una conversa buida surt com a «Conversa sense títol» i sense la data «01-01 00:00».

## v1.123.0 - 2026-12-03 - Escriptori i Android més nets

- **Escriptori: més net i més tranquil de llegir.** Una sola escala de lletra (el text a 15 px), els dos radis d'Android (8 i 16), una columna de lectura de 760 px i res en majúscules forçades. La teva bombolla, la portada i les targetes d'Avui són planes, sense degradats, lluïssors ni barres d'accent; les ombres només queden als elements que suren.

- **Escriptori: focus i eines més clars.** Els camps enfocats porten un sol anell, els botons tenen estat premut i una eina oberta és una sola superfície en lloc de tres caixes; un torn aturat queda plegat en una línia. La fletxa del projecte va després del nom i les cares dels vents són més grans i sense cercle.

- **Escriptori: arranjaments de la revisió visual.** A 900 px les icones de la capçalera ja no queden tallades, la fletxa del carrusel d'Avui no tapa el text i la barra de Vents deixa llegir els títols (sense el markdown cru). La cerca de converses buida té «Neteja la cerca», la franja sense connexió diu «No hi ha connexió amb Gregal · ho torno a provar…» i la pantalla d'error no ofereix canviar una connexió fixada. El text en viu apareix seguit en lloc d'a batzacades.

- **Android: la mateixa neteja.** Dos radis (8 i 16), sense majúscules forçades, i els passos d'eines són una frase d'una línia que es desplega en tocar-la.
- **«Sempre en aquest projecte» de debò.** El «Permet sempre» de Codi era només de la sessió: una conversa nova o un reinici del servidor el feia oblidar i tornava a preguntar. Ara es desa per a la carpeta del projecte i per a cada usuari, sobreviu a converses noves i reinicis, i els vents del mateix projecte també el respecten (i ofereixen el mateix botó a les seves targetes). Una ordre encadenada es recorda pel que fa (`cd android && ./gradlew assembleDebug 2>&1 | tail` → `gradlew assembleDebug`) i un `git_commit` no depèn del missatge. Instal·lar, baixar, esborrar fora del projecte, els serveis del sistema i publicar en públic continuen preguntant cada cop. `GET/DELETE /api/permissions/remembered` els llista i els oblida.

- **«Permet sempre» d'una ordre encadenada torna a coincidir.** Una ordre com `cd android && ./gradlew assembleDebug 2>&1 | tail` es recorda pel programa de cada etapa (`gradlew assembleDebug`): les etapes que no fan feina (`cd`, `echo`, `tail`, `2>&1`) no compten, i `./gradlew assembleDebug` sol ja no torna a preguntar. Una redirecció a un fitxer, `$(…)`, `&` al fons o un programa desconegut continuen recordant només l'ordre exacta. `git_commit` es recorda sense el missatge.

- **Android: tocar un avís obre la conversa que toca.** Un torn de Codi acabat al servidor, o que espera el teu permís o la teva resposta, obre aquella conversa (també amb l'app tancada); abans arribava com a novetat del vent Gregal i obria el seu xat buit. El permís que demana un altre vent (Xaloc…) porta el seu nom i obre el seu xat, i la resposta d'un permís aparcat torna al xat del vent i no a una rotllana inexistent.
- **Un permís contestat no torna a sortir.** Quan respons una aprovació o una pregunta (al mòbil, a l'escriptori o en una altra pestanya), els altres clients tanquen el diàleg i treuen l'avís «Gregal t'espera». Abans el mòbil, en reconnectar, tornava a mostrar una aprovació ja contestada i en respondre-la deia «caducada».
- **Android: els fitxers que envia l'agent es baixen a l'app.** Un enllaç de `send_file` (`/f/…`) o un fitxer d'una web publicada (`/share/…`) ja no s'obre al navegador sense la clau: es baixa en streaming amb el progrés, i un APK obre l'instal·lador (si cal, primer el permís d'instal·lar apps, i en tornar s'instal·la sol). La resta de fitxers s'obren amb l'app del telèfon.

## v1.122.0 - 2026-12-03 - Actualització automàtica de l'escriptori arreglada

- **Escriptori: l'actualització automàtica torna a funcionar.** Les últimes versions de l'app sortien sense les dependències d'`electron-updater` (`builder-util-runtime`, `js-yaml`…) dins l'`app.asar`, perquè es construïen amb un `node_modules` enllaçat; l'app es quedava en «actualització manual» i calia baixar l'instal·lador. Ara la comprovació de la release verifica que hi són totes, i si `electron-updater` no carrega l'app diu per què al registre. Per passar a aquesta versió cal instal·lar-la a mà una última vegada.
- **El TUI ja no s'embruta amb línies de registre.** Avisos interns com «notes: 1 injectades a …» sortien enmig de la pantalla i trencaven el quadre d'escriure. Ara, mentre el TUI és obert, van a `tui.log` a la carpeta de dades del perfil; els modes sense TUI (`-p`, servidor, Telegram) continuen escrivint-los a stderr.
- **El cost descompta la cache del proveïdor.** Els tokens d'entrada que DeepSeek, Claude o OpenAI serveixen de la seva cache es cobren al preu de lectura de cache (el del catàleg, o `cache_read` a `cost:`), i no al preu d'entrada sencer. A `/stats`, al resum del torn, a `-p`, al taller web i al límit de cost autònom, una sessió llarga ja no surt diverses vegades més cara del que és. Si el model no té preu de cache, es cobra com abans.
- **`send_file` ja no publica qualsevol fitxer del disc.** L'enllaç `/f/` és públic (qui el té, el baixa), i l'eina passava sense preguntar amb qualsevol ruta: un vent o un agent desviat per una injecció de prompt podia publicar `~/.ssh/id_rsa` o el `config.yaml` amb les claus. Ara només passen sols els fitxers del projecte de la sessió, de la carpeta de projectes dels vents, dels seus documents i imatges i de les sortides del Gregal (renderitzats, captures). Qualsevol altra ruta demana permís, i en mode autònom, on ningú no el pot donar, es denega. Els fitxers de secrets coneguts (`.ssh/`, `config.yaml`, `.env*`, clauers, credencials, magatzems de claus i els fitxers de tokens del Gregal) i qualsevol fitxer que porti una clau privada no es publiquen mai, tampoc amb un permís del config ni a través d'un enllaç simbòlic.
- **Els enllaços de fitxers enviats caduquen als 7 dies.** Passat aquest temps l'enllaç dona «no trobat» i la còpia s'esborra de la carpeta pública.

## v1.121.0 - 2026-12-02 - Actualitzacions soles amb l'app oberta

- **Escriptori: les actualitzacions es comproven soles mentre l'app és oberta.** Abans només es mirava en arrencar: si l'app quedava oberta (o a la safata) quan sortia una versió nova, no ho veies fins que la reiniciaves i havies de baixar l'instal·lador a mà. Ara torna a mirar cada hora, en despertar l'ordinador i quan tornes a la finestra (si fa més de 10 minuts), i la versió nova es baixa sola com sempre.

## v1.120.0 - 2026-12-02 - Línia del torn alineada i sessions que t'esperen

- **La línia «Executa…» del torn, a la columna de la conversa.** Quan la resposta ja s'escrivia sota el bloc de feina, la línia viva ocupava tota l'amplada i sortia arran de la barra lateral, lluny del text i del quadre d'escriure.
- **Una sessió que espera la teva resposta ho diu sempre.** El servidor indica a la llista de sessions quan n'hi ha una amb una pregunta o una aprovació pendent, i la barra lateral i les pestanyes en mostren «Necessita resposta» encara que hagis recarregat o l'hagis engegat des d'una altra finestra. Abans semblava que treballava i la pregunta caducava sense que la veiessis.

## v1.119.0 - 2026-12-02 - Captures i converses acabades a la barra

- **L'agent mira el que canvia a la interfície.** Eina nova `screenshot`: captura una finestra (una app d'escriptori, Electron, un terminal amb un TUI), l'emulador Android (adb) o tota la pantalla, i l'adjunta perquè el model la vegi. Una finestra o l'emulador no pregunten; tota la pantalla sí. A Windows, Linux (X11/Wayland) i macOS (pantalla sencera).
- **Porta visual.** Si un torn de codi toca fitxers d'interfície (CSS, HTML, pantalles, el TUI…) i no ha mirat mai el resultat, abans de tancar se li demana una vegada que en faci una captura i ho comprovi.
- **Barra lateral: les converses que han acabat i no has obert duen un punt.** Quan una sessió acaba la feina mentre ets en una altra, la seva fila té un punt de color fins que l'obres (es recorda entre recàrregues). El «Treballant» de les files i de les pestanyes és ara una onada de tres punts, i amb «reduir moviment» queden quiets.
- **Canviar de pestanya ja no confon quina conversa és oberta.** Si la llista de converses arribava just després de canviar de sessió, la barra marcava com a oberta la de la pestanya d'abans (i aquella no rebia el punt de no llegida en acabar). I amb Ctrl+T el cursor va directe al quadre d'escriure: abans el que escrivies tot seguit no anava enlloc.

## v1.118.0 - 2026-12-02 - Revisor autònom centrat i TUI més net

- **Mode autònom: el revisor dels checkpoints mira només la feina del torn.** Abans revisava tot el diff del directori, també la feina sense commit d'una altra sessió, i demanava canvis sobre codi que el torn no havia tocat. Ara compara amb com era el directori quan va començar el torn, veu les sortides de `go test` i similars que l'agent ja ha corregut, i no torna a revisar un diff que no ha canviat.
- **Cerques més ràpides en repos amb worktrees.** `grep` i `glob` ja no entren a `.claude/worktrees` ni a `.gregal/worktrees`, que són còpies senceres del projecte.
- **TUI més net.** A Windows Terminal, «autonomia total» feia saltar una fila tota la pantalla (el ⚠ de l'abast ocupava dues columnes) i el peu de l'entrada quedava trepitjat per la barra; ara l'abast total surt en color d'avís, sense el glif. Les respostes es tornen a pintar quan la finestra canvia d'amplada, en lloc de quedar tallades a trossos («preguntes. Què» / «fem?»). El mode ja no surt dues vegades (el diu la barra i el color de la vora), i en repòs la barra no diu «llest».
- **Navegador: la targeta de permís diu què aproves.** Quan un vent (o l'agent) vol clicar, escriure, triar una opció, pujar un fitxer o executar JavaScript en una pàgina, la targeta ja no diu «navegador: actua sobre la pàgina (click)» amb una referència interna com `e142`, sinó l'acció, l'element pel seu nom visible a la pàgina i el lloc: «Clic a «Accepta les galetes» (botó) a exemple.com», «Escriure «auriculars» a «Cerca» (quadre de cerca) a exemple.com i prémer Enter», «Executar JavaScript a exemple.com: «…»». Si l'element no es pot identificar ho diu clar («un element desconegut de exemple.com») en lloc d'ensenyar l'id. Els lots de passos es llegeixen pas a pas.

## v1.117.0 - 2026-12-02 - Escriptori connectat a un servidor

- **Escriptori: connecta't a un servidor des de l'app.** Preferències → General → «On treballa Gregal» (o el menú «Connexió…») obre una finestra per triar entre «Aquest ordinador» i «Un servidor». Escrius l'adreça (`gregal.casa.cat`, `192.168.1.20`…), un punt et diu si respon, i entres amb usuari i contrasenya, amb un codi d'invitació o amb la clau del servidor. Els servidors on has entrat es recorden per tornar-hi amb un clic, l'app canvia sense reiniciar i en tornar-la a obrir recorda on eres.
- **El token, xifrat.** La contrasenya va directa al servidor i no es desa; l'app només guarda el token, xifrat amb el teu usuari del sistema. Si el servidor el revoca, la finestra de connexió s'obre perquè tornis a entrar. Si el servidor no respon, la pantalla d'error té «Canvia la connexió».

## v1.116.0 - 2026-12-02 - Vents que només pregunten pel que és delicat, i sudo segur

- **Vents: només pregunten pel que és delicat.** Provat amb casos reals (una web amb npm, Python amb venv, `git clone`, túnels, llegir fitxers, cercar): amb la teva configuració ja no pregunten per la feina normal. Escriure fitxers de pas a `/tmp` no pregunta i, a Windows, els camins `/c/…` de Git Bash compten com a projecte.
- **Vents: posar un servei a internet pregunta sempre.** Obrir un túnel públic (`ssh -R`, cloudflared…) és un permís de tipus «públic», també des de la shell; abans passava sense preguntar. `dpkg -i`, `rpm -U` i `msiexec` compten com a instal·lar.
- **Vents: sudo amb la contrasenya segura.** Quan una ordre necessita root, el vent ensenya l'ordre exacta en un formulari segur; escriure la contrasenya l'aprova. Va a sudo per l'entrada estàndard, l'ordre de root no la pot llegir, i no es desa enlloc: viu en memòria uns minuts i s'oblida en acabar el torn. Una sola ordre simple per sudo, i cada ordre es continua aprovant. A Windows ho diu clar i et dona l'ordre.

## v1.115.0 - 2026-12-01 - Vents que no repeteixen permisos i avisos de Windows que diuen què ha passat

- **Vents: comprovar no és baixar.** Mirar si una web o un túnel respon (`curl -o /dev/null`, `wget --spider`) ja no demana permís de baixada, encara que l'adreça acabi en `.apk` o `.zip`. Al revés, `curl -sSLO` sí que compta com a baixada.
- **Vents: un permís de baixada val una estona.** Si aproves una baixada d'un servidor, les següents del mateix servidor no tornen a preguntar durant 30 minuts. Instal·lar, esborrar fora del projecte o tocar el sistema continuen preguntant cada vegada.
- **Escriptori: avisos de Windows útils.** L'avís porta el títol de la conversa i el començament de la resposta en lloc de «Tasca completada (pas 0)», i tocar-lo obre aquella conversa (o la novetat del vent). L'app es registra a Windows amb el seu nom, així que els avisos surten com a Gregal i es poden configurar.

## v1.114.0 - 2026-12-01 - Pestanya del vent a la vora de l'escriptori

- **Escriptori: pestanya del vent a la vora de la pantalla (opcional).** A Preferències, «Pestanya del vent a la vora de la pantalla» converteix el penell flotant, quan el deixes a la vora dreta o esquerra, en una pestanya sempre visible amb la cara d'un vent, el nombre de novetats per llegir i un «+». La cara obre el vent amb la novetat ressaltada, el «+» comença una conversa nova i el clic dret en fixa un altre. Ve apagada: sense activar-la, el penell s'enganxa a la vora com sempre.

## v1.113.0 - 2026-12-01 - Vents tranquils i ben repartits

- **Portada dels Vents tranquil·la.** El camp d'escriure és el primer i es veu sense fer scroll; a sota, discrets, Gregal i els quatre vents que fas servir més (cara i nom, l'especialitat al títol) i «Tots els vents · N». Ja no hi ha la graella de tots els vents amb una píndola de color cadascun, ni a la portada ni a la barra lateral. També a Android, on hi caben cinc cares sense lliscar.
- **Vents més aireats.** La conversa es queda ampla però centrada, amb aire als costats; les taules van dins d'una targeta. El selector de vents de la barra té la cara més gran sobre el color del vent, el nom i l'especialitat a sota; les converses porten l'hora. Les novetats són un punt discret i l'estat del vent («Treballant…», «Fet») és text gris en lloc de píndoles.

## v1.112.0 - 2026-12-01 - Vents que acaben la feina i barra lateral endreçada

- **Vents que acaben la feina.** Un «fes una web» es fa sencer: el vent la construeix, la prova, la publica amb un enllaç privat i te l'ensenya, sense parar a cada pas. El torn continua sol fins a acabar (abans s'aturava al pas 11 de 12), té 60 passos i 15 minuts per ronda sense comptar l'espera dels permisos, i «Endavant» o una petició en subjuntiu amb «A fons» ja compten com a feina.
- **Vents que no ho pregunten tot.** Dins la carpeta de projectes, escriure, editar, executar, publicar en privat i provar la pròpia web amb el navegador passen sols, encara que el mode Codi demani abans de canviar. Continuen preguntant per fer-ho públic, esborrar fora del projecte, instal·lar al sistema i les regles «Pregunta'm». Dos vents ja no comparteixen la mateixa carpeta de projecte.
- **Vents més ràpids i coherents.** El system dels vents és estable dins de cada conversa i la cache del prompt s'aprofita molt més des de la primera crida. El model triat per a un vent ja no es perd en reprendre una conversa ni en reiniciar, i el selector en mostra el nom.
- **Barra lateral sense duplicats.** Projectes a dalt, desplegables amb les seves converses i les subsessions niuades sota la conversa mare; a sota, només les converses sense projecte. `/api/sessions` porta `project_dir` i `parent`.
- **Conversa més neta (web i escriptori).** La targeta de permís sempre a la vista i resolta en aturar; la frase grisa de les eines en gerundi mentre corren; «Treballant» només a la conversa que treballa; el títol canvia en obrir-la; temps visible mentre un vent cerca informació.
- **Visor del panell lateral.** Els documents Office del projecte es veuen com a paper (`/api/file?raw=1`), les pestanyes no es tallen, les imatges tenen suggeriments propis, la web es previsualitza dins un telèfon i el codi surt acolorit per llenguatge.

## v1.111.0 - 2026-11-30 - Avisos d'Android que obren la conversa, sense duplicats

- **Android: tocar un avís obre la conversa.** Amb l'app tancada, tocar la notificació d'un vent o d'una rotllana obre aquell fil en lloc de quedar-se a la portada (o dir que no en sap l'origen).
- **Android: avisos sense duplicats.** La resposta que avisa el fil viu i la que porten el push o la comprovació periòdica comparteixen avís: la segona substitueix la primera i, si fa menys de 3 minuts, no torna a sonar.

## v1.110.0 - 2026-11-30 - Mode autònom amb un model sense límits

- **Vents: el missatge de treball sense botar.** La bombolla d'espera ja no es fa gran i petita: hi passa un degradat del color del vent per la lletra.
- **Mode autònom amb un model sense límits.** En passar a autonomia total amb un model de pagament per crida, Gregal recomana un de local o il·limitat (locals, llama-server/Ollama propis o `unlimited: true` al proveïdor) i hi canvia d'un toc, a la web i a Android. `/api/models` porta `unlimited`.

## v1.109.0 - 2026-11-30 - Capçalera, lateral i entrada a Android endreçats

- **Capçalera i lateral endreçats (web i escriptori).** A dalt només hi queden Canvis, Terminal, el panell i ⋯; Notes i Gregal Docs són al menú ⋯ amb el nom (Ctrl+Alt+N continua obrint les notes). Al lateral, Xat, Programat, Gregal Docs i Més són una llista vertical de files iguals.
- **Compositor.** El model i el raonament es llegeixen com un sol grup, i el botó d'aturar és vermell suau (en clar semblava el d'enviar).
- **El bloc de feina diu el que passa.** El resum de l'explorador surt plegat («L'explorador ha preparat un resum») en lloc del text intern en anglès, i un grup amb ordres i una edició diu «Ha editat fitxers i ha executat N ordres».
- **Android d'entrada.** Els suggeriments de l'inici són xips a l'esquerra (semblaven missatges teus), la pregunta del nom dels ajudants ja no surt just després de la benvinguda, i al mode Codi sense model «Connecta un model» obre directament Models.

## v1.108.0 - 2026-11-30 - La feina com a Claude Code i Codex, i Qwen3.8 més àgil

- **El bloc de feina, com Claude Code i Codex (web i escriptori).** Mentre treballa no hi ha capçalera ni marc: el que explica el model es llegeix com a text, les eines són línies grises curtes i a baix hi ha una línia viva amb la marca de Gregal, el pas en curs i el temps. En acabar es plega en «Ha treballat…».
- **La llista de tasques on passa la feina.** A la web, al fil sota el bloc de feina (abans enganxada al compositor) i, en acabar, plegada dins del bloc; a Android, per primer cop, dins la targeta de feina del mode Codi. L'estat diu el pas de la llista en curs en lloc de «Esperant el model» o «Actualitza el pla».
- **Revisió de pantalles.** Fora «todowrite» com a eina (web i Android), la píndola buida del peu del compositor (el context només surt a partir del 40%), «··· ··· Més» al lateral, el temps repetit «11s · 11s» i la capçalera «Ha treballat…» desplaçada cap al mig. A Android, un sol senyal de treball al mode Codi (sense l'anell al camp de text), la marca de Gregal mentre planifica i miniatures de les imatges en lloc de «🖼×1».
- **Models: Qwen3.8 i DeepSeek V4.** Els perfils de mostreig també s'apliquen als llama-server i Ollama propis amb adreça pública; Qwen3.8 fa servir el de la model card segons si raona (1.0 / 0.95 / 20 raonant, 0.7 / 0.8 / 20 amb presence 1.5 sense). DeepSeek V4/V4.1 amb 1M de context, els encerts de cache comptats i `thinking: disabled` a l'API directa. Amb un servidor propi, si la tasca ja diu el fitxer, l'explorador no s'engega en paral·lel. Mesurat amb Qwen3.8 Flash Next: la primera eina arriba als 11–15 s en lloc de 42 s.

## v1.107.0 - 2026-11-29 - Gregal treballant, preguntes clares i fotos netes

- **Gregal treballant.** La marca de Gregal de feltre, feta amb Blender ([logo_work.py](tools/characters/logo_work.py)), vola amb el vent al costat de «Treballant» mentre el mode Codi fa feina (web, escriptori i Android); amb moviment reduït o un torn encallat hi tornen les barres.
- **Preguntes que s'entenen (Android i web).** Quan l'agent pregunta: la pregunta en gran, «Toca una opció per respondre», opcions numerades amb la descripció a sota, «o escriu-la tu» i una caixa amb el botó d'enviar a dins. A Android és una fulla inferior en lloc d'un diàleg genèric; a la web el botó d'enviar ja no surt buit.
- **Fotos sense ruta al camp.** En enganxar una imatge (web) o adjuntar una foto (Android) només se'n veu la miniatura a sobre del camp, amb una × per treure-la; el camí, el nom del fitxer o la referència ja no apareixen com a text.
- **«Explorant (sense actuar)» desplegable.** El mode Pla ensenya cada lectura que fa (fitxer, cerca o consulta, amb el temps) i, plegat, quants passos porta i l'últim; nou `/api/plan/progress`.

## v1.106.1 - 2026-11-29 - Targeta del pla neta

- **Targeta del pla neta (web i escriptori).** Fons neutre en lloc del marc lila, capçalera discreta, passos numerats amb aire, la verificació en un bloc a part («Com ho comprovarem») i els botons a la dreta; el mode Pla demana com a màxim dues frases de context abans dels passos.

## v1.106.0 - 2026-11-28 - Vents de feltre nítids i animats, i menys tests

- **Vents de feltre més nítids i vius (web, escriptori i Android).** Els avatars passen a 512 px i, a més de parpellejar, respiren quan estan quiets, es balancegen quan pensen, treballen amb petits salts, celebren quan acaben i s'ajupen si alguna cosa falla.
- **Benvinguda a 720 px i sense scroll (Android).** L'animació es descodifica a la mida real de la pantalla (abans es veia borrosa i, a 720 px, retallada), i al recorregut els punts i el botó «Següent» queden sempre visibles a baix.
- **Menys tests, els importants.** De ~4.960 a ~2.920 (Go 1.614, JS 513, Android 790): fora els dels packs d'avatars antics, els de textos i píxels concrets i els duplicats; es mantenen seguretat, Vault, OAuth, contracte de l'API, release i OTA, persistència i el nucli de l'agent. `go test ./...` baixa de ~8 a ~4,5 min.

## v1.105.1 - 2026-11-28 - Tests del calaix al dia

- **Tests del calaix al dia (Android).** Els cinc tests que fallaven des de v1.103.3 i v1.103.4 ara comproven el calaix simplificat (Desat obre la seva pàgina, Carpeta només al de Codi, sense «Nou especialista») i el CI d'Android torna a estar en verd.

## v1.105.0 - 2026-11-28 - Benvinguda dels vents de feltre i comptes de Google

- **Benvinguda dels vents de feltre (Android).** El primer cop que obres l'app i quan tornes a configurar el servidor: una animació 3D on el minairó, la dona d'aigua i el tió engeguen un petit servidor i surt Gregal al fons ([intro.py](tools/characters/intro.py)); després, quatre escenes on t'expliquen amb bafarades què fan mentre una mini finestra de l'app ho fa en directe (una web publicada, el resum del dia, una feina que acaba sola, tot a casa), i a la configuració cadascun et demana la seva part (servidor, usuari, clau).
- **Comptes de Google (preparat).** Connexió OAuth pròpia (PKCE, accés offline, tokens xifrats al Vault) a Preferències › Connexions, web i Android. Els vents hi llegeixen el calendari, el correu i el Drive, i amb el teu permís hi creen esdeveniments i esborranys (mai envien). Cal crear un client OAuth un cop: [docs/google.md](docs/google.md).

## v1.104.0 - 2026-11-28 - Llegendes de feltre, escala tipogràfica i capçalera endreçada

- **Llegendes: avatars de feltre per defecte (web, escriptori i Android).** Cada vent és un minairó, una dona d'aigua o un tió de pelfa renderitzats amb Blender ([felt.py](tools/characters/felt.py)), tenyits amb el color del vent; només els ulls es mouen (parpelleig i alguna mirada), i el mateix vent és el mateix personatge a tot arreu. Nou pack `folk`, el tema per defecte dels comptes que no n'han triat cap.
- **Una sola escala tipogràfica.** Web: sis mides (`--t1`…`--t6`) en lloc de 96 mides soltes; Android: `GregalSize` en lloc d'uns 1.000 `fontSize` fixos.
- **Capçalera de Codi endreçada.** Tres grups separats (eines de la sessió · Notes i Docs · vista), icones diferents per a Canvis, Notes i Docs, i el mateix ¶ per a Gregal Docs a la barra lateral i a dalt.
- **Compositor i llista de converses.** La franja del compositor ja no té un color diferent del fil (només la caixa d'escriure), i «Avui», «Ahir», «Aquesta setmana» són etiquetes de secció i no semblen converses.
- **«Treballant» només quan és veritat.** La barra lateral ja no deixa converses marcades com a «Treballant» després d'acabar, fallar o reiniciar el servidor.
- **Fora l'extensió de VS Code.** Es retiren `vscode-gregal`, el seu instal·lador i els passos de CI i release; el bot de Telegram es manté.
- **Tests d'Android en paral·lel.** Els tests unitaris es reparteixen en una JVM per cada 4 nuclis (de 7 min 36 s a uns 5 min).

## v1.103.4 - 2026-11-28 - Canvas visual de workflows, barra lateral neta i Android simplificat

- **Constructor visual de *workflows* a Automatitzacions.** Nou canvas en 3 passos (`Trigger → Agent → Output`) a [vents-automations.js](internal/web/app/vents-automations.js) per triar periodicitat, estil de resposta, canal de notificació (*App*, *App + Telegram* o *Silenciós*) i provar-ho al moment; `/api/winds/rutina` accepta `notify`.
- **Barra lateral i *composer* més airejats (Web / Desktop).** Navegació superior compacta horitzontal dins de `#side` per guanyar espai vertical per a projectes i converses, i *composer* en càpsula suau ([refine.css](internal/web/app/refine.css)).
- **Calaix de Codi simplificat a Android.** Eliminades les seccions i entrades redundants a [Drawer.kt](android/app/src/main/java/xyz/solanes/gregal/Drawer.kt).

## v1.103.3 - 2026-11-28 - Minairons squircle, capçalera neta, Docs modernitzat i Vents Android simple

- **Nous Minairons *squircle* i mitologia catalana.** Redissenyat el pack `minairo` amb estil *squircle* net, ulls expressius amb parpelleig natural, barretina icònica i 4 variants (Minairó clàssic, Tió simpàtic, Dama d'Aigua i Follet/Drac) amb animacions suaus.
- **Línia de treball viva amb *shimmer* gris-blanc.** El bloc de treball comença plegat en una sola línia clicable amb l'activitat actual animada i fletxa `›`.
- **Capçalera sense pestanyes i Gregal Docs modernitzat.** S'amaga la barra de pestanyes superior, s'hi mostra el títol de la sessió activa (`#topSessionTitle`) i el botó directe de **Gregal Docs** (`#topDocsBtn`), amb panell de documents renovat.
- **Calaix lateral de Gregal Vents Android simplificat.** Eliminades les seccions redundants i grups niuats a [Drawer.kt](android/app/src/main/java/xyz/solanes/gregal/Drawer.kt).

## v1.103.2 - 2026-11-27 - Eines clicables estil Claude/Codex i selector de presència del vent

- **Bloc de treball, eines i raonament en línies de text clicables.** A [refine.css](internal/web/app/refine.css), les crides d'eines, la capçalera de treball i el raonament plegat es mostren com a línies de text netes i sense caixes que s'estenen en fer clic (estil Claude / Codex).
- **Selector de presència de l'avatar del vent a Preferències.** Nova opció *Avatar del vent al xat* (`gregal_wind_presence`) per triar entre *Discret a la capçalera* (per defecte) o *Present al lateral*.

## v1.103.1 - 2026-11-27 - Sortides d'eines arxivades per accelerar les respostes

- **Respostes més ràpides i enfocades en torns llargs (*observation masking*).** `MaskOldToolOutputs` arxiva les sortides d'eina antigues i molt llargues (`> 3000` bytes) ja vistes pel model —mantenint intactes les 4 més recents i una capçalera breu de les anteriors—, reduint la mida del *prefill* i millorant l'atenció dels models ràpids.

## v1.103.0 - 2026-11-27 - Vents discrets a la capçalera, síntesi en streaming i polits visuals

- **Avatar dels Vents tranquil a la capçalera.** A l'escriptori, el ninot del vent es queda ancorat al costat del seu nom a la capçalera sense baixar a la cantonada, sense volar per sobre del text en fer scroll ni ballar contínuament mentre treballa o espera.
- **Síntesi final en streaming (`motor_web.go`).** La síntesi final després d'exhaurir el límit d'eines ara fa servir `ChatStreamWithToolsFO` i es mostra token a token en lloc d'esperar la resposta sencera.
- **Polits visuals de targetes, menús i mode de treball (`refine.css`).** Millores d'estètica i acabat a les targetes d'aprovació i preguntes, menús emergents, inspector, visor de fitxers, selector compacte i animació suau a la capçalera de `.work-group.running`.

## v1.102.0 - 2026-11-27 - Barra lateral més ràpida, sense tabs redundants i detalls polits

- **Conversa activa marcada i menys pestanyes redundants a Desktop (web i escriptori).**
  - Clicar una conversa dins d'un projecte la marca a l'instant amb ressaltat d'accent i sincronitza el marcatge en canviar de sessió.
  - A Desktop, quan només hi ha una sessió oberta, la barra de pestanyes s'amaga i queden només els botons `+` i `⎇+` al costat del projecte; obrir una conversa del lateral reutilitza la sessió lliure en lloc de multiplicar pestanyes.
- **Llistat de converses més ràpid al backend.** `session.ListMatching` guarda en memòria les metadades dels fitxers de sessió per `ModTime` i mida, i `convs.obre()` evita recàrregues redundants en sèrie.
- **Polits visuals i qualitat de respostes (web, escriptori i Android).**
  - Les respostes finals que arriben per `done` també passen pel renderitzador de servidor (`mdBo`) amb ressaltat de sintaxi complet.
  - Guia vertical per a les converses desplegades dins d'un projecte, taules amb marc arrodonit i capçalera suau, i pastilles `StepChip` amb cantonades de `10.dp` a Android.

## v1.101.0 - 2026-11-27 - Missatges, eines i raonament més polits al xat

- **Missatges, eines, raonament i tasques més polits al xat (web i escriptori).**
  - **Grup de feina amb guia lateral:** desapareix la caixa exterior rígida; ara mostra una capçalera lleugera amb anell giratori mentre treballa, píndola d'estat en viu i una línia vertical discreta per als passos.
  - **Pastilles d'eines netes:** les pastilles surten en el seu propi bloc sota el text, amb comptador de repeticions en píndola, estat actiu en obrir-les, calaix d'inspecció amb capçalera pròpia i marcadors d'estat dibuixats amb CSS/SVG.
  - **Raonament (*thinking*) serè:** el raonament en viu té capçalera pròpia i esvaïment suau en lloc de tallar-se amb `…`; els blocs plegats tenen estil propi diferenciable de les eines.
  - **Missatges i llista de tasques:** bombolles d'usuari amb espaiat net (`white-space: normal`), cites i blocs de codi més cuidats, botó «Ves al final» translúcid i llista de tasques unificada en una sola targeta amb barra de progrés i indicadors dibuixats.

## v1.100.0 - 2026-11-27 - El xat més llegible i el terminal al lateral

- **Les converses d'un projecte, sota el projecte (web).** El chevron de la barra lateral desplega les converses d'un projecte i, mentre és obert, surten sota seu en lloc de repetir-se a la llista per dates.
- **La feina del torn es llegeix d'un cop d'ull al xat (web).** Les crides
  d'eines ja no són una paret de vint pastilles: la mateixa crida repetida
  es compta en una sola (`python - <<'EOF' ×6`), se'n veuen les sis més
  recents i la resta queden darrere d'un `+N` que les desplega. Les ordres
  amb heredoc només mostren la primera línia en lloc del programa sencer.
- **La imatge que adjuntes va a sobre del text.** La previsualització viu
  dins del requadre del missatge, sobre el camp, i el missatge enviat també
  ensenya les imatges abans del text i no a sota (o gens).
- **Connectar una eina: primer la via sense GUI.** El prompt de tots els
  modes (també xat, inspecció i pla) ara demana buscar un mode headless
  abans de donar una aplicació per GUI-only: `--background`, `--headless`,
  `--command`, un servidor o socket, una API HTTP/IPC o l'MCP oficial. Si
  n'hi ha, es prefereix; si no, es diu i es cau a la GUI. En connectar una
  integració, tria els valors menys intrusius que funcionin (només lectura,
  allow-list, headless, toolsets acotats) i diu quins ha triat.
- **Servidors MCP recomanats al manual.** Una secció amb els que més es fan
  servir (Playwright, Filesystem, Context7, GitHub, Chrome DevTools,
  Postgres, Notion/Slack), la comanda d'arrencada i els paràmetres que els
  fan discrets, amb els interruptors propis de Gregal (`timeout_s`,
  `readonly`, `permissions.tools`).
- **Les eines es llegeixen millor al terminal.** El color ja no tenyeix la
  línia sencera: el glif porta l'estat (`▸` en curs, `✓` fet, `✗` error) i
  el nom i els arguments van en text de debò. El resultat penja amb `└` i
  les continuacions queden alineades, en lloc de ser una altra fila del
  mateix to gris.

## v1.99.0 - 2026-11-27 - Respostes amples, documents foscos i «A fons» que fa la feina

- **Respostes amples a l'escriptori.** El text dels vents ocupa l'amplada del
  xat (fins a 64rem), com Claude o Codex, en lloc de quedar-se en una columna
  estreta.
- **Documents foscos en un tema fosc.** Els documents de text i els Word
  adjunts ja no són una pàgina blanca que enlluerna a les fosques; els temes
  clars la mantenen blanca.
- **«A fons» fa la feina que li demanes.** «Vull una pàgina web…» o
  «Escriu-me un fitxer…» ja no acaben en «només investigo»: el torn passa a
  mode normal. Les preguntes i les recerques continuen anant a fons.
- **Cada resposta, les seves webs.** Amb dos vents treballant alhora, una
  resposta ja no porta les targetes de les webs de l'altre.
- **L'enllaç al document funciona.** El Word que fa un vent és un enllaç que
  es baixa, i un enllaç inventat pel model ja no surt com a markdown cru (web
  i Android).
- **Retocs:** «Ho recordaré» i les files de sota la resposta s'alineen amb el
  text i hi deixen aire.

## v1.98.0 - 2026-11-27 - Gregal acaba la feina, converses a dalt i «A fons» a la teva mida

- **Gregal acaba la feina encara que el fitxer sigui gran.** Els fitxers
  llargs s'escriuen per parts; si una resposta es talla pel límit de sortida,
  el model ho torna a provar pensant menys i escrivint ja, en lloc de rendir-se.
  Un `write` que arriba sense contingut ja no buida el fitxer.
- **Veus què fa el model.** Mentre treballa, el xat diu «Escrivint index.html
  · 12k caràcters», «Preparant bash» o «Pensant» amb l'última frase del que
  pensa (web i Android).
- **«A fons» a la teva mida.** Tria el model de cada agent i de la síntesi a
  Preferències › Models, i cada agent diu què fa. Si amb «A fons» demanes fer
  una cosa, es fa en mode normal en lloc de quedar-se en lectura.
- **A la colla, qui ha fet la feina aplica la revisió.** Ja no diu que està
  «en mode inspecció».
- **Converses a dalt i Configuració com a pàgina.** A la barra lateral i al
  calaix d'Android, Avui i les últimes converses surten a dalt (amb «Mostra'n
  més»), barrejades per data; Configuració és una pàgina amb seccions, també
  des de l'engranatge.
- **Vents mira si hi ha versió nova en tornar a primer pla**, no només en
  obrir l'app.
- **Retocs:** les lletres amb cua ja no es tallen, «Els teus vents» mostra la
  plastilina amb la seva forma, «Posa ordre» no diu «sense ús» als vents nous,
  i al mòbil res no surt amb punts suspensius.

## v1.97.0 - 2026-11-26 - Vents que es pregunten, plastilina a tot arreu i negre de debò

- **Els vents es pregunten entre ells, i es veu (web, escriptori i Android).**
  Quan un vent demana una feina a un altre, el fil del que la rep diu
  «Encàrrec de X» amb la cara de qui la demana. Quan un vent consulta altres
  vents, el xat diu a qui pregunta i plega el que li han respost com un debat
  que pots obrir.
- **Crea un vent amb una frase.** Al creador, «Descriu el teu vent» omple el
  nom, el rol, la persona, el color, la cara i l'ofici; ho revises abans de
  crear-lo.
- **Plastilina a totes les mides.** Les files de llista i la capçalera del xat
  també mostren el vent de plastilina, quiet, amb la insígnia del seu ofici.
- **El vent que t'espera ho diu a la figura.** Si un vent espera la teva
  resposta, a l'inici, a l'equip i a la capçalera porta una bombolla amb «?».
- **Et mira.** Un vent gran de plastilina en repòs gira els ulls cap al ratolí
  (web) o cap al dit (Android).
- **Tres formes noves: gota, sol i onada.** Es trien al creador i també surten
  als suggeriments.
- **Mode fosc negre de debò.** El tema fosc és negre pur, pensat per a
  pantalles AMOLED, al web, l'escriptori, el terminal i Android.

## v1.96.0 - 2026-11-26 - Pelut, vents nítids i un capçal per a tots

- **Pelut, un paquet d'avatars nou (web, escriptori i Android).** Cada vent
  és una bola de pèl curt en 3D del seu color, amb ulls grossos i brillants.
  Es tria a Preferències › Avatars («Pelut» / «Furry») o, en mode Lliure, a
  l'editor de cada vent.
- **Vents de plastilina nítids al mòbil.** Totes les figures de plastilina
  (còdol, núvol, rínxol, minairó i pelut) es renderitzen al doble de
  resolució: ulls, boca i vores ja no es veuen borrosos. A Android ja no
  tenen un requadre fosc al voltant.
- **Selectors d'avatars ben repartits.** Els colors i els paquets queden en
  files i columnes iguals, sense cap opció sola en una fila ni noms tallats,
  i les mostres són més grans, les de plastilina en 3D.
- **Un capçal per a tots els vents.** Gregal inclòs, tots tenen la mateixa
  capçalera amb un menú «⋯»; el vent assenteix, s'hi acosta o fa que no amb
  el cos, i si un torn falla t'ho diu ell al fil amb «Torna-ho a provar».
- **Permisos amb la cara de qui demana.** La targeta de permís porta la cara
  i el color del vent que pregunta i el perquè en una línia.
- **Inici i Feina (Android).** La fila de cares de l'inici hi té tots els
  vents, llisca amb imant i el vent que respon porta un punt; en tocar-ne una
  vola al xat i en repren el fil. A Feina, cada feina en marxa és una
  targeta amb la cara de qui la porta, i «Què pot fer Gregal» s'obre amb tres
  targetes i «Més». La resposta del vent creix al seu lloc, com al web.
- **Avui.** Al web comença amb el resum del dia, una targeta per vent amb el
  que ha fet i el que proposa. Després d'un xat sobre una cosa que canvia, el
  vent ofereix «Vols que ho vigili?». Les feines nocturnes funcionen des que
  s'engega el servidor.
- **Correccions.** La barra de l'editor de documents parla l'idioma de l'app;
  Android anomena l'ordinador i les respostes desades com el web; la pàgina
  de vents antiga ja no es carrega; la primera paraula d'una resposta surt de
  seguida.

## v1.95.0 - 2026-11-25 - Xat més pro, vents que es mouen amb calma i proactius

- **Un xat més professional (web i escriptori).** La resposta d'un vent creix
  dins d'una sola bombolla, sense salts ni repintats, i quan acaba és el
  mateix missatge. Les respostes es llegeixen com un text net, amb una sola
  mida i amplada de lectura; els teus missatges, en una bombolla discreta.
  Si puges a llegir mentre escriu, ja no et torna a baixar.
- **El vent es mou amb calma (web, escriptori i Android).** Ja no salta entre
  la cantonada i la capçalera a la mínima: hi ha marge. Canvia d'estat amb
  una transició suau i, si canvia d'eina cada pocs segons, l'animació no
  torna a començar. Mentre treballa es mou una mica i fa servir un objecte
  segons la feina.
- **Plastilina amb objectes.** Els vents de plastilina tenen mans: escombren
  amb una lupa quan busquen, passen pàgines quan llegeixen, gargotegen amb un
  llapis, piquen un portàtil, fan girar engranatges quan pensen i tiren
  confeti en acabar. Els minairons porten cadascun la barretina d'un color,
  sempre amb la cinta negra, i trets propis (celles, bigoti, alguns ulleres);
  el color es tria a l'editor del vent.
- **Avui funciona de debò.** El temps i el que segueixes es desen (a Android
  també amb la tecla del teclat) i, si no es troba un lloc o uns partits,
  ho diu. Avui comença amb una targeta lliscable per a cada vent que ha fet
  o proposa alguna cosa.
- **Vents més proactius, sense ser pesats.** Preparen les teves reunions
  abans que comencin, continuen al matí el que va quedar pendent en un xat i,
  si dius «no m'interessa» sovint, afluixen o s'aturen («Torna-hi» els
  engega de nou). Només a l'app, mai per Telegram.
- **Inici i lateral.** A Android, la fila de cares respira, mostra qui
  treballa i, en tocar-ne una, s'obre la seva última conversa. A l'escriptori
  el document del vent al lateral s'obre i es tanca quan vols i se'n pot
  canviar l'amplada.
- **Correccions.** El navegador ja no té marcs blancs en tema fosc i la pàgina
  omple tot el marc; «Tots els vents» sempre és a la barra; a Android els
  estils dels vents es refresquen en tornar a l'app i les notificacions
  porten la cara i el color del vent; els coneixements es desen; els fils
  antics diuen «Encàrrec de Gregal».

## v1.94.0 - 2026-11-24 - Gregal Docs, Avui i vents amb vida

- **Gregal Docs: documents vius que fas amb els vents (web, escriptori i
  Android).** Demana «fes-me un Word» i el vent obre un document que pots
  editar al mateix temps, amb un editor com el d'un processador de textos
  (estils, colors, lletres, alineació, taules i imatges), presentacions i
  fulls de càlcul amb fórmules. Es baixen en Word, PowerPoint o Excel, i el
  document s'obre en una finestra pròpia que se sincronitza amb el panell.
- **Avui, d'una ullada (web, escriptori i Android).** A dalt de tot, el temps
  d'avui a la teva ciutat, el calendari d'avui i de demà i el que segueixes:
  el pròxim partit dels teus equips, amb compte enrere, o qualsevol altra
  cosa que els vents miren cada matí. «Segueix el Barça» també funciona des
  del xat.
- **Els vents es fan notar (web, escriptori i Android).** Quan un vent
  t'escriu pel seu compte, la seva cara salta amb una insígnia, surt un avís
  i, amb l'app tancada, una notificació. Escriuen en el teu idioma i curt.
  La pantalla «Activitat» recull el que han fet mentre no hi eres.
- **Vents amb vida.** Avatars redissenyats que parpellegen, miren i celebren
  la feina feta, i una versió de plastilina feta amb Blender. Al xat, el
  vent és un de sol: és a la cantonada amb tu i vola fins a la capçalera
  quan puges. Cada conversa agafa el color del seu vent.
- **Minairons.** Si dius «minairons» als teus ajudants, tenen aspecte de
  minairó català: barretina vermella amb la cinta negra, barba blanca i un
  canut d'agulles, un brot d'herba de Sant Joan o una pedreta.
- **Feina de veritat, a la vista.** Les aprovacions són targetes amb vista
  prèvia i «Permet / No»; mentre un vent fa servir l'ordinador el veus al
  costat del xat; i cada vent té un prestatge amb el que t'ha fet.
- **Comparacions en fitxes que llisques (a Codi i a Vents).** Amb foto o
  logo de cada cosa, o una fitxa per pàgina per a resums llargs, com els
  programes electorals.
- **Terminal integrat** al panell lateral, amb Ctrl+C que funciona a Windows.
- **Correccions.** Els batecs i recordatoris dels vents ja no arriben mai per
  Telegram, només a l'app; amb comptes, cada compte té els seus batecs; els
  botons que demanaven un text (taula, imatge, enllaç, carpeta, kanban…) tornen
  a funcionar a l'app d'escriptori; i l'app d'Android ja no es tanca en obrir-se
  ni ensenya els documents en negre.

## v1.93.0 - 2026-11-22 - Quatre aspectes nous per als vents

- **Quatre aspectes nous per als vents (web, escriptori i Android).** A
  Preferències → Avatars, a més de les Cares i l'Esperit de vent, hi ha el
  Cap de vent (el cap dels mapes antics que bufa cap on va el vent), la Rosa
  de rellotge (la rosa dels vents com una esfera, amb la punta del vent en
  el seu color) i el Mapa de vent (un mapa del temps viu dins del cercle,
  amb ratxes que bufen en la direcció del vent). Pots triar-ne un per a tots
  els vents, o el mode lliure perquè cada vent tingui el seu.
- **Android ja tria l'aspecte dels vents.** El tema es tria a Preferències i,
  en mode lliure, cada vent tria el seu a l'editor, com al web.
- **Les cares bufen quan el vent treballa (web, escriptori i Android).**
  Mentre un vent pensa, busca, llegeix o escriu, la seva cara bufa unes
  línies cap on va el vent. En les llistes, l'alè s'hi veu però quiet.

## v1.92.0 - 2026-11-22 - Els vents treballen sempre en Actua

- **Els vents treballen sempre en Actua (web, escriptori i Android).** El
  mode de Codi (Pregunta, Actua, Planifica) ja no arriba als vents: si tries
  Pregunta o Planifica a Codi, els vents i les colles continuen podent fer la
  feina en lloc de quedar-se en només lectura sense dir-ho. El que et demanen
  abans de fer ho decideix el cadenat (el nivell d'accés), i el que sempre
  demana permís (enviar correus, publicar, esborrar, fer push…) ho continua
  demanant.
- **El xat d'un vent ja no té la pastilla «Actua» (Android).** Ni a sobre del
  camp ni al «+», amb Vents net o sense: un vent decideix sol què pot fer, i
  des de Vents ja no es canvia el mode de Codi.

## v1.91.0 - 2026-11-22 - Pastilles d'ofici i l'Esperit de vent

- **Cada vent porta la pastilla del seu ofici (web, escriptori i Android).**
  Al costat del nom de cada vent hi ha una pastilla petita amb el que sap
  fer, del color del vent i amb la icona del seu ofici: a la barra lateral,
  a la portada, a la capçalera del xat i al directori de vents. Així saps a
  qui demanar una cosa sense obrir-ne el perfil.
- **Tria com es veuen els vents: les Cares o l'Esperit de vent (web i
  escriptori).** A Preferències → Avatars tries un tema per a tots els vents
  o el mode lliure, en què cada vent té el seu (es tria al perfil del vent).
  L'Esperit de vent és la cara amb dues cues de vent que apunten d'on bufa
  cada vent (la Tramuntana del nord, el Gregal del nord-est…) i que van més
  de pressa quan el vent treballa. A Android, els vents encara es veuen amb
  les Cares.

## v1.90.1 - 2026-11-22 - Portada de Vents al web i una barra lateral quieta

- **Vents s'obre en una portada d'inici (web i escriptori).** Com a Android:
  les cares dels vents, la salutació i el compositor, amb les converses
  recents a sota (o exemples si encara no en tens). Escriure-hi comença una
  conversa nova amb Gregal, tocar una cara n'obre una amb aquell vent i tocar
  una recent la reprèn. Les plantilles de «Fes» comencen la conversa a l'acte.
- **La barra lateral es queda quieta (web i escriptori).** Canviar de vent ja
  no fa saltar la barra lateral cap avall quan tens obert «Paràmetres i més».

## v1.90.0 - 2026-11-21 - Desats, portades d'inici i pantalles netes

- **Desa el que val la pena (web, escriptori i Android).** Qualsevol
  resposta d'un vent es desa amb un toc, amb la recepta, el gràfic o la web
  tal com eren (la recepta conserva el canvi de racions). Quan un vent et
  dona una cosa que voldràs tornar a tenir (una recepta, un consell, un pla,
  un tauler), et proposa desar-la; desar continua sent decisió teva. A
  «Desat» els trobes per tipus, i la cerca i l'extracte llegeixen el
  contingut de la targeta, no el JSON.
- **Vents s'obre en una portada d'inici (Android).** Les cares dels vents,
  les converses recents i el compositor, en lloc d'un fil etern amb Gregal:
  escriure-hi comença una conversa nova, tocar una cara n'obre una amb aquell
  vent i tocar una recent la reprèn.
- **La portada de Codi també (Android).** Sota el compositor hi ha les cinc
  converses més noves del projecte obert; un toc la reprèn.
- **El xat de Codi respira (Android).** El teu missatge és una bombolla a la
  dreta, el codi dins de les frases és una mica més petit i la feina acabada
  és una línia de resum.
- **Pantalles més netes (Android).** La cara flotant del vent ja no tapa les
  llistes: un punt al costat de «Vents», al calaix, avisa quan un vent
  treballa o té novetats. Notes s'obre a la llista de notes. Webs mostra
  l'enllaç en una línia curta i la Carpeta de treball deixa veure el final
  dels camins, amb una icona de carpeta. El calaix de Codi ja no repeteix els
  vents ni té tres entrades per a les automatitzacions: Activitat i Grafs
  s'obren des d'Automatitzacions.
- **Una sola capçalera (Android).** Webs, Notes, Automatitzacions, Desat i
  Retro fan servir la mateixa capçalera que la resta, sobre el fons comú. En
  una conversa amb un vent, el text s'esvaeix sota la capçalera flotant en
  lloc de llegir-se entre els botons. L'error de carregar l'activitat ja diu
  què ha fallat.

## v1.89.1 - 2026-11-21 - Vidre que es nota i un sol selector

- **Codi i Vents es canvien des del calaix (Android).** Fora les icones de
  canvi de dins de les pantalles: la cara del vent torna al centre de la
  portada, i el selector del calaix són dues meitats iguals.
- **El Vidre es nota (Android).** El fons té quatre taques de llum ben
  visibles (s'hi afegeix una de càlida), les targetes són més transparents i,
  en fosc, tenen el cantell de dalt il·luminat. El text gris s'ajusta perquè
  es continuï llegint damunt la llum.

## v1.89.0 - 2026-11-21 - Codi en viu i eines dins de frases

- **El text de l'agent surt mentre s'escriu.** A Codi, la resposta apareix
  paraula a paraula en lloc d'arribar tota de cop quan el model acaba. Si
  una crida es talla i es torna a fer, o salta el model de reserva, el text
  descartat es retira de la pantalla. Mentre arriba, els paràgrafs, llistes
  i blocs de codi ja acabats es queden quiets i només es repinta el tros
  que creix.
- **Les eines queden dins de frases (web i Android).** Cada crida és una
  pastilla petita al final de la frase que la precedeix («login.go +3 −3»,
  l'ordre, el domini) i el detall només s'obre en tocar-la; si el model no
  ha dit res, Gregal hi posa una frase seva en gris. Les ordres de només
  lectura diuen què fan (Llista, Llegeix, Cerca, Prova, Git) i les
  exploracions seguides es pleguen en una fila «Explorat · 4 fitxers · 3
  cerques». Una ordre que falla surt en vermell i oberta.
- **El senyal de vida no s'encalla.** Mentre el model raona o prepara una
  crida d'eina, el comptador i el raonament en viu s'actualitzen cada segon
  en lloc de cada tres.
- **El xat d'Android no salta i s'obre on toca.** El text que s'escriu ja
  no mou la llista, el missatge enviat puja a dalt, el teclat no tapa
  l'últim missatge, el xat s'obre pel final i en tornar-hi queda on era.
- **Selector Codi | Vents a Android.** A dalt del calaix; canviar de mode
  comença a la portada del mode nou, i Enrere ja no salta a l'altre mode.
- **Blocs de codi a Android.** Cada línia queda sencera i el bloc es
  desplaça de costat, amb la capçalera (llenguatge i Copia) quieta.
- **Mateixos permisos a Codi i a Vents.** Tots dos segueixen el mateix
  nivell d'accés, i fer pública una web per primer cop pregunta sempre.
- **El xat acabat, més net.** La velocitat (t/s) només es veu mentre el
  torn treballa, «Ves al final» ja no es queda a la vista en una conversa
  que hi cap sencera, i les respostes són més compactes.
- **El registre de torns diu on se'n va el temps.** `turns.jsonl` desa,
  per a cada torn d'agent, quant ha estat dins del model, quant executant
  eines i quant esperant que contestis un permís o una pregunta.

## v1.88.0 - 2026-11-19 - Estil Vidre a Android

- **Estil Vidre a Android.** A Preferències → Aparença hi ha l'interruptor
  «Vidre»: les superfícies de tota l'app es tornen translúcides damunt d'un
  fons amb taques de llum que es mouen a poc a poc (s'aturen amb l'app en
  segon pla o amb el moviment reduït). A Android 12 o més, la capçalera i
  el compositor del xat són de vidre esmerilat: els missatges hi passen per
  sota, desenfocats. Els diàlegs, els fulls i el calaix queden opacs perquè
  es llegeixin bé.
- **Els vents tenen aura quan treballen (Android).** Els vents grans que
  pensen, cerquen, llegeixen o escriuen porten un halo que gira i batega a
  poc a poc, i que es fon quan acaben.
- **Les pantalles d'Android entren amb direcció.** Obrir una pantalla la fa
  entrar des de la dreta i tornar enrere, des de l'esquerra; amb el
  moviment reduït, el canvi és immediat.
- **Backlog per projecte.** Cada projecte té una llista de tasques (feature,
  bug, task, spike, epic) amb criteris d'acceptació, a la web, al mòbil i
  per als agents; quan una tasca passa a revisió, una revisió independent
  comprova cada criteri contra el diff. Els objectius passen a ser tasques
  del backlog, i els desats abans s'hi traslladen sols.
- **La resposta en directe dels Vents ja no tremola (Android).** El text
  llisca fotograma a fotograma i es revela per paraules senceres.
- **L'escriptori arrenca amb els colors de la paleta actual.**

## v1.87.11 - 2026-11-18 - Vents que reaprofiten la memòria cau

- **Els Vents reaprofiten més la memòria del model entre missatges.** El
  que el vent aprèn mentre parleu (de tu i del tema) ja no canvia les seves
  instruccions a mitja conversa: ho fa servir a la conversa següent, i el
  que heu dit ja és al fil. Els missatges antics tornen exactament com es
  van enviar (amb la seva hora) i l'historial es retalla per blocs en lloc
  de moure's a cada missatge. Així el proveïdor pot reaprofitar la feina
  feta: amb deepseek, la primera crida de cada missatge passa del 18% al
  52% de memòria cau (més ràpid i més barat).

## v1.87.10 - 2026-11-18 - Vents ràpids amb models locals

- **Els Vents van molt més ràpid amb un model local.** Després de cada
  resposta, el vent fa unes quantes feines de fons (triar la foto, apuntar
  el que ha après de tu i del tema, i les lliçons de feina). Amb un model
  local raonaven molta estona i el missatge següent havia d'esperar-les.
  Ara no raonen, no ocupen el lloc de la conversa al servidor i, si la
  conversa no té cap font, ni es fa la del coneixement. Mesurat amb un
  servidor propi: una conversa curta passa de 149 s a 62 s, i en una de
  llarga amb cerques cada pas passa de 35 s a 19 s.

## v1.87.9 - 2026-11-18 - Fotos al xat i «A fons» que s'explica

- **Les fotos que demanes surten al xat, no els enllaços.** Quan un vent
  t'envia fotos i n'escriu l'enllaç mentre encara treballa, en una llista
  numerada o dins d'una frase, ara veus la foto (la frase es queda i la foto
  va a sota). Els enllaços a la pàgina d'un fitxer de Wikimedia Commons
  també es mostren com a foto.
- **«A fons» diu què fa.** En tocar-lo, una línia curta explica que diversos
  vents hi treballaran i et donaran una sola resposta, i desapareix sola al
  cap d'uns segons. A l'escriptori i a l'Android.
- **Gregal Jocs és un projecte a part.** El codi dels jocs, la seva app
  d'escriptori i el desplegament ara viuen a
  [alsolanes/gregal-jocs](https://github.com/alsolanes/gregal-jocs). Aquí no
  queda res dels jocs. Gregal Jocs fa servir el servidor de Gregal a través
  de `host/`, l'única porta pública de Gregal.

## v1.87.8 - 2026-11-18 - Més pantalla al xat de Vents

- **Més pantalla al xat de Vents per a Android.** La barra de dalt del xat
  d'un vent i de la colla ara és transparent: el fil hi passa per sota i
  només hi ha pastilles per tornar, per la cara amb el nom i per «…». A la
  portada de Gregal, el menú, la cara i l'ordinador porten el mateix fons.
- **«Pensa-ho a fons» ja no ocupa una fila.** Ara és una icona dins del camp
  d'escriure (al mòbil i a l'escriptori), que s'il·lumina quan està activat.

## v1.87.7 - 2026-11-17 - Vents per a Android al dia

- **Gregal Vents per a Android es torna a actualitzar.** Les últimes
  versions no portaven app nova i el mòbil es quedava a la 1.91.1. Aquesta
  porta tot el que ha canviat des d'aleshores: la resposta en directe
  apareix de manera contínua, la pàgina d'actualització és més clara, i el
  motor que va dins de l'app té les millores de les últimes versions
  (eines sota demanda i models locals més ràpids).
- **Models locals darrere d'un gateway: la sessió no perd la memòria cau.**
  Si el servidor no diu quants slots té, ara es fa cas del `slot` del
  config. Abans, de tant en tant, una petició queia en un altre slot i es
  tornava a processar tot el prompt.

## v1.87.6 - 2026-11-17 - Vents amb eines sota demanda

- **Els vents carreguen les eines quan les necessiten.** Abans cada pas
  enviava l'esquema de les 54 eines (uns 13.000 tokens), també per a una
  pregunta de cuina, i amb un model local això eren segons de preparació a
  cada pas. Ara porten completes les de cada dia (cercar, llegir, executar,
  recordatoris…) i les altres (documents, navegador, notes, calendari, apps…)
  només amb una línia; quan en cal una, el vent la carrega i la fa servir.
  El prompt d'una pregunta senzilla baixa de ~21.000 a ~10.500 tokens.

## v1.87.5 - 2026-11-17 - Models locals més ràpids

- **Els models locals ja no tornen a processar tot el prompt a cada missatge.**
  L'hora exacta (que canviava cada minut) era enmig de les instruccions i
  trencava la memòria cau del servidor local: cada missatge reprocessava
  desenes de milers de tokens. Ara l'hora va al final del teu missatge i el
  que canvia amb l'ús (memòria, calaix, lliçons) va al final del sistema.

## v1.87.4 - 2026-11-17 - Menys caigudes

- **Una eina que peta ja no tomba el torn.** Si una eina falla de manera
  inesperada (també quan se n'executen diverses alhora), el vent la veu com un
  error i continua. Més tasques de fons (retro, kanban, apps, túnels) estan
  protegides igual.
- **L'escriptori reengega sol el motor** si cau amb l'app oberta (fins a 3
  cops en 10 minuts) i recarrega la finestra; si no pot, surt la pantalla
  d'error de sempre.

## v1.87.3 - 2026-11-17 - Servidor més robust

- **El servidor no cau per un error en una tasca de fons.** Les veus de les
  rotllanes, els especialistes, els estudis, els avisos al mòbil i el
  programador de feines ara recuperen un error inesperat i segueixen en lloc
  de tombar tots els vents.
- **Límit de mida a les peticions** (256 MB) perquè un cos gegant no deixi el
  servidor sense memòria.

## v1.87.2 - 2026-11-17 - Mode codi sense aturades

- **El mode codi ja no s'atura a cada ordre.** En «Aprova les edicions» les
  ordres normals de desenvolupament dins del projecte (`npm install`, `pytest`,
  `make`, `cargo`, `git add`, `mkdir`…) passen soles; `git push`, instal·lacions
  globals, `docker`, matar processos i esborrats grans continuen preguntant.
- **«Permet sempre» recorda el programa i el subcomandament** (`npm install`
  val per a qualsevol paquet), però no per a ordres encadenades, globals o
  perilloses.

## v1.87.1 - 2026-11-17 - Webs per etapes

- **Webs per etapes.** Quan demanes una web, el vent en fa una primera versió
  que funciona, te la mostra al xat i et proposa 2-3 passos amb botons per
  continuar o canviar; cada etapa segueix el mateix projecte i no es publica
  fins que tu ho dius. Si vols que ho faci tot d'una, digues-li.
- **Prova la seva web sense preguntar.** Clicar i escriure a la pàgina que el
  vent està fent (al teu ordinador) ja no demana permís; una web de fora, sí.
- **La resposta, al final.** A l'Android, quan arriba una resposta el xat
  acaba a baix de tot (abans es quedava a mitges o tornava al principi).
- **Els botons de la resposta sempre hi són,** també quan hi ha una nota
  «Ho recordaré» al darrere.

## v1.87.0 - 2026-11-16 - Comparacions amb foto i xifres clau

- **Comparacions amb foto.** Quan preguntes «X o Y?» o la diferència entre
  dues o tres coses, el vent les posa una al costat de l'altra: la foto de
  cada una, els mateixos trets en files i un veredicte. A l'escriptori i a
  l'Android.
- **Xifres clau.** Quan uns quants números són la resposta (quant fa, quant
  pesa, quants), surten grans, en rajoles.
- **Galeries quan en demanes diverses.** «Ensenya'm quadres de Miró» en treu
  2-4 de diferents.
- **Cada cosa al seu lloc.** Foto per a les coses concretes, gràfic per a les
  xifres en el temps, targeta per a passos i plans; res en una resposta
  personal. Les targetes amb el JSON mal tancat es reparen en lloc de sortir
  com a codi.

## v1.86.9 - 2026-11-16 - Els vents tornen a buscar fotos

- **Els vents tornen a buscar fotos.** Un vent es podia apuntar com a lliçó
  que la cerca d'imatges estava bloquejada (un dia va fallar) i no la tornava
  a fer servir mai: feia webs amb dibuixos o enviava fitxers. Aquestes
  lliçons ara s'ignoren i no es desen.
- **Fotos enviades com a fitxer, com a fotos.** Una foto que el vent ha baixat
  i t'envia es veu al xat en lloc d'un enllaç «foto.jpg (327 kB)», també a
  l'Android.
- **Una resposta, un missatge.** Quan el servidor hi afegia una foto, la
  resposta es desava dues vegades.

## v1.86.8 - 2026-11-16 - «Configuració i més» es veu en obrir-lo

- **«Configuració i més» es veu en obrir-lo.** És a baix de tot de la barra
  lateral i, en obrir-lo, les opcions quedaven amagades sota la barra de baix:
  semblava que no s'obria. Ara la barra (escriptori) i el calaix (Android)
  baixen sols fins a les opcions.

## v1.86.7 - 2026-11-16 - Imatges quan les demanes

- **Imatges quan les demanes.** Si demanes imatges i la resposta d'un vent no
  en porta cap, s'hi afegeix una foto real de la Viquipèdia o Commons, encara
  que hi hagi gràfics, i ara també d'anatomia o d'objectes. Els vents les
  posen al xat (no només dins d'una web) i, per a coses reals, fotos reals en
  lloc de dibuixos inventats.
- **Fitxers que s'obren.** Un `index.html` enviat pel xat ja es baixa (abans
  l'enllaç no portava enlloc), i a l'Android els enllaços a fitxers i webs del
  servidor s'obren amb l'adreça del servidor encara que diguin 127.0.0.1.

## v1.86.6 - 2026-11-16 - Fotos, no adreces, a l'Android

- **Fotos, no adreces, a l'Android.** Les imatges sense text alternatiu ja es
  veuen (abans sortia l'adreça en cru). Una foto que no es pot baixar no
  deixa l'enllaç al seu lloc, com a l'escriptori, i el carregador segueix
  redireccions i torna a provar si la xarxa falla un moment.
- **Una adreça de foto soltera és una foto.** Si un vent escriu només
  l'adreça d'una imatge en una línia, es mostra la imatge (també a
  l'escriptori).

## v1.86.5 - 2026-11-16 - Visor a pantalla completa a l'Android

- **Visor a pantalla completa a l'Android.** Les fotos, les webs dels vents,
  els dibuixos SVG i HTML i els gràfics del xat s'obren en gran (toc o
  «⤢ Amplia»). Dins el visor es passa amb les fletxes per tot el que s'ha
  ensenyat en aquella conversa, i es pot compartir, copiar el codi o obrir al
  navegador. Les webs dels vents ara s'obren dins l'app.
- **Gràfics amb els colors del tema.** A l'Android ja no surten sobre un fons
  marró de la paleta d'abans.

## v1.86.4 - 2026-11-16 - El navegador es torna a obrir

- **El navegador es torna a obrir.** Un botó amb un globus a la barra de dalt
  (a Vents i a Codi) obre i tanca el navegador de l'agent, també després
  d'haver-lo tancat amb la ✕ o minimitzat. Si l'agent no l'ha fet servir, s'obre
  en blanc perquè hi naveguis tu. L'ordinador de Gregal té ara una icona de
  pantalla, per no confondre'ls.
- **Receptes que es llegeixen bé.** Als passos de les receptes, el número ja
  no tapa l'inici del text (va passar amb la 1.86.3).

## v1.86.3 - 2026-11-16 - Respostes que es llegeixen millor

- **Respostes que es llegeixen millor.** Les respostes dels vents tenen línies
  més curtes, més interlineat i aire entre paràgrafs i entre els punts d'una
  llista; les negretes són més suaus i els vents en fan servir molt menys
  (una idea clau per paràgraf, no frases senceres). També a l'Android.

## v1.86.2 - 2026-11-16 - Avui, permisos i avisos

- **«Avui» obre la safata.** A l'escriptori, «Avui» té la seva pàgina (el
  temps, «Ara toca» i el que els vents t'han deixat), com a l'Android. Abans
  portava a la conversa de Gregal i, si ja hi eres, semblava que no feia res.
- **El mode codi no pregunta cada edició.** El config per defecte demanava
  permís per a cada canvi dins del projecte en mode «edits». Ara hi passen
  sols; «Demana abans de canviar» continua preguntant si el tries.
- **Els vents avisen quan t'esperen.** Si un vent necessita el teu permís o
  una resposta, t'arriba una notificació al mòbil i a l'escriptori, i
  desapareix quan contestes.
- **Els grups esperen el teu permís.** La veu que fa la feina en un grup té
  temps de rebre la teva resposta des del mòbil (abans es perdia als 3
  minuts).

## v1.86.1 - 2026-11-16 - Fotos que encaixen i un blau suau

- **Fotos que són del plat.** Les receptes i les targetes només porten foto
  si de debò és del que diuen (el títol o el fitxer de la imatge nomenen el
  plat o el lloc). Abans es posava la primera imatge trobada i sortien plats
  que no tocaven; ara, si no n'hi ha cap que encaixi, la targeta va sense.
- **Un blau suau en lloc de la llima.** L'accent del tema fosc torna a ser el
  blau del logo, una mica més apagat, sobre un grafit neutre; l'enviar brilla
  menys. Igual a l'escriptori, l'Android i el terminal.

## v1.86.0 - 2026-11-16 - Posa ordre als vents

- **«Posa ordre» als vents.** Troba els vents duplicats (mateix nom o mateix
  ofici), els de prova i els que no has fet servir mai. Ajuntar-ne dos porta
  tot el de l'un a l'altre (memòria, coneixement, totes les converses,
  rutines, grups i preferits) i arxiva el que sobra, que es pot recuperar.
  A «Tots els vents» a l'escriptori i a «Els meus vents» a l'Android.
- **Menys vents a la barra.** Gregal i els cinc que has fet servir fa menys;
  la resta, a «Tots els vents». També al calaix de l'Android.

## v1.85.1 - 2026-11-16 - Colors polits a l'escriptori

- **Colors polits a l'escriptori.** El logo i la salutació de la portada de
  Codi passen del lavanda d'abans a la llima, fora les lluïssors lila,
  «Autonomia total» avisa només amb el punt ambre, la guia «Què pot fer
  Gregal» i els punts de les fonts fan servir la paleta, i cada pàgina diu
  el seu nom a dalt (Desat, Avui, Feina…).

## v1.85.0 - 2026-11-16 - Els grups responen junts

- **Els grups responen junts.** Quan en un grup hi diuen la seva dos vents o
  més, treballen alhora, cadascun des de la seva especialitat; les seves
  respostes queden plegades («3 vents hi han dit la seva») i a sota tens una
  sola resposta completa que ho ajunta. Abans parlaven d'un en un i la resposta
  conjunta només sortia si deies «debateu».
- **Sense «colla» ni «rotllana».** Ara només hi ha els teus vents i els grups
  (una conversa amb diversos vents). A l'escriptori i a l'Android.
- **Un «\*» a la resposta és un asterisc**, sense la barra al davant.

## v1.84.0 - 2026-11-16 - Tempesta: diversos vents alhora

- **Tempesta: «A fons».** A la conversa amb un vent, el botó «A fons» fa que
  tres vents treballin la mateixa pregunta alhora, cadascun des d'un angle
  (directe, fonts i advocat del diable) i amb models diferents si n'hi ha;
  després una síntesi compara el que han trobat i et dona una sola resposta.
  Mentre treballen, veus què fa cadascun. Més lent i gasta més: per a
  preguntes amb truc, comparacions i decisions. A l'escriptori i a l'Android.

## v1.83.0 - 2026-11-16 - Barra d'un sol nivell i webs dins del xat

- **Una barra d'un sol nivell.** Nova conversa i Cerca a dalt; Avui, Feina,
  Desat i la colla; tots els vents; les converses; i la configuració plegada a
  sota. Feina porta les pestanyes En marxa · Fes · Automatitzacions i Desat,
  Desat · Notes · Comparticions. Igual a l'escriptori i a l'Android.
- **La web que fa un vent, funcionant dins del xat.** La resposta porta la
  targeta amb la pàgina en marxa i «Obre»; els blocs html i svg tenen Vista i
  Codi. Aïllat: la pàgina no pot tocar l'app ni la teva sessió.
- **Llistes ben fetes a l'Android.** Sagnat penjant, nivells i números.
- **La cerca dels vents ja no baixa fitxers del núvol.** No entra a Nextcloud,
  OneDrive o Dropbox si no s'hi demana, no obre fotos ni vídeos i s'atura als
  30 segons.
- **L'avís de permís, en català** i sense soroll quan el vent només volia
  provar la seva pròpia pàgina.

## v1.82.1 - 2026-11-15 - Sortir de l'app ja no fa fallar el torn

- **Sortir de l'app ja no fa fallar el torn.** Si preguntes alguna cosa i
  surts de l'app abans que acabi, el vent hi segueix treballant al servidor;
  el mòbil diu que t'avisarà, t'envia «Resposta rebuda» quan arriba i la
  mostra en tornar, en lloc de «El torn ha fallat».

## v1.82.0 - 2026-11-15 - Colors sense barreja

- **Colors sense barreja.** El tema fosc deixa el mar blau per un grafit amb un
  punt de verd, i la llima només surt on hi ha acció: els seleccionats, les
  hores dels plans i els passos de les receptes són neutres amb el text en
  llima, i els gràfics prenen els colors de la paleta. A l'escriptori,
  l'Android i el terminal.
- **Android: el text del camp d'escriure, centrat.** Ja no queda més amunt que
  el «+» i el micròfon.

## v1.81.1 - 2026-11-15 - A prop teu: «Prova-ho ara» sense errors

- **«Prova-ho ara» d'A prop teu, sense errors.** Un tall de xarxa curt (al
  mòbil, sobretot) ja no fa fallar la prova, i tornar a tocar el botó segueix la
  que ja va en lloc de dir que n'hi ha una en marxa.

## v1.81.0 - 2026-11-15 - Comparteix respostes, plans i gràfics

- **Comparteix qualsevol resposta.** Cada missatge d'un vent té un botó
  «Comparteix»: copia'l o envia'l per WhatsApp o Telegram, amb els plans,
  menús, comparacions, rutes i gràfics passats a text llegible.
- **Envia-ho a algú de Gregal.** Li arriba a Desat → Rebut, amb les fotos, i el
  seu Gregal l'avisa. Des d'allà ho pot treure o tornar a compartir.
- **Enllaç públic de només lectura.** Una pàgina que pinta la targeta com a
  l'app (fotos, gràfics, tema clar o fosc) i s'obre sense compte; si l'adreça
  només va a casa, t'avisa.
- **A l'Android, també com a imatge.** Mantén premuda una resposta i comparteix
  la bombolla tal com la veus.

## v1.80.0 - 2026-11-15 - Rutines i webs des del mòbil, colors nous

- **Rutines des del xat.** «Cada matí feiner a les 8 envia'm les notícies de…»
  ara crea una rutina de debò al servidor (cada dia, feiners, caps de setmana,
  uns dies o cada N hores), que es veu i s'atura a Automatitzacions.
- **Webs des del mòbil.** Demana una web i el vent la fa, la prova i la publica
  sense esperar permisos dins de la seva carpeta; si el servidor no té adreça
  pública, t'avisa que l'enllaç només va a casa.
- **Colors nous, «Vent a favor».** Mar fosc, blanc trencat i llima; enviar és un
  avió de paper. També en tema clar, a l'Android i al terminal.
- **Xat més net.** Capçalera amb nom i rol, línies de lectura més curtes, «Ho
  recordaré» en una línia, permisos compactes i una barra lateral més curta.
- **Android endreçat.** «Avui» al menú, sense entrades repetides, Desat i La
  colla a l'abast, i la ubicació d'«A prop teu» al dia quan obres l'app.

## v1.79.0 - 2026-11-15 - Targetes amb l'estil nou

- **Targetes amb l'estil nou.** El pla és compacte: l'hora en una píndola, el
  que toca en una línia, el pressupost amb icona i «Detalls» per veure la resta.
- **Botons per seguir.** Sota una targeta, el vent pot posar el pas següent
  («Prepara el pla») i una alternativa («Una altra idea»): un toc i ho envies.
- **Targeta de trajecte.** D'on a on, sortida i arribada grans, el servei, la
  millor opció destacada, el preu i les alternatives. A l'escriptori i a
  l'Android.

## v1.78.0 - 2026-11-15 - Fotos a les respostes

- **Fotos a les respostes.** Quan preguntes per un lloc, un plat, un llibre o
  una persona, la resposta del vent porta la seva foto després del primer
  paràgraf, encara que el model no n'hagi buscat cap. Als consells i a les
  converses no se n'hi posa.
- **Fotos que representen la cosa.** Primer la imatge principal de l'article
  de la Viquipèdia (la basílica, el plat, el retrat, la coberta) i, si no
  n'hi ha, Wikimedia Commons. Abans sortia sovint una foto qualsevol.
- **Targetes que no es perden.** Si el model repeteix un tros d'una targeta de
  pla o de recepta, Gregal l'arregla i la targeta surt amb la foto.

## v1.77.0 - 2026-11-14 - Xats amb fotos, receptes i plans

- **Xats amb fotos.** Quan un vent et fa un pla o una recepta, la targeta porta
  una foto a dalt; si el vent no n'ha posat cap, Gregal en busca una. Dues o
  tres fotos seguides fan una galeria.
- **Receptes de debò.** Temps, dificultat i racions que pots canviar amb − i +
  (les quantitats es recalculen), ingredients per marcar, passos numerats amb
  el temps de cada un i un consell.
- **Plans en línia de temps.** Escapades, dies i horaris amb les hores, el
  total i les fonts.
- **Opcions més clares.** Les comparacions poden portar foto i numeració, amb
  la recomanada destacada.
- **Millor text.** Les llistes de coses per fer es poden marcar, els passos
  surten numerats i el consell que importa, destacat. A l'escriptori i a
  l'Android.

## v1.76.0 - 2026-11-14 - Imatges dels vents i A prop teu a l'abast

- **Els vents fan imatges.** Demana a un vent que et dibuixi alguna cosa i la
  imatge surt a la conversa, a l'escriptori i a l'Android. Fa servir el model
  d'imatges que tinguis configurat o, si no, un servei gratuït.
- **Pregunta-li.** Un vent pot convidar l'altre a la mateixa conversa quan en
  sap més d'un tema.
- **Prova «A prop teu» ara mateix.** El botó «Prova-ho ara» mira amb qualsevol
  lloc sense activar ni desar res i ensenya què t'arribaria, amb les fonts i
  el que ha buscat. Si no troba res, t'ho diu.
- **La festa major, amb temps.** T'avisa de les dates fins a 45 dies abans, et
  porta el programa quan surt i, durant la festa, les activitats del dia.
- **A prop teu, fàcil de trobar a l'Android.** Té entrada pròpia al menú i és a
  Automatitzacions, com a l'escriptori. «Canals» ara es diu «Especialistes».

## v1.75.1 - 2026-11-14 - A prop teu, context i velocitats de debò

- **A prop teu.** Gregal et porta el que passa a prop d'on ets: concerts,
  festes majors, esdeveniments, obertures i notícies locals, cadascun amb la
  font. Tu tries què vols i què no, i fins on; si no hi ha res, no diu res.
- **El context real dels models.** En obrir una conversa ja es veu la
  finestra de context que declara el model (per exemple 128K amb halogen), no
  32K fins al primer torn.
- **Velocitats de debò.** Si el servidor mesura la velocitat, es mostra la
  seva; si no, es compta del primer token real a l'últim, i quan la resposta
  arriba de cop no s'ensenya cap xifra impossible.
- La 1.75.0 es va compilar amb canvis a mig fer; aquesta és la versió neta.

## v1.75.0 - 2026-11-14 - Avisos de les respostes amb l'app tancada

- **La resposta et sona encara que hagis tancat l'app.** Si tanques Gregal
  mentre treballa, en acabar t'avisa al mòbil i l'avís obre el missatge exacte,
  també en hores tranquil·les. Abans la resposta es desava però no avisava.
- **Gregal Vents amb push.** L'app d'Android ara porta Firebase: amb el
  servidor configurat, els avisos arriben a l'instant amb l'app tancada, en
  lloc d'esperar la comprovació de cada 15 minuts. Ho veus a Preferències ›
  «Avisos en segon pla».

## v1.74.0 - 2026-11-14 - Diverses feines alhora, regles i veu

- **Diverses feines alhora al mateix fil.** Mentre Gregal treballa, demana-li
  una altra cosa («I de pas…») i la fa en el mateix torn. El que escrius mentre
  treballa ara es desa al fil, i el que arriba tard s'envia sol quan acaba. La
  web ensenya els avisos programats al torn amb «Desfés».
- **Regles en llenguatge natural.** A Regles dius què pot fer sol, què t'ha de
  preguntar i què no ha de fer mai. Un revisor les comprova abans de cada
  acció: «Mai» no es fa i «Pregunta'm» treu la targeta que cita la regla.
- **Formulari segur per a claus i contrasenyes.** Quan en necessita una, surt
  un camp amagat al fil; el valor va xifrat al servidor i ni el fil ni el model
  el veuen mai.
- **Fes.** Plantilles per començar d'un toc: llista del dia, triatge del
  correu, compara preus, planifica un viatge… Les del dia, també cada dia.
- **Aprèn i ho diu.** «📝 Ho recordaré» al fil quan aprèn alguna cosa teva, amb
  «Oblida-ho», i una pantalla «Què sap de tu» per veure-ho i oblidar-ho tot.
- **Conversa per veu.** Dicta, o parla-hi i et respon en veu alta, fins que
  l'aturis.
- Tot a l'escriptori i a l'Android.

## v1.73.0 - 2026-11-13 - Gregal torna amb captures del que ha fet

- **Gregal torna amb captures del que ha fet.** Quan fa servir el navegador,
  sota la resposta hi surt «Ho he fet així · N captures»; un toc les obre grans
  i les passes amb ‹ ›. També als torns que s'han aturat a demanar permís. Al
  model no li arriben mai i només les veu qui és propietari.
- **Fes servir l'ordinador de Gregal des del visor en directe.** Toca la
  pàgina, escriu, Enter, Enrere i desplaça't; mentre tens el control Gregal
  s'espera, i «Torna-li el control» l'hi retorna. Ningú altre el veu ni el toca.
- **Gregal diu qui de l'equip hi pot donar un cop d'ull**, amb un botó per
  demanar-ho.
- **Feina ensenya tot el que Gregal fa per tu:** T'espera (permisos que es
  responen allà mateix), Ara, Programat i Fet.
- **Targetes de resultat i de permís noves:** files d'una línia, fonts i
  «Veure tots ›»; els permisos pregunten en pla («Vols que esborri x?») amb el
  verb al botó.
- **Repàs visual:** una sola barra a dalt a Codi, Preferències per pàgines,
  el botó del model igual a Codi i a Vents, i moltes pestanyes es desplacen
  sense encongir res.
- Les captures en directe ja no surten en blanc després de desplaçar-se, i els
  accents de pàgines web i de sortides d'ordres a Windows surten bé.

## v1.72.6 - 2026-11-13 - Els vents treballen sense preguntar als seus projectes

- **Els vents no demanen permís per als seus projectes.** Un joc o una web que
  Gregal construeix a `~/gregal/projectes` s'escriu sense preguntar fitxer a
  fitxer; fora d'allà, els «deny» i el que és destructiu continuen demanant-ho.
  Quan pregunta, la targeta ho diu en pla: «Gregal vol crear game.js a
  Projectes › zefir/js».
- **Canvi de model sense soroll.** Ja no surt «model → proveïdor/id» a dalt del
  fil: el xip fa un flaix i, si hi ha conversa, un separador discret diu qui
  respon ara amb el seu nom.
- La salutació de l'inici queda centrada pel text, sobre l'eix del camp.

## v1.72.5 - 2026-11-12 - Gregal ensenya què fa

- **Gregal ensenya què fa mentre treballa (escriptori).** Sota «Escrivint la
  resposta», els passos que ja ha fet: ✓ Llegint fitxers ✓ Cercant al web.
  Al mòbil (Vents 1.75.5), el pas en curs també diu si navega, programa un
  recordatori, vigila, mira el calendari o el correu o consulta un especialista.
- **L'escriptori, més net.** Targeta de resultat com al mòbil; menú de Vents
  com el d'Android (Gregal, Feina · Canals · Recursos); al mode codi, una sola
  línia de «treballant», rutes relatives a les eines i el resum del torn en una
  franja; els avisos ja no tapen el camp d'escriure.
- **Push més fàcil d'activar.** El servidor agafa `fcm-service-account.json`
  de la carpeta de dades sense cap variable d'entorn (pas a pas a
  `docs/push.ca.md`).
- Inclou també tot el de la v1.72.4 (Gregal al mòbil com a la maqueta, targetes
  de resultat i menú curt), que no es va arribar a publicar.

## v1.72.4 - 2026-11-12 - Gregal al mòbil, com a la maqueta

- **Gregal al mòbil, com a la maqueta (Vents 1.75.4).** A dalt només hi ha el
  menú, la cara flotant de Gregal i l'ordinador, sobre un degradat transparent;
  l'avís d'actualització és una franja discreta que no bloqueja res.
- **Targetes de resultat.** Quan Gregal compara opcions (preus, bitllets,
  productes) les torna com una targeta amb fins a cinc files, la seva tria en
  verd, les fonts i «Veure'n més», al mòbil i a l'escriptori.
- **Menú curt i franja de l'ordinador.** Gregal, Feina, Vigilant i
  Recordatoris; els especialistes com a canals; Ordinador, Connexions, Webs i
  Notes a Recursos. Mentre navega, una miniatura en directe a sobre del camp.

## v1.72.3 - 2026-11-12 - L'ordinador de Gregal, sense VM

- **L'ordinador de Gregal, sense VM.** Si no tens cap ordinador remot muntat,
  l'ordinador de Gregal és el navegador d'aquest PC: obre'l des del mòbil
  (Vents 1.75.3) o l'escriptori i el veus treballar en directe, amb les
  últimes accions marcades. Abans deia que no havia pogut.

## v1.72.1 - 2026-11-11 - Què pot fer Gregal

- **«Què pot fer Gregal».** Una guia curta i bonica, al mòbil (Vents 1.75.1) i a
  l'escriptori: encarregar feina, recordatoris, vigilar coses, connectar
  comptes, el seu ordinador, especialistes i webs, amb exemples que s'envien al
  fil d'un toc. S'obre la primera vegada i des del menú (✦ a l'escriptori).

## v1.72.0 - 2026-11-11 - Gregal fa la feina ell mateix

- **Gregal fa la feina ell mateix.** L'assistent principal ja no només reparteix:
  cerca, programa recordatoris, vigila webs i calendaris, treballa amb fitxers i
  amb el seu ordinador al mateix fil, sense «Endavant». Quan un especialista hi
  sap més, el consulta en segon pla i et diu qui l'ha ajudat. Només demana
  permís per actuar fora (enviar, comprar, publicar, esborrar). Hereta el nom,
  la cara i la conversa del Ventet.
- **La portada és el fil de Gregal, al mòbil (Vents 1.75.0) i a l'escriptori.**
  A dalt, només la seva cara flotant, amb el menú i l'ordinador; en obrir,
  una lluïssor floreix al voltant de la cara i es queda suau.

## v1.71.2 - 2026-11-11 - La portada és el fil de Gregal

- **Gregal Vents per a Android (1.74.2): la portada és el fil de Gregal.** A dalt
  només hi ha la cara i el nom, amb el menú a l'esquerra i l'ordinador a la
  dreta; sense lluïssor, pestanyes ni fila de cares. Quan hi ha feines en marxa,
  una franja discreta sobre el camp les obre. Avui, Xats i Nova conversa són al
  menú, amb Els meus vents i Explora.

## v1.71.1 - 2026-11-11 - Vents que no et paren a cada fitxer

- **Un vent ja no demana permís fitxer a fitxer.** Si anaves a Codi i tornaves,
  el torn reprès treballava a la carpeta del projecte de Codi i tot el que
  escrivia a la seva queia «fora del projecte». Ara torna a la seva carpeta, i
  dins del projecte el `write: ask` de la plantilla ja no l'atura (fora del
  projecte, un `deny` i el que és perillós continuen preguntant).
- **Després de «Permet», el fil diu que treballa** i ensenya la resposta quan
  arriba, a l'escriptori i a Android. Aquesta feina ja no surt a Codi com una
  sessió «Treballant» que no has començat.
- **Veure on actua l'agent a l'ordinador.** Al visor, el cursor de l'agent en
  color viu, un halo on clica, el camp on escriu i una franja amb el que fa;
  «Últimes accions» repassa una feina que no miraves. Les contrasenyes surten
  emmascarades.

## v1.71.0 - 2026-11-11 - Un assistent que treballa pel seu compte

- **Gregal Vents per a Android (1.74.0) i escriptori: un xat nou.** Bombolles
  suaus per a l'assistent i amb l'accent per a tu, ratxes sense repetir cara ni
  nom, i taules, codi i respostes llargues per llegir sense caixa. Text a 16 px.
- **Vigila coses per tu.** Digues «vigila…» en un xat i Gregal ho fa: una web,
  la teva agenda, un calendari o una bústia connectats. Si res no canvia, no
  gasta model ni t'avisa; quan canvia, prepara la feina i te la porta al fil.
  Sota cada missatge així, «Per què ho has fet?» diu d'on ve. Les accions de
  fora (enviar, comprar, publicar) només les proposa.
- **Connexions de veritat.** Diversos comptes del mateix servei, amb l'estat
  comprovat, secrets xifrats per compte (la contrasenya IMAP surt del fitxer en
  clar) i connectors MCP amb OAuth. Una feina que espera un compte continua
  sola quan el connectes. Un compte que no és administrador ja no pot fer
  servir els servidors MCP globals que porten credencials.
- **Recordatoris que no fallen.** Es disparen sense cridar el model, i es poden
  editar, ajornar o cancel·lar sense perdre'ls. Les rutines es poden ensenyar
  («fes-ho així la propera vegada») i una rutina pausada no corre.
- **Avisos sense popups.** Les novetats arriben dins del fil; el permís de
  notificacions es demana un cop i es respecta si dius que no; una notificació
  obre el missatge exacte i el que llegeixes en un aparell queda llegit a tots.
- **Decisions que sobreviuen.** Una pregunta o aprovació pendent aguanta un
  reinici del servidor i no s'executa dues vegades.
- **Ordinador personal (pilot).** Una VM per persona, desada a disc quan no
  s'usa, amb visor remot, prendre i retornar el control, i iniciar sessió a un
  lloc perquè l'encàrrec continuï. Cal muntar-la a part (`deploy/ordinador`).
- **Webs pròpies.** Cada compte publica webs amb nom sota el domini que es
  configuri (o només a la xarxa local), amb versions, «desfés» i comprovació
  després de publicar. Funcionen amb l'ordinador apagat.
- **Correccions.** Una colla ja no mostra dues vegades el mateix missatge a
  l'escriptori; el cor dels vents no publica «(res)» quan no té res a dir.

## v1.70.0 - 2026-11-10 - Els vents, al centre

- **Gregal Vents per a Android (1.73.0): els vents, al centre.** La portada
  porta les cares dels teus vents a dalt (un toc hi parla), la salutació al
  mig i el camp a baix, on arriba el polze. La capçalera es queda amb el
  menú, el títol i el `+`, i l'app s'obre a la portada dels vents, no al xat
  de codi.
- **Un calaix de quatre.** Vents, Els meus vents, Explora i Notes. Els
  programats, els desats, la wiki i la biblioteca són a Explora, que ara
  puja des de baix. Les eines de codi queden plegades a «Codi».
- **La fitxa del vent parla del vent.** Primer el que sap de tu; les
  instruccions, el nivell i les fonts de l'ofici queden plegats a
  «Instruccions i ofici». Quatre pestanyes com a molt, totes visibles.
- **Esperar sense maquinària.** Ni rellotge ni «Pas 3»: el vent escriu al
  fil amb la seva cara, i la franja de dalt només surt quan cerca, llegeix
  fonts o fa servir una eina. Una resposta llarga es llegeix des del
  principi, amb «Últims ↓» per anar al final.
- **Respostes sense caixa.** El que respon el vent és text net a tota
  l'amplada; el que escrius tu va en bombolla. La capçalera del xat té un
  sol «⋯» amb noms, i la píndola de mode passa al `+`.

## v1.69.0 - 2026-11-10 - Equips d'agents

- **Equips d'agents per posició a Gregal Jocs.** A l'Arena, cada estratègia pot
  ser un equip: l'entrenador, els coordinadors i el quarterback a NFL; l'IGL,
  l'AWPer, el support, l'entry i el lurker a CS2; el coach i cada línia a LoL.
  Cada posició té les seves instruccions i decideix la seva part de la jugada,
  i al registre es veu qui ha decidit cada cosa. La lliga deixa de ser «dels
  vents»: cada franquícia té el seu cos tècnic amb instruccions per posició.

- **Gregal Jocs, del tot a part.** Gregal Jocs té el seu perfil:
  `~/.config/gregal-jocs` (config, claus, memòria) i
  `~/.local/share/gregal-jocs` (converses, comptes, contrasenyes, tokens,
  el seu servidor). Ja no comparteix res amb Gregal, que es queda on era
  (no cal migrar res). `GREGAL_DATA_DIR`, `GREGAL_AUTH`, `GREGAL_MEMORY` i
  `--config` continuen manant.
- **«Fes servir el mateix model que Gregal».** La primera vegada que obres
  Gregal Jocs sense cap model connectat, si Gregal en té un, te l'ofereix:
  se'n copien el proveïdor, el model i la clau una sola vegada (Gregal no
  canvia i no queda cap enllaç). També hi pots connectar un altre proveïdor,
  com a Gregal.
- **La lliga dels vents, amb equips propis.** La lliga de Gregal Jocs ja no
  agafa els vents de Gregal ni escriu a la seva safata «Avui»: té els seus
  membres (dos entrenadors i un comentarista per començar) desats al perfil
  de Gregal Jocs.
- **Desinstal·lar no esborra dades.** Ni l'instal·lador de Gregal ni el de
  Gregal Jocs toquen el perfil de cap de les dues apps.

## v1.68.0 - 2026-11-10 - Gregal Jocs, a part

- **Gregal Jocs, un binari a part.** Els jocs (l'Arena i la lliga dels vents)
  viuen a `jocs/` i surten del binari de Gregal, que queda més lleuger (uns
  6 MB menys): sense els jocs, `/jocs/` diu que són l'app Gregal Jocs i on es
  baixa. Gregal Jocs porta el seu backend, `gregal-jocs`: el mateix servidor
  amb els jocs.
- **Gregal i Gregal Jocs alhora.** Cada app té el seu servidor amb la seva
  identitat (`service.json` i el port 8097 per a Gregal; `service-jocs.json`
  i el 8197 per a Gregal Jocs) sobre les mateixes dades: els vents, el config
  i els comptes són els mateixos. Les programacions, el Racó, les apps i els
  túnels només els fa córrer el servidor de Gregal, i la safata «Avui» i les
  veus dels vents ja no perden res quan tots dos hi escriuen alhora.
- **Gregal Vents per a Android (1.72.0).** Els plugins que el servidor no té
  ja no surten (els jocs, en un servidor de Gregal sense jocs).

## v1.67.0 - 2026-11-10 - El calaix dels vents

- **El calaix de cada vent.** Cada vent guarda el que tornaràs a preguntar
  per respondre a l'instant: la classificació dels teus equips, el calendari
  de discos i de llibres dels que segueixes, el receptari del cuiner. Ho
  manté al dia ell mateix i ho veus al seu perfil, cada cosa amb la seva
  vista.
- **El temps amb gràfic propi.** Tries on el vols seguir i el vent del temps
  et mostra les properes 24 hores (temperatura i pluja) i els 7 dies, també
  a dalt d'Avui.
- **Dos vents nous a la colla.** Un cuiner, que et fa el receptari i el
  revisa cada mes per trobar errors, i un vent del temps. Si ja tens la
  colla, «Nous a la colla» els afegeix amb un toc.
- **Gregal Vents per a Android (1.71.0).** El calaix al perfil, la targeta del
  temps amb el gràfic i els vents nous.

## v1.66.0 - 2026-11-10 - Avui i vents especialistes

- **Avui: els vents et diuen el que toca, i s'acaba.** Tot el que un vent
  diu pel seu compte (el resum del matí, el que troba vigilant, un
  recordatori, una feina acabada) és una targeta amb una decisió: Fet, Més
  tard, Ara no o una acció que obre la conversa. El resum arriba en tres
  seccions, el que deixes obert torna l'endemà, «Útil» i «No m'interessa»
  ensenyen el vent, i en hores tranquil·les el mòbil no sona.
- **Vents especialistes de debò.** Cada ofici té les seves fonts de dades i
  el seu format: el cuiner fa fitxes de recepta, l'esportiu fitxes de partit
  amb on veure'l, el del temps fa servir Open-Meteo. El perfil ensenya el
  nivell, les fonts i les vigilàncies que t'ofereix, que s'activen amb un
  toc, i «Fes-lo més expert» també arriba a la web. Sis oficis nous amb la
  seva eina a l'avatar: cuina, el temps, viatges, salut, finances i cinema.
- **Una conversa, un vent.** Per defecte la porta el vent que hi encaixa més;
  la conversa en grup és una tria. En grup, qui parla continua el fil, les
  propostes les respon qui les ha fet i tries a qui parles tocant-ne la cara.
- **Avatars nous i Vents amb l'aspecte de Codi.** Cares amb volum, figures
  senceres amb l'eina del seu ofici i un sol accent a tots els productes.
- **Codi amb un sol mode.** «Planifica primer» és un interruptor i «Només
  lectura» un permís més del cadenat.
- **Notes àgils.** Obrir les notes et deixa davant d'un full en blanc que es
  desa sol, amb les altres notes al costat.
- **Enllaços llegibles a Vents.** En fosc sortien en el blau del navegador;
  ara fan servir l'accent clar del tema, com a Codi.
- **Gregal Vents per a Android (1.70.0).** La pestanya Avui amb els botons Fet
  i Més tard a les notificacions, avisos amb icona segons el que són, el
  perfil d'ofici, notes àgils i el compositor de Codi amb un sol mode.

## v1.65.0 - 2026-11-09 - Tot més polit

- **Tot més polit, a tots els productes.** Una revisió sencera de la interfície
  de Codi, Vents, Jocs, Android i l'aplicació d'escriptori: un sol joc
  d'icones, menys duplicats i soroll, diàlegs centrats, text llegible sobre
  l'accent i una barra inferior de Vents per al mòbil molt més clara.
- **El compositor no es mou mentre escrius.** A l'inici de Codi, el camp
  baixa al seu lloc quan envies el missatge, no quan comences a escriure.
- **Primer inici sense sorpreses.** Si encara no hi ha cap model connectat,
  Gregal t'ajuda a triar proveïdor i a provar la clau, en lloc de respondre
  amb un error. El punt d'estat avisa quan falta la clau.
- **Preferències endreçades.** Set grups, el calendari i el correu a
  Integracions, controls iguals arreu i dreceres de teclat al dia.
- **L'escriptori obre al moment.** La finestra surt en mig segon amb els
  colors del teu tema, la pàgina d'error explica què passa i deixa tornar-ho
  a provar, i en tancar l'app el servidor s'atura net.
- **Jocs.** La lliga dels vents ja té lloc a la web de Jocs, i sense clau
  d'API una partida s'atura i diu per què.
- **Gregal Vents per a Android (1.69.0).** Una portada neta amb la salutació
  i el compositor, tipografia i formes coherents, el tema Calma com a
  l'escriptori, botons més fàcils de tocar i notes amb projecte i IA.

## v1.64.0 - 2026-11-09 - Notes a mà

- **Notes a mà des de qualsevol lloc.** Un botó a la capçalera (a Codi i a
  Vents) o Ctrl+Alt+N obren un full amb la nota i, al costat, totes les
  altres, amb cerca. Cada nota es pot associar a un projecte i filtrar per
  projecte. S'escriu en markdown amb una barra de format i es llegeix ben
  formatada, amb les tasques que es marquen amb un clic.
- **IA a les notes.** Neteja, organitza, resumeix o extreu les tasques d'una
  nota, o demana-li el que vulguis: veus la proposta i decideixes si
  l'aplices.
- **Una portada més neta.** Fora els suggeriments sota el compositor i la
  targeta del resum setmanal (ara a Més → Estadístiques). La salutació, la
  portada i el compositor tenen un aspecte nou, i les icones de Preferències
  són totes del mateix estil.

## v1.63.0 - 2026-11-09 - Un aspecte més polit

- **Un aspecte més polit.** El tema fosc torna al grafit blavós de Gregal (el
  mateix que a Android) en lloc del gris pla, amb superfícies amb més
  profunditat. Cada tema té un sol color d'accent: el botó d'enviar i els
  enllaços ja no són verd menta. Codi i Vents comparteixen el mateix
  compositor, el mateix botó «Nova…» i la mateixa barra lateral, i les
  Preferències tenen enllaços, desplegables i files ben alineats.
- **En català des del primer instant.** En canviar entre Codi i Vents la
  pàgina ja no surt un moment en anglès.

## v1.62.0 - 2026-11-09 - Actualitzacions d'un clic

- **Actualitzacions d'un clic.** La versió nova es baixa sola en segon pla i,
  quan és a punt, a la barra lateral apareix un únic botó «Actualitza a la
  …». En prémer-lo, s'instal·la en silenci —sense assistent ni preguntes— i
  Gregal es torna a obrir sol. Si tanques l'app abans, s'instal·la en sortir.

## v1.61.0 - 2026-11-09 - Més ràpid i sense salts

- **Canviar de Codi a Vents ja no salta.** La pàgina surt directament amb el
  tema triat (abans es veien un instant els colors per defecte), la barra
  lateral apareix ja muntada i sense animar-se, i el pas d'una pestanya a
  l'altra és un fos curt amb la pàgina vella quieta fins que la nova és a punt.
- **Gregal Vents per a Android, més ràpid (1.68.0).** L'APK es publica
  optimitzat (abans sortia la build de depuració) i ocupa la meitat. El xat
  dels vents ja no redibuixa totes les bombolles a cada paraula que arriba,
  les animacions no recalculen la pantalla a cada fotograma, l'arrencada fa
  les peticions en paral·lel i en segon pla l'app deixa de consultar el
  servidor.

## v1.60.0 - 2026-11-09 - Codi i Vents en dues pestanyes

- **Codi i Vents, dues pestanyes.** El desplegable del peu de la barra
  lateral desapareix: a dalt de «Nova conversa» hi ha dues pestanyes —Codi i
  Vents— amb el mateix aspecte que la resta de controls segmentats de l'app,
  i la que és activa queda marcada. Les fletxes del teclat mouen el focus
  entre les dues; Jocs, que és una app a part, ja no hi surt.

## v1.59.0 - 2026-11-09 - Un inici net i la memòria que decideix sola

- **Inici net.** La pàgina inicial ja no té el botó «Ves al final» (ja hi ets)
  ni la llista «Continua a…» amb les converses recents: només queden els
  comptadors d'allò que està obert i els tres punts de partida. En començar a
  escriure, la salutació i les targetes desapareixen i el camp de text baixa
  animat fins al lloc de la conversa; si esborres el que has escrit sense
  enviar, torna a pujar.
- **Els missatges escrits mentre el torn treballa.** Ja no semblen avisos amb
  vora discontínua: tenen la mateixa forma que un missatge teu, amb «Mentre
  treballava» i l'estat (esperant, llegit, interromput, fallit) a la capçalera.
- **Claude des de Gregal (`gregal mcp claude`).** Qui només té Claude per
  subscripció el pot registrar com a servidor MCP i l'agent el crida amb
  `claude_ask` per a una segona opinió, una revisió o una subtasca difícil,
  amb accés `none`, `read` o `edit`.
- **Els Vents no perden el fil.** En repintar un xat, la llista es queda on
  eres si havies pujat a llegir, i la navegació de prompts deixa de recalcular
  posicions a cada desplaçament.
- **La memòria del projecte es fa sola.** En acabar un torn de codi que ha
  aplicat edicions, el model decideix quines notes duradores val la pena
  recordar i les escriu directament a `.gregal/memory.md`: ja no surt la
  targeta «Ho recordo?». A la web només queda un avís efímer amb «Desfés»;
  al terminal, una línia amb quantes notes ha desat. `/keep` desapareix
  (les notes ja hi són); `GET /api/memory/suggest` torna `state:"saved"` i
  `POST {action:"undo"}` esborra les notes d'aquella decisió.

## v1.58.0 - 2026-11-08 - Un desplegable per triar Codi o Vents

- **Un sol selector de producte.** Al peu de la barra lateral, els dos botons
  d'icones (un per Codi i un per Vents) es converteixen en un únic desplegable:
  l'opció marcada és el producte on ets i l'altra t'hi porta directe. A
  l'escriptori, Gregal ofereix Codi i Vents al mateix desplegable; al
  navegador també hi surt Jocs.
- **Els vents cuiden els recordatoris.** Un vent pot consultar els
  recordatoris de l'usuari, editar-los i eliminar-los (remind_list i
  remind_edit).
- **Rotllanes col·lectives.** L'adreça col·lectiva fa parlar tots els
  membres de la rotllana.
- **Rellotges quiets.** Els rellotges dels vents no avancen quan no toca i
  el sondeig és conscient del cicle de vida.
- **La barra lateral dels Vents sempre es pot tornar a obrir.** El botó ☰ de
  la capçalera de Vents, que abans només sortia al mòbil, ara també hi és a
  l'escriptori: amaga la barra i la torna a obrir (abans, un cop amagada a
  l'escriptori no hi havia cap botó per recuperar-la).
- **Xat general a l'inici.** Els vents comencen amb el xat general, amb
  consulta col·lectiva i sessions per vent.

## v1.57.0 - 2026-11-07 - Navegador amb pestanyes i Office més silenciós

- **Navegador amb pestanyes.** El navegador integrat té pestanyes manuals per
  conversa, una pestanya reservada a l'agent i una entrada animada discreta.
  Si l'agent demana intervenció, la seva pestanya torna al davant.
- **Xat més net.** Tema de grafit, taules més llegibles i un selector compacte
  per a Pregunta, Planifica i Actua.
- **Lliuraments més directes.** Per navegar i puntuar candidatures es prioritza
  una sola web local. Word, Excel i PowerPoint es creen quan cal el format.
  L'Excel pot crear enllaços i distingir les entrades en una sola passada.
  Word i Excel senzills es poden validar sense obrir el motor visual.
- **Mètriques compartides amb els Vents.** El registre distingeix tokens reals,
  tokens de memòria cau i crides sense mètriques del proveïdor. Els Vents
  preparen el context una sola vegada i comparteixen les pautes d'Office,
  revisió de candidatures i verificació de resultats.
- **Android i Vents.** El backend actualitzat s'inclou als APKs. El xat
  d'Android també agrupa els modes en un selector.
- **Windows.** El bloqueig de fitxers dels Vents funciona amb el mecanisme
  natiu de Windows.

## v1.56.0 - 2026-11-07 - Parla amb els vents mentre treballen

- **Parla amb els vents mentre treballen (steer).** Un vent, una rotllana o
  una colla en marxa ja no s'han d'aturar per escoltar-te: el que escrius al
  xat mentre treballen entra al context del torn en curs al punt segur
  (entre passos del model) i l'agent l'usa de seguida. Si el torn s'acaba
  just abans d'enviar, el missatge no es perd: es reenvia com a missatge
  nou. A l'app Android el camp d'escriure no es bloqueja mentre treballen:
  escrius i envies, i el botó d'aturar segueix al seu lloc.
- **La web del Gregal no cau en reiniciar.** El gestor de túnels escrivia la
  config del túnel amb credencials d'un altre túnel (una combinació que no
  pot autenticar mai) i el domini queia en silenci. Ara les credencials
  només s'hi escriuen si són realment del túnel que s'engega. El túnel del
  servidor passa a un servei propi que sobreviu a reinicios, i hi ha un
  domini alternatiu (`gregal.example.org`) per quan l'ISP bloqueja el
  principal.
- **Compositor compacte amb el navegador de l'agent obert.** El panell treu
  ~46% d'amplada al xat i la fila quedava atapeïda, amb el botó d'atura
  mogut. Amb el panell obert els modes s'aprimen, el permís queda en icona
  i el botó d'enviar/atura es queda fixat al final, sempre a la mateixa
  mida.
- **Vents més lleugers i mai bloquejats.** L'historial de cada vent i
  rotllana té un sostre (100 missatges) en lloc de créixer sense límit, la
  llista de converses no espera mai una resposta del model (abans un GET
  podia quedar penjat fins a 15 minuts) i dues instàncies del servidor
  (web + escriptori) ja no es trepitgen els canvis als vents. Les preguntes
  curtes a un vent van al model barat i la feina pesada al fort, com als
  torns d'agent, amb l'estalvi que comporta.
- **UI dels vents més neta i accessible.** Botons amb diana completa de
  48dp, colors sempre del tema (res d'hexadges fora de paleta), textos
  petits a 12sp per al contrast, icones úniques a Explora, la fila
  d'automatització assenyala que s'obre i els filtres de la bústia usen el
  mateix component Material que la resta de l'app. Els punts d'escriptura
  i el cursor animen a la fase de dibuixat: l'animació no recomposa la
  conversa sencera.
- **Les colles van fins al final i ho ensenyen.** Quan respons la pregunta
  d'una colla, el xat mostra en directe com treballa fins a la conclusió
  (abans semblava aturada i no en veies res fins al missatge següent). Fan
  fins a 6 voltes de feina en lloc de 3, pregunten com a molt una cosa i mai
  el que ja els has dit que busquin, i una web o un joc no es dona per acabat
  fins que està fet i provat. En acabar, el servidor la publica i l'enllaç
  surt a la conclusió (abans provaven Netlify o Cloudflare sense comptes).
- **Preguntes amb botons.** La pregunta d'una colla porta 2-4 respostes que
  es toquen (web i Android), i en un grup, quan demanes que es faci alguna
  cosa, en contesta un de sol: o comença, o fa una pregunta amb opcions, en
  lloc de sis membres explicant què «farien».
- **Una carpeta massa ampla no és un projecte.** Si la carpeta de treball és
  la de l'usuari o l'arrel del disc, els vents i les colles treballen a la de
  projectes (abans una colla en copiava tot el perfil per a cada membre). La
  carpeta va a sota del quadre d'escriure, més petita.
- **Notes: un quadern compartit amb els vents.** Nova secció Notes a Vents
  (web i Android): notes en markdown amb quadern, #etiquetes, [[enllaços]]
  entre notes i qui les enllaça, cerca sense accents, fixades i tasques que
  es marquen amb un clic. Apunta ràpid amb Enter, sense obrir res, o comença
  una reunió amb la plantilla (data, notes, decisions i tasques). Una tasca
  amb data (`- [ ] envia el pressupost @2026-11-12`) surt a l'agenda
  (vençudes, avui, aquesta setmana), on també es pot marcar. Els vents hi
  tenen l'eina `notes`: llegeixen, cerquen, consulten l'agenda, creen notes i
  hi afegeixen coses quan els ho demanes, i s'ofereixen a recordar-te les
  tasques amb data. «Només per a mi» amaga una nota als vents i «Bloquejada»
  la deixa llegir però no canviar. Cada nota és un fitxer `.md` amb capçalera
  a l'estat de l'usuari; esborrar-la la porta a `notes/.trash`.

## v1.55.1 - 2026-11-06 - Paleta que troba fitxers i visor de codi amb números de línia

- **La paleta Ctrl+K també troba fitxers.** Escriu part del nom d'un fitxer
  del projecte i obre'l; amb `fitxer:línia` s'obre a aquella línia.
- **Visor de codi més llegible.** Números de línia i les línies llargues ja no
  es parteixen.

## v1.55.0 - 2026-11-06 - Vents més útils, mòbil de reserva i xats compartits

- **L'agent de codi aguanta més feina.** El context es poda abans de
  desbordar i, quan cal retallar, la tasca i les regles no es tallen mai. El
  resum de la compactació passa de 1.024 a 4.096 tokens i conserva la tasca
  sencera, i `read` torna fins a 30.000 caràcters (abans, 8.000). Les
  instruccions de gràfics només hi van quan la feina en parla, i els missatges
  que llegeix el model (eines, bloquejos, errors) són en anglès i sense
  regles duplicades. Les lectures que s'obliden per fer lloc són només les de
  la sessió del torn. La targeta d'aprovació ja no mostra l'aposta interna
  («bet»).
- **La finestra, més polida.** Paleta d'ordres amb Ctrl+K (converses,
  accions i projectes), icones de veritat a la barra de dalt, la pastilla de
  pensament en l'idioma de la interfície, la navegació de Vents sense entrades
  repetides, menys etiquetes repetides a cada torn i la targeta del pla més
  llegible. La pregunta de com es diuen els ajudants espera si hi ha una
  aprovació o una pregunta pendent.
- **El mode Pla de Codi, més sòlid.** Les regles van al missatge de sistema i
  la tasca a part (abans, un sol bloc d'usuari). Quan la conversa no hi cap, la
  tasca es conserva sencera fins a 4.000 caràcters i el retall ja no parteix
  cap accent (abans es quedava en 600 bytes). El Pla només rep eines de lectura
  i, si en prova una altra, un avís propi en lloc del dels vents, i el seu
  pressupost de sortida ja no talla el pla a 1.024 tokens. «Executa el pla»
  envia també la tasca original, perquè l'agent sàpiga per a què és cada pas.
- **Tria com es diuen els teus ajudants, i els noms hi encaixen (Android).**
  El primer cop que obres l'app et pregunta com vols dir als ajudants en
  conjunt: vents, fullets, minairons, esperits o el nom que vulguis (pirates,
  bruixes…). Amb «Ara no», t'avisa que ho pots canviar quan vulguis a
  Preferències → «Com els vols dir». El nom es desa també al servidor, i els
  noms que es proposen per a cada ajudant nou s'hi adapten: al creador, a les
  colles que munta l'app i a les colles fetes (un minairó ja no es diu
  Tramuntana). Per a un nom inventat, el model n'inventa una llista (mai
  personatges coneguts) que queda desada. Fins i tot amb «vents», els noms
  proposats són més originals que la rosa dels vents de sempre (Garbinada,
  Terral, Embat…). La persona que es proposa per a cada ajudant també
  encaixa amb el nom triat. Nous `GET/POST /api/winds/collective` i
  `GET /api/winds/names`.
- **També a la web.** La primera visita pregunta el mateix (si ja has respost
  al mòbil, no), els textos dels ajudants fan servir el nom triat (la marca
  «Gregal Vents» es queda), el creador de l'espai dels vents i el de la llista
  proposen noms que hi encaixen, i a Preferències → Aparença → «Com es diuen
  els ajudants» es pot canviar o tornar a «vents». El servidor recorda si ja
  s'ha preguntat (`asked`), i el que es tria en un dispositiu el segueixen els
  altres.
- **Xats compartits amb altres persones del servidor.** Des del «+» dels Vents
  (Android) o de la secció «Compartits» (web) crees un xat de grup amb altres
  comptes del mateix servidor (per exemple, la Carla) i els teus vents que hi
  vulguis. Cada persona rep una invitació —una finestra en obrir l'app i, a
  Android, també una notificació— amb **Accepta** i **Rebutja**; només quan
  l'accepta el xat li surt a la llista i hi pot llegir i escriure. Cada
  bombolla diu qui l'ha escrita, i els vents saben que hi ha diverses persones
  i les tracten pel nom. Qui hi és convidat no veu res més de qui l'ha creat:
  en un xat compartit els vents no fan servir la teva memòria, els teus
  fitxers ni els altres xats, i només poden buscar al web. Qualsevol pot
  sortir-ne; qui l'ha creat l'esborra per a tothom. API: `/api/winds/shared`.
- **Els vents responen millor.** Cada torn del xat directe arriba al model com
  una conversa de debò: un missatge de sistema amb qui és el vent i com
  respon, els torns anteriors com a torns reals i la teva pregunta al final.
  Abans tot anava en un sol bloc de text, i quan la conversa no hi cabia el
  retall s'enduia la persona i les regles. «Continua» també manté ara la
  persona. Les respostes ja no estan limitades a «1-4 frases»: la llargada
  s'adapta a la pregunta (un correu surt sencer, una recepta amb mides i
  temps), la resposta va primer, sense farciment ni lloances a la pregunta, i
  amb una recomanació clara quan demanes què fer. Menys tics: botons de
  suggeriment, emojis i ofertes només quan aporten, res inventat sobre la teva
  vida i cap promesa d'avisar sense haver programat l'avís.
- **Amb servidor, el mòbil fa de reserva (Android).** El servidor és on viuen
  els vents; si no respon, l'app ja no queda a la pantalla de connexió: s'obre
  amb la còpia desada al mòbil (la llista de vents i els últims 60 missatges de
  cada xat). El que escrius sense connexió queda a la cua amb «⏳ s'enviarà
  quan torni la connexió» (i **Treu** per desfer-ho) i surt sol, en ordre,
  quan el servidor torna: l'app el reprova sola i també quan la xarxa canvia.
  Els recordatoris del servidor també els vigila el mòbil: si a l'hora el
  servidor no respon, l'avís surt igualment del mòbil, i quan el servidor el
  dispara més tard no sona dues vegades (les veus de recordatori de
  `/api/winds/novetats` porten ara el camp `job`). La xapa de dalt passa a ser
  un estat (servidor connectat, «Sense connexió · 2 per enviar») i canviar al
  mòbil queda plegat dins el detall. Amb còpia, en obrir l'app els vents i el
  xat surten de seguida i el servidor els posa al dia (abans: uns segons de
  portada buida), i sense connexió ja no surt l'error «failed to connect …
  after 15000ms». El mode «Al mòbil» continua a part, amb els seus vents i
  converses: res se sincronitza sol, i una conversa del mòbil passa al
  servidor només quan tries «Continua al servidor». Si el servidor ja té un
  vent amb el mateix nom, ara s'ofereix d'**afegir-hi** la conversa (al final
  del seu xat, sumant la memòria i les skills marcades sense esborrar res) en
  lloc de crear-ne un segon; fer-ne una còpia a part continua sent possible.
  Nou camp `into` a `POST /api/winds/transfer`.
- **Els teus missatges es distingeixen d'una ullada (Android).** La bombolla
  pròpia és plena amb el color de l'app; abans era grisa i es confonia amb les
  dels vents.
- **Un torn que falla diu per què (Android).** Si el proveïdor rebutja la clau
  d'API, no té saldo o limita peticions, el xat ho diu amb aquestes paraules i
  com arreglar-ho, en lloc de «Torn interromput… revisa la feina desada».
- **Els vents fan seguiments pel seu compte.** Si els expliques una cosa teva
  amb data (un examen, el metge, una entrevista, un concert), s'ofereixen a
  tornar-hi després: programen el seguiment, t'ho diuen en mitja frase i al xat
  surt una targeta amb **Desfés**. Amb mesura: un per torn, màxim tres de
  pendents per vent i cap a menys de tres hores d'un altre. Cada vent té
  l'interruptor «Seguiments pel seu compte» al perfil (web i Android).
- **Els recordatoris demanats des del xat tornen a funcionar.** La política de
  permisos de la sessió tractava l'eina `remind` com a desconeguda i la
  denegava, i els vents responien «l'eina m'ha fallat». Les lliçons falses que
  n'havien après («no invoquis remind», «fes-ho amb el calendari») ja no es
  tenen en compte. L'eina accepta també `"true"` i `"15"` com a text.
- **Automatitzacions, en una sola llista amb accions.** Recordatoris,
  seguiments, vigilàncies i rutines de tots els vents, amb la cara del vent,
  quan tocarà, comptadors (avui, aquesta setmana, en pausa), filtres i
  **Fes-ho ara / Pausa / Reprèn / Treu**. Android ja no té dues llistes que es
  trepitgen (ni recordatoris duplicats); la pestanya «Programat» del perfil hi
  filtra per vent. Nou `GET /api/winds/automations`.
- **Desat: tot el que els vents han fet per a tu.** Documents, webs
  publicades, gràfics (es tornen a dibuixar), imatges, fitxes i les fonts que
  han citat, amb l'autor i el dia, filtrables per tipus i per vent. Pantalla
  pròpia (calaix i Explora a Android, «Desat» a l'espai dels vents a la web) i
  pestanya al perfil de cada vent. Nou `GET /api/winds/saved`.
- **Menús més clars.** El «+» d'Android ja només crea (xat, grup, vent,
  colla); Automatitzacions i Desat encapçalen Explora.
- **Seguretat:** `/api/winds/rutines/delete` només esborra automatitzacions
  pròpies d'un vent; abans s'hi podia esborrar qualsevol feina sense vent
  (també les de l'administrador).

## v1.54.2 - 2026-11-05 - Colles que acaben i diuen la veritat, botons que no es perden

- **Una revisió mal formada ja no tomba la colla.** El revisor ha de contestar
  amb un veredicte estructurat; si el model no ho feia bé (text pla, l'objecte
  després d'una frase, o sense el camp del lliurable), tota la volta fallava
  després de minuts de feina. Ara s'accepta l'objecte encara que vingui darrere
  d'una frase, un lliurable absent és la feina revisada, i si el veredicte és
  inservible la feina es queda marcada com a **no verificada** (mai com a
  aprovada).
- **L'informe final d'una colla és un resum.** Abans enganxava les notes
  senceres de cada membre (més de 6.000 caràcters en una prova real); ara la
  conclusió és curta i les notes completes queden als fitxers.
- **Una colla fallada ja no bloqueja el fil.** Si en fallar havia deixat
  l'estat al disc, el fil responia «reinicia el servidor» per sempre (i
  reiniciar no ho arreglava). Ara aquest estat vell s'esborra en tornar-hi;
  una colla que espera la teva resposta es continua respectant.
- **Els botons de resposta ràpida es reparen sols.** En proves repetides, una
  resposta de cada deu escrivia el bloc malament (la primera opció a la línia
  de «```choices», o totes en una línia) i els botons es perdien. El servidor
  ara el refà quan és segur fer-ho.
- **Un membre de la colla que no crea (o esborra a la seva còpia) un fitxer
  assignat ja no tomba la volta.** El fitxer simplement no s'integra i el
  projecte queda com estava; la colla no esborra mai res del projecte.
- **Dos vents nomenats: com a molt un enllaç cadascun**, com a la resta del grup.
- **Proves d'estil repetides.** `scripts/style-eval.cjs --repeat N` passa cada
  escenari N vegades amb vents nous i en treu un resum per escenari i per tipus
  d'error: el que falla sovint i el que és soroll.

## v1.54.1 - 2026-11-05 - Les colles executen ordres a Windows i macOS

- **Les colles poden executar ordres a Windows i macOS.** El shell aïllat de les
  colles necessita bubblewrap, que només hi ha a Linux: sense, els membres no
  podien ni passar un test. Ara, on no hi ha bubblewrap, el shell corre a la
  còpia privada del projecte de cada membre, sense aïllament del sistema, amb
  aquests límits: les mateixes ordres prohibides que l'agent, res d'instal·lar,
  baixar, esborrar fora ni tocar el sistema (a una colla ningú pot dir
  «Permet»), cap clau ni token a l'entorn, i 2 minuts per ordre. El que s'hi
  escrigui fora dels fitxers assignats no passa al projecte. A Linux amb
  bubblewrap tot continua com abans.

## v1.54.0 - 2026-11-05 - Colles a Windows, estil de les respostes i fotos HEIC

- **Les colles tornen a funcionar a Windows.** Desar l'estat de la colla feia
  un fsync del directori, que Windows no permet («Access is denied»): cap colla
  podia arrencar i el fil quedava bloquejat. També s'ha recuperat l'historial
  sencer del CHANGELOG, que un canvi recent havia deixat en 54 línies.
- **Grups i vents que parlen l'idioma del teu missatge.** Un missatge en anglès
  o castellà dins d'una conversa en català rebia resposta en català (també els
  botons de resposta ràpida). Ara l'últim missatge mana, i la colla fa l'informe
  en l'idioma de l'encàrrec, no en el de la configuració.
- **Dos vents nomenats, una resposta cadascun.** «@Llevant i @Mestral, …» feia
  que cada vent escrivís les dues veus i el torn sortia duplicat (A, B, A, B).
  Ara cadascú respon només per ell, en l'ordre en què els has nomenat.
- **Veus de grup netes.** L'etiqueta «Nom:» (també amb negreta) s'arrenca sense
  tocar la negreta del text, i «Anna: Bob, …» és l'Anna parlant al Bob, no el Bob.
- **Un vent nou no hereta la memòria d'un d'arxivat amb el mateix nom.** Abans
  recordava converses que no havia tingut mai.
- **Botons de resposta ràpida que surten de debò.** El model a vegades escrivia
  totes les opcions en una sola línia i es perdien; la consigna ara en mostra el
  format exacte.
- **Fotos HEIC (iPhone i molts Android).** Es poden adjuntar a la web, a
  l'escriptori i al mòbil: el servidor les passa a JPEG (com a molt 2560 px),
  que és el que entenen els models i els navegadors.
- **Proves d'estil de les respostes.** `scripts/style-eval.cjs` parla amb un
  servidor real (vent sol, grup, mencions, idiomes i colla) i passa cada
  resposta per regles comprovables (`scripts/style-rules.cjs`): sense etiquetes
  pròpies ni veus d'altres, curt i sense llistes en una xerrada, l'idioma de
  l'usuari, cada veu un sol cop, sense marcadors interns. Vegeu evals/README.md.
- **El xat de grup ja no duplica el nom de qui parla.** La resposta de cada vent
  es desa sense el prefix «Nom: » (la identitat viatja per dins del missatge i
  la interfície ja mostra qui parla): s'acaben els «Fredolic: Fredolic: …».
  Les converses antigues es segueixen veient netes.
- **Les veus d'un grup es responen entre elles.** La consigna del grup demana
  una conversa real — una veu pot estar d'acord amb una altra, corregir-la o
  afegir-hi alguna cosa nova — en lloc de monòlegs paral·lels que repeteixen
  el mateix consell. I res de llistes d'enllaços: curt i pla, com als xats
  individuals.

## v1.53.5 - 2026-11-04 - Nom del model i nivell de raonament

- **Nom llegible del model i nivell de raonament, com a OpenCode.** El model surt
  com «DeepSeek V4.1 Flash» (nom del catàleg models.dev, amb un derivat de l'id si
  no hi és) a la web i a Android; l'id complet queda al tooltip. Nou selector de
  raonament (thinking): una píndola al costat del model a la web i una secció al
  menú del model d'Android, amb Per defecte, Auto, Sense i els nivells que el
  model declara al catàleg (p. ex. Baix, Alt, Màxim); si el model no raona,
  s'amaga. Es desa per usuari (`POST /api/think`) i no afecta el revisor ni els
  vents.
## v1.53.4 - 2026-11-04 - Cua de missatges a Android

- **Android: cua de missatges amb l'agent treballant.** Escriure mentre l'agent
  treballa posa el missatge a la cua (visible sobre el compositor, amb «Ara» i ×);
  tocar-lo o «Ara» el hi diu ja (steer), mantenir premut el botó d'enviar
  interromp, i en acabar el torn el següent de la cua s'envia sol. «Stop» buida la
  cua. També es corregeix que el botó d'enviar quedava desactivat durant un torn.
- **Els dumps de peticions fallides ja no embruten el projecte.** Anaven a un camí
  relatiu quan HOME és buit (Windows); ara a `GREGAL_DATA_DIR` o al perfil.
## v1.53.3 - 2026-11-04 - El mesurador de context, de debò

- **El mesurador de context deixa de quedar-se curt.** Només comptava els
  missatges guardats de la conversa i no el que l'agent llegeix amb les eines ni
  les instruccions del sistema: «explora tot el codi» marcava 2.366 tokens quan la
  crida en duia desenes de milers. Ara segueix els tokens de l'última crida real
  al model, també en viu durant el torn.
## v1.53.2 - 2026-11-04 - Respostes de l'agent més netes

- **Respostes de l'agent més netes.** El codi en línia deixa de dur vora i caixeta
  (ara és un ressalt suau), el text és una mica més gran i respira més, i la
  capçalera dels blocs de codi és més lleugera.
## v1.53.1 - 2026-11-04 - Recordatoris amb feina, més polits al mòbil

- **Recordatoris amb feina, més polits al mòbil.** El missatge d'un recordatori
  apareix al xat obert sense haver de sortir-ne; en segon pla l'app fa una segona
  passada dos minuts després de l'hora, així la notificació d'una feina amb cerca
  web no espera 15 minuts. El resultat arriba en l'idioma en què has demanat la
  feina. Si rebutges una aprovació, el vent ho sap i ho diu clar. Sense servidor
  configurat l'app ja no consulta les aprovacions.
## v1.53.0 - 2026-11-04 - Preguntes, aprovacions i recordatoris que fan feina

- **Els recordatoris poden fer feina, no només avisar.** «Quan acabi el partit
  avisa'm del resultat» abans només desava un text fix i a l'hora el vent el
  repetia, sense cercar res. Ara l'eina `remind` accepta una `task`: a l'hora
  el vent fa un torn complet (cerca web, eines), diu el resultat al xat i et
  notifica. Si encara no es pot saber (el partit no ha acabat) respon
  `NOT_YET` i ho torna a provar cada `retry_minutes` (fins a 8 cops); l'última
  passada sempre contesta. «Programats» mostra la feina pendent.
- **Els vents pregunten de debò, i les aprovacions bloquegen.** Abans un vent no
  tenia cap lloc on esperar una resposta: una acció que demanava permís es
  bloquejava en silenci («falta permís») i les seves preguntes no arribaven a
  ningú. Ara el torn s'atura i et surt una targeta amb botons, al mòbil i a la web:
  - **Aprovacions (bloqueig dur):** instal·lar programari (SDK, JDK, paquets
    globals, `sdkmanager`, `apt`…), baixar paquets o binaris, esborrar fora del
    projecte i tocar serveis del sistema no s'executen fins que toques «Permet».
    La targeta diu què vol fer i l'ordre exacta. Si rebutges (o no contestes), el
    vent ho sap i no ho torna a provar. Netejar el seu propi build, instal·lar
    dependències del projecte o compilar no pregunta mai.
  - **Preguntes amb opcions:** el vent pot fer servir l'eina `question` (1-4
    opcions més text lliure) i el torn espera la teva tria.
  - **Respostes ràpides:** un missatge del vent pot acabar amb botons («Publica-la»,
    «Canvia el títol»…) que s'envien com a resposta.
  - Si tanques l'app mentre espera, la petició et troba en tornar (`/api/winds/pending`).
  - **Límit:** les tasques i colles en segon pla (mode autònom, que per decisió teva
    no pregunta) continuen fora d'aquesta porta.

## v1.52.0 - 2026-11-04 - Webs i apps al mòbil, i APKs

- **Els vents pregunten abans d'instal·lar.** Els vents no tenen cap finestra d'aprovació,
  i amb els poders de servidor ordres com baixar l'SDK, descomprimir-lo o acceptar
  llicències s'executaven sense preguntar. Ara la consigna els obliga a aturar-se i a
  esperar el teu «sí» al xat abans de qualsevol cosa gran o difícil de desfer que
  ningú no hagi demanat: instal·lar programari (SDK, JDK, paquets del sistema o
  globals), baixar fitxers grans, esborrar carpetes o tocar res fora del projecte, o
  canviar la configuració d'una web en marxa. Dir què, de quina mida i on.
- **Webs i apps al mòbil.** Una pantalla nova («Programar → Webs i apps», o a Eines)
  amb tot el que els vents han construït i serveixen: les pàgines publicades, les
  apps que corren al servidor (amb el seu estat) i els túnels de Cloudflare. Cada
  una té l'enllaç per obrir-lo o copiar-lo, i es poden despublicar, reiniciar,
  aturar o treure. Es refresca sola cada 10 segons.
- **Els vents construeixen APK i te'ls passen.** El vent de l'administrador ja sap
  si el servidor té l'SDK d'Android i el JDK, i com construir (./gradlew), millorar
  una app que ja tens (mateix applicationId i clau, versionCode més alt) i lliurar
  l'APK: la publicació ara admet fitxers `.apk` (fins a 150 MB, màxim 3 per web,
  sense comptar al límit de 20 MB de la resta) i els serveix com a descàrrega, de
  manera que l'enllaç s'obre al mòbil i Android ofereix instal·lar-lo.
- **L'inici dels Vents, pensat per construir.** El «+» del camp d'escriptura
  adjunta una foto o un document (PDF, Word, Excel…) perquè el vent el llegeixi com
  a context, i les suggestions són les feines de debò: fer i publicar una web,
  cercar i resumir, llegir un PDF, fer una app Android i enviar-ne l'APK.

- **El navegador de l'agent, de debò.** El panell té barra d'adreces (que també
  cerca), enrere/endavant, recarregar o aturar, barra de càrrega, candau HTTPS i
  obrir al navegador del sistema; es minimitza a una píndola mentre l'agent
  treballa o s'amplia a tota la finestra. Els enllaços que obren pestanya nova
  ja no «fan res»: carreguen al mateix panell, i els inicis de sessió amb finestra
  emergent (OAuth) funcionen. La pàgina Navegador hi guanya el mateix.
- **«Et toca a tu».** Nova acció `handoff` de l'eina `browser`: quan cal una
  contrasenya, un codi, un CAPTCHA o triar compte, l'agent t'ho demana en una
  franja al panell (o a dalt de la pàgina en els modes `window` i `chrome`) i
  espera que premis «Fet, continua». El Gregal continua sense escriure mai
  credencials.

## v1.51.0 - 2026-11-04 - Programar des del mòbil

- **Gregal Vents 1.60.0 (Android): programar des del mòbil, a mà.** El menú dels
  Vents té ara una secció «Programar» amb el xat de programació, les converses, el
  projecte (amb la branca) i les feines, sense haver d'activar res a Preferències.
  Els objectius, els gràfics, Office i Retro continuen a Preferències → «Eines de
  programació».

## v1.50.0 - 2026-11-04 - El perfil viatja amb el teu compte

- **El teu perfil viatja amb el teu compte.** Les preferències (tema, idioma,
  densitat, mida de la lletra, vista, mascota…) es desen al compte del servidor
  i, entrant des d'un altre dispositiu amb el mateix usuari, es recuperen soles.
  És per persona: cada compte té el seu perfil, tants com calgui, i ningú —ni un
  administrador— pot llegir o canviar el d'un altre. Cada canvi porta la seva
  hora, així dos dispositius que toquen coses diferents no es trepitgen i en una
  mateixa preferència guanya l'últim canvi. Mai hi viatgen el token, les sessions
  obertes ni res propi del dispositiu (amplades de finestra, esborranys). Es pot
  apagar a cada dispositiu a Preferències → General → «Sincronitza les meves
  preferències».

## v1.49.0 - 2026-11-03 - Colles al xat de grup: construeixen i revisen de veritat

- **El xat d'un grup existent fa feina de colla de veritat.** Quan en un grup
  demanes programar o construir alguna cosa, la colla s'engega sola: discuteixen
  el disseny, un construeix (escriu fitxers reals) i un altre revisa amb eines
  pròpies; els missatges de cada vent arriben al fil mentre treballen, amb el
  mòbil seguint el progrés en viu i botó d'aturar. Una pregunta o una negació
  («no creeu res») no engegen res: van al xat de sempre.
- **La revisora ja no publica el text del constructor.** El veredicte de la
  revisió viatja separat del lliurament: al fil només hi surt el que la revisora
  ha dit i comprovat de debò. Si el model de revisió no sap donar un veredicte
  utilitzable, la feina es conserva però es diu clar que no està revisada —
  mai no es presenta com a èxit.
- **Progrés de fitxers de tota mena.** El seguiment de fitxers de la colla ja no
  compta només HTML: qualsevol escriptura reeixida dins el projecte (Python,
  Go, Kotlin…) s'hi registra.
- **Cancel·lació i concurrents.** Aturar la feina des del mòbil cancel·la la
  colla (canvis ja fets es conserven); dos missatges simultanis no engegen
  dues colles ni perden l'historial; obrir el grup reprèn el seguiment de la
  feina en marxa.

## v1.48.0 - 2026-11-03 - Veu als Vents, navegador de prompts i icona nova

- **Gregal Vents 1.58.0 (Android): veu i xats nous.** Tots els xats tenen el camp
  nou, una sola pastilla com l'inici amb «+», el text i un botó rodó que és el
  micròfon (per dictar), enviar o aturar. Cada resposta té un altaveu per
  escoltar-la. A dalt d'«Avui» surt el resum del matí que t'ha escrit el vent (si
  ja ha sortit), i des de l'inici pots afegir una foto. Amb l'app oberta, els
  missatges nous dels vents arriben en 20 s (abans, en un minut).
- **Navegador de prompts.** Al xat del Codi i dels Vents, una línia curta per cada
  missatge teu al costat de la conversa: passant-hi el ratolí es veu què havies
  preguntat, un clic hi porta, i es marquen els respostos, el que està en marxa i
  els que han fallat.
- **Icona nova, més gruixuda.** El Ventet sobre una rajola fosca arrodonida, més
  llegible a la barra de tasques de Windows i a totes les mides (escriptori, web,
  extensió de Chrome i complement d'Office).
- **Corregit: la finestra de l'escriptori sortia descentrada,** amb un tros fora de
  la pantalla o sota la barra de tasques. Ara sempre s'obre sencera dins la pantalla
  on era (i centrada la primera vegada).

## v1.47.1 - 2026-11-03 - El resum de la setmana, en una línia

- **El resum de la setmana, en una línia.** A l'inici del Codi, «La teva setmana
  amb Gregal» ja no és una targeta gran: és una sola línia discreta sota el camp
  («Aquesta setmana · 5 torns · 8 eines · Mira-ho tot ✕»). ✕ l'amaga fins a la
  setmana que ve.

## v1.47.0 - 2026-11-03 - Lantern Legends i Gregal Jocs a part

- **Dos instal·ladors: Gregal i Gregal Jocs.** L'instal·lador de Gregal porta el
  Codi i els Vents i ja no hi ha res dels jocs: ni drecera, ni menú, ni botó per
  anar-hi (en actualitzar, es treu la drecera «Gregal Jocs» d'abans). Gregal Jocs
  és una app a part, amb el seu instal·lador (`Gregal-Jocs-Setup`), la seva
  finestra i les seves actualitzacions, i només obre la web de la competició.
  Totes dues fan servir el mateix servidor.

- **El League of Legends de l'Arena ara és Lantern Legends**, un joc fantàstic i
  amable inspirat en League of Legends: dos equips de guardians il·luminen la vall
  de Glowvale al capvespre. Ningú no surt ferit (els campions es toquen amb
  encanteris de llum i tornen a la base a reencendre's), les torres són fanals
  que s'apaguen, els minions són espurnes i els objectius són dracs del cel, el
  Baró de la lluna i l'Herald de pedra. Canvia a les regles, la plantilla, les
  vistes 2D i 3D, la web de Jocs, la retransmissió, la demo i els manuals; les
  estratègies, els partits i el rànquing es conserven.

## v1.46.0 - 2026-11-03 - Splash Strike i esports sense confusions

- **El Counter-Strike de l'Arena ara és Splash Strike**, una batalla d'aigua
  inspirada en Counter-Strike 2: pistoles i rifles d'aigua, rajos blaus i bassals,
  la Mega Balloon en lloc de la bomba i la taca de sabó en lloc del molotov; qui
  cau queda xopat. Canvia a tot arreu (regles, plantilla, comentaris, 2D, primera
  persona, 3D, mode en directe, web de Jocs, manuals i el partit de demostració).
  Per dins és el mateix joc: les estratègies, els partits i el rànquing es
  conserven.

- **Corregit: el vent d'esports buscava e-sports.** En català l'ofici del Garbí és
  «Esports», però els prompts dels vents són en anglès, on «esports» vol dir
  videojocs competitius. Ara l'ofici s'aclareix a tots els prompts (xat, grups,
  colles, Ventet i Racó) i els vents saben que en català «esports» és esport en
  general: a les cerques posen l'esport, l'equip o la competició, mai la paraula
  sola. Val també per als vents que ja tenies.

## v1.45.1 - 2026-11-03 - Gregal Vents: primer es pregunta

- **Gregal Vents 1.57.0 (Android): primer es pregunta.** L'inici és com el dels grans
  assistents: una salutació, la colla a un toc, suggeriments, «Avui» (missatges
  nous, feina en marxa, converses per reprendre, els propers recordatoris i el
  resum del matí) i un camp gran a baix. El que hi escrius va al Ventet, que
  respon o ho passa a qui toca. Les converses són a la pestanya «Xats», amb files
  més compactes.
- **Gregal Vents ja no porta res de l'Arena:** l'Arena és només a Gregal Jocs.

## v1.45.0 - 2026-11-03 - Gregal Jocs, la web de la competició

- **Gregal Jocs és ara la web de la competició.** `/jocs/` és una web sencera, fosca
  i a pantalla completa: portada amb el nom de la competició, compte enrere o qui
  juga ara en directe (o els campions), xifres, els tres jocs amb el teu rànquing,
  el podi de cada joc i els últims partits. Té pàgines de Juga (l'editor i els
  partits de sempre), Classificació, Torneig (grups i quadre, amb les estratègies
  revelades), Partits i Com funciona. L'organitzador hi posa el nom, el lema, la
  data i el lloc de la competició (es desa al servidor, no al codi) i hi té les
  eines per crear-la, començar-la i retransmetre-la.
- **Gregal Vents, més net.** L'inici és com el de Grok o dots: una salutació, els
  equips en pastilles, un compositor gran i rodó, la colla a un toc i «Avui»
  amb el que hi ha en marxa (converses per reprendre, feines, els propers
  recordatoris i el resum del matí). A la barra lateral queden Inici, Feines i La
  colla; el Pati, la Biblioteca i la Wiki són a «Més».
- **Corregit:** en obrir Gregal Vents, la primera vista es carregava abans que el
  mòdul dels vents i sortia un error a la consola.

## v1.44.0 - 2026-11-03 - Gregal Jocs i Automatitzacions

- **Gregal Jocs, a part.** L'Arena (NFL, CS2, LoL) i la lliga de jocs ja no són dins
  dels vents: són a `/jocs/`, amb el seu rail i el seu botó al peu de cada producte. A
  l'escriptori hi ha la drecera «Gregal Jocs» i el menú Gregal porta a qualsevol
  dels tres. Fora del Codi ja no surten la sessió nova, els projectes ni la carpeta.
- **Automatitzacions a Gregal Vents (web).** Una vista amb tot el que els vents fan
  sols: el resum del matí (amb «Envia-me'l ara»), els recordatoris pendents, les
  rutines (executa ara, pausa i reprèn, historial amb el que van dir, esborra), què
  vigila cada vent (quants cops ha mirat, parlat i callat) i un formulari per crear
  rutines noves. Tot per compte: ningú no veu ni executa les rutines d'un altre.

## v1.43.0 - 2026-11-03 - Gregal Codi i Gregal Vents

- **Gregal Codi i Gregal Vents, separats.** El mateix servidor serveix dues
  interfícies: el Codi a `/` (xat de l'agent, projectes, fitxers, canvis, terminal,
  objectius, MCP, GitHub, Office…) i Gregal Vents a `/vents/` (els vents, el Racó, els
  jocs i l'Arena). Cadascuna només ensenya el que és seu i un botó al peu porta a
  l'altra. Les converses dels vents ja no surten a la llista del Codi. A
  l'escriptori hi ha la drecera «Gregal Vents» (`--vents`), una sola instància (obrir
  la segona drecera porta la finestra oberta a Vents) i «Canvia entre Gregal Codi i
  Gregal Vents» al menú.
- **Els torns de l'agent ja no surten duplicats amb «sessió invàlida» als comptes.**
  Amb comptes, la clau interna de la sessió fa 72 caràcters i els events sense
  `?session=` la rebutjaven: la feina sortia dos cops, una marcada com a aturada, i
  acabava amb «Agent · error: sessió invàlida». Ara es fa servir l'id curt.

- **L'Arena, més fàcil de començar i d'entendre.** Assistent **✨ Build my
  strategy**: tres preguntes amb targetes per joc i un `.md` complet a punt per
  jugar, amb les taules de contrajoc tretes del motor (l'estil només desempata
  entre respostes igual de bones). Guia **What beats what** al costat de
  l'editor, generada de les taules de cada motor: tria què fa el rival, mira les
  respostes amb el perquè, afegeix la regla amb un clic o obre la taula sencera.
  A la tele, «How it is played» ensenya els duels clau (NFL, CS2) i el cicle de
  postures del LoL animats. Arreglat: la prèvia i l'anàlisi ja no es tallen a
  mitja frase, la targeta del moment del prompt no tapa el marcador del visor,
  la barra del reproductor no tapa el marcador de baix, i a la càmera de
  jugador de l'NFL qui passa davant de l'objectiu es fa transparent.

## v1.42.0 - 2026-11-03 - Calendari, correu i resum del matí

- **Google Calendar, Gmail i el resum del matí.** Cada compte connecta el seu
  calendari (l'«adreça secreta en format iCal» de Google Calendar, o qualsevol
  calendari iCal) i el seu Gmail (IMAP amb contrasenya d'aplicació) a Preferències
  → Calendari i correu, a la web, l'escriptori i el mòbil. Els vents tenen les eines
  `calendar` (avui, demà, setmana, interval; repeticions, excepcions, cancel·lats i
  solapaments) i `mail` (sense llegir, recents, cerca amb la sintaxi de Gmail i
  llegir), sempre de només lectura: la bústia s'obre amb EXAMINE i res no es marca
  com a llegit, i enviar, respondre o acceptar ho fa la persona. El contingut dels
  correus va marcat com a no fiable. L'hora és la del calendari de la persona encara
  que el servidor vagi en UTC. El **resum del matí** és una rutina diària: el vent que
  triïs et diu a l'hora que vulguis què tens, quins correus demanen atenció i què
  hi ha pendent, en un missatge curt amb la seva veu (notificació al mòbil). En
  activar-lo no s'envia de seguida: el primer arriba a la propera hora triada.
  Versió 1.56.0-vents (170).

- Les colles ja no generen automàticament rondes addicionals de debat en cada resposta: es reserven per quan es demana discutir. A la discussió inicial cada vent parla per si mateix, sense atribuir-se les respostes dels altres. Si es repeteix una revisió idèntica sense escriptures, el treball s'atura com a incomplet; una revisió fallida no es marca com a èxit.
- El format de codi amb accents greus es conserva als missatges. En enviar un missatge, els xats segueixen el final, també amb missatges llargs i teclat obert; si la persona puja a llegir, no se la força avall.


- **El xat no fa salts mentre arriba la resposta.** El text del darrer missatge
  creix a cada token i els elements de sobre (barra de treball, narracions)
  canvien d'alçada: la llista mantenia el desplaçament i el que estaves llegint
  anava amunt i avall. Ara, mentre s'escriu, el final queda fixat a baix sense
  animació (abans cada missatge nou engegava una animació que xocava amb la
  següent). Versió 1.55.1-vents (168).

- **Els vents poden fer el commit.** Un commit local dins del seu projecte ja no
  queda «pendent d'aprovació»: el xat del vent no té cap finestra on confirmar-lo
  i la feina s'acabava dient «feta» sense commit, amb una nota d'aprovació que
  semblava una errada. Els PRs i els pushos al remot continuen sent del xat
  principal. I la resposta s'escriu curta i plana: què s'ha fet, on és i què
  queda, sense taules de SHA ni comptes de línies si no els demanes.

- **Els vents et poden enviar fitxers pel xat.** Eina nova `send_file`: donat un
  fitxer del disc, el publica amb un enllaç propi (`/f/<clau>/<nom>`, clau
  aleatòria de 24 caràcters, sense sessió) i el model enganxa l'enllaç a la
  resposta. El mòbil el baixa amb el nom i el tipus correctes (prova: l'APK de
  35.412.620 B baixat amb el mateix SHA-256). Límit de 250 MB.

- **La colla respon sencera quan preguntes a tots.** A la consigna del torn en
  grup s'hi diu qui hi ha de respondre: si la persona parla a la colla (sense
  nomenar ningú), responen tots els membres que tinguin alguna cosa a dir, un
  bloc curt per cap amb el seu nom al davant; si en nomena un, només contesta
  aquell. Abans només hi responia un (el que havia parlat menys) i la resta
  callava. Mateix torn i mateixa crida al model, no tres.

## v1.41.0 - 2026-11-02 - Vents vius

- **Els vents tornen a moure's a Android.** Des del 31 d'octubre el «Moviment
  expressiu» venia apagat per defecte i les cares quedaven quietes del tot (cap
  píxel no canviava): sense respirar, parpellejar, parlar, reaccionar en tocar-les
  ni seguir la inclinació del mòbil. Ara ve activat (l'opció «Elimina les
  animacions» del sistema el continua aturant) i el repòs és més viu però calmat:
  respiració que es veu, una mica de flotació i una mirada a cada costat de tant
  en tant. Parlant, pensant, treballant o enllestint mantenen els seus gestos.
  Versió 1.55.0-vents (167).

- **El que el vent ja ha escrit no s'esborra.** Quan el model narrava alguna
  cosa i tot seguit cridava una eina, el text desapareixia de la conversa: el
  client llençava els tokens («tokens were speculative») i el servidor només
  desava la resposta final. Ara la fita tanca el text com a missatge (xat d'un
  vent i rotllana, també a «Continua») i el servidor el desa com a missatge
  propi, així que en recarregar el fil hi segueix sent. Versió 1.54.0-vents (166).

- **L'APK porta el nom de l'app i la versió.** Gradle deixa de banda els
  «app-<abi>-debug.apk» i escriu `Gregal-Vents-<versió>[-<abi>].apk` (o
  `Gregal-Android-...` per a l'app d'escriptori), així que al mòbil i a les
  descàrregues se sap de seguida quina app és i quina versió. El guió de
  publicació calcula el mateix nom en lloc de fer servir noms fixos.
  Versió 1.53.1-vents (165).

- **Pots canviar com es diuen els {vents}.** A Preferències hi ha «Com els vols
  dir»: un camp per al singular i un per al plural. Buit vol dir «Vent» i
  «Vents» (o «Wind»/«Winds» en anglès). Els textos porten {Vent}/{Vents} (o
  {vent}/{vents}) i el mot triat s'hi posa amb la majúscula o la minúscula que
  demana la frase; el canvi es veu a l'instant a tota l'app.
- **Secció Automatitzacions.** Un sol lloc amb tot el que es fa sol:
  recordatoris, tasques programades, plans dels {vents} i fluxos, cadascun amb
  el seu estat i quan toca. És al calaix, tant al normal com al simple. Els
  treballs manuals no hi surten: si els has de prémer tu, no són automatismes.
  Versió 1.53.0-vents (164).

- **Fora la targeta de «ja en sap» del perfil.** Entre el nom del vent i les
  pestanyes hi havia una targeta amb dos resums (personalitat i memòria) que
  repetia el que ja surt a les pestanyes i es menjava 140 dp d'espai. Ara el
  perfil comença amb la cara, el nom i l'ofici, i tot seguit les pestanyes.
  Versió 1.52.4-vents (163).

- **El perfil del vent es pot llegir sencer.** La cara, el nom i la targeta de
  «ja en sap» s'emportaven mitja pantalla i es quedaven fixes: el contingut de la
  pestanya era una columna `fillMaxSize()` dins d'una altra columna, tan alta com
  la pantalla, i tot el que queia per sota del marc visible no es podia fer
  lliscar. Ara és una sola llista: el capçal llisca quan hi passes el dit i les
  pestanyes (Caràcter, Memòria, Pla, Fitxes) queden enganxades a dalt, amb tota
  l'alçada per a la informació. El botó de xat tampoc no queda mig tapat per la
  barra de gestos. Versió 1.52.3-vents (162).


- **El teclat ja no tapa l'últim missatge.** Els índexs de la llista no són els
  dels missatges (a dalt hi ha sempre l'element de l'esquelet o del xat buit, i a
  baix de vegades el «hi pensa»), així que `scrollToItem(msgs.lastIndex)` es
  quedava un element curt i, en obrir-se el teclat, el darrer missatge quedava
  amagat. Ara el xat dels vents i el de la colla baixen al darrer element de
  debò (`atLatest`/`scrollToLatest`/`followLatest`) quan el viewport s'encongeix.
- **Fotos al xat dels vents.** El menú «+» del compositor té «Adjunta una foto»:
  es puja pel camí dels documents (una imatge no s'obria com un document, així
  que `/api/office/upload` ara accepta PNG/JPEG/WebP/GIF validant els bytes) i al
  camp hi queda la imatge, que es veu a la teva bombolla, seguida de la ruta per
  al vent. La bombolla pròpia ara també passa pel renderitzador ric.
  Versió 1.52.1-vents (160).


- **Els túnels amb nom apunten el DNS al túnel correcte.** `cloudflared tunnel
  route dns <nom> <amfitrió>` d'aquesta versió crea el CNAME cap a un altre túnel
  (el primer de la llista) i l'amfitrió dona 404 tot i tenir el connector viu:
  provat amb un túnel `vents` nou, la ruta va anar a parar a `main`. Gregal ara
  resol el nom a l'identificador (`cloudflared tunnel list --output json`) abans
  de demanar la ruta i l'escriu també a la configuració del connector, amb dos
  tests nous (`TestCloudflaredRouteResolElNomAlIdentificador`).

## v1.40.1 - 2026-11-02 - Dos administradors

- **Dos administradors.** Un compte gestionat es pot fer administrador (Preferències →
  Comptes del servidor → «Fes-lo administrador», o `gregalctl account-admin NOM on`):
  té el mateix que l'administrador del config, també els poders de servidor,
  publicar i túnels. Val a l'instant, també a la sessió que ja tenia oberta, i
  es desa per als reinicis.

## v1.40.0 - 2026-11-02 - Poders de servidor

- **Poders de servidor: els vents fan de sysadmin.** L'administrador els
  activa a Preferències (o `gregalctl powers on`) i els seus vents treballen al
  servidor com un agent amb terminal.
  - Shell sense la llista de perilloses: internet, `ssh`, paquets i
    desplegaments.
  - Editar webs que ja serveix la màquina, i servir-les amb `app`/`publish`
    des de fora de la carpeta del compte.
  - Llegir i mantenir unes notes del servidor (quines webs hi ha, on viuen,
    com es despleguen).
  - Continuen prohibits `sudo`, tocar el Gregal, `rm -rf /`, baixar i
    executar, i els camins crítics. Mai per als altres comptes.
- **Eina `tunnel` (Cloudflare).** Posa a internet un port, una app o el mateix
  Gregal: un enllaç ràpid `trycloudflare.com` sense compte, o el teu domini amb
  un túnel amb nom. Gregal hi afegeix la ruta DNS i l'entrada, i el supervisa
  (torna si cau o es reinicia el servidor). Comandes noves a `gregalctl`:
  `cloudflared-install`, `tunnel-login`, `tunnel-create`, i `site-allow` per
  deixar escriure el servei en una web de fora de `/var/lib/gregal`.

## v1.39.1 - 2026-11-02 - Vents net

- **Gregal Vents net.** A l'app de Vents, el menú només té els vents, el
  Ventet, les preferències i el compte; l'agent de codi, els objectius, els
  gràfics, Office i Retro tornen amb **Preferències → Eines de programació**.
  El xat ja no ensenya el xip de la carpeta del projecte, les preferències
  amaguen la carpeta, els permisos, el revisor i la verificació mentre les
  eines estan apagades, i la vista prèvia de les converses mostra les taules
  com a text pla (abans «| Botiga | Què |»).
- **Només l'administrador canvia els proveïdors i les claus.** Amb comptes,
  qualsevol usuari podia afegir o treure proveïdors i canviar la clau del
  model de tot el servidor (`POST /api/providers`). Ara és 403 per als altres;
  la lectura continua oberta per triar model, i l'app amaga «Canvia el
  proveïdor» a qui no administra.

## v1.39.0 - 2026-11-02 - Vents per a dos

- **Gregal Vents, a punt per a dues persones al mateix servidor.**
  - *Entrar*: tres pestanyes clares (Entra / Tinc invitació / Clau), mínim de
    contrasenya 8 com el servidor (l'app en demanava 12 i el botó quedava
    gris sense dir per què), ull per veure la contrasenya i «Torna-ho a
    provar» que repeteix el que havies fet (abans sempre provava la clau).
  - *Sortir de debò*: «Surt del compte» tanca la sessió al servidor. Si la
    sessió deixa de valer (contrasenya canviada, compte esborrat), l'app torna
    a entrar i ho explica, en lloc de fallar a cada pantalla.
  - *Convida algú des del mòbil* (admin): genera el codi i el comparteix amb
    l'adreça del servidor.
  - *Primer cop*: un compte nou veu la benvinguda amb la colla del dia a dia
    d'un toc, i cada xat buit proposa tres primeres preguntes segons l'ofici
    del vent.
  - *Recordatoris a l'hora*: connectat a un servidor, un «d'aquí a 2 minuts»
    arribava fins a 15 minuts tard; ara el mòbil es desperta just després.
    Tampoc no surt una ràfega de notificacions velles el primer cop.
  - *Comptes que no són admin*: l'app ja no demana els jobs ni GitHub (sortia
    «només per a l'administrador» després de cada missatge) i amaga aquestes
    entrades del menú.
  - *Aturar un vent* ja no es presenta com un error amb notificació de «ha
    fallat», i les feines que no es poden llegir ho diuen en lloc de «no hi ha
    feines».
- **Servidor.** Els avisos d'un torn ja no es poden barrejar entre dos comptes
  amb un vent del mateix nom, i porten l'hora exacta (`at_iso`). La carpeta
  d'un compte es mostra amb el nom del compte, no amb el hash de 64 xifres
  (també al context que llegeix el model).

- **Registre de temps dels torns.** Cada torn de l'agent, de xat amb un vent,
  d'encàrrec a un vent i de cada veu d'una rotllana afegeix una línia a
  `turns.jsonl` (carpeta de dades, privat). Hi consta el temps fins a la primera
  paraula, el temps total, els passos, el temps de model i d'eines, el model i
  com ha acabat. Mai no hi va el text de la conversa. Serveix per comparar dies
  amb números; vegeu `docs/performance.md`.
- **Es poden esborrar comptes del servidor.** Al panell («Esborra el compte»),
  amb `gregalctl account-delete NOM` o amb `{action:"delete"}` a
  `/api/server/accounts`. Se'n tanquen les sessions i les dades s'aparten
  (`.deleted-<data>`) en lloc d'esborrar-se, perquè un compte nou amb el mateix
  nom no hereti els fitxers ni la memòria de l'anterior.
- **Noms de compte sense duplicats per majúscules.** `Anna` i `anna` ja no poden
  ser dos comptes diferents, ni des del panell ni amb una invitació.
- **Canviar una contrasenya ja no fa créixer el fitxer de comptes.** Les sessions
  tancades s'esborren del fitxer de tokens, i les empremtes que les bloquejaven
  només hi queden fins aleshores. Les escriptures del fitxer de tokens ara van
  en fila, perquè un login simultani no hi pugui tornar a escriure una sessió
  tancada.
- **`gregalctl` accepta contrasenyes de 8 caràcters**, com la web i l'app (en
  demanava 12). La llista de comptes surt ordenada per nom.

- **El títol de la capçalera ja no queda tallat.** Amb el commutador de lloc, la
  cerca i quatre botons més, a «Vents» li quedaven deu punts d'amplada i es
  partia en dues lletres soltes («e» sobre «nt»). Les dues accions secundàries
  (Explora i el directori) baixen a la fila dels filtres, a la dreta, i el títol
  passa a una sola línia amb punts suspensius si mai no hi cap.
  Versió 1.49.4-vents (156).
- **L'APK tornava a arrencar el backend.** La 1.49.2 portava `libgregal.so`
  compilat com a biblioteca compartida (`-buildmode=c-shared`) en lloc del
  programa que l'app executa: el procés fill moria amb senyal 11 (`backend exited
  (code 139)`) i el mòbil es quedava sense Gregal local. Ara l'APK surt de la
  tasca `buildGregalBackend` del Gradle, que compila un executable PIE per a cada
  ABI, i el binari de dins de l'APK torna a ser un `ELF pie executable` com el de
  la release. Versió 1.49.3-vents (155).
- **Contrasenyes de 8 caràcters, com abans.** El mínim per crear un compte o
  registrar-se amb invitació torna a ser 8 (era 12). El número surt d'una sola
  constant (`minPasswordLen` a `internal/web/server_accounts.go`), de manera que
  el text de la web, la validació del servidor i la documentació no es poden
  separar mai més; hi ha un test que comprova que 7 es rebutja i que 8 crea el
  compte i deixa entrar.

## v1.38.1 - 2026-11-02 - Conversa dels vents

- **Winds conversation polish.** The model selector is easier to recognize and displays a more readable model name, while retaining the full identifier for accessibility. Conversation avatars and composer controls are a little larger.

## v1.38.0 - 2026-11-02 - Avatars dels vents

- **Vents 1.49.0 — more expressive winds.** Winds get cheeks, feet and a fringe on the ball shape, so they read as characters at a glance. The wind creator suggests ideas and shows a live preview. The context gauge has a tooltip and the speed readout is clearer.

## v1.37.1 - 2026-11-02 - Insígnies i apps

- **Apps behind `/apps/` can call their own API again.** The proxy duplicated the CORS header when the app set it too, and browsers rejected the response.

- **Vents 1.48.0 — opening a chat feels like opening a chat.** Tapping a conversation now slides the chat in and, while its history is still on the way, shows a skeleton of alternating bubbles instead of the “start the conversation” state that vanished half a second later. Unread messages say **how many** are waiting: a count badge on the row (`9+` above nine) and on the *No llegits* filter, instead of a nameless dot.

## v1.37.0 - 2026-11-01 - Vents especialistes

- **Winds finish the job: build, test, publish or serve, without permission dead-ends.** A wind asked for a website, a game or a program now does it whole on the server, in its own project folder, and answers with the folder and a link. Wind turns no longer inherit the main chat's **Ask** mode (that left them unable to even create the project folder; only **Plan** keeps them read-only), get 12 steps per round and 15 minutes instead of 6 and 5, and treat heredoc bodies and `node -e`/`python -c` scripts as content, not as writes outside the project (a JS file written with `cat > f <<EOF` used to be blocked). When something really needs approval the model is told to carry on another way, and the reply ends with one short line instead of a "REQUIRES APPROVAL" block.
- **Managed apps.** Projects that need a server (node, python, go, a game server) run as managed apps: a free port in `PORT`, kept running after the chat, restarted when they crash and when Gregal restarts, served at `/apps/<id>/` (also WebSockets, also from the phone) in an isolated origin with Gregal's credentials stripped. New `app` tool (start, status, logs, restart, stop, list) for winds and the main agent, and `GET/POST /api/apps`.
- **Winds publish.** New `publish` tool: a wind (or the main agent) publishes a folder with the one-tap publishing and returns the `/share/<id>/` link; publishing the same folder again keeps the link. Links are absolute, using the address the phone or computer used for that turn. Published pages and apps with scripts get a small shim so a game that saves its high score in `localStorage` doesn't break in the sandbox.
- **"Learn to make web games".** Writing "aprèn a …", "learn …", "estudia …" or "fes-te expert en …" to a wind starts a study that practises: it researches, builds and checks a minimal example in its practice folder and writes a playbook (checklist, commands that worked on this server, a template, known errors, how to publish or serve). Studying again improves the same playbook. After every job the wind also writes up to three lessons from its errors and fixes into its **Lliçons de feina**, and the latest ones guide its next jobs.
- **Summon a specialist.** The main agent has a `wind` tool: it lists what each wind is good at and hands a task to the best match (or a named wind), getting back the answer, folder and links; the exchange also lands in the wind's chat. `GET /api/winds/specialists?task=…` exposes the ranking.

## v1.36.0 - 2026-11-01 - Primera persona 3D

- **Arena: watch American football in first person 3D.** A **👁 First person 3D** button in the match player and in single-match TV mode puts you inside a 3D stadium (field with its lines, numbers and end zones in team colours, goal posts, pylons, stands with an instanced crowd of ~8,000 that cheers and does the wave, light towers and videoboards), looking through a player's helmet with a faint facemask. The 22 players are low-poly figures with their numbers, animated from the same play tracks as the 2D view (running, throwing, reaching and catching, blocking, tackling, falling and getting up) and the ball spirals, tumbles and bounces as before. The camera follows the QB, then the receiver or runner, on its own; drag to look around, Tab/Q-E or ◀ ▶ to lock onto any player, A for auto, F for a free camera, Esc back to 2D. It is not a second simulation: the 2D viewer keeps the clock (seek, speed, pause, replays, captions and the commentary track stay in step) and the video export still uses the 2D broadcast. About 5 ms a frame at 1280×720 on an integrated GPU (Radeon 780M). Without WebGL 2 a message says so and the 2D view stays. Adds three.js r187 (MIT, vendored, works offline) and a documented adapter API (`arena-3d.js`) for the other games.
- **Arena: League of Legends in 3D, over a champion's shoulder.** The **👁 First person 3D** button now works in LoL too: a 3D Summoner's Rift built from the match's own map (lanes, an animated river, instanced jungle walls and trees, team-coloured bases and fountains), towers with HP bars that collapse into rubble, inhibitors, the nexus, instanced minion waves walking the lanes, and the dragon in its element's colour, Baron, the Herald and the Void Grubs with HP bars (and a boss bar while one dies on camera). The ten champions are built from the kit's class silhouettes in team colours and animated from the 2D viewer's positions: walking, casting, knocked up, dying where they fell and showing their respawn timer. The abilities are the 2D action cam's (skill shots, AoE circles, dashes, slams, spins, shields, heals, tower shots, smites, damage numbers) and its replays play in 3D. The camera sits over the shoulder (*👁 Eyes* or V for eye level) and on its own follows the champion in the fight or objective the action cam films; lock onto any of the ten with Tab/Q-E. The HUD has kills, gold, towers, the game clock, the watched champion's role, K/D/A, gold and HP, the kill feed and the banners. About 4 ms a frame at 1280×720 on a Radeon 780M (p95 ≤ 6.2 ms). Also fixes the LoL viewer's ticker box shadowing its own `tick()` (the 3D view could not drive its clock) and keeps the action cam's framing running while the 2D view is headless.
- **Arena: Counter-Strike 2 in first person 3D.** The **👁 First person 3D** button now works in CS2 too (no more "coming soon"): a 3D Mirage built from the same map as the tactical view and the 2D POV (its zones, corridors, crates and plant spots, through the same occupancy grid), with sandstone walls of varied heights and diagonal corridor walls, paved floors, wooden crates, arches and open doors where corridors meet the areas, awnings, planters, the painted A and B on the site walls, sky, sun and haze. The ten players are soldiers in their side's colours (CT blue, T orange) holding their weapon, animated from the viewer's tracks and aim: walking, aiming at their duel, crouching to plant, defuse or hold an angle, falling where they died. Kills fire tracers and muzzle flashes, smokes are sprite clouds that grey out the view when you are inside one, molotovs burn, flashbangs white out the eyes of whoever they catch, and the bomb is carried on the back, planted with a blinking light, explodes (with a shake) or is defused, with a plant/defuse progress bar. You look through the player's eyes with the gun in your hands (rifle, AWP with its scope, SMG, pistol or the C4) and a crosshair; on its own the camera follows the 2D POV director (the killer about to get a kill, the planter, the defuser, the clutch player, else the bomb carrier) and the kill-cam replay's killer; Tab/Q-E lock onto any of the ten. The HUD has the score, round, clock or bomb timer, the watched player's money, HP, armour and ammo, and the kill feed. About 3–4.5 ms a frame at 1280×720 on a Radeon 780M (p95 ≤ 5.6 ms).

## v1.35.1 - 2026-10-31 - Ona x_low

- **Catalan narrator: Ona x_low.** The Catalan caster is now Ona x_low (21 MB, trained from scratch) instead of Ona medium, which was fine-tuned from a research-only voice. Installs that had Catalan get it automatically and the old model is removed; both Catalan voices remain CC BY-SA 3.0 ES (credit required, share-alike).

## v1.35.0 - 2026-10-30 - L'Arena, millorada

- **Arena: faster and cheaper.** The Arena page loads in about 15 ms instead of 2 s with a hundred matches (match summaries are cached and match files are saved compact). Practice and official matches have separate slots (1 official and 2 practice at once by default, admin-configurable), so practice no longer waits behind a competition, and a waiting match shows its place in the queue. Saving a match no longer freezes the viewers, and a slow caster can no longer stall a match. Model calls put the fixed part of the prompt first so the provider's cache serves most of it, ask for shorter answers, and on an invalid answer say what was wrong instead of asking the same thing again; each match records its model calls, tokens (and cached tokens) and time. Bots get no coach report in practice. The viewer can poll only the new decisions and caster lines, and the Arena state lists the history of your `.md` versions.
- **NFL hints are a competition setting.** The decision format's "stops / beaten by" hints for every call stay on in practice but are off by default in official competitions (an option when creating one), so the `.md` has to do the reading.
- **Arena: bracket, schedule and OBS overlays.** The TV broadcast shows a **Bracket** segment between playoff matches (quarterfinals, semifinals and final in a tree with each best-of-3 series score, where each slot comes from — "1st Group A", "Winner SF1" — the live match and the champion) next to the schedule (live now, up next, played); the standings segment shows the group table, and all the groups once the group stage is over. New overlays for OBS browser sources with a transparent background that follow the live competition: `arena-stream.html#overlay=scorebug` (teams, score, game and series), `#overlay=standings` and `#overlay=bracket`, also with `&spectator=<key>`. The bracket is a standalone module (`arena-bracket.js`) the Arena page can reuse.
- **Arena: licence-clean English voices, and faster.** The English caster voice (Ryan) was licensed for non-commercial use only (CC BY-NC-SA 4.0) and the analyst (Alan) was built on a research-only voice: they are replaced by **Norman** (caster, US) and **Cori** (analyst, UK), both public domain (LibriVox recordings, trained from scratch). Existing installs download the new voices automatically (~127 MB) and delete the old ones. Each voice now keeps one Piper process running instead of starting one per line: a line takes about 0.3–0.5 s instead of 1.1–1.7 s. Preferences → Narrator voices shows each voice's name and licence (linked to its model card) and notes that the Catalan voices are CC BY-SA 3.0 ES (share-alike).
- **Arena viewers: lighter, and better on the phone.** The NFL, CS2 and LoL viewers share one frame loop that stops completely (drawing and polling) when the viewer is hidden or off screen, redraws a paused match only when something changes, follows its container's size, caps the pixel density (2, or 1.5 on touch screens) and runs at 30 fps on phones. NFL frames cost about half (players, helmets and the bench are cached sprites, no blur on the first-down line, cheaper crowd); CS2 no longer stutters on the first first-person cut. The standalone match page has an auto-hiding control bar at the bottom instead of buttons over the scoreboard, and portrait screens are framed for the phone (NFL TV and player cams, CS2 map zoomed and following the action, the arena set cropped). LoL champions have drawn portraits instead of initials and the draft is shorter; the CS2 first-person view has compact rosters, solid player figures and a detailed gun and gloves.
- **Arena: from the report to the next win.** After a practice game a **Last match** card beside the editor (where step 3 now points) shows the result, the coach score and the top mistakes with the coach's rewritten rule; **Apply fix** puts the rule in the editor — replacing the line the coach quoted or the most similar one, next to related rules, or under *Coach fixes* — shows the change and can **Undo** it. **.md versions** lists your saved versions with the games played with each one, a line-by-line diff between any two with how the results changed, and **Restore this version**. The player shows each match's cost (model calls · tokens with the cached share · time) and the place in the queue while waiting. The match card only fetches new decisions and caster lines and appends them instead of rebuilding up to 400 rows every 3 s, and nothing is polled while you are away from the Arena or after closing the match. The practice counter is hidden for admins, the live CS2 button is disabled on touch-only screens, and the progress chart no longer floats one bar in an empty box.
- **Arena: the highlights video renders faster than real time.** Where WebCodecs can encode H.264, **⬇ Download video** steps the viewer frame by frame (no real-time playback), mixes the effects and voices offline into an AAC track and writes an MP4 with mp4-muxer 5.2.2 (MIT, vendored): about 3× real time for a CS2 match and 4× for LoL on a laptop, with a progress bar, the time left, and it keeps going in a background tab. Browsers without WebCodecs H.264 fall back to the real-time recording.

## v1.34.1 - 2026-10-30 - Segueix-me

- **CS2 live: bots that follow you.** A new bot role, **follow**, makes a bot your escort: it walks your actual path a few metres behind you (several escorts keep their distance from each other), watches the angles you are not looking at, enters a site right after you, turns on whoever shoots you and goes for your killer first, throws its smoke and flash for you when you hit a site (as CT, a molotov or HE where the team spots enemies near you) and rotates when you rotate. If you die, escorts trade you and then play the team plan for the rest of the round. Set it per bot, with **🛡 All follow me** in the setup, or by writing an instruction like "follow me", "stick with me", "cover me", "segueix-me" or "sígueme" (the role is picked for you, and the coach is told to use it when your strategy asks for it). In game, **V** switches the whole team between "follow me" and "play the plan" until the end of the round, shown on the coach's card.

## v1.34.0 - 2026-10-30 - CS2 en directe

- **CS2 live: play it yourself.** In Counter-Strike 2, **🎮 Play it yourself (live)** opens a first-person match on Mirage where you control one player with keyboard and mouse (WASD, mouse look, shoot, AWP scope, walk, crouch, weapons, grenades, reload, hold E to plant or defuse, a buy menu, scoreboard) and the other nine are autonomous bots that move, hold angles, trade, throw utility, plant, rotate, retake and defuse. The model still only coaches: before every round it reads each team's `.md` and calls the buy and the plan, and can give each bot a role for the round (entry, support, lurker, AWPer, anchor, rifler); you set your bots' roles and instructions before the match, or ask the coach to write them from your `.md`. A card on screen shows the coach's call, its reason and what each bot is doing. Short (MR6) or full (MR12) format, three bot skill levels. The round is simulated in the browser and the server applies the normal rules to what happened (money, loss bonus, kill rewards, halves), so the match is saved with the others (kind *live*, not ranked, doesn't use practice games) and replays in the match player with the tactical map and the POV.
- **CS2 view: the gun points at the crosshair.** In the first-person view the weapon in the player's hands was drawn at a fixed angle, so its barrel pointed below and to the side of the crosshair (more on wide screens). Rifles, the AWP, SMGs and pistols are now aimed at the crosshair at every aspect ratio, foreshortened so the muzzle stops short of it, and stay clear of the side rosters.

## v1.33.1 - 2026-10-30 - Pilota, recepcions i placatges

- **American football looks real.** The ball bounces with the irregular hop of an oval ball, rolls and settles, spirals in flight and tumbles on kicks; snaps and handoffs go hand to hand, the QB visibly throws, receivers reach out and catch (chest, high-point, over the shoulder or diving) and tuck the ball away; tackles have an approach, a wrap-up, a brief impact freeze with a flash and grass, and both players falling together, plus gang tackles, stiff-arms, sacks, pass breakups and fumbles; linemen engage at the snap and players no longer overlap.
- **Broadcast fixes.** The standings screen no longer hides the top two rows (they took the style of the page's top bar), the ticker text now passes under the yellow GREGAL ARENA label, and "Up next" announces the match the server is actually about to show.

## v1.33.0 - 2026-10-30 - El reproductor dels partits

- **Arena: matches play in a real video player.** The match card is now a player: a large 16:9 picture with a control bar under it — ▶/⏸, ⏮ restart, ⏪/⏩ 15 seconds, a timeline you can click or drag (★ for prompt moments, marks for scores and big plays, a tooltip with what happens at each point), elapsed / total time in mm:ss, speed, CC captions, 📺 TV mode and an always-visible **⬇ Download video** (greyed out with an explanation until the match has finished; then it records the highlights video, and offers **Share…** where the system can share files). Beside it, a **Commentary** track works like video chapters: one line per prompt moment, score, big play and caster line, with its time, the team's call and the `.md` rule behind it; the current line lights up and follows the match, clicking a line jumps there, and All / Key moments / Prompt moments filter it (the decisions list is the **Decisions** tab next to it). When the match ends, a summary appears inside the player: result, analysis, the deciding rule, the prompt moments (click one to watch it again), coach scores and how often each team followed its `.md`, with ↻ Watch again, ⬇ Download video and Close.
- **Go back, restart or jump anywhere in a match.** The same progress bar is in the TV broadcast (it appears when you move the mouse and hides again) and on the Games page. Keyboard: ←/→ 15 seconds, Space pause, Home restart, End to the end. Jumping rebuilds the match up to that point at once (score, positions, structures, round) without replaying banners, replays, arena shots or sounds, and keeps the score bar, the team calls, the captions and the prompt-moment cards in step. On TV, going back after the match has ended returns to the live segment; in a competition broadcast you can only move within the match being played. The time shown is playback time at 1×, the same on the bar, the commentary track and the exported video.

- **The narrator really speaks now.** A single match on TV (or a demo) never played any voice when there was no competition, even with the voices installed: the broadcast only got the voice information from a competition. Fixed. And Preferences has a new **Narrator voices** group: the voice engine, every language with its status, Install / Download again, and ▶ buttons to test the caster and the analyst right there.

## v1.32.1 - 2026-10-30 - L'Arena dels esports

- **CS2 and LoL as live esports events.** Both viewers now cut to an arena: a stage with the two team booths (players at their PCs), a giant screen with the live score, light beams and thousands of fans in team colours who stand, wave light sticks and roar on the big moments; a caster desk, booth celebrations after round wins and big objectives, big-screen graphics (match point, half time, overtime in CS2) and a trophy lift with confetti at the end.

## v1.32.0 - 2026-10-30 - Plugins, moments del prompt i vídeos

- **Arena, Games and Corner are now plugins.** They are optional features that the server administrator can turn on or off in Preferences → Plugins (all on by default). A disabled plugin disappears from the sidebar and the phone's home screen, its API answers 404 and its background work stops; turning it back on resumes it without restarting. New `GET/POST /api/plugins`.
- **Preferences, reorganised.** Options are grouped (General, Appearance, Models & agent, Plugins, Extras, Integrations, Advanced) with a short description under each heading, an index on the left and a search box that filters as you type. Every existing option is still there.
- **Arena: you hear the narrator.** Sound is on by default in the broadcast and TV mode (it only stays off if you mute it), and if you already use the free local voices (Piper) the English ones are downloaded automatically the first time the games need them, with progress shown in the Arena.
- **Arena: prompt moments, match summary and highlights video.** When a match ends, up to six plays where a line of a team's `.md` really mattered are picked (by the analyst, checked by the server; computed from the scoring plays when there is no model, also for demo and older matches). They pop up as a “📋 PROMPT MOMENT” card while you watch (with a short slow-down and a jingle in TV mode) and get a ★ in the decisions list. TV mode ends with a **Match summary** (moments, analysis, deciding rule, coach scores, how often each team followed its `.md`), and “⬇ Export video” records a highlights video in the browser (intro → fast-forwarded match, normal speed at each moment with its card → summary, with sound) and downloads it as MP4, or WebM where MP4 can't be recorded. Older League of Legends matches also get their decisions renumbered so each one lines up with its plays.
- **Publish what the agent builds, with a link anyone can open.** From the preview (phone: **Publish** in the preview and next to its chip, with Copy and the Android share sheet; desktop and web: ⇪ in the preview panel), a copy of the page goes to your Gregal server at `/share/<id>/`, opened in any browser without the app or the key. Publishing again keeps the link; Unpublish (or Preferences → Shared links) deletes it. The link uses the server's public address (`GREGAL_PUBLIC_URL`) when it has one; otherwise the app warns that it only works on your network (or only on the phone). Pages run sandboxed, away from your Gregal session. New `POST /api/shares/site` and `GET /share/{id}/{path}`.
- **Android: the agent's preview shows on the phone.** When the agent built a web page and opened its preview, the phone only showed a "Preview" step and nothing opened: the app ignored the preview, and the server's event log cut it to 3000 characters. Now it opens full screen (HTML runs isolated, without network; Markdown with the app's renderer), and a chip above the composer reopens it after you close it. A `localhost` dev-server address is loaded through the server's address instead of the phone's own, with "Open in browser" and a hint when the dev server only listens on localhost.
- **Kanban mode (experimental).** A board where every card is a live Gregal TUI running in its own terminal, so several tasks can work at once. Cards move by themselves between Definition, Ready, In progress, Review and Done from the state the TUI reports (waiting for a task, working, needs approval or an answer, plan to approve, finished); minimised they are colour-coded and show what the model is doing, the last lines and an activity pulse, and a click opens the real terminal big to type, approve and scroll. Cards can be dragged between columns, at most six terminals run at once (the rest wait in Ready), and the board survives restarts with stopped cards ready to restart. Turn it on in Preferences → Extras.
- **Vents (Android): winds with volume.** The winds now look like soft 3D figures instead of flat stickers: light from the top left, their own shade underneath, a reflected rim of light and a soft shadow on the ground, all in each wind's colour, same shapes and faces. On large faces (profile, creator, chat start) tilting the phone moves the eyes and mouth slightly while the light stays put, so the ball turns like a sphere. The tilt stops with reduce-motion, battery saver or when the app is in the background, and it uses one shared sensor and no new libraries.

## v1.31.1 - 2026-10-30 - Càmera de jugador i estadi

- **American football: player cam and a full stadium.** The main live camera is now a player cam, low behind whoever has the ball (behind the QB before the snap, then over the receiver's shoulder after the catch, behind the runner or returner), with slow motion on catches and tackles. The field sits in a three-tier stadium with about 11,000 animated fans in team colours who do the wave and jump with flags and camera flashes on big plays, two video boards, benches and light towers. New angles: end-zone and pylon cams for touchdown replays, a low rail cam, and a blimp shot for kickoffs, each tagged on screen.

- **Arena: the narrator's voice in English.** Games are in English, so the narrator needs the English Piper voices: if they are missing, the Arena says so next to the Play button with a one-click install, and the TV mode shows "captions only" instead of staying silent. Demo matches are now narrated with this computer's voices (the recording carried audio from another machine, so they never spoke).

## v1.31.0 - 2026-10-30 - Guanya el millor prompt

- **Arena: demo matches.** 🎬 Watch a demo match shows, in TV mode and at 2×, a real recorded game for the chosen sport (the model playing an expert `.md` against a beginner one, with commentary, analysis, the rules applied and what the model saw), instantly and without spending model calls.

- **Arena: the better prompt wins.** The three engines were retuned so the result depends on what the `.md` says. Before, a vague "always attack" strategy beat a careful one in 5 of 6 live games. Every option now has real counters, the rules text is generated from the engine so it can't contradict it, fixed one-note play loses to a strategy that reads the situation (by 85-98% in simulations), defaults are fair to both sides and luck matters less. Each situation now also shows what has been working (yards and success per call in NFL, your recent calls and whether you won in CS2, both teams' plans and what happened in LoL).
- **Arena: you can see that it follows your orders.** Every decision says whether the rule the model quotes really is in your `.md` (checked by the server), each match shows how often each team followed its `.md`, and clicking a decision shows exactly what the model saw.
- **Arena: new cameras.** American football alternates the TV sideline camera with a skycam behind the offense, with instant replays of big plays and field goals from behind the kicker. Counter-Strike 2 cuts from the tactical map to the player's view for entries, duels, plants and defuses, with kill-cam replays. League of Legends has a broadcast-style map (towers, pits, minion waves, plans drawn as arrows, rosters, gold graph) and an action cam that zooms into fights and objectives, with replays.

- **Arena: TV mode.** Any match opens full screen as a TV broadcast (📺 TV mode): how the game is played, the analyst's preview, the match with the caster, and under each team the call it just made and the rule of its `.md` that led there, then the result and the analysis. The winds' Games get a full-screen button too.
- **Games are always in English.** Engine texts, casters, analysts, coach reports, the broadcast and the Arena page are in English whatever the app's language.
- **Arena: what to write and how you are doing.** Next to the editor, each game lists exactly what your `.md` decides (every option), what the model sees at each decision and example rules. Under the Play button, a chart of your games (won/lost and margin) with the coach's score for your `.md`, so you can see whether it improves.
- **Arena: fairer competitions.** Playoffs are best of 3 with sides swapped; an official game where the model could not decide for one side more than 10% of the time does not count and is replayed (twice at most); a competition plays every game with the same model, with no per-side fallback model, and retries model errors with backoff; the pre-match analyst only sees each strategy's identity in official games, so rules stay secret until the end; in League of Legends the scoreboard follows the side shown on the map.

## v1.30.2 - 2026-10-30 - Jugadors de futbol que no tremolen

- **Football games look right.** Players no longer shake when someone has the ball: a few plays picked a new random position on every frame (after a catch, on returns, sacks and interceptions), and players were drawn in the wrong depth order, so they flickered when they met. The players are now proper football players: running legs, arms, shoulder pads, the number, a team helmet with a stripe and a facemask facing where they go, and the tackled carrier lies on the ground. Applies to the Arena and to the winds' Games.

## v1.30.1 - 2026-10-30 - L'Arena, més senzilla

- **The Arena is simpler.** Pick a game and press Play: the template is already in the editor, your `.md` saves itself, and the opponent is the easiest bot you have not beaten yet. The bots are written automatically the first time, the ranking, games, competitions and broadcast settings fold away below, and a waiting match says the coaches are picking the play. Matches now use your conversation model instead of the winds' one, so a slow model no longer turns a game into half an hour.

## v1.30.0 - 2026-10-30 - L'Arena dels prompts

- **The Arena: a prompt-writing competition in three games.** Each player (a user of your Gregal server) writes a strategy `.md` per game — American football (NFL), Counter-Strike 2 and League of Legends. Both teams in a match are identical; at every decision point the same model reads each team's `.md` plus the situation (score, resources, and what the opponent has done so far) and decides: in NFL, every play call on offense and defense; in CS2, each round's buy, strategy, utility and site (or the CT setup); in LoL, the pick-and-ban draft and every phase's objectives and stance. The engines are real simulations with counterplay (NFL calls that beat or lose to each coverage, CS2 economy, stacks and fakes, LoL compositions, power curves and objectives), so a clear, adaptive `.md` beats a vague one: in the engines' tests an adaptive scripted strategy beats a naive one 93% (NFL), 84% (CS2) and 84% (LoL) of the time, and two equal strategies split ~50%. During the week players edit their `.md` (with a template per game and a version history), play practice games against bots whose `.md` the model writes at four levels (rookie, aggressive, conservative, expert) and can read to learn, and ask for a review of their `.md`. Every match keeps each decision with the model's reason and the exact line of the `.md` it followed, and ends with a coach's report per team: scores for clarity, coverage, adaptivity, specificity and consistency, the key moments where the `.md` failed with a concrete rewritten rule, and lessons. The organiser creates a competition (groups seeded by Elo, then playoffs), starts it and opens the stream page, built for OBS: each match full screen with the players' names and mottos, then the result, the standings and who plays next, and the champions at the end. Official matches move an Elo ranking per game; when a competition ends, everyone's `.md` is revealed so people learn from the winners. There is also an Arena row on the Vents phone app to edit your `.md`, play the bots, see the ranking and watch matches or the live stream.

- **The Arena on TV.** The stream page is now a sports broadcast: an opening that explains how it works, an explainer the first time each game appears, an analyst's preview, the match with a play-by-play caster, the result with the analyst's verdict and the deciding `.md` rule, standings and up next, and the champions, with wipes, a jingle, crowd sound and a ticker. The narrators speak with a free voice that runs on your own machine (Piper, installed from the Arena's Broadcast panel) or any self-hosted `/v1/audio/speech` server (Chatterbox, Kokoro, Orpheus…); the audio is made ahead and cached. A spectator link lets anyone in the company watch the stream, and only the stream, or put it in OBS for Teams, YouTube or Twitch.

## v1.29.0 - 2026-10-29 - Els vents juguen a futbol americà

- **The winds play American football.** A new Games section (sidebar on desktop and web, a row on the Vents home on the phone) runs NFL-rules games between two franchises made of your winds. If there are not enough winds, the missing players are created automatically as team players (name, wind face, number, position and attributes): they are kept with the league, not in your list of winds. The game is a real engine, calibrated against NFL averages over hundreds of simulated games (about 24 points, 63 plays and 4.4 yards per carry per team, ~63% completions at ~7.6 yards per attempt, ~2 sacks, 0.7 interceptions, 4 punts, 88% field goals): downs, the clock with the two-minute warning and timeouts, kickoffs, punts, field goals, extra points and two-point tries, sacks, scrambles, interceptions and pick-sixes, fumbles, pass interference, safeties and overtime. Players' attributes (speed, strength, arm, accuracy, hands, blocking, tackling, coverage, kicking) decide each matchup. Two winds are the head coaches: before every quarter each sets the game plan with the model (run/pass mix, deep shots, aggression on fourth down, blitz rate, tempo, a featured player) and says a line for the broadcast; another wind is the commentator, who calls the key plays and writes the recap and picks the player of the game. That is about 15 model calls per game; 3 games a day, and Stop ends one. You watch it "live, compressed": a TV camera from the sideline with the field in perspective, both teams' colours and end zones, numbers and helmets, the first-down line, the ball's flight on passes and kicks, a broadcast scoreboard, TOUCHDOWN banners with confetti and the commentator's line under each key play; pause, 2× and 4×, or jump to the end. The league keeps each team's record.

## v1.28.0 - 2026-10-29 - El Racó dels vents

- **The winds' Corner: a page that only they make.** A new Corner section (sidebar on desktop and web, a row on the Vents home on the phone) shows a page the winds build on their own: they decide what it is, when to work on it and who reviews the work. Every ten minutes the server checks whether they feel like meeting (a comment from you, visitors talking to them, hours without changes, a bit of chance); the meeting can decide to rest, or picks a builder and a different wind to review. The builder writes the whole page, an automatic check stops anything that loads from outside, uses the network or arrives cut off, and only what the reviewer approves is published, with a notification. They never touch files or run commands: each step is a model call that returns text. The page runs in a sealed frame (sandboxed iframe or WebView with a CSP that blocks every connection) whose only bridge is the winds' data and `gregal.ask`, so visitors can talk to a wind from the page (60 conversations a day). Every version is kept with who made it and why, and one click goes back to any of them; your comments are read at their next meeting. **It starts paused**: nothing is spent until you press "Let them work"; "Stop now" cuts a running session (nothing is published and they stay paused); a daily budget of 4 sessions and 16 model calls caps it, shown next to the buttons.
- **The agent's browser reads web apps inside the desktop app.** The app's browser bridge did not let the accessibility tree through, so in the app pane the agent fell back to the old reading and pages built with JavaScript (games, dashboards) came out empty ("0 words"). It now reads them like in Chrome. Pages inside iframes are read too (each under an "iframe" line) and their refs can be clicked; iframes from another site are named so the agent uses a screenshot there.

## v1.27.2 - 2026-10-29 - El panell del navegador es pot fer més ample

- **The agent's browser pane can be resized and zoomed.** Drag its left edge to make it as wide as you need (it always leaves room for the conversation, and double-clicking the edge goes back to the default width); the width is remembered. −, 100% and + in its header zoom the page from 50% to 200%, and the zoom stays when the page changes.

## v1.27.1 - 2026-10-29 - «Deixa que Gregal faci servir aquest navegador» funciona

- **"Let Gregal use this browser" works.** Chrome does not let an extension ask for the debugger permission later, so the switch always answered "without the debugger permission…". The extension (1.1.1) now declares it when it is installed, and the switch is what decides whether Gregal uses it. If you loaded the extension before, reload it on chrome://extensions (or press "Prepare the extension" again).

## v1.27.0 - 2026-10-29 - El navegador de l'agent al dia i el teu Chrome

- **The agent's browser is now on par with the best browser agents, and it can use your own Chrome.** Pages are read as an accessibility tree (role, name, state) with stable refs (`e12`) tied to the page's own nodes, like Playwright MCP and Chrome DevTools MCP, instead of markdown plus a numbered list; after each action the tool returns only what changed, so the model rarely needs to read the page again. New actions: `select`, `hover`, `drag`, `upload` (a project file into a file input), `scroll`, `wait` (for text, for something to disappear, or for the page to settle), key combinations (`Control+a`, `Shift+Tab`), clicking screenshot coordinates for canvas apps, zoomed screenshots, `console` and `network`, `dialog`, `forward`/`reload`, and tabs (`tabs`, `tab_new`, `tab_select`, `tab_close`; a click that opens a tab moves the agent there). `batch` runs up to 15 steps in one model turn with a single diff at the end. Dialogs (`alert`/`confirm`/`prompt`) no longer freeze the page: they are answered (cancel by default), reported, and the agent can accept them on purpose; once you confirm an irreversible click, the page's own "are you sure?" counts as the same decision and is accepted. Safety: the first action on each new website asks once per session; anything that sends, pays, buys, deletes or publishes always asks, even with auto-approve; passwords, card numbers and one-time codes are never typed. **Your Chrome:** in the extension's side panel, "Let Gregal use this browser" asks Chrome for the debugger permission at that moment and connects to the desktop app; then `chrome:true` makes the agent work in your real Chrome, with your logins, only in tabs of a "Gregal" tab group; every new site asks first (also with auto-approve), and Stop in the panel, or Chrome's own "Cancel" bar, ends it until you turn it on again. The approval card now says why it asks ("act on shop.example", "irreversible action «Pay now»"). Measured live on a fixture shop: fill, choose and submit a form in one call in 0.7 s, against Chrome and, through the real extension, against Edge.


- **API keys typed in the desktop app stay saved until you remove them.** The desktop app starts its backend with `GREGAL_PERSIST_KEYS=1`, as the Android app already did, so a key entered in Providers goes to the key store (`auth.yaml`, 0600), the same one the TUI uses, and never to `config.yaml`; it used to say "active in memory only" and was gone after a restart. To remove it, open the provider's key editor and save it empty. Clearing a key, switching it to `${VAR}` or deleting the provider now also deletes it from the key store (before, a cleared key came back on the next start), and adding a provider with a literal key on such a server stores it there instead of in `config.yaml`. Shared servers still keep typed keys in memory unless they set the variable.

- **Notes per camí: context sense cap crida al model.** A projecte es declaren notes a `.gregal/notes.yaml` (i `.gregal/notes.local.yaml`, que no es versiona) amb un `match` glob i un text; quan el model toca un d'aquells fitxers amb `read`/`edit`/`patch`/`write`, el **resultat de l'eina** porta la nota en un bloc `[notes]`, un cop per sessió i amb topall de 3 notes / 700 caràcters. Cap torn de model, cap subagent: és la versió barata del lliurament tardà que fan els harnesses amb regles per ruta — i amb un servidor d'una sola ranura (llama.cpp local) és el que cal, perquè el scout competint amb el coordinador empitjora el torn (58 s → 2m18s). Cada injecció deixa `notes: N injectades a <camí>` al registre. Vegeu docs/notes.md.

- **The writing box glows in circles while a wind works.** When you have sent something (or a wind is still busy), a tail of the accent colour runs round the composer with a bright head behind it and a soft halo, going round the whole pill: slow (1.8 s per lap) so it reads as work in progress and not as a spinner. It is drawn outside the field, so it never covers the text or the buttons, and it takes each theme's accent colour (violet in Midnight, mint in Graphite, terracotta in Paper). It is on all three composers: the chat with a wind, the winds and crew chat, and the retro chat. The first attempt turned the gradient and the light did not follow the pill's shape (a straight line crossed the field), so the tail travels the real outline; the tail pieces overlap and carry a head dot so a straight edge does not come out dotted.

- **Five themes for the app and the chats.** Preferences → Appearance → **App theme** picks between Gregal (the one you had), Midnight (true black and a single violet), Calm (sage green), Paper (warm off-white and terracotta) and Graphite (cool grey and mint). The light/dark switch stays separate, so every theme has both faces; the chat bubbles, the drawer, the panels, the pills and the code blocks all take the theme's colours (a wind's chat keeps its own warm tint on top). The swatches show the real palette — two bubbles and the accent — so you pick by eye, and choosing one repaints the app at once, no restart. Every palette passes a contrast test (text 7:1, secondary text 4:1, accent 3:1, text on the accent 4.5:1): the test caught the first Graphite accent, which was darkened before shipping.

## v1.26.0 - 2026-10-28 - Tasques amb documents 4 vegades més ràpides

- **Long tasks with documents no longer stall on page images.** Images that a tool returned (such as the pages from `pdf_read detail=images` or `office_render`) are sent to the model only until it has answered once; later steps keep a short note instead. A real run on the local model sent an 847 KB page image on every step, each step took over 100 s to process, and Cloudflare cut three of them with HTTP 524 until the turn died. Rendered pages are also sent as JPEG (quality 70) and full pages at 1024 px instead of 1280, about a third of the size.
- **PDF and Office fixes found in that run and in a review.** Filling a PDF form with "€" (or other characters the form's font lacks) works: the Unicode font was installed but never used, so every such fill failed and the model rewrote € as EUR and retried field by field. `pdf_edit` accepts colours written as `FFFFFF`, `0xFFFFFF` or `#FFF` (it failed with "invalid color constant" and the model fell back to Python libraries that were not installed). `office_edit add_slide` with a single slide object adds that slide (it reported "0 slides added"). With Microsoft Office installed, `office_render` now uses Office first (PowerPoint about 3 times faster than LibreOffice) and falls back to LibreOffice; the Office scripts were fixed for Word, PowerPoint and Excel, and an Office instance opened by a render that times out is closed instead of being left running.
- **Speed indicator.** While the agent works, the turn bar shows the speed of the last model call: PP (prompt tokens processed per second until the first reply) and TG (tokens generated per second); at the end the work summary shows the turn's weighted average ("Worked for 6s · 2 tools · ⚡ PP 5.1k · TG 209 t/s"). Tokens come from the provider's usage (estimated, marked with ~, when it gives none). Server: event `speed`.
- **Opening a tool call shows the whole call.** The full command (or the arguments as readable JSON) appears above the result with a Copy button; the header still shows the short summary. In the default transcript view an opened card also shows its output (it used to open empty).
- Faster turns: the post-turn reviewer runs without long reasoning unless the reviewer role sets `think`, and the check that a model picked in the UI still exists no longer blocks the start of a turn (a stale result is used and refreshed in the background).
- The README now starts with the Windows desktop installer and the Gregal Vents APK, the paths that work with the current releases, and no longer recommends the VS Code installer, which is not attached to recent releases. Release notes list only the files that are actually published.

## v1.25.1 - 2026-10-28 - Calma més fidel al disseny

- **The Calm layout, closer to its design.** The sidebar shows only the current project (the others a click away) and one conversation list grouped by day with the current project's and the general conversations, instead of a project tree with each project's conversations plus a second list; titles start with a capital letter. With one session the tab bar keeps only ＋ and ⎇＋. The header shows Changes, Inspector and ⋯; Files and Preview moved into ⋯. The start page shows three starting points under the conversations to continue, and long titles on the cards wrap instead of being cut.

## v1.25.0 - 2026-10-28 - Distribució Calma i el blau del logo

- **A calmer layout for the web and desktop app.** One sidebar instead of an icon rail plus a sidebar: the Gregal logo on top, "New session", then Chat, Winds, Scheduled and More (no more cut labels such as "rogramat"), the projects and the conversations; Winds keeps the same sidebar. The header shows only the project chip and the tools (no path line or "workspace"), tabs are quieter, the "+" next to each project and the add-project button appear on hover, temporary folders (sandboxes under the system temp folder) leave the list unless they are the current one (search still finds them), and the "Folders that no longer exist" row is dimmer. The start page greets you by the time of day with a larger, floating composer and the conversations to continue as cards; "No questions" is an amber dot and label instead of an amber frame around the composer. The default dark palette follows the logo's blue, and **Preferences → Theme → Calm (warm)** offers a graphite and amber variant.

## v1.24.0 - 2026-10-28 - Complement de Word d'un clic

- **The Word add-in installs in one click** from the Windows desktop app: Preferences → Word add-in → **Install in Word**. The app takes the manifest from the running backend, puts the backend's real port in it (it was fixed to 8097, so the pane did not load when the backend used another port) and registers it for Word under `HKCU\Software\Microsoft\Office\16.0\WEF\Developer`, instead of sharing a network folder and adding it in the Trust Center. On every start the manifest is rewritten with the current port, and **Remove from Word** takes it out. See docs/addin.md.

## v1.23.0 - 2026-10-28 - Modes més clars, portada neta i Vents s'actualitza sol

- **Crews coordinate for real.** After the design discussion, a coordinator decides each next step instead of a fixed script (the first builds, the second reviews): it puts 1-4 specialists to work **at the same time**, each on its own part and files, with another member reviewing it all; it repeats only what the review left open (3 rounds at most); it **asks you** a concrete question when a decision that changes the result is missing, and the crew waits (also across server restarts) until your reply in the thread **resumes it**; and it ends with a result that has the conclusion, the files, what was checked and what was not. On Android the debate is folded into one line per stretch ("Crew debate · 5 contributions", tap to open), a waiting question shows a card and the text field says "Answer the crew…", and the result is labelled.

- **Fewer, clearer modes and permissions, the same everywhere** (web, desktop, terminal and Android), like ChatGPT and Claude: three modes, **Ask** (answers and reads, changes nothing), **Plan** (investigates and proposes a plan you approve; replaces the "Plan first" toggle) and **Act** (makes changes), and one permission for Act: **Ask before changes** (new: edits inside the project also ask), **Auto-approve edits** (the default, as before) or **Full autonomy** (the autonomous mode, now picked as a permission instead of a mode). The four old permission choices (Manual, Accept edits, Auto, Auto-review) are gone from the composer; the permission reviewer moved to Preferences and per-tool permissions stay in the config (TUI: `/permissions tools`). Goal and Debug remain as advanced modes (`/goal`, `/debug`). Leaving Act and coming back keeps the permission, and running a plan switches to Act with it. Old configs, saved sessions and API values keep working (`chat`, `inspect`, `code`, `autonomous`, `goal`, `debug`; `/permissiu on` is Full autonomy). Config: `mode: plan` and `permissions.access: ask|edits`; API: `POST /api/access`, `/api/state` `ui_mode` and `access`, `/api/mode` accepts `ask|plan|act`. The verify switch in Preferences is now called "Automatic second opinion" so it no longer shares a name with the permission reviewer. See docs/modes.md.

- **The web and desktop chat start page is calmer and easier.** The title, the composer and what you can continue now sit together in the middle of the screen instead of a title at the top, the composer at the bottom and an empty gap between them. The folder is one chip ("proj · Not a git repository") that opens the folder menu (change folder, copy path) instead of four lines with the full path and two buttons, the subtitle is one short line, recent conversations are a plain list under the composer, and the starting points of a new project are small pills instead of large cards.

- **Mode and permission are always visible in the composer** (web and desktop). Ask, Plan and Act are a compact switch next to the model instead of being hidden behind "···", and the permission button says its name ("Asks first", "Auto edits", "No questions") instead of only showing a lock. With "No questions" in Act, the composer border turns amber, so you can tell at a glance that the agent will not ask before acting. On phones the switch takes its own row and the permission stays an icon.

- **Gregal Vents for Android updates itself from GitHub.** The app checks `gregal-vents-version.json` on the latest published release, downloads the APK for its ABI from github.com and verifies its size and SHA-256 before installing (before, the update URL was empty and the app never checked). Install 1.35.0 by hand once; later versions arrive through the app. Releases attach the Vents APKs and that manifest with `node scripts/release.cjs apk X.Y.Z --vents`.

## v1.22.0 - 2026-10-28 - Ventet com a conversa i molt més ràpid amb models locals

- Android Winds: **Ventet is a real conversation**, pinned at the top of the list with its last message and news. It opens as a full chat with the same header and text field as the winds, and its whole thread is kept (up to 1000 messages instead of the last 40). Delegations live in the thread: the proposal with the faces of who will do it, "Go ahead" or another option, and then a card that opens the resulting conversation; a pending proposal can still be accepted after reopening the app, and "Not now" is remembered. Feeding, playing, dressing and renaming Ventet moved to its profile (tap the header). A message that cannot be sent goes back to the text field with "Try again", and a failed load says so instead of showing an empty card. The drawer's Ventet section opens the same conversation; the Preferences switch is gone.
- Android Winds home: the conversations start right below the header. The phone/server switch and its explanation became a small indicator in the header that opens the selector; the strip of faces became the **winds directory** (each wind with its trade and "Talk"); Scheduled, Library and Work moved to the "+" menu, and running work shows as a single line only when there is some. The list loads only the last message of each conversation (`GET /api/winds/summaries`) and each thread when it is opened, instead of every history. Server: `/api/winds/cap/link`.

- **Winds create documents**: asked for a PDF, a letter, a CV or a Word/Excel/PowerPoint file, a wind now makes it (before it answered that it did not have the tools). In a wind's chat or a group, winds can use the new `pdf_create` (a PDF from markdown: headings, bold/italic, lists, quotes, code, tables, page breaks, page numbers; pure Go, no LibreOffice) and `office_create`, and edit with `pdf_edit`/`office_edit`, only in their own documents folder or on documents you attached. The reply carries a download link that the web/desktop app and Android download with their own key (Android saves to Downloads). Server: `/api/winds/doc`.
- **The mascot does what it proposed when you say "go ahead"**: typing "endavant", "sí", "som-hi" or "yes" right after it proposes a wind, a group or a crew now carries out that proposal with your original request (before it went to the model as a new message, which answered "done!" without doing anything or proposed the same again). On Android, "Go" on a crew proposal (or a typed "go ahead") proposes and starts the crew in one go instead of stopping at a second confirmation. The mascot is also told it cannot do anything itself, so it no longer claims to have created things.
- **Faster with slow local models** (measured with the local qwen flash behind Cloudflare on a "fill this PDF from a document plus web research" task: 39.7 min before, see docs/research/speed-local-models.md). An HTTP 524 from a proxy (the origin took more than ~100 s) is no longer retried six times with the same request (about 11 silent minutes, while the server kept generating the abandoned answers): Gregal switches that endpoint to streaming at once. A turn has a web research budget: after 8 searches/fetches the model is told to stop researching and produce the deliverable, marking what it could not confirm, and from 14 on web calls are answered without running. A streamed step is cut after 5 minutes of complete silence in autonomous mode (it was 20), is asked again once, and subagent steps get the same limit (they had none); headless runs stream so the limit measures silence. `pdf_edit` fills forms with accented text: it failed with "font Roboto-Regular not available" on forms using /Helv (such as those made by reportlab), and multiline fields drew accented letters as blanks (a pdfcpu wrapping bug that Gregal now repairs in the field appearance). `pdf_read` shows each text field's character limit, and `pdf_edit` with only `fields` fills the form. Same task after the changes: 3.9 min.

## v1.21.0 - 2026-10-27 - PDFs i subagents que implementen en paral·lel

- The agent implements in parallel: `delegate` tasks can carry `files`, the files that subagent alone may create or edit (code, autonomous and debug modes; never the same file in two tasks, at most 12 per subagent, task text up to 6000 characters so it can carry the shared interface). Such a subagent writes only those files with the same rule as the agent (writing inside the project needs no approval unless the config says otherwise), can only run read-only commands, and gets 24 steps; the agent integrates and runs the checks. The code-mode rules now say when: small independent files are written together in one step (several writes in the same answer, which is already parallel), and large parts or parts that need their own reading of the code go to subagents after the agent settles the shared interface. A task that orders creating or editing files without `files` is sent back to the model asking for them (otherwise the subagent stays read-only and the agent ends up copying its code).

- **PDFs** are first-class files. New tools `pdf_read` (text page by page; scanned pages come back as images when `pdftoppm` or Windows 10/11 is available; `detail=info` lists sizes, metadata, form fields and annotations; `detail=images` shows pages) and `pdf_edit` (merge, split, extract, reorder, delete pages, rotate, add text, stamp, watermark, fill forms, annotate with notes, highlights, boxes and links, set metadata), journaled and validated before replacing anything. `pdf_read` is allowed like `read`; `pdf_edit` is treated like `write` and denied in read-only modes. `office_read` and `@file.pdf` mentions now give a PDF's text instead of failing. Upload PDFs (and Office files) from the chat paperclip in the web and desktop app, the Office page (with page previews), the winds desk, Android (chat **+** → Attach a document, Office screen with on-phone page rendering) and the Chrome extension (a PDF open in the tab is uploaded and used as context). Editing uses pdfcpu (Apache-2.0, pure Go); the PDF text extractor moved from knowledge indexing to `internal/pdfdoc` and now also opens PDFs protected only against copying. See docs/pdf.md.

## v1.20.0 - 2026-10-27 - Extensió de Chrome i la mascota juganera

- Crews no longer fail at the very end: the reviewer's JSON answer is accepted when the model adds an extra field (`agent`, `revisor`…) or wraps it in a ```json block; before, the whole crew ended with "the review could not be done". On the phone, a crew that cannot start says why (the server's error, "can't reach the server" or a timeout) instead of only "That didn't work", and once the server has started it, a failed list refresh no longer shows an error (retrying created the new winds twice).

- New **Chrome extension** (`extension/chrome/`, also for Edge): a side panel to talk to your winds about the page you have open. It reads Google Docs (whole document), Google Sheets (current tab as CSV and the selected range), the Apps Script editor (open files) or any page (selection or main text), and every answer and code or formula block has **Copy** and **Insert** (at the Docs cursor, into the selected Sheets cell, into the Apps Script editor, or into the focused field), falling back to the clipboard when the page refuses. It connects to the desktop app by itself (the app now keeps its backend on port 8097 when it is free) or, with a one-tap switch, to your server with address, port and key, and uses the existing winds chat API. In the desktop app, Preferences → **Chrome extension** → **Prepare the extension** copies it to a fixed folder, opens the browser's extensions page and shows the three steps (Chrome only lets you install it yourself). See docs/chrome-extension.md.

- Android Winds: the mascot is now a pet you can play with. It breathes, floats, hops when you tap it, sends hearts when you pet it, dozes with "Zz" when it is tired or late at night, and throws confetti when it levels up. It has joy, energy and tummy bars and a level: feed it (cookie, apple, coffee for energy), pet it, play **Catch the clouds** (20 seconds, golden stars worth 3) or **Rock, paper, scissors**, give it a nap, and dress it from a wardrobe whose clothes unlock with its level and with the season (a pumpkin in October, flowers in April, a Santa hat in December). Looking after it, playing and giving it work all earn experience; it never punishes you: after days away it is just a bit less cheerful. Server: `/api/winds/cap/play`.
- The mascot now gathers the **specialists**: for a real question it opens a chat with the winds whose trade is the subject, and when nobody knows it, it proposes creating a new specialist (with its own name, colour and face). Winds that do not know anything yet get a **crash course** offer: they search the web and save what they learn as knowledge before going deeper. When there is nothing to decide, the chat opens by itself after a short countdown. Server: `/api/winds/cap/go`.

- Android Winds: a mascot of your own, the crew's **chief of staff**, sits at the top of the Winds home. Tell it what you need: it answers quick things itself, passes the message to the wind it belongs to ("This one is for Marinada"), gathers two or three winds in a group chat, or puts a crew on long work. Its decision shows with the faces of who will do it; "Go ahead" opens the chat with your message already sent, and "Someone else" lets you pick another wind, a group, a crew or have it answer itself. When you come back it says what happened meanwhile (work finished or stuck, work running, new notes from the winds). Tap it and it hops; long-press to rename it. Server: `/api/winds/cap`.

- Android Winds: the chat list really follows the latest activity. Message times from the server were read as milliseconds instead of seconds, so every chat loaded from the server looked like it was from 1970 and only chats written on the phone rose to the top. Chats where a wind spoke on its own (reminders, routines) or a crew is working are reloaded so they move up; crew and group messages carry their time; a chat with old messages without a time no longer falls under "Start a chat"; older rows say "yesterday", the weekday or the date instead of only the hour. Scheduled, Wiki and Work are one row of chips, so the chats start higher on the screen.

## v1.19.0 - 2026-10-27 - El pati dels vents

- Desktop Winds: a new **Playground** view shows the crew at playtime in an illustrated schoolyard that grows with your winds: each wind brings a corner for its topic (football, American football, basketball, tennis, pool, running track, gym, chess, stage, library, computer lab, data lab, kitchen, garden, art studio, market, cinema, travel stop, money corner, arcade, observatory, office, lookout, post office, or a corner of its own), laid out in two rows around a central square with the chalk circle, the workshop, swings, slide and fountain. When there are many, the playground scrolls sideways (drag the ground, use the wheel, or jump with the corners bar) and zooms out. Winds play in their corner with their own energy (balls are passed between players), visit other corners, chat, ride the swings and nap at night under a moving sun or moon. Winds doing real work go to the workshop, whose sign shows the task (click it to open the thread) and balloons rise when it finishes. Click a wind to see what it is doing, what it is thinking and the last thing it told you; drag winds into the chalk circle to start a group chat or give them a task; ring the bell to line everyone up, or freeze time. Respects reduced motion.

## v1.18.0 - 2026-10-27 - Servidor propi: mòbil o servidor d'un toc i feines al mòbil

- Long work from the phone: the Winds screen has a **Work** card with the server's tasks (running, done, needs a look, or stopped by a restart), who works on each, the result and the files it produced; a web page opens as a page and other files as text. Progress resumes when you reopen the app (crew tasks show up from the design discussion on), finishing tasks are announced in the app, and with the app closed a notification arrives (the watcher checks every 3 minutes while something runs); tapping it opens the task thread. Server: `GET /api/winds/tasks?summary=1`.

- Phone or server in one tap: the Winds home has a "📱 On the phone · Server" switch with a dot that says whether the saved server answers; if it does not, you stay on the phone with a clear message, and without a saved server it opens the form to add one. Connecting takes three things: address, port and key. `gregal --serve --addr 0.0.0.0` no longer refuses to start without a token: it creates and keeps a short key and prints the address, port and key to type in the app; the Linux installer does the same with your HTTPS domain (accounts with passwords are now optional).

- Own server on the internet: `deploy/linux/install.sh` sets Gregal up on an always-on Linux machine as a sandboxed systemd service on 127.0.0.1 behind Caddy (automatic HTTPS, HSTS, unbuffered streams), with a password-protected admin account; see docs/server.md. Sign-in limits can no longer be bypassed by spoofing X-Forwarded-For (it is only trusted from a local proxy, last hop), and there is also an overall cap; responses carry basic security headers and the HTTP server has header and idle timeouts. Crew work saves its step, so after a server restart the app says it was interrupted. The Android app accepts `https://your-domain` (no port) and treats public domains as HTTPS.

## v1.17.3 - 2026-10-26 - Model dels vents i xats més llegibles

- Desktop Winds: the model chip in the composer opens a model picker for the winds (their own model, separate from the work model) instead of a menu that closed on the same click, and looks like a button.
- Android Winds: markdown tables keep words whole and scroll sideways when they have more than two columns, and replies with tables, code or images use the full width; the home list separates real conversations from winds you have not talked to yet; a group shows "The group is thinking…" instead of "… is thinking…"; group messages are trimmed like one-to-one ones.
- Installed squads no longer repeat wind names (two "Garbí", two "Gregal"…): the templates use distinct names, and a squad member whose name is taken gets a free one.

## v1.17.2 - 2026-10-26 - TUI net i panell «ara»

- TUI: while a turn runs, the side panel opens with a "now" section: your request, the sentence where the model says what it is doing, the tool running and the elapsed time; on narrow terminals that sentence replaces "working…" in the footer. In code mode the model is asked to start each tool step with one short sentence saying what it is doing.

- TUI: an MCP connector writing to stderr (the demo server's "dataset ready" line) no longer corrupts the screen with duplicated rows; its output is kept and shown only if it fails. Long tool rows wrap inside the work rail, dialogs get a clear margin, `todowrite` no longer repeats the plan in the conversation, the settings menu reads "no key", "manual" and "1 endpoint" in the UI language, question prompts give the real option count, and wrapped lines are cached instead of re-wrapped on every repaint.

- `gregal update` works on Windows: untracked files no longer block it, it rebuilds when the installed binary is older than the code even if the repository is up to date, and it moves the running .exe aside (kept as `.abans`) instead of overwriting it, which Windows refuses.

## v1.17.1 - 2026-10-26 - Cerca web amb Exa

- Web search that agents can actually use: `web_search` asks Exa first (its public MCP service, no account needed; results carry the page text) together with your own SearXNG, and only falls back to DuckDuckGo and Bing when those find nothing. An engine that blocks (captcha, 403/429, Exa's free limit) is paused for 15 minutes to 2 hours instead of being hammered, and when none is left the agent is told not to retry. Unrelated Bing results are dropped. `EXA_API_KEY` (or an `exa` key in auth.yaml) lifts Exa's daily limit.
- `web_fetch` reads pages that block agents (Stack Overflow, Medium) from Exa's copy, ignores empty Wayback snapshots, only tries Firecrawl when `FIRECRAWL_URL` is set, and tells the agent plainly when a site rejects bots so it stops retrying with `web_fetch` or the browser.

## v1.17.0 - 2026-10-26 - Vents més ràpids, xat endreçat i TUI més segur

- TUI: a tool-approval dialog that just opened ignores Enter and the approve letters for a moment, so text you were typing can no longer approve a tool by accident. The resume picker hides Winds conversations (resuming them in the TUI damaged them), lists conversations whose folder is gone at the bottom (picking one explains instead of failing), shows "title · project · date · messages", filters accented letters and pages with PgUp/PgDn/Home/End. Ctrl+C with nothing running asks for a second press and keeps your draft. Long tool previews are cut without breaking characters, and prompt history follows GREGAL_DATA_DIR.
- Android Winds: list rows and chat headers show each specialist's trade tool, your own bubble is a soft tint instead of solid white, and the Scheduled view shows dates in the app's language, says when a look is overdue and skips winds that no longer exist.
- Desktop Winds: the navigation uses line icons instead of Unicode glyphs, and the Work list shows who worked on each task, its status, project, date and the files it produced.
- A new chat tab without messages is labelled "New · <project>" instead of its internal id.
- Chat sidebar: a project shows its six latest conversations with "Show more"; conversations and projects whose folder no longer exists are grouped apart (with an explanation instead of an error, and a way to delete them); same-named projects show their parent folder. The chat is denser by default: 14 px text, ~30 px sidebar rows, a lower top bar and composer, smaller hero, and message actions that no longer reserve a tall strip under every reply. Size and density preferences still apply.
- Faster Winds replies: a group answer usually comes from one wind (two at most) instead of up to three in a row; naming a wind ("Ponent, …") skips the step that picks who answers; that step is a short deterministic call; group turns send a shorter recent history; and wind tasks no longer waste steps on shell commands the review blocks or on browser screenshots. The server log now shows how long each turn spent choosing, thinking and using tools.
- Every wind knows its own name from the first line of its instructions, in one-to-one chats, groups and watch messages, and never calls the person by a wind's name. Without accounts the user is no longer called "local": the wind asks for their name instead.

## v1.16.0 - 2026-10-26 - Vents amb gràfics, imatges i wiki

- Winds wiki: a summary now has its own title and one-line description, keeps a closing chart intact, follows the conversation's language and updates the same page when the conversation is summarized again (with the previous version as context) instead of piling up copies. Pages list newest first and say who wrote them. On desktop, an open conversation has a "Save to wiki" action and pages open in a wider reader with their charts and images.
- One chart format everywhere: ```chart and ```gregal-plot draw the same chart on desktop (now also inside Winds and the wiki) and on Android, which maps area, doughnut and horizontal-bar charts and shows values above bars with readable labels. Winds are told to add a small chart when real numbers compare or change.
- Image search works without SearXNG: winds fall back to Wikimedia Commons (freely licensed photos, light thumbnails, link to the file page).

- Keep group replies in Winds conversations: each wind's finished answer is saved and shown at once, a slow wind has its own time limit instead of sharing three minutes with the whole round, and a wind that cannot answer no longer erases the others. Errors are explained in plain words.
- Format group replies while they stream (bold, tables, images) instead of showing raw markdown until the end, and keep images a wind shows inside a bounded frame on desktop.
- Android Vents: images in a conversation are shown whole (tall pictures are no longer cropped), without blank bands around them, with a caption naming what they are and where they come from. A tap opens them full screen with pinch zoom and a link to the source.

- Summon a crew for a task, on desktop and Android. Gregal reuses the winds that already know the subject (including ones summoned before, with their memory and knowledge) and proposes new specialists only for what is missing, each with its own name, trade, playful persona and a colour far from the existing ones. Once summoned, the crew discusses the design in a group conversation (you can join in), then one builds and another reviews, all on the server so closing the app does not stop it. The closing message lists the files written and says plainly when the review asks for changes.
- Android Vents preview 1.17.0 (103): messaging-first home with one mascot strip, searchable conversations, compact shared chat headers/composer and quiet flat bubbles. Mascots use matte silhouettes and simple eyes; the visual editor puts shape/color first while preserving personality, memory and knowledge. No voice features or production service changes.

- Android: a calmer, more organised app. The drawer is grouped (crew, agent, automate, tools) with the connection and project at the top and one primary «New session» action. The Winds home shows the whole crew by squad on swipeable shelves above the conversations, with management as a header action. Conversations get readable titles and a face or icon per kind. Work, Preferences and empty states use the same cards, section labels and illustrations, and the companion bubble moved left so it no longer covers screen actions.
- Center Winds dialogs (profile, new wind, routines and library) instead of pinning them to the top-left corner.
- Stop repeating the speaker's name at the start of group replies in Winds conversations.
- Make Winds work activity readable: wind names instead of flow seats, a recognisable file, pattern or command instead of raw tool arguments, and no raw tool output. Saved tasks remember who filled each seat.
- Lead finished Winds work with the deliverable and the builder's summary; the reviewer's verdict is folded underneath, and a finished task opens at the top.
- Show the Winds collaboration example only before the first conversation or task, with an everyday example that matches each specialist's role.
- On phones, the Winds bar replaces the app rail; the menu opens the rail and Winds navigation together and closes after choosing a destination.
- Give every squad specialist a recognisable mascot with the tool of their trade (bag, book, headphones, magnifier, laptop, shield, hard hat…) and its own colour and expression, on the web and on Android. Personal winds keep their chosen face.
- Animate wind faces only from observed state: breathing and blinking at rest; thinking, searching, reading, writing, working, discussing, done and needs-attention each with a small badge, in chats, group conversations and live tasks. Reduced-motion preferences turn the motion off.
- Show when a wind has something new to tell you (a reminder or a watched topic) until you open its chat, on the web and on Android.
- Android: live chat phases drive the faces, the crew grid names the state in words, and mascots no longer breathe or blink in unison.
- Show the right specialist's face in live task rows when names repeat across squads.
- Fire reminders and scheduled jobs at their time instead of up to a minute early.
- Keep the web test suite away from the real jobs store and recent workspaces list.

## v1.15.1 - 2026-10-23 - Polish Winds conversations and live responses

- Polish the Winds conversation composer: use centered vector send/stop icons, an enabled stop control that cancels chat requests, and a more compact input area.
- Show waiting, search activity and streamed replies beside the responding wind inside the conversation. Remove the detached thinking footer, preserve drafts after stopping, and respect reduced-motion preferences.
- Check pending-state layout and actual stream cancellation on desktop and mobile, including both interface languages and transitions from speculative tokens to tool activity.

## v1.15.0 - 2026-10-23 - A shared home for Winds, conversations and projects

- Redesign Winds as a shared workspace with complementary Conversations and Projects, a calm responsive interface, a compact in-chat model selector and folder-based project threads.
- Add ready-to-use everyday, data science and software/security squads with 16 defined specialists. Route common tasks locally and bind each participant to its own persona, memory and knowledge.
- Expose separate editable Memory and Knowledge, document import, a recoverable library, export and selective assignment between winds. Archiving preserves information and identity; transfers keep a previous copy and reject conflicting documents.
- Persist delegated work and its public progress, connect results to their conversation and folder, and open the actual HTML deliverable with its local CSS and JavaScript in the isolated preview.
- Add daily research routines that use the responsible wind's current information, with pause/resume and result history. Preserve ownership of private routine history after deletion. The local scheduler requires Gregal to remain open.

## v1.14.13 - 2026-10-23 - Start Winds with one request

- Start Winds with a request and one click: choose helpers and review automatically, prepare a starter crew on first use, and keep manual options collapsed. Put the composer first, show the project folder, and make character cards and routines more compact.

## v1.14.12 - 2026-10-23 - Show Winds progress and open website deliverables

- Show live tool activity and automatic reviews while Winds work, and open a successfully created HTML file from the project as the result preview.

## v1.14.11 - 2026-10-23 - Let Winds finish tasks autonomously

- Let Winds run tasks without pausing for tool approvals: project-local file changes are authorized directly, and other approval requests go through an automatic reviewer. Explicitly denied tools remain blocked; uncertain actions are refused so the wind can try another approach.
- Guide the builder to use scoped file tools instead of shell redirection and runtime probes when editing project files.

## v1.14.10 - 2026-10-23 - Allow Winds to edit project files

- Let Winds write and edit project files inside the selected workspace without per-file permission prompts, while preserving explicit deny rules and path-specific approval rules.
- Guide the builder to use scoped file tools for project edits; shell commands and operations outside the workspace still require approval.

## v1.14.9 - 2026-10-23 - Keep Wind tasks in their workspace

- Keep Winds tasks on the Winds workspace while automatic session polling reports activity or completion. Background session refreshes no longer navigate to an empty main chat; explicit tab selection still opens the selected chat.
- Add browser coverage that starts the actual Wind runner with a controlled event stream and checks the workspace during busy and completion polls.

## v1.14.8 - 2026-10-23 - Keep the app shell fixed when opening Winds

- Fix selecting a Wind scrolling the entire app document upward, which hid the navigation and tabs and left a blank strip below the sidebar. Keep the outer document stationary and scroll only the Winds panel after its history loads.
- Add a browser regression check for empty conversations, long histories, and wind profiles that verifies the document, sidebar, and tab strip stay at their original position.

## v1.14.7 - 2026-10-23 - Reset Winds scroll after navigation

- Reset the Winds sidebar after the conversation list has been hidden and the wind roster is visible, so the browser applies the new scroll range before positioning the list.

## v1.14.6 - 2026-10-23 - Keep the Winds sidebar aligned

- Reset the shared sidebar scroll position when entering Winds so the shorter wind roster starts at its heading instead of inheriting a conversation-list offset.

## v1.14.5 - 2026-10-23 - Keep the Winds view in place

- Keep the Winds conversation section heading visible when opening a wind from the contextual sidebar, avoiding a jump that clipped the heading.

## v1.14.4 - 2026-10-23 - Readable wind conversations

- Center wind conversations in a narrower reading column and cap message width for easier reading on wide desktop windows.

## v1.14.3 - 2026-10-23 - A quieter sidebar

- The sidebar now uses one scrollable region for projects and conversations. Its bright nested scrollbar is hidden while wheel and trackpad scrolling remain available.


## v1.14.2 - 2026-10-23 - Winds that stay in context

- Winds now configure and save scheduled routines in a dialog without leaving the Winds workspace. The Winds surface follows the selected theme, and project names in the sidebar have a folder icon.


## v1.14.1 - 2026-10-23 - A calmer sidebar and compact composer

- Refined the desktop sidebar into a continuous surface with separate Projects and Conversations sections. Open a folder using the Projects + button; start project conversations with their own working directory, including folders with no saved history.
- Kept the model selector, permission lock, attachments and send action on a single composer row. Moved work modes and planning into the advanced options popover, with keyboard and mobile support.


## v1.14.0 - 2026-10-23 - A warmer workspace for the Winds

- Split desktop navigation into a permanent app rail and a collapsible
  project/conversation sidebar. Winds show their own context list. Move
  secondary destinations into More and keep help/settings on the rail.
  Files, changes, terminal, browser and knowledge open beside the chat.
  Move the model picker into the composer and keep its popup in the viewport.

- Keep Wind task results mounted during live activity, preserving focus,
  selection, open sections and output scroll position. Reuse unchanged wind
  cards and participant options. Add Ctrl/Cmd+Enter to start a task and a
  direct shortcut back to the current work.

- Refine the Winds desk with an editorial heading, warmer surfaces, expressive
  character portraits, a visible owner selection, and a quieter routine rail.
  Improve task hierarchy across desktop, dark mode and narrow screens.

- Winds follow the selected English/Catalan language across the work desk,
  conversations, profiles, character presets, forms, examples and status
  messages. Switching language updates open UI without changing user drafts,
  saved names, memories or conversation content.

- Winds now have a desktop work desk with pastel character cards, concrete
  task briefs, a read-only research mode, and an optional second wind to review
  and request one revision. Work uses the real team runner and project
  permission policy, with live states, inline approvals and result previews.
  Selected winds contribute their saved context. A routine shortcut prepares
  the existing scheduler form without saving or starting it automatically.
  New character presets offer research, coding, review and organisation roles;
  existing profiles and conversations are preserved.

- Desktop/web: keep help and preferences visible while More is expanded and
  in the compact sidebar. Navigation and conversation history scroll together;
  Winds have a direct entry. Desktop updates show a persistent sidebar notice
  while available, downloading, or ready to install.

## v1.13.1 - 2026-10-23 - CI estable i aturada neta

- **Stable CI and clean shutdown:** the data races that made the `-race` job
  flaky are gone — background learning and reminder work now settles before a
  test restores its hooks, and the Telegram typing indicator no longer reads a
  context the turn rewrites afterwards. The bot also waits for in-flight
  updates before exiting (bounded to 10 s), so stopping it never leaves a
  half-written state file behind.
- **No more Windows timeouts:** the huge-output guard is exercised with one
  `head -c 20MB` instead of twenty thousand forks (0.03 s instead of 46 s, and
  it no longer dies at the 60 s limit on the Windows runner).

## v1.13.0 - 2026-10-23 - Vents, gràfics al xat i un bot més sòlid

- **Vents (company mode), on the web and on the phone:** a chat with one wind
  or with a whole `rotllana`, each with its own voice, memory and knowledge.
  Rename or delete chats from the list, and a wind that speaks unprompted sends
  a local notification. On Android it is a first-class section; on the web it
  sits in the sidebar as a secondary view.
- **Plots in the chat:** `gregal-plot` data blocks render as real charts — line,
  bar, scatter and the other types — in the web chat and natively on Android,
  inside a card that can be expanded or collapsed.
- **Winds stay quiet:** faces rest by default and only move when the wind is
  happy, speaking, or when you press it. No continuous animated bots.
- Android 0.11: vents as a main screen, chart cards, per-wind profiles and
  names, and the same backend and updater as the desktop build.

- Updater: check-only remains read-only with force enabled; force rebuild
  no longer bypasses the dirty-tree guard.
- Telegram: learn provider context windows at startup and avoid inheriting a
  different model's context window when selecting an override. Keep role
  think/fallback settings and honor the explicit same-model configured cap.
- Router: a default unpinned chat role can escalate heavy coding tasks.

- Reliability: reject destructive self-service systemctl commands before
  permission overrides and before foreground/background shell execution.
  Parse compound commands and static shell wrappers; this is a command guard,
  not a sandbox for arbitrary scripts. The built-in updater also refuses to
  restart its own cgroup unit and requires an external restart.
- Telegram: release and persist short no-model turns, retain the motor's
  compacted history and tool transcript, honor configured model-step timeouts,
  and run the heartbeat independently of blocked model/tool calls.
- Telegram: make sanitized-empty responses visible, deduplicate terminal
  errors and preserve their full diagnostics in the local log.
- Add deterministic reliability regressions and an opt-in real-Qwen Telegram
  driver test with isolated sessions and a local delivery sink.

- Telegram: hide the live tool-activity message by default. Tool calls,
  failures and retries accumulate in a silent per-turn trace; the chat only
  shows the typing indicator, the answer, and the one-line summary. The new
  /eines (alias /tools) command prints the full trace of the last turn (sent
  as a file when it does not fit one message). The summary line now shows a
  ✗ count when tools failed and mentions /eines whenever tools ran.
- Telegram: the bot no longer asks for permission dialogs (Permet/Sempre/Denega)
  on every «ask» tool call in autonomous mode. Who enters autonomous mode is
  already gated by `mayRunUnattended`, and hard denials (sudo, `rm -rf /`,
  download→execute) still block before any approval. Mode `code` keeps the
  interactive approval dialog exactly as before. `AutoAprova` is now decided
  by each frontend; the motor no longer special-cases autonomous mode.

## v1.12.4 - 2026-10-19 - Session web views and continuity

- **Web views belong to their session:** Preview has page tabs, keeps loaded
  frames and page input when switching projects, and restores saved tab addresses
  after a page reload. Background preview requests update their owning session.
  The desktop agent browser also keeps a separate webview and control channel
  per session; navigating, releasing or closing one does not affect another.

- **Reliable session navigation:** restore cached conversation nodes and scroll
  positions immediately, retain background run events, and ignore stale responses
  during rapid tab changes. Reconnect to existing runs after a page reload or
  event-stream interruption without submitting or cancelling work. Conversation
  loading returns the full available transcript and seeks directly to the active
  run's events, without waiting for Git queries. Fix welcome content intercepting
  tab clicks and stale working badges in the conversation sidebar.

## v1.12.3 - 2026-10-19 - Interrupted turn recovery

- **Interrupted turn recovery:** save the accepted task before model or tool
  work starts, then restore the durable assistant and tool-event transcript
  when a backend interruption ends the run. Unfinished tools are marked for
  review and are never replayed automatically. Long event histories are
  searched from the run's indexed starting point.
- **VS Code localization:** keep extension-manifest labels separate from
  runtime messages so local-backend status and setup are translated correctly
  in Catalan and English.

## v1.12.2 - 2026-10-19 - Session continuity and live status
- **Session continuity and status:** reopening a saved conversation returns to its
  existing live session and restores the earlier transcript, including tool
  activity. The session list shows which work is active or needs input, and
  closing a busy session clearly confirms that its task will stop. Background
  agent events and attention requests remain associated with the right session.
## v1.12.1 - 2026-10-19 - Specialist skills and smarter suggestions

- **Specialist skills:** choose optional skills in Agent settings. Gregal keeps
  short routing descriptions in the prompt and opens the full skill only when
  the task calls for it. After a successful task, it may suggest a reviewable
  project or personal skill when it finds a concrete reusable workflow; it
  saves nothing without the user's agreement.
- **VS Code 0.6.0:** add optional inline completions through a dedicated,
  cancellable, tool-free backend endpoint, plus diagnostic quick fixes to ask
  Gregal to edit or explain the affected code.
- **Standalone VS Code setup for Windows:** release a single executable that
  installs the extension and backend without PowerShell, then starts the server.
- **VS Code 0.5.0:** restore saved conversations from the backend with their
  project context, and review Git changes by staging or discarding selected
  lines directly in VS Code's diff editor.
- **VS Code 0.4.0:** add a themed sidebar conversation with explicit editor
  context, Code/Chat/Inspect modes, live tools and subagents, native decisions,
  cancellation and Source Control access. Isolate default sessions by project,
  keep run routing immutable, store tokens in SecretStorage, and harden durable
  events and legacy streaming. Add strict type checking and client regressions.
- **Scheduled jobs run on the phone with the app closed** (Android 0.11.0).
  A job such as "every day at 8:00, summarise today's tech news" now fires
  from a system alarm, also after a reboot and while the phone is in Doze;
  the app starts its backend just for the run and shows the result as a
  notification that opens the run. Activity has templates for news
  summaries, a time picker, and a card that says when to allow exact alarms
  or notifications and when to lift battery restrictions. `/api/jobs` now
  includes `next_due_at`, and `/api/jobs/run` accepts `scheduled: true` for
  an external scheduler (`GREGAL_JOBS_SCHEDULER=external`). See
  `docs/mobile.md`.

## v1.12.0 - 2026-10-18 - Goal loop, MCP import, permission globs

- **The model picks `lsp` on its own.** When a language server is available,
  the mode rules now say when to prefer `lsp` over grep (uses of one symbol,
  definition, type, rename across files), and the read-only explorer
  subagent has the tool too. Measurements in
  `docs/research/next-improvements.md` section 8.9.
- **`gregal --goal <id|last|"text">`** runs a goal in rounds until an
  independent verifier confirms it with evidence (files, diff, check
  output), or stops on a clear limit (`--goal-rounds`, `--max-steps`,
  `--goal-minutes`, `--goal-cost`, or no change between rounds) with a
  partial summary. Reuses `--verify`, the `reviewer` role and autonomous
  checks. Exit code 3 when the goal is not met.
- **`gregal mcp import`** and `/mcp import` read the MCP servers already set
  up in Claude Code, Codex and opencode, show what would be added and write
  only after you confirm. Secrets are masked in everything it prints.
- **Permission patterns and per-subagent permissions.** `permissions.tools`
  entries (or `permissions.rules`) can be maps of globs, such as
  `bash: {"git *": ask, "git status*": allow}` or `edit: {"*.env": deny}`,
  and `permissions.subagents.<name>` changes them for one subagent. Hard
  denials, read-only modes and the rule that autonomous mode never asks are
  unchanged; an `allow` pattern never lets through a compound or redirecting
  shell command. See the manual.

## v1.11.0 - 2026-10-17 - Gregal on the phone without a computer, LSP and a live model catalog

- The Android download is smaller: each phone now gets an APK with only its
  own backend (about 27 MB instead of 42 MB), and in-app updates pick the
  right one for the phone. The universal APK is still attached for anyone
  who needs it.
- **Gregal works on the phone without a computer.** The Android app (0.10.0)
  now carries the same Go backend as the desktop app and runs it on the
  device by default ("This device"): your conversations, workspace and keys
  stay on the phone, and turns, retries and partial answers behave as on
  desktop. Connecting to `gregal --serve` on another computer is still
  there behind "Switch server", and each server keeps its own
  conversations. On the phone, tools that need a computer (`bash`,
  `browser`, `git_commit`, `gh_pr_create`) are denied by default. See
  `docs/mobile.md`.
- The app no longer hangs or loses work when Android kills it. The backend
  stops with the app instead of being left running, starts again when you
  reopen it, and the app goes back to the conversation you were in. If a
  turn was cut off, the app says so instead of waiting forever.
- When the agent needs your approval or an answer while the app is in the
  background, a notification tells you.
- Android, first run on the device: a "Connect a model" card asks for a
  provider and an API key before the first message, instead of the first
  turn ending in a raw 401. Preferences show which server you are on and let
  you change the provider or the key.
- Android polish from a QA pass on an emulator:
  - Stopping a turn no longer shows a red error.
  - Approvals show real line breaks.
  - Conversation times are right ("1 min ago", not "2 h ago").
  - Resumed conversations no longer show internal notes such as "[This
    request did not finish…]".
  - The drawer scrolls and the top bar and composer fit with large system
    fonts.
  - On tablets the chat keeps a readable width.
  - The GitHub dialog shows all four actions, and GitHub is hidden in
    device mode, where the `gh` CLI does not exist.
  - Local model servers (Ollama, LM Studio, llama.cpp) no longer say "API
    key missing".
  - You get a notification when you leave the app while an approval is
    pending.
- The backend on Android uses the phone's time zone (Go always used UTC
  there), and the greeting no longer promises to run commands on a phone.
- `gregal --serve --lifeline` exits cleanly when stdin closes, for apps that
  run the server as a child process. `SIGTERM` now cancels running turns
  and releases the lock before exiting.
- When the server starts, turns that a previous process left half done are
  marked as failed, so clients that follow them stop waiting.
- The server starts again after a crash even if its old PID now belongs to
  another program. A stale `service.lock` used to block it until it was
  deleted by hand.
- The event log can be read again after an event over 64 KiB. Before, one
  such event broke every later read.
- `/api/sessions` marks as `current` the conversation of the session that
  asks, not the desktop's main tab.
- `GREGAL_PERSIST_KEYS=1` saves API keys typed in the web UI or the app to
  the key store (`auth.yaml`), as the TUI already did, instead of keeping
  them in memory only.
- **Language servers: the `lsp` tool.** When `gopls`, pyright,
  `typescript-language-server`, `rust-analyzer` or `clangd` is installed,
  the agent can:
  - jump to a symbol's definition;
  - list every reference across the project;
  - read the type and docs of a symbol (hover);
  - get a file's errors and warnings;
  - rename a symbol in every file in one step, without touching strings,
    comments or unrelated names with the same text.

  A rename can be undone and asks for approval like any edit. Nothing is
  downloaded. Set `lsp.mode: off` to remove the tool, or `lsp.servers` to add
  a server ([docs/manual.md](docs/manual.md#language-servers-lsp-tool)).
- **Model catalog.** Context windows, prices and capabilities of remote
  models now come from [models.dev](https://models.dev), cached for a day.
  Models whose provider does not report a window get the right one: for
  example, deepseek-v4.1-flash on opencode zen is 1M instead of 128K. The
  estimated cost shows without setting prices. Set `models_catalog: off` to
  disable it.
- `write` no longer replaces an existing file the agent has not read, or one
  that changed since it read it. The agent has to read the file first, or
  use `edit`. New files are not affected.
- `gregal -p` works like `claude -p`, `codex exec` and `opencode run` in
  scripts and CI ([docs/manual.md](docs/manual.md#non-interactive-runs--p)).
  Details in [docs/research/next-improvements.md](docs/research/next-improvements.md#7-segona-ronda-v1102).
  - Every run is saved as a session, in the same list as the TUI and web
    ones. `-c` continues the latest session of the folder, so "now do it"
    builds on what the previous run found instead of starting over.
    `--resume <name>` continues a given session, and `--no-session` skips
    saving.
  - Piped input is added to the task: `git diff | gregal -p "review this"`.
    `-p -` reads the whole task from stdin.
  - `--model provider/model` picks the model for one run.
  - `--output stream-json` prints one JSON line per step, tool call, result
    and warning while the run goes, then the final result.
- The agent can test the server it starts again. Its usual wait loop
  (`for …; do code=$(curl … http://127.0.0.1:…); if [ "$code" = 200 ] …`)
  was denied. In 3 of 9 runs the agent then gave up without testing
  anything and left the server running. Shell keywords such as `do`, `then`
  and `if` no longer make every following word count as a command.
- `bash_output` can wait: `wait` (seconds, up to 300) returns when the
  background process finishes, and `until` returns as soon as a line
  contains a text such as "Listening on". The agent no longer needs
  `sleep 90` in one step and a read in the next.
- Cheaper questions about large projects
  ([docs/research/explore.md](docs/research/explore.md)). On five questions
  about Gregal's own repository (two runs each), input tokens fell from
  294k to 65k per question, time from 53 s to 29 s and the coordinator's
  steps from 14 to 2, with citations at least as accurate as before.
  - In inspect mode, a question about a project of 40 files or more starts
    with an **explorer**: a read-only subagent with only `read`, `grep`,
    `glob` and `symbols`, the project map and up to 8 steps, that reports
    the answer with `path:line` citations. The coordinator answers from the
    report instead of repeating the search, and after two steps of its own
    reads it is reminded to answer. Runs in `gregal -p` and the web/desktop
    app; `agent.scout: off` disables it, and a user-defined `explorer`
    subagent replaces it.
  - `grep` also understands the regular expressions models write (`a|b`,
    `Decide\(`, `^func`), escaped text and gofmt-aligned spaces: before,
    about a quarter of the searches in those questions found nothing for
    that reason. `grep` and `glob` paths are relative to the project, and
    a match in a very long line (minified files) shows the part around the
    match instead of the whole line.
  - `gregal -p --output json` reports `timings` again (they were always
    zero), plus `interrupted`, the bench counters and the new `explorer`,
    `explorer_report` and `timings.explore_ms`.

## v1.10.2 - 2026-10-17 - Empty replies are retried and the recap works again

- An empty reply from the model (a stream the provider closes with nothing,
  `finish_reason ""`) no longer stops a task halfway with a partial answer.
  The same request is sent again up to three times (2, 4 and 8 s apart, shown
  in the status line) before giving up. A model that answers with a tool call
  where no tools are offered is not retried.
- Recap and side questions (`/recap`, `/btw`, memory tidy) use the model
  you are working with, with the chat role as fallback. They used the chat
  role only, so when the provider stopped serving that model ("Model is
  unavailable") the recap failed every time. When they fail, the card now
  says why instead of just "The recap failed".

## v1.10.1 - 2026-10-17 - Tolerant tool arguments, smarter shell guard and project facts

- Fewer wasted steps from small mismatches
  ([docs/research/next-improvements.md](docs/research/next-improvements.md)).
  On the bench: 24/24 passing (was 20/24), no failed edits (was 2 of 33).
  - Tool arguments named the way other harnesses name them (`old`/`new` in
    `edit`, `file_path`, `filePath`, `oldString`, `cmd`…) are mapped to
    Gregal's names instead of failing, also inside `patch` edits and with
    Anthropic and OpenAI Responses providers. `edit` gains `replace_all`,
    and an empty `old_string` now says it is missing.
  - Hard-deny rules match the program a command runs, not words in its
    arguments: `git log --format '%h'`, `grep -rn curl .` or `clang-format`
    are no longer blocked. Code passed as a string (`bash -c`, `python -c`,
    `eval`, heredocs) is still checked as before. `curl` and `wget` to
    `localhost`, `127.x` or `[::1]` ask for permission like any other
    command instead of always being denied, so the agent can test the
    server it is building. They stay denied for other hosts, with a proxy,
    or when piped into a shell.
  - The project map tells the agent when the folder is not a git repository
    and when files use CRLF line endings, so it stops running `git status`
    there and stops chasing `gofmt -l` output caused by Windows line
    endings.
  - Bench task t8 can pass now: its assert skips the test that needs an
    external service and checks that the answer reports that it still fails.

## v1.10.0 - 2026-10-16 - Brandings, parallel subagents, faster turns and first-class local models

- Subagents work in parallel, and the Agents view shows it. A task that
  names several independent areas (a "(1) … (2) …" list, numbered or
  bulleted lines, paths in different folders, or "the TUI, the web server
  and the Telegram bot") now starts with one researcher per area, up to 3 at
  the same time, instead of a single scout; the coordinator gets their briefs
  grouped by area. The coordinator prompt and the `delegate` tool now ask to
  send independent investigations together in one call. Limits: 4 subagents
  at once per turn and 8 per process; children over the limit show as
  **Queued** instead of being invisible, and their 8-minute clock starts
  when they begin working. Subagents on a local server (Ollama, llama.cpp,
  LM Studio, localhost) run one at a time; `agent.parallel_subagents` sets
  the limit by hand. The live room seats parallel researchers side by side
  with a "3 at once" pill; each child card has a bar on the turn's time axis
  so overlapping work is visible, and the heading keeps "up to N at once"
  after they finish.
- Agents view fixes: the room no longer collapses into a narrow strip when
  the content area is under ~920px wide (the layout dropped the room's grid
  area); child cards show their area or task instead of the scout's whole
  instructions, the reason a child failed, and the current tool only while
  it works; counts use singular forms ("1 child agent"); the turn history
  collapses repeated tools ("grep ×3"); static labels follow a language
  switch; the step strip keeps its button semantics for screen readers and
  the role panel no longer re-announces itself on every poll; the canvas
  repaints at 15 fps when nothing is moving.
- Faster turns ([docs/research/speed.md](docs/research/speed.md)). On the
  bench (8 tasks × 4 runs, deepseek-v4.1-flash through zen, Windows) a
  headless task takes 12.3 s instead of 16.5 s (median; mean 17.9 s instead
  of 20.6 s), with the same pass rate. On the web, a task in a small project makes its first tool call
  about 2-3 s after it starts instead of 18-45 s.
  - Python output is UTF-8 on Windows (`PYTHONIOENCODING=utf-8`
    for `bash` and `bash_background`), and output that is not valid UTF-8 is
    decoded as cp1252 instead of turning into `�`. The model used to see
    `TOT B�`, distrust it and run the tests again: a whole extra step in 9
    of 32 runs. `PYTHONUTF8` is not set, so `open()` keeps its usual default.
  - The turn-start researcher (scout) no longer runs in projects with fewer
    than 40 files, where the project map already lists every file. There it
    cost 17-43 s before the first step and saved the coordinator no work.
    `agent.scout: always` keeps the old behaviour.
  - The git checkpoint taken before a shell command that may write costs
    ~400 ms instead of ~700 ms (~180 ms instead of ~310 ms when nothing
    changed): the repository root and index path are remembered, and old
    checkpoint refs are only pruned when there are more than
    `git.checkpoint_keep`.
  - A remote provider's `/models` probe is remembered for a day in
    `<data>/windows.json`. Each `gregal -p` no longer waits 0.4-0.7 s for it,
    and providers that do not report a window (zen, OpenAI) are no longer
    probed every ten minutes. Local servers are still probed every time.
  - At the start of a turn the git checkpoint, the project map and the window
    probe run at the same time (web, terminal, Telegram). Chat turns on the
    web no longer build a map that is then thrown away.
  - The web runs the automatic verifier (`verify.mode` auto/both/strict) only
    after turns that changed something, as the terminal already did. A plain
    question used to cost one more model call before the turn could end.
  - `gregal -p --output json` reports `timings` (setup, window probe, map,
    model, tools, engine, compaction, extension, synthesis and retry waits,
    in ms), and each `trace` entry has the call's `ms`. Eval logs carry both.

- Autonomous mode never asks for permission: it decides and does everything
  on its own, including what used to wait for a person (writing outside the
  folder, destructive git, global installs, MCP services, commits and pull
  requests). Only what is forbidden stays blocked: commands the classifier
  denies (`sudo`, piping downloads into a shell, formatting disks…) and `deny`
  rules in `permissions.tools`. To keep it away from something, set it to
  `deny`. Autonomous is back as a button next to Ask and Act in the web
  composer; it had been tucked away in the ⋯ menu.
- Brandings: your own colours, fonts and logo for the whole app (web,
  desktop, terminal) and for the documents Gregal generates
  ([docs/branding.md](docs/branding.md)). Drop a `.gregal-brand.json` file
  on Preferences → Brandings to see a card with its colour swatches, fonts,
  logo and a preview of the app; it is installed only if you accept, and a
  newer version of an installed branding shows as an update. You can also
  create one from scratch with colour pickers, font menus and a logo upload,
  and export it to share. The active branding drives Word headers (logo),
  PowerPoint masters (logo on every slide), Excel colours, HTML exports and
  chart colours. It also appears in the terminal's `/theme` menu.

- Local models get first-class providers ([docs/local-models.md](docs/local-models.md)).
  `type: ollama` uses Ollama's native `/api/chat` with a fixed `num_ctx`, so
  Ollama no longer silently drops the system prompt and tools at its 2-4k
  default. The value is chosen once per model: the config's `num_ctx`, the
  context the model is already loaded with, or 32k. It also sends
  `keep_alive: 30m` and checks `/api/show` for tool support. `type: llamacpp`
  sends `cache_prompt: true` and pins the session to one `id_slot`, with side
  calls on another slot. It reads `timings`, so `cache_n` shows up as cached
  tokens. Context windows for llama.cpp, Ollama and LM Studio now come from
  what the server allocated (`/props`, `num_ctx`, `/api/v0/models`) rather
  than the training context. New configs and the provider catalog set these
  types; existing configs are unchanged.
- `gregal doctor` checks local servers. It warns about an Ollama provider
  without `type: ollama` or with less than 16k of context, a model without
  tool support, llama.cpp `--context-shift`, a chat template that falls back
  to the Generic tool format, and a missing `type: llamacpp`. It also
  suggests `--cache-reuse 256`, `-ctk q8_0 -ctv q8_0` and
  `--spec-type ngram-mod`.
- **Smarter project map, best-of and Python checks.**
  - The project map now follows references: files that define what the
    relevant files use (a type, a function they call) are ranked up with a
    personalised PageRank over a reference graph, as in Aider's repo map,
    even when they share no words with the task.
  - Best-of-N picks its winner the way Agentless and CodeMonkeys do: the tests
    each attempt wrote are run against the other attempts (cross-tests) and
    attempts that converge on the same patch get votes. `--best-of-apply`
    applies the recommended attempt without asking.
  - After editing Python, type errors from pyright (or mypy) are reported in
    the same step when either is installed, like an editor's language server.
- **Better results with local and small models.**
  - Tool calls that a model writes as text (Hermes/Qwen2.5 `<tool_call>{…}`,
    Qwen3-Coder `<function=…><parameter=…>`, or a bare JSON call) are now
    turned into real tool calls instead of being refused and re-asked, which
    cost a whole extra turn (and prefill) on local servers. Only tools offered
    in that request are accepted, and the calls go through the same policy and
    approvals as any other. Malformed arguments are repaired when the schema
    makes the intent clear (trailing commas, `"20"` for an integer, `"false"`
    for a boolean, an object passed as a string).
  - Requests to local servers (llama.cpp, Ollama, LM Studio, vLLM) carry the
    sampling the model card recommends for each family (Qwen3, Qwen3-Coder,
    Qwen2.5-Coder, DeepSeek, gpt-oss, GLM, Devstral, Mistral, Gemma, Llama…);
    a role's own temperature still wins, and a server that rejects the extra
    fields simply stops receiving them.
  - Small local models (14B or less, or a window under 32k) get a compact
    system prompt and only the core tools; set `prompt: full|compact` on a role
    to override. Chat and inspect modes no longer show write tools at all.
  - A reply stuck repeating the same paragraph is cut as soon as the loop is
    detected, instead of running to the token limit.
  - Code mode now asks to reproduce a bug before fixing it and to re-read the
    request before answering.
- **Office documents at the level of the best assistants.** Word, PowerPoint
  and Excel files are now built with real structure and checked visually:
  - Editing no longer corrupts real files. `office_edit replace` and
    `set_cell` used to rewrite the XML with Go's encoder, which broke the
    namespace prefixes, so Word and Excel could no longer open a document
    edited by Gregal. Edits now keep every prefix, keep each fragment's
    formatting, and an edit that would break the package is refused.
  - Word: markdown becomes Heading styles, real numbered and bullet lists,
    tables, quotes, code, images, table of contents and page breaks, with a
    cover, header and page numbers. New edits: insert, delete, comment,
    tracked changes (only the changed words are marked), accept changes,
    `{{marker}}` filling; text is also replaced in headers, footers and notes.
  - PowerPoint: a 16:9 theme with nine layouts, native charts, styled
    tables, speaker notes and five colour themes; templates (`.potx`) are
    reused with their layouts; slides can be added, duplicated, moved,
    deleted and filled shape by shape.
  - Excel moves to excelize: formulas, number formats, colour roles, frozen
    headers, tables, conditional formats, validation, comments, charts and a
    `recalc` that lists every formula error.
  - Templates: `.dotx`, `.potx` and `.xltx` (and corporate `.docx`/`.pptx`)
    keep their styles, headers, footers and colours.
  - New `office_render` tool: renders documents to images with LibreOffice
    (or Word/PowerPoint on Windows) plus automatic QA (overflow, overlaps,
    off-slide shapes, leftover sample text, formula errors). The agent renders
    and fixes before delivering; the web API gains `/api/office/render`.
  - Built-in skills `office-docx`, `office-pptx` and `office-xlsx` with the
    formatting and design rules.
- Running out of steps no longer throws the work away, on any surface (TUI,
  web/desktop, `-p`, Telegram) or mode (Plan, Ask/Act, Goal, Autonomous,
  Debug, subagents, #retro reviewers). A Plan request like "do a deep review
  of the project" used to end with only `Plan · error: límit de 10 passos
  exhaurit`. Now the agent is warned two steps before the limit. When it
  reaches the limit, it makes one last call with tools disabled and gives
  its best plan or findings and the next steps from what it has gathered.
  The answer is marked **partial**: a **PARTIAL PLAN** card with
  **Continue exploring** on the web and Telegram, and `[c]ontinue` in the
  terminal. Continuing resumes with a fresh budget and the conversation
  intact. Subagents and the scout return their partial answer marked
  `[PARTIAL…]` instead of an error.
- The same applies when a turn is cut short after it has already done work:
  a model timeout, a provider that stops answering, or a context that no
  longer fits. The turn ends with a summary instead of a bare error. If even
  that call fails, Gregal lists what was looked at and the model's last
  words. `-p` prints the partial answer, reports the error on stderr and
  still exits non-zero.
- Plan explorations get at least 25 steps (review requests read many
  files). The config template now sets `agent.max_steps: 40`, matching the
  built-in default, instead of 10.
- `edit` and `patch` tolerate the ways models usually miscopy a block.
  When the block is not in the file exactly, they try, in order: ignoring
  trailing spaces, relative indentation (spaces where the file has tabs, or
  the block copied one level up or down; the new text gets the file's
  indentation), trimmed lines, Unicode quotes, dashes and odd spaces, and
  finally the first and last lines with a similar middle. They also accept
  a block copied from `read` with its `12|` line numbers. The match must be
  unique and not much larger than the block. A non-exact match says which
  level it used. When nothing matches, the error shows the most similar
  fragment with line numbers and a similarity percentage.
- A non-exact edit is only applied to a file the agent has up to date: read,
  written or edited by it in this conversation, and unchanged since. If the
  user or another agent changed the file, the agent is asked to read it
  again. A block that is in the file exactly and only once is always
  applied.
- `edit` and `patch` return the diff of the change with numbered context, so
  the agent does not have to read the file again. Reading a range that was
  read a few tool calls ago and has not changed returns "sense canvis"
  instead of the whole text; asking again returns it in full.
- Long command output keeps the start and the end (60/40) instead of only
  the start, so compiler and test errors at the end are no longer lost. The
  full output is saved to `.gregal/out/` (git-ignored, cleaned after a day)
  and the agent is told where to read it. `read` of a large file now stops
  at a whole line and says which `offset` to continue from.
- Local models answer the next message much sooner. Earlier turns are no
  longer rewritten, so llama.cpp, Ollama and LM Studio can reuse their KV
  cache instead of processing the whole conversation again on every
  message (on a laptop that was tens of seconds before the first token).
  - The project map on a new turn only lists what changed since the
    previous one (files added or removed, and the new git status). Old
    maps are removed all at once, only when the conversation is compacted.
  - The compaction summary now goes in a marked `<compacted-summary>`
    message at the start of the conversation, not in the system prompt.
    Saved sessions are converted when they are opened.
  - The system prompt stays the same for the whole session (TUI, web and
    Telegram). If `AGENTS.md`, the project notes or the skills change in
    the middle of a session, the change is added to the next message.
- Making room in the context is cheaper and does not break the cache at
  every step. Old tool outputs are replaced in one block (all but the last
  10) with a note such as "output of `read foo.go` cleared; call the tool
  again if you need it", and enough are cleared that the next steps do not
  hit the limit again straight away. The model summary is only used when
  that is not enough, and it is now a handoff note: goal, done, pending,
  decisions, files and open errors. A tool call and its result are never
  separated.
- Context use is measured more accurately. Gregal compares its estimate
  with the prompt tokens the provider reports and learns the ratio for each
  model, including the size of the tool definitions. Compaction uses that
  estimate, so small local windows are neither overrun nor compacted too
  early.
- In long tasks the agent sees the current checklist again every 6 steps
  and after each compaction, at the end of the context.
- New optional `small` (or `fast`) role for side tasks. When it is
  configured, it writes the compaction summaries and the project-note
  suggestions and runs the pre-turn scout. If it fails, the main model does
  the work as before.

## v1.9.4 - 2026-10-16 - Team review, no lost replies and a faster terminal

- A reply cut off by the output token limit is no longer lost, on every
  surface (terminal, `-p`, web, Telegram). The partial text is kept and
  Gregal asks the model to continue, up to three times. A tool call whose
  arguments were cut off is never run: it is requested again with twice the
  `max_tokens` and a hint to split the work into smaller calls. Each step
  shows in the status line, and if the limit is still hit the reply ends
  with a note instead of disappearing.
- Terminal (TUI): with the mouse on, dragging over the conversation selects
  text with a visible highlight and copies it on release, and the wheel
  still scrolls. Shift+drag still uses the terminal's own selection. `/copy`
  and the selection now use the native clipboard on Windows and macOS.
- Terminal (TUI) opens at once: MCP servers connect in the background, their
  tools appear as each one connects and the status bar shows how many are
  still connecting. A slow or hung server no longer delays startup by up to
  30 seconds.
- An older `gregal` on PATH that didn't know `gregal mcp demo` opened a
  terminal UI instead, which started the demo connector again, and so on
  until memory ran out. Gregal now rejects unknown commands and never opens
  the terminal UI when it was started as an MCP server.
- #retro team review: when the retro opens, reviewers who did not do the
  work look at it in parallel with the summary, each from its own angle:
  Design (only when something visible changed), Code, QA (new: bugs, edge
  cases, missing tests), Product and Security. Each posts a verdict and up to
  three findings with severity, receipts and a fix that **Fix it** starts as
  a run; they appear as they finish. A "Team review" bar counts the findings
  and filters them by severity. Same on Android, which also gets **Fix it**.
- The coordinator's opening in #retro explains how the work was implemented
  (approach and key files).
- #retro judged a turn against the wrong task when another conversation was
  loaded: the task is now saved with the turn. `@all` gets a reply from every
  agent again (it was capped at three).

## v1.9.3 - 2026-10-15 - Aligned surfaces

- Same mode vocabulary everywhere: the terminal (TUI) and Telegram now say
  Ask/Act (Pregunta/Actua) like the web and the app, with Goal, Autonomous
  and Debug as special modes. `/mode` accepts the visible names in both
  languages (`act`, `ask`, `actua`, `pregunta`, `depuracio`…) as well as the
  old ids. The Telegram mode keyboard has Ask/Act on the first row.
- The terminal (TUI) is fully in English when the language is English: the
  session status screen, the activity timeline, tool summaries, approvals,
  provider setup, review and settings menus no longer show Catalan. The
  mode picker now also lists Debug and Autonomous, like the web.
- Office add-in re-themed with Gregal's light/dark palette (dark follows
  Office), the wind-gust mark in the header and new icons.
- The desktop "could not start" page uses the gust mark and the palette
  tokens.
- `docs/identitat.md` documents the brand (gust graphic, `≋` on text
  surfaces) and the mode vocabulary per surface.

## v1.9.2 - 2026-10-14 - Fast #retro with specialists by area

- #retro is fast and never hangs: the agents chat without reasoning (with
  a model that always reasons, the opening went from minutes to ~5 s), the
  opening has a 75 s limit and replies 60 s, after which the summary from
  the evidence is shown. The dialog shows the elapsed time and, after 20 s,
  a "Show a quick summary" button; a pending request no longer blocks other
  retros, a second click waits for the first generation, and a lost reply
  is recovered from the server.
- #retro specialists by area: Design (looks, UI/UX, accessibility), Code
  (best practices), Product and Security, and the coordinator also answers
  feasibility and who would take something. Without an @mention the model
  picks the 1-3 agents that fit the question (before, keyword matching
  sent most questions to the coordinator).

## v1.9.1 - 2026-10-14 - Talk to the agent while it works, parallel sessions and Azure

- Azure OpenAI and Microsoft Foundry: API keys go in the `api-key` header
  (Entra ID tokens as Bearer), classic `?api-version=` URLs work, and the
  Foundry Model Inference endpoint gets `extra-parameters: pass-through`.
  `reasoning_effort` is negotiated per model: an unsupported value falls
  back to the nearest supported one, GPT-5.6 with tools gets `none`, and a
  model that does not know the parameter only drops it for itself. See
  docs/provider-presets.md.
- Azure OpenAI and OpenAI reasoning models (o-series, gpt-5…) work: when a
  model rejects `max_tokens` (HTTP 400 "use max_completion_tokens instead")
  or a non-default temperature, Gregal resends with `max_completion_tokens`
  or the default temperature and remembers it for that model.
- Several requests at once: sessions on the same project now work in
  parallel instead of the second one waiting as "queued" (only unattended
  jobs and graphs still take the folder exclusively).
- Talk to the agent while it works, like other coding agents: Enter sends
  the message into the running turn (it is read at the next safe point and
  the agent adjusts), Ctrl/⌘+Enter interrupts the current model call and
  redoes it with the message, Alt+Enter keeps the old "queue for after".
  On Android, Send tells it now and a long press interrupts. Messages that
  arrive too late are sent as a new message, never lost.
- Stopping a turn now closes it in the conversation, so the next question
  is answered on its own instead of resuming the stopped task.
- One release pipeline. `node scripts/release.cjs bump X.Y.Z --title ...`
  sets every version and turns the Unreleased notes into the release
  section; Quality CI fails if versions or the changelog drift; pushing the
  tag builds the Windows installers and the CLI for Linux, macOS and Windows
  (amd64/arm64) and creates one draft release with notes from the
  changelog and a single SHA256SUMS.txt. `build.sh` now writes the same
  asset names, the Android app is tested in GitHub CI, and the unused Gitea
  workflow is gone. See docs/release.md.

## v1.9.0 - 2026-10-14 - Work groups, #retro everywhere and Android 0.9.8

- #retro is easier to reach: its own sidebar entry with a dot for turns
  you have not discussed yet, a clearer button on every finished turn, and a
  new Android screen to read the agents' write-up, ask or challenge them
  (@name) and react with emojis.
- #retro specialists: Product, Code and Security join every channel. They
  did not do the work; they review it from their angle with the same
  evidence and receipts, speak at most once in the opening stand-up (only
  when the evidence gives them something concrete), and answer questions on
  their topic even without an @mention. `@all` / `@tots` asks everyone.
- Redaction tests build their fake keys at runtime, so GitHub secret
  scanning no longer reports them as leaks.

- Android 0.9.8, aligned with the desktop. Each turn's tools, reasoning and
  narration fold into one live "work" card (what it is doing now, elapsed
  time, a timeline of steps with summaries such as "Read src/app.py ·
  lines 10–40"); the final answer stays outside. Live text streams outside
  the list (no more O(n²) copies), events are handled in order on one thread,
  short network drops no longer fail a turn, and model errors read in plain
  words. Composer with Ask/Act, Plan first, a send/stop/dictate button and a
  "+" menu for goal, autonomous and debug modes and the permission lock.
  Fixed: the "always allow" button was labelled "New session"; streamed
  chunks and subagent lanes showed up as raw rows; autonomous/debug turns ran
  as chat; the conversation is restored on open; notices show on every
  screen; safer foreground-service start/stop, rotation and file reads.
- Android visual identity aligned with the desktop: new launcher, monochrome
  and notification icons from the Gregal wind-gust mark; the mark (floating,
  blinking) on the sign-in and empty chat screens; rounded icon set; tighter
  typography; project and branch under the model title and as a pill; tinted
  empty states; drawer with a clear New session button. Pull to refresh on
  every list (no new dependency), automatic reconnect at startup, and
  reopening the app re-attaches to a turn that is still running.
- Server: run ids no longer restart at 1 after a restart (the queue continues
  from the highest id in the persistent event log), so clients following the
  log can't mix a new turn with an old one.
- Working folder always visible: a folder chip in the header (name, full
  path on hover and underneath; click to change, ▾ for Change folder / Open
  in Explorer or Finder (desktop) / Copy path), "Working in <folder>" with
  branch, git and worktree status on the home page, a discreet "in <folder>"
  under the composer, and full paths in session tab tooltips. `/api/state`
  adds `git`, `worktree` and `worktree_repo`.
- Floating weathervane (desktop): drag it from anywhere (a short click still
  opens the app), minimize it to a compass dot, snap it to a corner or hide
  it from hover controls; position and folded state are remembered and kept
  on screen when displays change. The sidebar vane gets a Hide action.

- Agent browser: `browser.mode` (`auto` | `app` | `headless` | `window`). In
  the desktop app the agent drives an "Agent browser" pane next to the
  conversation through a loopback, token-protected CDP bridge instead of
  opening an external Chrome window; elsewhere it runs headless by default.
  Browser screenshots show in the web tool card.
- Composer: Ask | Act (Tab switches), a "Plan first" switch that proposes a
  plan and waits for approval before acting, and the permission lock. Goal,
  autonomous and debug modes move to `/goal`, `/auto`, `/debug` and the ⋯
  menu, shown as a chip you can leave.
- New default palette (dark and light): cool slate neutrals, one periwinkle
  accent used sparingly, aqua for playful touches; WCAG AA text contrast
  throughout (`docs/identitat.md`).
- #retro: a Slack-style debrief channel per finished turn. Agents explain
  what they did with links to real evidence (diff hunks, commands, tests),
  react with emoji and answer @mention challenges; 🤔 asks for a
  justification, 👎 records a preference, "Fix it" starts a follow-up turn.
  Personas and an optional Slack/Teams webhook.
- Git: per-step checkpoints on hidden refs (rewind now also undoes shell
  changes), isolated worktree sessions, `git_commit` and `gh_pr_create`
  tools with Commit/PR dialogs, and a reusable PR review GitHub Action.
- Lifecycle hooks (`session_start`, `user_prompt`, `pre_tool`, `post_tool`,
  `stop`, `pre_compact`); remote MCP over Streamable HTTP/SSE with OAuth,
  resources and prompts; `gregal mcp serve` exposes Gregal to other clients.
- User-defined subagents (`.gregal/agents/*.md`); team roles can use tools;
  `/btw` side questions and `/recap`; suggested project notes and a memory
  tidy, never written without approval.
- Native Anthropic Messages and OpenAI Responses providers; a symbol map of
  the repository in the turn context plus a `symbols` tool; Markdown/HTML
  transcript export with secret redaction and revocable share links.
- Debug mode, "Try N ways" (best-of-N in worktrees), a plan critic and
  calibrated confidence bets before checks.
- Room replay with clip export, weekly "Wrapped" stats, the Gregal
  weathervane (opt-in), voice input and image paste in the composer.
- Opt-in shell sandbox (`sandbox.mode: workspace|strict`, `network`,
  `allow_write`, `backend`): bubblewrap or Landlock on Linux, sandbox-exec on
  macOS, Docker on request (the only option on Windows). Without a backend,
  `workspace` warns once and runs unsandboxed and `strict` refuses shell
  commands. Status in `gregal --doctor`, `/api/state.sandbox` and the web
  permission menu.
- Auto-review permission mode (`permissions.mode: auto-review`, web menu,
  `/autoreview` in the TUI): a reviewer model allows, denies or hands back
  each call that needs approval; hard-denied calls never reach it, and
  timeouts or malformed replies fall back to the human prompt.
- Simpler navigation: the sidebar keeps four daily destinations (the
  project chat, Changes with a file count, Files, Agents); Goals, Terminal,
  Browser, GitHub, Office, Plots, Graphs, Scheduled and Connectors fold
  under "More". Activity stays in the inspector. "Agents" merges the 2D
  workshop and Team into one page with Live / Team run tabs; the Team tab
  drops its duplicate 2D office.
- 2D room: name, state and step sit on a readable plate in front of each
  desk instead of tiny overlapping text over the monitor; a coordinator
  working alone is centred; delegates sit behind their desks; the room and
  the coordinator card adapt to the space actually available.
- First page shows what is pending in the project (uncommitted changes,
  agents working, open goals) and its three most recent conversations;
  the generic starter suggestions only appear in a project with no history.
- Liveness: the running work group and the turn bar say what the agent is
  doing now and for how long (waiting for the model, thinking with a live
  character count, writing, running a tool, waiting for approval, reviewing);
  the server emits `progress` events for model, tools, review and compaction
  phases, and a model that sends nothing for 90 s is flagged as such.
  Autonomous checkpoints with nothing to report no longer print a line.
- Web transcript: each turn's intermediate work (narration, tool calls,
  thinking, answered approvals) folds into one "Worked for … · N tools"
  group that stays open while running and collapses when done, leaving the
  final answer below; tool rows read as plain actions ("Read src/app.py ·
  lines 10–40", "Edit a.py +3 −1") instead of raw JSON; resolved approvals
  shrink to one line; finished answers keep the code-block Copy button;
  resumed conversations no longer show the internal project map in the
  user's message and restore tool calls when the session stored them.
- Web UI consistency: one button/field/page-header style across every
  workspace page, compact composer mode switch, theme-aware Team graph
  arrows with a revision edge that no longer crosses nodes, and no
  untranslated Catalan left in the English UI or the Office add-in.
- English model-facing prompts (rules, tool descriptions, nudges, final
  synthesis, compaction, reviewer) with a language directive placed last,
  so answers follow `lang` (English runs answered in Catalan about half
  the time before).
- Agent loop: loop-guard nudges no longer break the tool-call protocol
  (HTTP 400); DeepSeek `reasoning_content` is sent back; unreachable
  providers fail in about a second instead of ~96 s; "ok" confirmations
  reach the model; only the newest message carries the project map;
  known-model context windows when the provider reports none.
- Headless (`-p`): `--dir` is honoured, in-project writes work without
  `--auto-approve` in code mode, explicit `--max-steps` is a hard cap with
  `exhausted` in JSON, a failed `--verify` exits 3, invalid flags fail
  before any paid call, JSON errors go to stdout, the trace pairs results
  by call ID, and interactive-only tools are not offered.
- Workshop fusion: team pipeline runs publish as live bays in the single
  2D room (states, agents, per-bay flow graph, detail, queue, stop),
  sharing one graph module with the Team page; team stops have their own
  slot and `/api/agent/cancel` stops both run kinds; failure messages in
  the room never carry provider URLs.
- Team flow editor: the fixed pipeline is now data (validated server-side),
  with a visual editor (nodes, links, instructions, rounds, save/export/import)
  and live graph preview; custom flows run through the same SSE vocabulary.
- Team pipeline graph: the fixed order (plan, parallel pair, review,
  revision back to builder) drawn live with per-agent states, clickable
  nodes and handoff highlights; topology pinned by contract test.
- Desktop app writes the managed backend log to `gregal-backend.log`
  (rotated past 2 MB) so stopped runs can be diagnosed after the fact.
- Server log: turn and team lifecycle lines on the terminal (outcome and
  elapsed, credentials redacted), optionally appended to a file with
  `--log-file` (or `GREGAL_LOG_FILE`). Team timeouts report as failures
  instead of "Stopped", team runs no longer hijack the agent stop slot,
  and role errors are logged sanitized (the only place a hidden provider
  failure can be diagnosed).
- Show real model consumption in the 2D workshop: per-turn and per-child
  tokens (never estimated — bare call counts when the provider declares
  nothing), turn cost only with a configured price, and an inspection-only
  step timeline per bay.
- Let each busy workshop bay stop its own turn in place, and count sessions
  waiting for a response in the browser tab title.
- Harden long runs: cancelled tools leave no fake results in history;
  global cap of 8 live subagents per process (4 per call kept); background
  polls never trip loop detection while the job runs; child summaries capped
  with an explicit mark and a non-recallable prune note; at most 8 executable
  calls per step (rest deferred with its tool result); cost caps stop loudly
  instead of silently when the model has no price; web/fetch/GitHub tools
  honor turn cancellation; post-edit hooks die with the turn.
- Estimate image tokens by data size instead of a flat 1000.
- Connect the 2D workshop to real coordinator and delegated-agent activity:
  task/model/tool/step states, retained results and failures, accessible child
  details, and responsive animation that respects reduced motion.
- Encourage automatic delegation of independent investigations; support an
  optional `delegate` model role and cap web turns at four concurrent children.
  Keep worker configuration session-scoped, propagate cancellation, and contain
  child failures without losing sibling results.
- Keep numbered-file reads and paginated reads from triggering fuzzy loop
  detection; identical repeated reads are still blocked.
- Preserve cancellation and timeout errors from fallback models so long runs
  stop without additional retries. Stop headless runs between steps and prevent
  queued tools from starting after cancellation.
- Honor Retry-After seconds and HTTP dates on 429/503 responses, capped at
  30 seconds; allow retry backoff with jitter disabled.

## v1.8.1 - 2026-10-07 - Chat plots and project dashboard

- Render inline line, bar and scatter charts from `gregal-plot` data blocks.
- Save plot snapshots per project and user with their source session.
- Organize dashboard cards with notes, ordering and compact or wide layouts.
- Edit titles and data, import JSON and export PNG/JSON.
- Validate chart data and prevent concurrent edits from silently overwriting changes.
- Saved plots do not refresh automatically.
- Create, rename and delete named dashboards; move plots between them without
  losing their library data. Search plots and export the collection as JSON.

## v1.7.10 - 2026-10-06 - Interrupted agent stream recovery

- Recover interrupted buffered agent streams with up to three attempts at the
  same model step; discard partial text and tool calls without replaying prior
  tools. Live chat output is not automatically replayed. Cancellation stops
  recovery immediately.

## v1.7.9 - 2026-10-05 - Clearer configuration, agent previews and safer execution

- Simplify provider setup with labeled fields and separate advanced settings.
- Make working Team agents easier to identify, improve role animations, and stop
  activity animations when a run stops.
- Let agents request isolated HTML, Markdown and localhost previews; keep the
  newest artifact visible and respect the user's dismissal of automatic previews.
- Share shell permission restrictions between foreground and background tools;
  hard-denied commands cannot be enabled by a broad allow override.
- Allow internal task-list bookkeeping without unnecessary approval prompts.
- Propagate cancellation into headless tool execution and delegated runs; clean
  up foreground shell descendants on cancellation, timeout and normal exit.
- Require HTTPS for remote desktop backends and tighten Unix password-file access.
- Add a functional checklist, coding/budget/cancellation regressions and real-model
  acceptance evidence. Benchmark observations are task-specific, not a general
  guarantee of higher speed or equivalent quality than another harness.


## v1.7.5 — 2026-10-05 — Modes simplificats i continuïtat de sessions

- El desplegable de modes avançats conserva l’obertura escollida per l’usuari
  durant els refrescos d’estat.
- Entrada simplificada amb «Fer una tasca» i «Conversar», modes especials
  desplegables i selecció de rols dins de les opcions avançades.
- Detecció de models limitada al rol actiu per evitar esperes de proveïdors aliens.
- Control explícit de l'esforç de raonament i compatibilitat amb els passos
  mecànics de GLM-5.3, que no permet desactivar el raonament.
- Taller 2D de sessions amb cua d'atenció per a aprovacions i preguntes.
- Cerca de converses pel títol, el nom, el projecte i la carpeta de treball.
- Estat visible dels torns mentre treballen, esperen una resposta o acaben.
- Resum de fitxers modificats i comprovacions observades, amb checkpoints
  recuperables després d'una reconnexió.

## v1.7.4 — 2026-10-04 — Recuperació dels límits de resposta

- Conserva les opcions de raonament i de model alternatiu en canviar de model.
- Corregeix el tractament dels torns truncats i la duplicació d'errors de l'agent.

## v1.7.3 — 2026-10-04 — Taller mediterrani i actualitzacions

- Oficina 2D mediterrània integrada a l'Equip, amb panell d'agents sense
  solapaments, contrast millorat i focus del teclat conservat.
- Actualitzacions de l'app accessibles des de Preferències, amb comprovació,
  descàrrega, progrés i instal·lació en reiniciar per decisió de l'usuari.
- Accés a les descàrregues oficials per als executables portables.


## v1.6.1 — 2026-09-30 — Windows, continuïtat i acabats visuals

- App portable de Windows x64 amb el backend local integrat.
- Model seleccionat persistent per usuari i rol; cada conversa conserva
  la seva selecció i les converses noves hereten les últimes tries.
  Si un model ja no està disponible, s'utilitza el configurat i se n'avisa.
- Preferències d'aparença i models recents independents del port local.
- Esborranys separats per pestanya i errors visibles en gestionar sessions.
- Capçalera més neta, icones coherents, compositor i blocs de codi més cuidats,
  amb controls accessibles també en finestres estretes.
- Respostes completes al transcript durable i estat de permisos coherent
  quan una actualització falla.


## v1.6.0 — 2026-09-29 — bucles llargs, un sol motor i banc contra opencode

Una tirada real va cremar 146 passos i 50 minuts en una tasca trivial:
el model tornava a córrer una suite que no podia quedar verda (un test
viu contra un model que l'endpoint ja no servia) i cada corrida comptava
com a progrés. D'aquí surt aquesta tanda.

- **Ratxa de comprovacions vermelles**: tres test/build/vet/lint en
  vermell seguits guien el model (llegeix l'error sencer, comprova amb
  `git stash` si és preexistent) i bloquegen l'ampliació (sis en
  autònom); nou seguides en interactiu tanquen el torn amb síntesi encara
  que quedin passos. Només compten les ordres que són comprovacions: un
  `grep` buit no és un vermell ni un `sed` verd un verd.
- **Bash sense `cd`**: el prompt diu que cada ordre comença al directori
  del projecte; el model posava `cd <camí> &&` a totes.
- **Mapa del projecte en començar el torn** (`agent.MapaProjecte`):
  llistat de fitxers (o resum per carpetes), estat de git i el contingut
  dels fitxers petits que la tasca anomena. Va amb el missatge de la
  tasca, no al system (no trenca el KV cache), no es repeteix si no ha
  canviat i no surt a la bombolla. Les primeres voltes del model eren
  `pwd`/`ls`/`find`/llegir `TASK.md`: t1 passa de 5 passos a 3.
- **`think: auto`**: el model raona per planificar, després de llegir i
  davant d'un vermell, i no als passos mecànics (després d'una edició
  aplicada o d'un verd), l'ampliació ni la síntesi.
- Prompt: el resum final diu què ha canviat, com s'ha verificat i què
  queda, sense tornar a escriure el codi; `write` és per a fitxers nous.
- **Topall interactiu de 3 ampliacions** i síntesi llarga (canvis, què
  passa, què queda en vermell i si és preexistent, pas següent).
- **La web i l'escriptori condueixen el motor compartit** (`agent.Torn`,
  `internal/web/motor_web.go`) en comptes d'un bucle propi de 400 línies:
  cap de les proteccions anteriors hi arribava. El motor guanya el que
  la web tenia i ell no: checklist per sessió, síntesi davant d'una
  resposta buida o del topall autònom, reintent de la síntesi per
  context i topall de recuperacions de context.
- **Web: la conversa es pinta en ordre**. Les targetes d'eina arribaven
  pel registre durable com a «activity» genèric i no es pintaven; la
  resposta final quedava a dalt, per sobre de les aprovacions; una eina
  denegada deixava l'última targeta girant per sempre. Aprovacions amb
  diff llegible, sense «Permès» doble.
- **Aprovacions web sense el tall de 120 s**: `agent.approval_timeout_s`
  (defecte 30 minuts, negatiu = sense límit) i aturar el torn talla
  l'espera.
- **`think: no` arriba al proveïdor**: el wire no copiava
  `enable_thinking` ni `chat_template_kwargs`, i només el headless posava
  el mode al context. Ara el respecten tots els clients, i també s'envia
  `reasoning_effort: none` (el que entén opencode zen).
- **Camps opcionals negociats** (`internal/llm/compat.go`): zen rebutja
  amb 400 `enable_thinking` i `chat_template_kwargs`. Si un proveïdor
  rebutja un camp opcional (`stream_options`, els de pensar), es torna a
  provar sense i se'n recorda per a aquell endpoint: un camp opcional mai
  no trenca una crida.
- **Tokens reals**: el headless suma l'`usage` de cada crida (streaming
  amb `include_usage`, amb reintent si el proveïdor no l'accepta) i el
  topall de cost autònom el fa servir. `tokens_source` diu d'on surten.
- **Diagnòstics després d'escriure** per a Python (`py_compile`, i
  `ruff`/`pyflakes` si hi són), JS (`node --check`), TypeScript (`tsc`
  si hi ha `tsconfig`) i shell, a més de Go, JSON i YAML.
- **`--config` inexistent és un error**: abans s'hi escrivia la plantilla
  per defecte i el torn anava a `localhost:5800` sense dir res.
- **Banc A/B contra opencode** (`bench/ab.py`): mateix model, mateix
  prompt, còpia neta per tasca, fitxers que no es poden tocar i tests
  ocults. Dues tasques noves: t8 (trampa amb un test extern en vermell) i
  t9 (bug entre mòduls amb test ocult).
- TUI: la carpeta de treball a la barra d'estat s'adapta a l'espai i no
  talla mai l'estat (a 80 columnes l'aprovació sortia «◌ espera la t»).
- Els tests del TUI ja no desen converses a les dades de debò.

## v1.5.4 — 2026-09-25

- **Streams truncats**: si el model talla la resposta a mig stream (MTP,
  cursa del mòbil, tall de xarxa), el client el recupera en lloc de
  quedar-se amb una resposta incompleta.
- **Desbordament final de context**: l'error d'entrada massa llarga a
  l'últim pas es recupera en lloc de tomba el torn sencer.
- Correccions menors de failover i proves (emptyreply, stream_tools).

## v1.5.3 — 2026-09-23

- **`gregal advise`**: detecta millores (dependències, toolchain, higiene del
  repositori i backend) sense necessitat de xarxa.
- **TUI i escriptori**: estètica i solidesa (sis pantalles, cockpit en columna,
  diàlegs superposats, composer de dues files), un sol tema amb markdown i codi
  pintats als dos fronts, i selector de models amb pestanyes.
- **`:root` regenerat** des d'`internal/tema` (prova `TestCSSAlDia` en verd).
- **Clients alineats** amb la cua d'execucions i els esdeveniments v2.
- **Telegram**: la prova de permisos 0600 només corre a Unix (a Windows no
  existeixen aquests permisos) i el bot fa servir el motor de torn compartit.
- **Skills**: el gregal sap què és i què pot fer.

## sense publicar — TUI al nivell d'opencode

Tres coses separaven el TUI d'opencode: dos bucles d'agent que anaven
divergint, una configuració pensada per a qui edita YAML, i una pantalla
que acumulava cromat. Aquesta tanda va per aquí.

### Un sol tema, i el codi pintat als dos fronts

La paleta vivia copiada a tres llocs (`internal/tui/theme.go`, el `:root`
d'`index.html` i `desktop/main.js`) amb tests que comparaven les còpies amb
`docs/identitat.md`. Els tests feien la seva feina, però vigilar tres còpies
no és tenir-ne una, i cap de les tres sabia res dels colors del codi.

- **`internal/tema`** és ara la font: els tokens, l'estil de glamour (el
  markdown del TUI), l'estil de chroma (el codi als dos fronts) i el bloc
  `:root` del CSS en surten. El full d'`index.html` es genera i un test
  (`TestCSSAlDia`) avisa si es queda enrere.
- **Vuit colors de sintaxi** documentats a `docs/identitat.md`, derivats de
  la paleta. El TUI feia servir l'estil per defecte de glamour, d'una altra
  marca, i en tema clar ni canviava.
- **Contrast**: el gris més apagat del tema clar puja de `#7C8B95` a
  `#5F6E78`. El de abans donava 3,2:1 sobre el panell i no passava AA.

### El markdown de les respostes

- **Al web, el renderitza el servidor** (`POST /api/md`) amb goldmark,
  chroma i bluemonday. El renderitzador propi del client (`app/md.js`, 157
  línies) es queda per al text que arriba en directe: cobria el que els
  models solen escriure, però una taula en sortia com un paràgraf massís en
  negreta i els blocs de codi mai no havien tingut color. Vuit tests, quatre
  d'ells d'injecció (`<script>`, `onerror`, `javascript:`, `position:fixed`).
- **Al TUI, el text es pinta com a markdown mentre arriba**, refet cada
  150 ms. Abans era una cua de 160 caràcters retallada per l'esquerra: amb
  paràgrafs la línia ballava i no es podia llegir res. El bloc de codi que
  queda obert a mig arribar es tanca per pintar-lo.
- **Els diffs del TUI porten sintaxi**: chroma sobre el fitxer sencer (així
  veu el context de les cadenes i els comentaris) i els `+` i `−` al marge.

### La pantalla del TUI, de dalt a baix

El pla és a `docs/plans/2026-09-21-tui-pla-de-millora.md`: cinc tandes,
cadascuna amb el seu commit i la suite verda.

- **La conversa**: el diff d'un edit es pinta dins del rail de feina, sota
  la fila de l'eina, amb sintaxi i els `+`/`−` al marge. La sortida d'una
  eina s'ensenya fins a sis files i diu quantes en queden (`Ctrl+L` les té
  totes). El resum del torn és un peu apagat amb plurals bons. Fora el rail
  de scroll: el percentatge ja és a la barra quan no s'és al final.
- **Capçalera, composer i barra**: la capçalera diu `≋ GREGAL │ projecte
  │ branca` i és quieta. El composer té dues files: l'entrada a dalt i un
  peu amb el mode, el proveïdor/model i `↵ envia · ? ajuda`; amb feina, el
  peu porta el spinner, què fa, quant fa i com aturar-ho. La barra d'estat
  passa de nou senyals i tres jocs de pistes a quatre segments: mode,
  `ctx n%`, estat i permisos. Els comptadors ↑↓ i el cost són a `/stats`.
- **`animacions: off` per defecte**: la mar, la mascota i la marea del
  mesurador només amb `on`. Un test comprova que dos `View()` seguits en
  repòs són idèntics byte a byte.
- **Diàlegs superposats**: el selector, l'aprovació (amb el diff a dins),
  la pregunta del model, la cerca a l'historial (ara amb la llista de
  coincidències) i l'ajuda es pinten centrats sobre la conversa, amb el fons
  atenuat i amplada màxima de 72. Abans s'encabien entre la conversa i el
  composer i obrir-los feia saltar tot el text. `?` amb el composer buit
  obre l'ajuda de tecles i modes; qualsevol tecla la tanca.
- **Benvinguda de sis files** sense caixa: marca amb `[45° NE]`, una frase,
  tres exemples i les tecles. Els modes s'expliquen al selector de mode i a
  `?`. Abans era una targeta de tretze files que ocupava mitja pantalla.
- **Cockpit en columna**: a 120 columnes o més, la conversa cedeix 34
  columnes i a la dreta hi va la tasca, els canvis, la cua, el context (amb
  mesurador) i la validació. `Ctrl+T` la commuta i ho desa (`cockpit:
  on|off`). Per sota de 120, la caixa de sempre. El revisor automàtic també
  hi viu: a la barra ja no hi cabia.
- **Fitxers dorats**: sis pantalles × dos temes × tres amplades (80, 120,
  160) desades tal com es pinten a `internal/tui/testdata/golden`. Un canvi
  d'estil que no es volia surt al `go test` abans que a la pantalla de
  ningú; els volguts es regeneren amb `-update` i es revisen al diff.
- **Desviació**: la barra `┃` a l'esquerra dels blocs de codi del markdown
  no és possible amb glamour v1 (pinta l'`Indent` com a espais i ignora
  l'`IndentToken` als blocs de codi). El bloc queda sense fons i amb la
  sintaxi pintada.

### Tipografia i línies

- **Escala de cinc mides** al web (`--t1`..`--t5`), amb res per sota d'11,5
  px: 120 declaracions hi passen, i les 47 que estaven a 9,5-11 px pugen.
  La barra lateral era el pitjor cas.
- **Una sola línia vertical** al TUI: el missatge teu perd la barra `▌` i es
  distingeix pel fons i per la marca. Amb el rail de feina i el de scroll
  n'hi havia tres competint.
- **Els torns se separen** amb una línia en blanc, i un pas que només crida
  eines ja no deixa un «◌ escrivint…» penjat.

### Aturar de debò

- **La cursa d'Atura**: la cua marca el torn com a «running» abans que
  l'executor n'hagi registrat l'id, i entremig hi cap una premuda. Qui
  aturava just quan el torn arrencava no aturava res: el botó deia que sí i
  el torn seguia, amb la mar de la capçalera movent-se. Ara `stopRun` busca
  el torn viu de la sessió a la cua quan encara no en sap l'id.
- El proveïdor fals dels tests s'allibera sempre en acabar: una fallada de
  mig segon es convertia en quatre minuts de timeout que amagaven quin test
  havia petat.

### Un sol motor de torn

Hi havia dues màquines d'estats fent la mateixa feina. La del headless
era un bucle `for` a `run.go`; la del TUI vivia dins d'`Update`, repartida
entre sis casos de missatge i 1.100 línies, amb tretze comptadors al
`Model` que `startAgent` havia de posar a zero un per un. Cada arranjament
s'havia de fer dues vegades i sempre se n'oblidava una.

Ara la màquina és a `internal/agent/motor.go` i no fa entrada ni sortida:
rep el que ha passat (`RepPas`, `RepExecucions`, `RepAprovacio`,
`RepPregunta`, `RepAmpliacio`, `RepCompactacio`, `RepCheckpoint`,
`RepSintesi`) i diu què cal fer després (`Seguent()` torna una ordre:
demanar un pas, compactar, executar eines, demanar permís, preguntar,
ampliar el pressupost, sintetitzar, acabar). Els clients hi posen com
criden el model, com executen les eines i com demanen permisos.

- El TUI passa de 4.226 a 3.737 línies: `Update` només alimenta el motor
  i executa l'ordre que en surt. Els tretze comptadors han desaparegut.
- **El bot de Telegram també hi passa.** Portava una tercera màquina
  d'estats pròpia a `turn.go`: sense compactació (una conversa llarga
  acabava desbordant la finestra), sense síntesi quan s'esgotaven els
  passos, amb un topall fix de 180 s per pas que tallava els models lents,
  i `/stop` no aturava l'eina en marxa (només la crida següent). Ara
  alimenta el mateix motor, executa les eines amb el context del torn i
  publica els avisos del motor (reintents, compactació, checklist) a
  l'activitat del xat. Els textos per defecte dels events viuen a
  `agent.Event.Missatge()`, amb un test que vigila que cap clau nova es
  quedi sense text.
- El headless condueix el mateix motor amb un bucle de trenta línies.
- La màquina d'estats té quinze tests propis que corren en un segon,
  sense terminal, sense xarxa i sense fitxers. Abans no era provable:
  només es podia tocar a través de la interfície.
- El motor parla amb claus de traducció, no amb text: no depèn de la i18n
  de cap client.
- Les diferències que arrossegaven les dues còpies queden resoltes per
  construcció, no per haver-les tornat a sincronitzar a mà.

### Fiabilitat del bucle

- **Un sol registre d'eines** (`tools.Noms()`). N'hi havia tres i no
  coincidien: 24 noms a l'agent, 14 a la validació del config i 13 al
  menú de permisos. `permissions.tools.office_edit: deny` feia fallar la
  càrrega d'un config que l'agent executava sense problema, i el menú no
  deixava tocar ni office ni el navegador.
- **Ctrl+C durant una eina ja no tanca el programa.** El camí que executa
  eines no registrava cap cancel·lació, o sigui que Ctrl+C enmig d'un
  `go test` de dos minuts queia al «surt» i s'enduia la sessió. Ara el
  primer atura (i mata de debò la comanda: `tools.BashCtx` i el navegador
  reben el context del torn) i el segon surt.
- **Esc atura també el que ja s'ha aprovat**: `pendingOp.run` rep context.
- **El mode autònom del TUI respecta els tres topalls.** Només mirava el
  cost; `max_tool_steps` i `max_minutes` no existien fora del headless.
  Ara tots dos bucles criden `agent.TopallAutonom`.
- **La decisió d'eines és la mateixa a tot arreu** (`agent.PlanCalls`).
  El TUI en tenia una còpia amb l'ordre de comprovacions canviat.
- **Els reintents d'error de servidor són dos**, com al headless (n'era 1).
- **L'aprovació ja no es denega sola als dos minuts.**
- **Quan el proveïdor no envia ni un byte, el bloc de feina ho diu**: «el
  proveïdor no ha respost en 23 s · Esc atura», a partir dels 8 s. Abans
  deia «escrivint…» durant minuts amb el motor d'inferència caigut darrere
  d'un gateway (504/524 o cap resposta) i semblava que el TUI s'havia penjat.
  Test amb un proveïdor que no respon mai: Esc talla la petició en menys d'un
  segon i la capçalera queda quieta.
- Les files de les eines segueixen sent les seves després del retall de
  línies velles (l'índex del timeline es desplaça amb la resta).
- Al web, el test de cancel·lació comprova també que `agent_busy` cau abans
  de 2 s: és el que mou la mar de la capçalera (`body.working`). El compte enrere
  venia de la web; en un terminal, aixecar-se de la cadira volia dir
  tornar amb l'edició rebutjada i l'agent continuant amb «EINA REBUTJADA».

### Aprovació

- **El diff es veu ABANS de decidir.** Fins ara el que es llegia era el
  JSON dels arguments retallat a 300 caràcters i el diff arribava després
  d'aprovar: un `write` d'un fitxer sencer s'aprovava a cegues.
- **Tres botons**: Permet · Sempre en aquesta sessió · Denega. «Sempre»
  existia (la tecla `r`) però només com a lletra dins d'una pista, i
  semblava que l'agent demanava permís per la mateixa cosa a cada pas.
- La descripció és llegible (`edit internal/config/config.go`) i la barra
  d'estat ja no en repeteix una còpia tallada a mig JSON.

### Proveïdors, claus i menús

- **Catàleg de proveïdors** (`config.Cataleg()`): Ollama, LM Studio,
  llama.cpp, OpenRouter, OpenAI, Groq, DeepSeek, Mistral, Together,
  Cerebras i OpenCode Zen, amb la URL bona i la variable d'entorn
  habitual. Es dona d'alta des de providers → «+ afegeix un proveïdor»;
  si la variable ja existeix, la clau s'agafa sola.
- **Les claus es desen** a `~/.config/gregal/auth.yaml` (0600), fora del
  config. Abans una clau literal només vivia en memòria i, sense cap
  `${VAR}` definida, cada arrencada te la tornava a demanar.
- **La clau no s'escriu mai a la pantalla**: les tecles no passen pel
  composer, es pinten com a rodonetes i no toquen l'historial.
- **Els menús filtren escrivint.** Amb un proveïdor que llista seixanta
  models, triar-ne un era baixar cinquanta cops amb la fletxa.
- **Triar model desa sempre.** El menú ho feia només per a la sessió i
  `/provider rol` ho desava: dos camins que feien coses diferents sense
  dir-ho.

### Pantalla

- **Una fila per eina.** La crida i el resultat compartien dues files
  (`▸ bash …` i després `✓ bash`); ara el resultat reescriu la fila de la
  crida: `✓ read internal/config/config.go · 9 línies`. Les escriptures
  tampoc repeteixen «edit aplicat a x.go» just sobre el diff.
- **La benvinguda marxa amb el primer missatge.** Ocupava tretze de les
  trenta-quatre files d'una pantalla normal i no se n'anava mai.
- La mar de la capçalera ja no surt enganxada a la branca.
- La barra lateral de scroll només es pinta quan hi ha res a desplaçar.
- Fora emojis de la conversa i de la barra: la identitat va de glifs
  monoespaiats, i els cadenats feien una cel·la o dues segons el terminal.

### `gregal advise`: el gregal proposa millores

- Sis detectors de només lectura (toolchain Go, lockfile npm, backend
  empaquetat desfasat, higiene del repo, mòduls Go i paquets npm
  actualitzables) que tornen propostes amb severitat, esforç i caducitat.
- Robusta per disseny: cada detector té timeout i recuperació de pànic;
  sense xarxa, sense git o sense npm, ho diu (`no-disponible`) i continua.
  `--offline` omet la xarxa del tot; el codi de sortida sempre és 0.
- Les propostes es desen a `propostes.json` (atòmic, 0600, sense duplicats,
  caduquen a 30 dies); un fitxer corrupte es conserva com a `.corrupte-*`.


## v1.5.2 — 2026-09-20 — mode autònom, cua d'execucions i servei compartit

- **Mode `autonomous`**: tasques llargues per fites. `internal/agent/autonomous.go`
  i `autonomousRules` (les regles de `code` més un contracte de llarg abast).
  Cada `checkpoint_every` eines (10 per defecte) fa un checkpoint i cada
  `review_every` (2) demana revisió al rol `reviewer`. Límits de seguretat:
  `max_minutes` (120), `max_tool_steps` (500), `max_cost_usd` i les comandes de
  `verify` que corren a cada checkpoint. Vàlid a `--mode`, a `/mode` i a la webapp.
- **Cua d'execucions compartida**: un torn per sessió, serialització per
  workspace, prioritat i cancel·lació per id; API v2 de runs amb idempotència i
  esdeveniments de cicle de vida (`/api/v2/events`). El TUI i l'escriptori
  deleguen els torns a la cua quan hi ha servei connectat.
- **Fixats (pins) persistents** al model i al llistat de converses.
- **Servei compartit**: descoberta local amb descriptor, lock recuperable i
  identitat del servei a `/api/health`.
- **Workspace explícit** a les execucions no interactives i als fluxos;
  verificació amb el shell del sistema.

## v1.5.1 — 2026-09-20 — el mode xat pot mirar el sistema, i el rol nou surt al teclat

- **La data del sistema entra al prompt** de tots els modes («DATA D'ARA:
  2026-09-20 (diumenge)»), només el dia i no el rellotge: el motor local de
  Halogen desa el punt de represa del seu KV cache al final del system prompt,
  i un valor que canvia cada minut el tornava a invalidar a cada torn (2 s
  contra ~88 s en un torn de seguida, xifres del mateix motor). L'hora exacta
  la dona `date`.
- **`date` i companyia són lectura segura**: `date`, `uname`, `hostname`,
  `whoami`, `id`, `uptime`, `free`, `nproc`, `lsblk` i `locale`. Abans `date`
  no hi era i el mode xat responia «EINA BLOQUEJADA: fora de la llista
  segura» a qualsevol pregunta sobre el dia, i el model acabava responent de
  memòria. Els encadenaments, les redireccions i `sudo` continuen denegats.
- **El teclat 🧠 Rol del bot surt del config**: un rol nou (com `halogen`) hi
  apareix sol, darrere dels tres de sempre, i el reviewer no s'hi posa mai.
  Abans la llista era fixa al codi (chat/think/code) i un rol només es podia
  triar escrivint `/role`.

## v1.5.0 — 2026-09-18 — navegador, cerca web pròpia, pla viu i context per model

- Banc d'evals des del binari: `gregal --config evals/example.yaml --eval
  evals [--tasks t1,t6] [--eval-baseline]` corre les tasques en còpies,
  pinta veredicte, passos, tokens i segons, escriu `results/summary.json`
  i compara amb `evals/baseline.json` (codi 1 si hi ha regressions). El
  run.sh i el run.sh duplicaven la lògica i no donaven cap xifra.
- Finestra fora de línia: quan el backend no respon, una franja vermella
  ho diu a dalt amb «Torna-ho a provar», els sondejos s'espaien i en
  tornar la connexió tot es refresca sol. Abans: «Failed to fetch» dins
  d'una bombolla i sondejos cada segon en silenci.
- Finestra: capa de lectura. Text de conversa a 15 px amb interlineat
  1,7 (abans 14 px), columna de lectura de 760 px compartida per
  missatges i composer, missatges de l'agent sense icona ni reixa, els
  teus com a bombolla suau, composer amb més aire i ombra, etiquetes en la
  mateixa lletra que el text (fora monoespai en majúscules), «Segoe UI
  Variable» a Windows, i l'inspector plegat per defecte (botó ▥ a la
  capçalera, es recorda). El que separava la finestra de Claude i ChatGPT
  era la densitat, no el color.
- Reintents del client LLM per a proveïdors que arrenquen sota demanda:
  sis intents amb espera exponencial (1 s → 20 s, uns cinquanta segons en
  total; abans tres intents en mig segon), `Retry-After` respectat als
  429, i l'avís «proveïdor HTTP 502 · reintent 2/6 d'aquí a 4 s» visible
  al bloc de feina del TUI, a la barra del torn de la finestra i com a pas
  al headless. Vist en viu amb `localhost`: la primera pregunta
  passava i les següents morien al tercer 502 sense dir res.
- Selector de projecte a la finestra: en comptes d'un `prompt()` amb una
  llista numerada, un quadre amb els recents, un navegador de carpetes
  del servidor (`/api/dirs`: engrunes, unitats, repositoris git primer) i
  ruta a mà; a l'escriptori també el diàleg del sistema. S'obre des del
  nom del projecte a la capçalera i des de «Projecte…» a Fitxers. Les
  converses de la barra lateral duen el nom del projecte quan no és el
  d'ara: obrir-ne una canvia de workspace i ara se sap cap a on.
- Diagnòstic després d'editar: a més de la sintaxi, `go vet`,
  `py_compile`, `node --check` o `bash -n` sobre el fitxer tocat
  (`hooks.diag: full`, defecte; `syntax` per tornar a només sintaxi).
- Conversa més neta: les crides d'eina diuen «read internal/x.go» o
  «bash go test ./…» en comptes del JSON; les lectures que van bé es
  pleguen a una línia («✓ read 42 línies»; el cos sencer és a Ctrl+L);
  el codi en línia de les respostes ja no porta espais de farciment.
- Pressupost de passos tou: el `max_steps` és el tros base, i mentre el
  model avanci (eines noves executades des de l'últim tros) i digui
  CONTINUA se li concedeixen trossos de 20 passos tantes vegades com
  calgui (topall de seguretat de 25). Abans eren dos trossos de deu i les
  tasques llargues quedaven a mitges. Les regles de mode code li diuen que
  acabi el checklist en comptes d'estalviar passos.
- Ratolí: amb `mouse: off` el programa ja arrenca sense capturar-lo (a
  Windows, activar-lo i desactivar-lo després no sempre alliberava la
  selecció del terminal); pista de Shift+arrossegar per seleccionar amb la
  roda activa.
- Cerca web sense cap servei local: `web_search` consulta DuckDuckGo i
  Bing alhora (i SearXNG si hi ha `SEARXNG_URL`), fusiona i desduplica
  els resultats i els guarda deu minuts en memòria. Abans depenia d'un
  SearXNG a 127.0.0.1:4000 i sense ell la cerca no existia.
- Lector web per a agents (`internal/tools/webread.go`): `web_fetch`
  torna el contingut principal de la pàgina en markdown compacte (títol,
  data, autor, capçaleres, llistes, codi, taules i enllaços; sense menús,
  peus, banners, formularis ni imatges). Opcions `find` (només els
  paràgrafs que contenen un text), `max_chars` i `raw`. Les vies de
  recuperació (render local i Wayback) corren en paral·lel i el render
  només s'intenta si hi ha un Firecrawl escoltant.
- Eines en paral·lel dins d'un pas: les lectures (read, grep, glob,
  web_*, gh_*, office_read…) que el model demana juntes s'executen alhora
  (fins a 6) al TUI, al headless, al web/escriptori, al Loop i als
  subagents; les escriptures i el bash continuen en ordre i l'historial
  no canvia.
- Pla viu: en executar un `/plan` aprovat, els passos numerats passen al
  checklist abans del primer pas del model; si el model marca un pas fet
  sense dir quin és el següent, el primer pendent passa sol a «en marxa»;
  i passades cinc eines sense `todowrite`, l'últim resultat del pas porta
  un recordatori perquè actualitzi el checklist.
- Eina `browser`: navegador real (Chrome/Edge de la màquina via Chrome
  DevTools Protocol, sense extensions ni serveis) amb perfil propi del
  gregal i finestra visible. Obre, llegeix la pàgina en markdown amb
  elements interactius numerats, clica, escriu, prem tecles, captura
  pantalla i executa JavaScript. Mirar passa sol; actuar demana permís;
  en mode consulta i xat només mira. Prova viva: `GREGAL_LIVE_BROWSER=1`.
- Complement d'Office redissenyat amb el llenguatge de l'Office (Segoe UI,
  reixa de 4 px, tema clar/fosc del programa): accions ràpides sobre la
  selecció (reescriu, corregeix, resumeix, tradueix…), «Substitueix la
  selecció» i «Insereix», resultat amb format de debò al Word
  (`insertHtml`) i taules a l'Excel com a matriu de cel·les.
- Complement d'Office: mode consulta («Només consulta: no toca el
  document») per a documents compartits: l'agent respon al panell, sense
  inserir ni substituir, amb accions de lectura (resumeix, explica,
  revisa, punts clau, preguntes, verifica) i el torn en mode xat al
  servidor (`/api/agent` accepta `mode: chat|inspect` per restringir un
  torn).
- `office_edit`: `append` (paràgrafs amb format al final d'un docx o de
  l'última diapositiva d'un pptx) i `set_range` (bloc de cel·les xlsx
  d'una vegada).
- `--doctor` comprova quins motors de cerca web responen, si hi ha navegador per a `browser`, i quina finestra
  de context s'aplica a cada rol (config, model o defecte).
- Finestra de context per model: `context_window: 0` vol dir «la que
  declari el proveïdor» (`/v1/models`: `context_length`, `max_model_len`,
  `n_ctx`…), detectada a l'arrencada i apresa dels errors de context
  excedit. Abans un 0 volia dir 32K (8K en local) fos quin fos el model.
- Compactació per etapes a mig torn (`internal/agent/histcompact.go`),
  al TUI, al headless, al web/escriptori i als subagents: retall de les
  sortides d'eina velles, després resum dels passos anteriors amb el
  model (com opencode), i retall segur només si el resum falla. Abans es
  tallava cegament als quatre últims missatges.
- Detector de bucles per fitxer (`DoomSig`): quatre `write` de fitxers
  diferents a la mateixa carpeta ja no es bloquegen com a «eina repetida».
- `PlanCalls` unifica la decisió de permís i repetició de les crides d'un
  pas per al headless, el web i els subagents.

- `/verify on|off|toggle` al TUI (drecera de `verify mode auto/off`, es desa),
  amb indicador persistent `✓ verif` a la barra quan el revisor passa sol.
- Reintent automàtic acotat d'errors de servidor (5xx/429/xarxa) a mig torn
  al TUI, al headless (`-p`) i al backend web/escriptori: guia el model
  perquè regeneri el pas en comptes de matar la feina feta.
- Regles de mode code per a models petits: noms de fitxer exactes (sense
  traduir ni inventar) i comprovar dades del repo amb eines abans de respondre.
- Client LLM tolerant amb models locals: camps `thought`/`thinking`,
  extracció de `<think>`, i `question` que accepta `question:` i opcions com
  a strings o mapes (`internal/tools/question.go`).
- Evals reproduïbles contra `localhost`: `evals/example.yaml` +
  `.\evals\run.sh`; prova viva del mode pla (`TestStrixPlanLive`).
- Fletxa ↓/↑ de l'historial: navegació d'un en un sense salts, no es
  duplica en drenar la cua, no s'encalla en entrades multilínia ni la
  segresta el popup de `/ordres`; bloc de feina en viu d'una sola línia.
- Cadenat de permisos a la barra: 🔒 tancat (cal permetre) per defecte,
  🔓 obert en `/permissiu` (l'agent tira sol).
- Crida d'eina escrita al text: en comptes de tancar el torn, el TUI,
  l'headless i el web guien el model perquè la refaci estructurada
  (acotat; el text no s'executa mai).
- Vista del TUI d'alçada constant en escriure: el viewport cedeix les
  files visuals reals dels popups i del composer (inclòs l'embolcall);
  ja no fa scroll ni amaga blocs a cada tecla.
- Mode goal amb eines de només lectura: com que el prompt li promet
  read/grep/glob, ja passa per l'agent (la política denega escriure);
  abans anava sense `tools` i la crida arribava en text i matava el torn.
- Preguntes seleccionables a tots els modes: el prompt de xat i de goal
  ja diu que les decisions van amb l'eina `question` (mai llistes en
  text pla); el TUI obre el seleccionable igual a code, xat i goal.
- Menú d'accions en desar l'objectiu (Executa/Edita/Llista/Esborra amb
  fletxes); Executa del menú /goal ja no penja el torn (el Cmd anava
  a parar enlloc: ara va per deferred amb l'estat del pas).
- `/mouse` es desa (`mouse: on|off` al config): la tria entre roda i
  selecció nativa sobreviu reinicis.
- Sessions que es reprenen de debò: `/resume N` (o clic a la fila) amb
  llista numerada, restaura rol, conversa i resum, treu duplicats,
  avisa de rol perdut o altre directori; en obrir diu quantes n'hi ha.
- El seleccionable es navega: ↑↓ mouen el ressaltat (amb volta),
  Enter el confirma; escriure text continua sent resposta lliure.
- El seleccionable té fila de text lliure (✎, sense número): mostra en
  directe el que escrius al composer, retallada perquè no mogui el layout.
- Barra lateral de scroll a la conversa (rail + polze de posició),
  sempre visible i sense moure res.
- Escriure no mou la conversa: el KeyMap de pager del viewport (u, d,
  k, j, b, f, espai…) buidat; l'scroll va per dreceres explícites i la
  roda. Ctrl+U/D només desplacen amb el composer buit (amb text són
  edició) i el Tab només ensenya en buit.
- La capçalera porta la mar en feina: el buit viatja (swell) mentre
  l'agent treballa; en repòs, mar plana.
- El torn no es tanca amb el checklist a mitges: si el model anuncia i
  s'atura amb todos pendents, es guia i continua (acotat, als 3 fronts);
  doble Enter encuat una sola vegada.
- Checklist que no avançava: els models petits diuen `completed` o
  `in_progress` en comptes de `done`/`working` i tot queia a `pending`;
  ara s'accepten els àlies (vist en viu amb el Qwen) i la descripció de
  l'eina fixa els estats exactes.
- Office sense markdown imprès: `office_create` converteix `#`, `-`,
  `**`, `*`, taules i enllaços a format Word/PowerPoint de debò (el
  codi entre ``` queda literal); `office_edit`/`set_cell` netegen a
  text pla.
- Pressupost de passos decidit pel model: en esgotar `max_steps` se li
  demana `CONTINUA n` o `FINAL`; fins a 2 extensions de 10 passos, només
  si ha executat eines de noves (lectures i tests també compten), als 3
  fronts. El `%` de context és l'ompliment real de l'última petició.
- Rutes Windows a Git Bash (`C:\...` → `/c/...` automàtic a l'eina
  `bash` i processos, mai als hooks): els `ls` amb rutes absolutes ja
  funcionen; el web ancora el model al Directori de treball (res de
  Downloads sense que ho demanin).
- Doom difús: a més de 3 idèntiques, 4 seguides amb la mateixa plantilla
  (repro8.mjs → repro9.mjs…) també aturen amb guia.

Millores prioritàries d'estabilitat, recuperació d'errors i consistència:

### Sessions segures de reprendre
- Persistència completa de l'estat de sessió (`Workspace` i resum `Compacted`) tant al backend web com al TUI. En reobrir una sessió es restaura el directori de treball i el resum compactat sense perdre context.
- Escriptura atòmica via fitxer temporal (`.tmp` + rename) evitant corrupció per fallades durant el desat.
- Timestamps a nivell de milisegon a `NewName()` per evitar sobreescriptures de fitxers en desats automàtics simultanis.

### Inicialització i recuperació de l'aplicació d'escriptori
- Capçalera d'autorització `Authorization: Bearer <TOKEN>` a la comprovació de salut `ping()` de l'escriptori quan hi ha token configurat.
- Canal IPC `gregal:retry-backend` que reinicia el servidor backend quan l'usuari prem «Reintenta» a la pantalla d'error.
- Disseny de `error.html` adaptat a la paleta oficial de `docs/identitat.md` (`#7FD4C1`, `#0F172A`, `#111C2F`), amb suport bilingüe català/anglès.
- Menús natius i diàlegs d'Electron bilingües segons l'idioma configurat.

### Consistència d'interacció i traduccions
- Traducció completa de la llista de converses (`convs.js`): agrupació temporal (avui, ahir, últims 7 dies, aquest mes, anteriors), confirmació d'esborrat, estats de càrrega i d'error en català i anglès (15 noves claus amb paritat estricta).
- Correcció d'execució de hooks `post_edit` en entorns Windows (`internal/agent/hook.go`) via resolució dinàmica de shell (`sh.exe`/`cmd.exe`).
- Eliminació de falsos positius a `doctor.go` amb permisos Unix en Windows.

## 1.4.3 — 2026-09-16 — recuperar el que has escrit, i un TUI que es llegeix de dia

Aquesta tanda surt de comparar Gregal amb el que es dona per fet en una
eina d'aquestes el 2026 i quedar-se amb el que faltava de debò.

### Edit i patch fallaven sempre en fitxers de Windows

Un fitxer sortit d'un git amb `core.autocrlf` —aquest repositori mateix—
té `\r\n`, i el model escriu el bloc amb `\n`, que és el que fa tothom. La
comparació era exacta: no casava **mai**. El que rebia el model era «bloc
no trobat», sense cap pista, i el que feia llavors era tornar-hi igual o
reescriure el fitxer sencer. A `patch` feia més mal encara, perquè aplica
diverses edicions seguides i n'hi ha prou que en falli una perquè no se'n
faci cap.

Ara la comparació ignora els finals de línia i el fitxer es desa amb els
que tenia. I quan de debò no hi és, l'error distingeix els tres casos, que
es resolen de maneres diferents: hi és amb un altre sagnat, hi ha la línia
però no el context, o no hi ha res semblant.

### Quan el model escriu la crida d'eina al text

Alguns models, quan la crida estructurada no els surt, l'escriuen al cos
del missatge (`<tool_call><function=write>…`). Per a l'agent el torn s'ha
acabat, i això anava tal qual a la pantalla: markup en comptes de la feina
feta, i sense cap indici que el model ho havia intentat i no havia pogut.
Ara es treu, es manté la frase que l'acompanya i es diu què ha passat. No
s'executa: ve del model i el nostre client no l'ha validada.

### Recuperar el que ja has escrit

- **Ctrl+R al TUI**: cerca a l'historial per trossos, com al bash. Amb ↑/↓
  el recorries d'una en una, i per trobar aquella ordre llarga de fa dos
  dies havies de picar la fletxa vint vegades. Enter la posa al camp i no
  l'envia.
- **↑/↓ al composer de la finestra**: no hi havia historial **gens**. Per
  repetir un missatge o corregir-ne un de llarg l'havies de tornar a
  escriure sencer.

### Un TUI que es llegeix de dia

En un terminal de fons clar, el text apagat de la paleta fosca és `#475569`
sobre blanc: la meitat de la pantalla no es llegeix. Ara hi ha `theme:` al
config i `/theme` per canviar-lo en calent. Els colors surten de la taula
«Paleta clara» de `docs/identitat.md`, la mateixa que fa servir la
finestra; no n'hi ha cap d'inventat.

## 1.4.2 — 2026-09-16 — que sàpiga quina màquina trepitja

### Set passos de dotze buscant el compilador

Mirant un torn real amb el model de debò, sobre un projecte Go a Windows:
de dotze passos, **set** se'n van anar buscant on era el compilador. `go
version` fallava —el toolchain no és al PATH d'aquesta màquina— i a partir
d'aquí va provar `which go.exe`, `ls /c/Go`, `find /c -maxdepth 3 -name
go.exe`, `echo $PATH`… fins a trobar-lo al pas dotze, amb el pressupost ja
esgotat. La feina va sortir bé, però per sort.

No és res que pugui deduir: o li ho diem, o ho busca. Ara el system prompt
porta el sistema, amb què s'executen les ordres (a Windows és Git Bash, no
cmd) i les eines trobades. El cas que importa no és «hi és» sinó «hi és
PERÒ no és al PATH», amb el directori a punt per enganxar.

Mateixa tasca, mateix model: **7 passos en comptes de 12**, sense esgotar
el pressupost, i els tests que escriu passen.

### El bash tenia trenta segons i compilar en fred en costa trenta-sis

Mesurat en aquest mateix repositori amb la cau de Go buida, `go build
./...` triga 36s. Amb el topall a 30s, la primera compilació d'una sessió
es tallava **sempre**, i el que arribava al model era un «timeout (30s)»
sec del qual no es pot saber si el codi està trencat o si només ha faltat
temps. Ara són dos minuts, i quan salta, el missatge diu per on sortir-se'n.

### La barra del TUI canviava informació viva per ajuda fixa

Pintant la pantalla de debò a 110 columnes —una amplada de terminal de les
normals— el mesurador de context no hi era: les pistes de teclat li havien
pres el lloc. Ara les pistes van les últimes, i cedeixen per graons
—llargues, curtes, cap— com ja feia l'esquerra.

De passada, la caixa de pregunta i la de checklist es quedaven a 78
columnes mentre el menú, la confirmació i el composer feien tota l'amplada.

### L'anglès arribava a la barra lateral i s'aturava abans de la pantalla

Obrint la finestra amb `lang: en` i mirant-la: el menú en anglès i tot el
que hi ha al mig en català. La benvinguda, les quatre targetes d'inici, els
xips Codi/Xat/Objectiu, els buits de GitHub, Fitxers, Office, Objectius i
Grafs, i les dreceres. És literalment la primera pantalla. Comptat amb un
recorregut del DOM: **29 rètols abans, 0 després**.

El TUI tenia el mateix forat i s'ha tancat igual: 70 literals que no
passaven per T().

Tres coses que hi han sortit pel camí:

- Traduir en carregar el mòdul no funciona: la taula de modes cridava la
  traducció abans que existís i petava la pàgina sencera. És el mateix
  error que ja havia passat amb la paleta d'ordres del TUI.
- `refresh()` posava l'idioma al final, després de pintar.
- Tres claus dels grafs eren al diccionari en totes dues llengües i no les
  feia servir ningú. Hi ha una prova nova de claus mortes.

## 1.4.1 — 2026-09-16 — la finestra ja no oblida en silenci

### La conversa deixava de cabre-hi i ningú ho deia

El TUI compactava des del principi: en acabar el torn, si la conversa
passava del 75% de la finestra, la resumia i es quedava els darrers
missatges. La finestra —que és on es passen les hores— no ho feia mai.
Una sessió llarga hi creixia sense límit fins que el model retallava el
context pel seu compte, sense dir-ho, o petava.

Ara compacta **abans** de cada torn, així el que ve ja hi cap en comptes
d'assabentar-nos que no hi cabia quan ja és tard. I es diu: surt un
missatge al fil i una entrada a l'activitat. Perdre detall en silenci és
el que fa que després no s'entengui per què l'agent ha oblidat una cosa
dita fa estona. Comprovat contra l'endpoint real amb una finestra de 2000
tokens: torns 1-3 sense tocar res, i al quart la compactació.

### Amb «lang: en» al config, la finestra sortia en català

El TUI respectava el config i la finestra no: només mirava el navegador
i, si no hi havia res desat, es quedava en català per sempre. Ara mana la
tria del navegador quan n'hi ha, i el config quan no.

### L'anglès estava fet a mitges

Els rètols fixos es traduïen, però tot el que l'app diu **en marxa** —la
cua, el torn aturat, els passos esgotats, el permís caducat, les entrades
d'activitat— eren frases en català escrites al codi. Amb la interfície en
anglès, cada missatge que et deia alguna cosa et sortia en una altra
llengua.

51 claus noves i una prova nova: es comprovaven els `data-i18n` de la
pàgina, però ningú mirava els `gregalT('clau')` del codi. Fent-ho s'hi van
escapar catorze claus que no arribaven mai al diccionari i pintaven
literalment `ui.passos` a la pantalla; com que els dos diccionaris hi eren
igual de buits, la prova de paritat passava tan tranquil·la.

### Rebobinar una pestanya retallava la conversa de l'altra

Els fitxers ja anaven filtrats per workspace, però les marques de conversa
—on retallar l'historial en rebobinar— compartien sac, indexades pel seq
global. Amb dues pestanyes obertes, un rewind a la sessió A podia trobar
la marca de la B i retallar-li la conversa a una llargada que no era seva:
missatges perduts sense cap avís.

### Detalls

- `--addr 0.0.0.0:9000` ja no respon «too many colons in address»: si
  l'adreça porta port, mana ella.
- L'avís d'«exposat a la LAN sense token» ja no salta amb `::1` ni
  `127.0.0.2`, que són loopback. Un avís que salta quan no toca s'ignora.

## 1.4.0 — 2026-09-16 — que les eines treballin on toca, i tot en dos idiomes

### Les eines treballaven al directori equivocat

Canviar el projecte d'una pestanya canviava els panells de fitxers però
**no on treballaven les eines**: `bash` s'executava al directori on
s'havia engegat el servidor, i `read`/`write`/`edit`/`grep`/`glob` amb
rutes relatives hi resolien també. A l'escriptori, una pestanya que havia
canviat de projecte llegia i escrivia a l'altre.

La resolució es fa en un sol lloc, sobre el JSON dels arguments, i no als
dotze casos: n'hi hauria hagut prou que un s'oblidés. Amb el TUI i el
headless —una sola sessió— no canvia res.

### Tres coses més que es creuaven entre pestanyes

- **Els processos de segon pla** duien tots l'etiqueta `"agent"`: no
  sortien al Terminal de la pestanya que els havia engegat i tancar-la no
  els matava. El comentari deia que el web hi posava l'id de sessió i no
  era veritat.
- **La checklist** era global: la sessió que començava un torn esborrava
  la de la que estava treballant, i un `todoread` podia tornar la llista
  de l'altra conversa.
- **Canviar de pestanya** feia cinc peticions en sèrie, dues d'elles
  duplicades i dues cares (`git diff` i l'arbre de fitxers) que es feien
  encara que estiguessis mirant la conversa. Ara en fa una d'esperada:
  mesurat, 239 ms.

### L'agent avisa si una edició deixa el fitxer trencat

Escrivia un JSON amb una coma de més i l'eina responia «escrit, 412
bytes» i tan amples. Ara `write`, `edit` i `patch` comproven Go, JSON i
YAML i ho diuen al mateix resultat. Només sintaxi i en procés: 0,9 ms en
un `.go` de 400 funcions.

### El TUI ja no es torna espès

Mesurat amb 20.000 línies: el `strings.Join` de la conversa costa 0,5 ms
i el `vp.SetContent` del mateix text, 6,3 ms. El temps se n'anava tot al
viewport i creixia amb la sessió. Ara la pantalla s'acota a 6.000 línies
i una sessió de 40.000 es queda a 2,2 ms. No es perd res: la conversa
sencera es desa a disc.

### Català i anglès a tot arreu

- **La finestra**: les vuit pàgines, no només la navegació.
- **El TUI sencer**: pancarta, insígnies, composer, barra d'estat,
  `/help`, el desplegable de `/`, els menús, els proveïdors, els
  objectius i tots els missatges d'estat i d'ús. 267 claus.

Tres tests ho sostenen: els dos diccionaris han de tenir les mateixes
claus, cap clau pot quedar sense fer servir, i les descripcions d'ordres
han de seguir l'idioma actiu. El tercer va néixer d'un error real: com a
variable de paquet, les traduccions s'avaluaven abans que es fixés
l'idioma i el desplegable es quedava en català per sempre.

### Colors fantasma al TUI

Quatre colors escrits a mà fora de la paleta, entre ells dos `#526DFF`
—el mateix blau genèric que ja vam treure de la web. El test d'identitat
existia però només mirava `theme.go`, i vivien als altres fitxers; ara
mira tot el paquet.


## 1.3.2 — 2026-09-15 — canviar de pestanya deixa d'esperar

Amb dues sessions treballant, canviar de pestanya es quedava penjat
segons. Feia cinc peticions en sèrie —sessions vives, `/api/state`,
`/api/state` un altre cop (per al transcript, que ja venia a la primera),
el `git diff` i l'arbre de fitxers— i les dues últimes, que són les
cares, es feien encara que estiguessis mirant la conversa i no aquells
panells. Amb l'agent escrivint al disc, encara més lentes.

Ara en fa **una** d'esperada i la resta van després sense bloquejar; els
panells cars només es carreguen si els estàs veient. Mesurat: 4
peticions, 239 ms, i ni diff ni arbre.

La barra de pestanyes també: el sondeig de cada 5s demanava la llista i
`render()` la tornava a demanar, i repintava encara que no hagués canviat
res.

### Sobre les preguntes amb opcions: és el model

Mesurat amb el mateix banc, mateixa tasca ambigua, 8 mostres:

| model | crida `question` |
|---|---|
| Qwen38-Flash-FAST | **8/8** |
| Ornith-1.5-35B | 6/8 |
| **Nex-2.5-mini** | **0/8** |

El `roles.code` per defecte apuntava a `Nex-2.5-mini`, que és el que mai
no la crida. No hi ha res a arreglar al codi: cal triar un model que
faci tool-calling de debò per al rol que fa la feina.


## 1.3.1 — 2026-09-15 — el tema, els models i «qui respon»

### «rol: chat» desapareix: ara és «Qui respon», dins la píndola del model

Era un desplegable a la barra lateral que deia el **nom intern d'una
entrada del config**, i no hi havia manera de saber què feia. A més era
un segon control per a la mateixa pregunta que ja responia la píndola de
dalt: quin model contesta.

Ara és allà, amb **Automàtic** (i quin ha triat ara mateix) i cada rol
amb el model que duu a sota, dit en pla: *per parlar*, *per pensar*, *per
programar*, *per revisar*.

### Llistar models amb un proveïdor apagat

Baixa de 10s a **4s** per proveïdor: llistar models és un GET a un
endpoint que ha de ser instantani, i amb 10s un proveïdor que s'empassa
la connexió feia esperar tota la llista.

I l'error deixa de ser el de Go en cru —«dial tcp [::1]:8089: connectex:
No connection could be made because the target machine actively refused
it»— per dir el que necessites saber: **«localhost:8089 no accepta
connexions (el servidor no està engegat?)»**.

### Els botons de la finestra segueixen el tema

Els botons de minimitzar, maximitzar i tancar els pinta el **sistema**,
no el CSS, i el color anava escrit a mà al `main.js` amb els valors del
tema fosc. Amb el tema clar quedava un requadre negre a dalt a la dreta
enmig d'una barra clara.

Ara la pàgina li passa els colors del tema actiu (els mateixos tokens que
la fila de pestanyes, que és la que fa de barra) en arrencar, en canviar
de tema i quan el sistema canvia. L'alçada també surt d'una constant
compartida, que abans hi havia el 38 escrit a dos llocs.

La finestra tampoc no neix fosca: els colors d'arrencada —els que es
veuen abans que la pàgina carregui— surten del tema del **sistema**, que
és el que el gregal segueix si no tries res. Abans, a qui va en clar li
feia un flaix negre. Un test lliga aquests colors a la paleta de
`docs/identitat.md`: és exactament així com s'havien desenganxat.


## 1.3.0 — 2026-09-15 — que les eines es cridin quan toca

Una tanda de fer que el que ja hi havia surti de debò a la pantalla, amb
els números al costat: tot el que diu aquesta entrada està mesurat contra
el model real, no per impressió.

### L'agent pregunta en comptes d'endevinar

El mode `code` **no tenia cap regla** al prompt: l'únic que llegia el
model era «primer la solució», i davant d'una petició ambigua endevinava
i es posava a escriure fitxers. L'eina `question` —amb tot el circuit fet
a la web i al TUI— no la cridava mai.

Mesurat amb el projecte ja explorat, o sigui amb la decisió damunt de la
taula, 16 mostres per variant:

| | tasca ambigua | tasca clara (control) |
|---|---|---|
| sense regla | **0/16** | — |
| regla base | 14/28 (50%) | 0/12 |
| regla afinada | **11/16 (69%)** | 0/12 |

El control importa: la regla no el torna preguntaire. I el segon
paràgraf parla de fitxers perquè el mode de fallada observat era aquest —
la meitat de les vegades que no preguntava, triava ell (SQLite, JSON, una
interfície) i escrivia el fitxer.

**La descripció de l'eina no mou res**: provada llarga en català, curta i
en anglès imperatiu, totes donen el mateix. Queda escrit al codi perquè
ningú ho torni a provar.

### Les eines que es perdien

Provades **soles, sense competència, totes es criden 3/3** —`todowrite`,
`patch`, `delegate`, `gh_issue` i `bash_background` incloses. Els
esquemes i les descripcions són correctes: el que es perd, es perd contra
les altres 22. Dues arreglades fent que la **germana** els cedeixi el
pas: `bash` avisa que si la comanda pot passar dels 30s se'n vagi a
`bash_background` (2/3 → 3/3), i `edit` que per a diversos canvis al
mateix fitxer vagi a `patch`.

El `todowrite` depèn del model i no del text: **Nex-2.5-mini 4/4** (0/4
sense la regla), Qwen38-Flash-FAST 1/4, i els dos Ornith **0/4** amb
quatre formulacions. Si el checklist no surt, el que falla és el model
del rol `code`.

### Els passos esgotats ja no passen per feina acabada

Quan el loop esgotava `agent.max_steps`, el web i el TUI feien la síntesi
final i prou: a la pantalla arribava igual que una feina acabada. Ara ho
diuen tots dos (`steps_exhausted`) i diuen què fer.

### L'escriptori

- **Un sol commutador de mode**, al composer, amb els tres modes visibles
  i un color cadascun. N'hi havia tres alhora dient el mateix i cap
  ensenyava on eres.
- **Permisos**: un cadenat al costat, amb el detall al hover i un menú
  que explica els tres modes.
- **«rol: chat» deia què era, no què feia.** Ara diu «respon: automàtic»
  o el model fixat — i **s'hi pot tornar**: abans, triar-ne un apagava el
  router per a tota la sessió sense cap manera de desfer-ho.
- **Temps del torn** en viu i, en acabar, quant ha trigat.
- **Cua de missatges**: amb un torn en marxa, Enter encua en comptes de
  bloquejar-te. Aturar el torn la buida i ho diu.
- **El checklist, en un desplegable** just sobre el xat. L'agent el
  reescriu a cada pas i cada reescriptura deixava una targeta nova.
- **Pestanyes de sessió a dalt de tot**; a l'escriptori passen a ser
  elles la barra de títol, que si no els botons de finestra hi cauen
  a sobre.
- **Revisor automàtic com a interruptor** a Preferències. Passava un
  segon model per sobre de cada resposta i des de la finestra no hi havia
  manera d'apagar-lo.
- **Idioma triable** (català i anglès): canvia la finestra i també la
  llengua de les respostes de l'agent. Cobreix navegació, Preferències i
  el composer; la resta de pàgines i el TUI, encara no.

### Office

- **La subfinestra s'eixampla** amb l'agafador de l'esquerra (i amb
  fletxes), amb mínim i màxim que es recalculen.
- **El full es llegeix**: capçaleres A·B·C i números de fila, fixes en
  desplaçar-se, i **pestanyes de fulls a baix** com a l'Excel. Ensenyava
  20 columnes fixes i perdia la resta sense dir-ho.
- **Una ruta amb espais ja no es perd**: «EWEC EDH Project Plan.xlsx» es
  desava amb els espais i el lector de `@ruta` talla al primer espai, o
  sigui que el model rebia mitja ruta i deia, amb raó, que el fitxer no
  existia. Ara el temporal es desa sense espais i les mencions admeten
  `@"entre cometes"`.

### TUI

- **`/graf`** per mirar i executar els grafs del projecte. No els edita:
  dibuixar vol arrossegar. Els passos surten a mesura que acaben i Esc
  talla.
- Les accions dels missatges són icones dibuixades, no text.


## 1.2.0 — 2026-09-15 — grafs

Un **graf** és un procediment dibuixat: quins passos es fan, en quin
ordre, i quina fletxa se segueix segons el que hagi sortit. Es dibuixa a
la vista **Grafs** (Ctrl+G) i es desa a `.gregal/flows/` **del projecte**,
perquè «com es revisa un PR aquí» és del repositori i ha de viatjar-hi.

Val la pena dir què **no** és, perquè amb el mateix nom es venen tres
coses: un graf d'execució no és un graf de dependències ni un graf de
coneixement, i **tenir-lo no et dona memòria ni context**. Serveix quan
el procediment es repeteix, quan un pas ha de veure el que ha fet
l'anterior, i quan després vols poder mirar d'on ha sortit un resultat.
Per a una pregunta d'un sol cop no val la pena i no s'ha de fer servir.
Tot això és a `docs/grafs.md`.

- **Editor visual.** Passos d'agent, d'eina i de nota; s'arrosseguen pel
  llenç i es connecten estirant des del punt de sota d'un pas fins a un
  altre. A cada fletxa s'hi escriu quan s'agafa.
- **Llenguatge de condicions curt a posta**: `clau`, `!clau`, `==`, `!=`
  i `conté`. Tot el que demani més ha de ser un pas d'agent, no mitja
  gramàtica nova.
- **L'estat passa de pas a pas** amb `{{clau}}`, més `last` i
  `<id>.error`.
- **Després d'un pas que falla només valen les fletxes amb condició
  escrita**; sense cap, s'atura i diu quin pas ha estat. Continuar per la
  fletxa sense condició passant un valor buit era la manera silenciosa
  d'equivocar-se.
- **Sostre de 100 passos.** Els cicles hi són a posta —reintenta fins que
  els tests passin— i sense sostre un cicle mal posat dona voltes.
- **Executar il·lumina els passos** a mesura que passen i deixa el resum
  a la conversa: un graf que s'executa i desapareix no serveix de gaire.
  Amb «sense demanar permís» les eines que en demanen passen; les
  denegades continuen bloquejades.
- El motor (`internal/flow`) no coneix ni model ni eines, així que es
  prova sencer sense cap proveïdor; el TUI i el mode `-p` hi poden
  endollar el mateix agent quan els toqui.

També:

- **Al tema fosc, `--hover`, `--raised`, `--edge` i `--red-soft` es
  definien amb ells mateixos** (`--hover:var(--hover)`). CSS descarta una
  definició circular i el token es queda sense valor: tots els *hover* del
  fosc eren transparents, sense cap error a la consola. Hi ha test.
- `max_steps` admetia fins a 50 tot i que la configuració ja deixava
  posar-ne més.


## 1.1.9 — 2026-09-15 — tema clar i preferències

- **Tema clar**, amb la seva taula a `docs/identitat.md`: els accents
  s'enfosqueixen perquè l'escuma i l'arena del fosc no passen AA sobre
  blanc. Surt del sistema si no tries, i el segueix si el sistema canvia.
  Fer-lo va destapar **24 colors escrits a mà** en `rgba()` fora dels
  tokens —entre ells **dos blaus de la paleta antiga** i una pila de vels
  `rgba(255,255,255,…)` que en clar són blanc sobre blanc. Ara són tokens,
  i el test d'identitat mira també els `rgba` de color, que el tema clar
  defineixi tots els tokens del fosc, i que els valors surtin del document.
- **Preferències** (⚙ o Ctrl+,): un sol lloc amb seccions i tries d'un
  clic. Aparença (tema, densitat, mida del text: mouen tot l'espaiat i la
  tipografia alhora), Conversa, Agent, i els proveïdors com a secció.
  Abans el ⚙ només obria proveïdors, la vista vivia al menú ⋯ i els
  permisos a la capçalera.
- **El clip obre un menú**: imatges, **carpeta com a context** (tria una
  carpeta del projecte i en posa l'arbre al missatge) i **canviar de
  projecte** (diàleg natiu a l'escriptori).
- **Icones d'enviar i adjuntar dibuixades**, no emoji: l'emoji canvia de
  forma i de color a cada sistema i desentonava.

## 1.1.8 — 2026-09-15 — l'escriptori recorda de què heu parlat

L'escriptori tenia el motor però li faltava el que fa que ChatGPT o
Claude es facin servir cada dia: saber quines converses has tingut i
poder-hi tornar.

- **Historial de converses.** Es desen soles en acabar cada torn (abans
  només clicant «Nova sessió», i cada cop en creava una còpia), sempre
  al mateix fitxer: si tanques l'app enmig, no perds res. Cada una té
  títol, tret del primer missatge teu. A la barra lateral, agrupades per
  data (Avui / Ahir / Aquesta setmana / Aquest mes / Abans), amb cerca,
  l'actual marcada i esborrar en passar-hi per sobre. Reprendre'n una la
  continua en comptes de clonar-la. Les converses velles, que no tenien
  títol, se'l treuen del contingut.
- **Una targeta per crida d'eina**, que evoluciona: en curs → ✓ feta o
  ✗ fallada, plegada, amb la sortida a dins i els errors oberts. Abans
  n'hi havia dues i la primera duia «pas 1 · 1 eines», que es repetia
  sol i ja sortia a Activitat.
- **Accions al missatge** en passar-hi per sobre: Copia a tots dos, i
  «Torna-ho a provar» a la resposta.
- **Botó «↓ Al final»** quan has pujat a llegir.
- **Ressaltat de sintaxi** als blocs de codi (comentaris, cadenes,
  números, paraules clau). Era el que més distància marcava.
- **Dreceres**: Ctrl+N conversa nova, Ctrl+F cerca converses, Ctrl+K al
  camp d'escriure, i Escape atura el torn des d'on sigui.

## 1.1.7 — 2026-09-15 — el TUI deixa de saltar

- **Es pot fer scroll.** PageUp/PageDown no estaven implementades
  enlloc, tot i que la barra d'estat anuncia «Pg↑↓ scroll» des de
  sempre: pujar a llegir la conversa era impossible si no sabies
  la drecera no documentada (shift+fletxa). Ara hi són, amb
  ctrl+home/ctrl+end als extrems; home/end es queden per al cursor
  dins del text. I la roda del ratolí ve activada de sèrie, com a
  opencode (`/mouse` la desactiva per seleccionar text del terminal).
- **Escriure ja no et baixa al final.** `View()` forçava anar al
  final cada cop que canviava l'alçada del viewport, i l'alçada
  canvia cada cop que s'obre o es tanca l'autocomplete: escrivint
  et tornava al final a cada tecla i el text apareixia i
  desapareixia. Ara només se segueix el final si ja hi eres.
- **Una sola animació, i que digui alguna cosa.** N'hi havia tres
  alhora en tres punts de la pantalla: la marea a la capçalera, el
  shimmer «TREBALLANT» al composer i el spinner a la barra. Queda
  el spinner del composer, que ara diu què passa («agent pas 7/40 ·
  bash go test ./...»), quant fa que hi és i que Esc atura. La
  barra d'estat no repeteix la frase: només el comptador de passos.
- **Tres veus a la conversa.** `TU ›` i `GREGAL ›` eren dues
  etiquetes bessones i una crida d'eina pesava igual que la
  resposta. Ara el teu missatge porta barra i fons propis (`▌`), el
  que fa l'agent —pensament, crides i resultats— va en un rail
  tènue (`│`), i la resposta no porta cap adorn. El pensament passa
  al rail: era el que es confonia amb el principi d'una resposta.
- **La resposta ja no arrossega una cua d'espais.** Glamour omple
  cada línia fins a l'amplada amb espais pintats: un bloc de fons
  en terminal fosc, i una cua a qualsevol còpia del text.
- **El sostre de passos passa de 10 a 40** (rang 1–200). Deu és poc
  per a una tasca de codi real —llegir quatre fitxers, un grep i
  editar-ne dos ja te'ls menja— i el torn s'acabava a mitges. Esc
  atura el torn, que és el control de debò.
- El marc del composer sortia dues columnes més ample que la
  capçalera: `Width` és el contingut i la vora hi suma 2.

## 1.1.6 — 2026-09-15 — capçalera neta, navegació a la lateral

- Les seccions (Agent, Objectius, Activitat, GitHub, Office)
  viuen a la barra lateral plegable, que recorda si la vols
  oberta o tancada; la capçalera queda en burger + projecte +
  model + mode + permís + menú ⋯ (Pla, Compara, Desfés, Vista).
- L'Esc amb el menú obert el tanca sense aturar el torn.

## 1.1.5 — 2026-09-14 — estil Claude Code + reintent per length

- Preguntes triables, todos amb checks, cua de tasques i onada pro.
- Reintent automàtic quan el raonament es menja el pressupost:
  la tasca ja no mor per `length`.
- Web: el model de configuració es tria d'una llista;
  desktop: `build-backend` troba Go fora del PATH.

## 1.1.4 — 2026-09-14 — Office amb l'agent + barra pròpia

- Office com a subfinestra amb l'agent i `@docx` de debò;
  selector de models (pill + `/model` al composer).
- L'escriptori estrena barra superior pròpia.

## 1.1.3 — 2026-09-14 — cap eina fantasma

- **El mode xat prometia eines que no tenia.** El prompt deia "POTS
  llegir el disc amb read/glob/grep" (des de la 0.9.17), però xat i
  consulta anaven per `ChatStream`, que no porta `tools`. Un model que
  s'ho creu —DeepSeek— escrivia la crida en el seu format natiu (DSML)
  dins de la resposta, i l'usuari veia
  `<｜DSML｜invoke name="glob">…` imprès en comptes d'una llista de
  fitxers. Ara **tot mode que promet eines passa per l'agent** (TUI i
  web): code amb permís, xat i consulta amb la política de només-lectura
  que ja hi era. Goal es queda parlant, que és el que ha de fer. El preu:
  el xat perd el text en directe (l'agent no fa streaming); recuperar-lo
  és el primer punt de la fase H del pla 1.2.
- **Xarxa de seguretat per al DSML.** Si un proxy filtra el markup igualment,
  `ChatWithTools` el converteix en `tool_calls` normals i el loop continua;
  `ChatStream` el treu del text i l'error diu quina eina volia cridar i per
  què no pot. El markup no arriba mai a la pantalla. Provat amb la cadena
  exacta que va sortir al terminal.
- **El xat recupera el text en directe (H0).** Nou `ChatStreamWithTools`:
  la via amb eines fa streaming i reconstrueix les `tool_calls` dels
  deltes de l'SSE (acumulades per índex: l'ordre d'arribada no és l'ordre
  de les crides). L'agent —i per tant el xat i la consulta— tornen a
  ensenyar el text mentre creix, al TUI (mateix streamer que abans) i a la
  web (bombolla viva que es tanca a cada crida d'eina). Amb això ja no hi
  ha cap via que hagi de triar entre veure el text créixer i poder cridar
  eines; el pas anterior d'aquesta mateixa versió havia pagat el streaming
  per la correcció, i ara no cal.
- **Escriptori: el markdown del model es pinta de debò.** El renderitzador
  només feia codi, negreta i salts de línia: les respostes sortien amb els
  `##` i els guions en cru. Nou `app/md.js` (títols, llistes amb nivells,
  cites, regles, taules, enllaços només http(s), èmfasi, caselles de tasca,
  codi amb capçalera i «copia»), amb tot el text escapat abans de construir
  res i tests propis.
- **Escriptori: Canvis, Fitxers i Terminal es quedaven a mitja pantalla**
  amb el xat visible a sobre, com una làmina. `setView` sí que posava
  `hidden` al xat, però `#main.on` té més especificitat que la regla
  d'agent d'usuari i la trepitjava. `[hidden]{display:none!important}` i
  els panells ocupen tota l'alçada.
- **Escriptori: detalls que feien pobre.** El fil d'Ariadna (`/ main`)
  trepitjava les pestanyes en amplades mitjanes; «mode codi» es partia en
  dues línies; l'`input` del Terminal era blanc sense tema; les targetes
  d'eina duien el glif ≋ cadascuna (cinc en columna per un torn) i el text
  de treball d'un pas sortia dues vegades (bombolla viva i «Pensant…»). Tot
  resolt: la branca s'amaga per sota de 1100px, els botons no es parteixen,
  els inputs dels panells porten el tema, les targetes van sense glif
  alineades sota el text, i el text de treball es queda apagat a la seva
  bombolla sense repetir-se.
- **TUI: cap línia més ampla que el terminal.** Test que pinta la vista
  sencera a sis amplades i onze estats; va trobar la capçalera (projecte o
  branca llargs) i la barra d'estat desbordant a 60 columnes. La capçalera
  escurça amb «…» i la barra cedeix per graons (context → model → rol)
  abans que l'estat del torn.
- **Windows: el Terminal de l'escriptori no podia engegar cap procés.**
  `/api/exec` feia `sh -c` a pèl i al portable moria amb «"sh": executable
  file not found in %PATH%»; l'eina `bash` de l'agent, en canvi, tirava
  amb `cmd`. Nou `internal/shell`, un sol criteri per a tots dos: `sh` si
  és al PATH, el `sh` del Git for Windows si hi és instal·lat (entén `&&`,
  pipes i `npm run dev`), i `cmd /C` com a últim recurs. `GREGAL_SHELL` ho
  força. Trobat conduint el portable, no els tests: a la màquina de
  desenvolupament `sh` sí que hi era.
- **Mòbil: les pestanyes Agent/Objectius/… no es veien.** Dues causes
  sumades: per sota de 760px van a una fila sota la capçalera, però la
  barra de sessions (G1) va arribar més tard i ocupava el mateix lloc; i
  l'`overflow:hidden` que J4 va posar a `#top` per a l'onada retallava la
  fila, que és filla de la capçalera però viu fora de la seva caixa. Ara
  van a sota de la barra de sessions i `#top` no retalla (l'onada es
  retalla dins de la seva franja). Verificat amb `elementFromPoint` al
  mig de la fila: torna la pestanya, no el fons.
- **Escriptori: selector de models.** El pill «model …» de la capçalera és
  un botó (i `/model` al composer): llista el que cada proveïdor anuncia
  ara mateix (`/api/models`), agrupat, amb filtre, fletxes, l'actual
  marcat i els proveïdors que no responen dits en clar; triar-ne un el
  valida al servidor (`/api/model`) i el fixa per al rol actiu només en
  aquesta sessió, com el `/model` del TUI. I al quadre de configuració
  (⚙ → Providers i rols), «Assigna rol» tria el model d'una llista que
  s'omple amb el que anuncia el provider triat (i canvia amb ell), amb
  «altre…» per escriure'l a mà si cal. Abans a la web s'havia d'escriure
  el nom a mà a tots dos llocs.
- **Escriptori: l'Office deixa de ser un formulari.** Deixa caure un
  .docx/.xlsx/.pptx (o tria'l) i s'obre en una **subfinestra lateral** que
  es queda mentre parles amb l'agent; hi ha peticions ràpides per tipus
  (resumeix, corregeix, tradueix, explica les dades…) i una lliure, que
  s'envien a l'agent amb el document adjunt (`@ruta`) perquè hi treballi
  amb `office_read`/`office_edit`; quan acaba el torn el document es
  rellegeix sol i es pot baixar tal com ha quedat. La pujada torna la ruta
  del fitxer al disc (`path`) per fer-ho possible. En pantalles estretes la
  subfinestra ocupa tot l'ample. Nou `app/office.js`.
- **Web: `@document.docx` adjuntava el zip.** `expandMentions` llegia els
  office com a text pla (bytes del zip al prompt); ara passa per
  `OfficeRead`, com al TUI. I una ruta absoluta de Windows (`C:\…`) es
  tractava com a relativa i s'enganxava darrere del workspace: el `:` i la
  `\` ara són vàlids a la menció i `IsRooted` decideix. Amb test que munta
  un .docx real en memòria.
- **Escriptori: barra superior pròpia.** La finestra ja no porta la barra
  de títol de Windows a sobre, d'un altre color: la capçalera de l'app fa
  de barra (arrossegable pels buits) i els botons minimitza/maximitza/tanca
  els pinta el sistema dins la mateixa franja amb els colors de la marea
  (`titleBarStyle: hidden` + `titleBarOverlay`). Al Mac, lloc per als
  semàfors a l'esquerra. Al navegador no canvia res.

## 1.1.2 — 2026-09-14 — identitat única + dist-win que sí porta backend

- Una sola paleta Gregal (`docs/identitat.md` com a font de veritat):
  la web i l'escriptori deixen el blau genèric i passen als colors
  de la marea; Android com a comandament (pla 1.2).
- `dist-win` produïa un portable sense backend i sense signatura:
  ara l'exe de Windows porta el backend integrat i compila sense
  signar (winCodeSign no s'extreu a Windows).
- `package-lock` de l'escriptori al dia (era de la 0.9.6).

## 1.1.1 — 2026-09-14 — cap torn en blanc

- **Un torn que no responia i no deia per què.** Amb un model de raonament
  i `max_tokens` curt, el pensament es menja tot el pressupost i la
  resposta ja no hi cap: el proveïdor tanca amb `finish_reason: "length"`
  i zero tokens de contingut. `ChatStream` no mirava mai el
  `finish_reason` i tornava `("", nil)`, o sigui que el TUI pintava una
  línia en blanc i no hi havia res a què agafar-se. Ara l'error diu quants
  caràcters ha pensat i que cal pujar `max_tokens` del rol. Si hi ha text,
  encara que sigui tallat, es conserva: val més mitja resposta que un
  error. `Chat` i `ChatWithTools` tenien el mateix punt cec; a
  `ChatWithTools` el contingut buit amb `tool_calls` continua sent vàlid,
  que el torn és la crida. El TUI, com a xarxa de seguretat, ja no pinta
  mai un torn buit.
- **La línia d'onada era una barra massissa.** `waveLine` repetia "≋" a
  amplada completa i era el més pesant de la pantalla. Ara l'onada
  s'esmorteeix cap als extrems: separa igual i sembla volguda.
- **A la benvinguda hi faltava el mode CONSULTA**, que existeix, té
  insígnia i surt al composer. També tenia una pancarta de 32 columnes
  fixes que no seguia l'amplada i línies en blanc descordades. Ara hi són
  els quatre modes, alineats.

## 1.1.0 — 2026-09-14 — l'escriptori deixa de ser un mirall

Fins ara l'app d'escriptori era una finestra Electron sobre la webapp, i
la webapp tenia una sola conversa. Aquesta versió obre la porta a fer-hi
la feina diària sense tornar al TUI.

- **Sessions en paral·lel (G1).** El servidor deixa de tenir una única
  conversa: `X-Gregal-Session` (o `?session=`) tria pestanya, cadascuna
  amb la seva conversa, mode, rol i permisos. Sense id tot va a la sessió
  `default`: Android, VS Code i Telegram no s'han de tocar. S'acaba el
  409 "ja hi ha un agent en marxa" quan el que volies era una altra cosa.
  Nou `POST /api/agent/cancel` per aturar el torn des de qualsevol client.
- **Workspaces (G2).** El directori de treball era `os.Getwd()` a
  l'arrencada; ara és per sessió i es canvia amb `/api/workspaces`, amb
  recents desats a `~/.local/share/gregal/workspaces.json`. Dues
  pestanyes, dos repositoris. Amb més d'una sessió viva, `/rewind` i els
  checkpoints es filtren al workspace propi per no desfer la feina de
  l'altra pestanya.
- **Fitxers i diffs (G3).** `/api/tree`, `/api/file` i `/api/diff`
  (fitxers → hunks → línies, en JSON). Totes rebutgen `..`, rutes
  absolutes i `~`.
- **Revisió de canvis amb accepta/descarta (G4).** Pestanya *Canvis*:
  diff acolorit per hunk i `/api/diff/discard` per desfer-ne un de sol
  (`git apply -R` del pegat), un fitxer sencer, o esborrar un fitxer nou.
  És el flux que abans només existia al terminal.
- **Arbre de fitxers i visor (G5)** amb marca d'estat git, i doble clic
  per posar el fitxer al missatge.
- **Composer de debò (G6).** Ordres `/` amb menú, `@fitxer` amb
  autocompleció real (abans era text del placeholder) i HUD de cost.
- **Electron natiu (G7).** `contextIsolation` + `preload` (abans la
  finestra no ho declarava), notificació quan acaba un torn sense focus,
  *Obre projecte…* amb diàleg natiu, *Sessió nova* (Ctrl+T), *Canvis*
  (Ctrl+D), mida i posició recordades i auto-update opcional amb
  electron-updater.
- **Processos en segon pla (G8/H3).** `/api/exec` + pestanya *Terminal*, i
  les eines `bash_background`, `bash_output` i `bash_kill`: el bash de
  l'agent té 30 s, això no. Es maten per grup (matar `sh` deixava els
  nets vius) i amb la sessió. Mateixa política de permisos que el bash:
  el terminal no és una porta del darrere.
- **UI modular.** `index.html` ja no creix: el que és nou viu a
  `internal/web/app/*.js` com a mòdul ES, servit des de l'`embed.FS`.
- **Contracte i CI (fase F).** `docs/api-contract.md` documenta totes les
  rutes i events; un test (`TestContracteAPIDocumentat`) falla si se
  n'afegeix una sense documentar. La CI feia servir Go 1.24 amb un
  `go.mod` que en demana 1.27 — ara llegeix `go-version-file`. I el test
  `/attach` tenia una ruta absoluta de la màquina de desenvolupament: mai
  hauria passat a la CI.
- **Contenció de rutes a Windows.** `filepath.IsAbs` hi demana lletra
  d'unitat, de manera que `/etc/passwd`, `\Windows\System32\…` o
  `C:fitxer` passaven per relatives i s'unien tan tranquil·lament al
  projecte: `safeJoin` (`/api/tree`, `/api/file`, `/api/diff`) i
  `InsideProject` (el pas automàtic de write/edit dins del projecte) les
  deixaven entrar. Ara ho mira `tools.IsRooted`, que no depèn del GOOS on
  corre. Només afectava el binari de Windows, que és el que distribueix
  `dist-win`.
- **Descartar un hunk ja no reescriu el fitxer sencer.** Amb
  `core.autocrlf=true` (el que ve de sèrie al Git de Windows) el
  `git apply -R` de G4 convertia tot el fitxer a CRLF: desfeies una línia
  i te'n quedaven setze de modificades. Si el fitxer és LF pur, l'apply va
  amb el filtre apagat.
- **Els tests ja no toquen el `$HOME` de debò.** Aïllaven el directori
  d'usuari només amb `HOME`, però `os.UserHomeDir()` a Windows llegeix
  `USERPROFILE`: `go test ./...` llegia —i sobreescrivia—
  `~/.local/share/gregal/history`. També hi havia tests que construïen
  JSON enganxant rutes sense escapar (`\U` de `\Users` no és cap escapada)
  i tests de POSIX (permisos 0600, backends de porta-retalls, servidors
  MCP amb shebang) que a Windows petaven en comptes de saltar-se.
- **Animacions de la marea al TUI.** El buit de la capçalera entre el logo
  i la versió no feia res; mentre hi ha feina hi passa una onada. A
  "TREBALLANT" hi passa una cresta d'escuma per sobre i al costat el temps
  del torn: saber que fa 2m04s que hi és treu l'angoixa de no saber si
  s'ha penjat. El context passa de percentatge a barra amb resolució de
  vuitens, que batega per sobre del 80%. En repòs no s'hi encén res: el
  tick va a mig segon i qualsevol animació hi parpellejaria.

## 0.9.17 — 2026-09-14 — verificació només amb feina real

- L'auto-verificació només corre si el torn ha tocat fitxers
  (journal o git diff): en xat pur ja no surt el bloc VEREDICTE.
- Regla anti-soroll al revisor: sense canvis ni eines → APROVAT
  d'una línia; mai CAL REVISAR dient alhora "res a validar".
- Mode xat: el prompt deia "no inspeccionis" però la política
  permet llegir — ara diu POTS llegir amb read/glob/grep i
  l'assistent ja no s'inventa límits.

## 0.9.16 — 2026-09-14 — avís Model access del Zen

- Quan el Zen torna 500 "Internal server error" (model
  desactivat al workspace — Model access, típic sense zero
  data retention), l'error ja diu on activar-lo en comptes
  de deixar-te endevinant.

## 0.9.15 — 2026-09-14 — permissiu + office a l'escriptori

- Mode permissiu (l'agent tira sense demanar; deny bloqueja):
  TUI `/permissiu [on|off]` (cobreix agent + /write + /edit),
  API `POST /api/permissive`, botó ◇/◆ a la web (només sessió).
- Web/desktop: vista Office (puja docx/xlsx/pptx, llegeix,
  posa valors a cel·les, cerca/substitueix, baixa el fitxer).
- Desktop 0.9.15 amb backend integrat al dia.
- Fix: /api/state es penjava (mutex) en afegir-hi permissive.

## 0.9.14 — 2026-09-14 — errors de provider sencers

- Els errors HTTP del provider (401/500/…) ara mostren el cos
  SENCER (fins a 2000 caràcters, abans 200-300) i amb un sol
  prefix: el motiu real (model inexistent, clau dolenta, …)
  ja es llegeix al TUI sense haver d'endevinar.

## 0.9.13 — 2026-09-14 — gregal config

- NOU `gregal config`: assistent per posar claus api (tria
  provider, enganxa la clau sense eco, la prova contra
  /models i la DESA al disc, permanent). `config list` i
  `config set-key <prov> --stdin [--persist]` per scripts.
- El config ara força 0600 a cada Save (abans només en crear).
- Neteja: el probe GET /models vivia copiat 3 cops (web,
  telegram, tui); ara és `llm.ProbeModels` compartit.

## 0.9.12 — 2026-09-14 — claus al TUI

- En triar un provider sense clau (/model, menú de models), el
  TUI ho avisa i la següent línia es menja com a secret: sense
  eco a la pantalla, sense historial d'entrada, sense conversa.
- /provider key <nom> sense clau també la demana; amb clau
  inline funciona com abans. Esc cancel·la la captura.
- Literal = només memòria (mai al disc, test que ho afirma);
   o buit persisteix al config.

## 0.9.11 — 2026-09-14 — office

- Word/Excel/PowerPoint (.docx/.xlsx/.pptx) amb stdlib, sense
  dependències: `office_read` (text/dades) i `office_edit`
  (set_cell xlsx amb números numèrics, replace docx/pptx fins i
  tot amb text partit en fragments). Tot passa pel journal:
  /rewind ho desfà. Formats antics (.doc/.xls/.ppt) deriven a
  LibreOffice amb la comanda exacta.
- TUI: /read i @adjunts entenen office; /permissions els llista
  (read=allow, edit=demana permís).
- API nova /api/office/{upload,read,edit,download} per a l'app
  (el fitxer viu al mòbil: puja en base64, edita al servidor,
  baixa el resultat). Android 0.6.8 amb diàleg Office complet.

## 0.9.10 — 2026-09-13

- Diff sense "+" fantasma: el salt final no compta com a línia.

## 0.9.9 — 2026-09-13

- Alt+Enter fa salt de línia de debò (el textarea ignora l'enter amb
  modificador; s'insereix a la posició del cursor). També Shift+Enter.

## 0.9.8 — 2026-09-13 — edició TUI

- Identitat "la marea": paleta pròpia (escuma #7FD4C1, arena #F2E7C9,
  blau llacuna), onada ≋ sota la capçalera, pancarta de benvinguda,
  eines amb capçalera ≋ nom i resultat ✓/✗ nom.
- Diffs inline: cada write/edit/patch de l'agent mostra el canvi
  (+ verd / − vermell, retallat a 40 línies). Nova ordre /diff
  (canvis de la sessió + git).
- Entrada multilínia (textarea, alçada 1..6): Enter envia,
  Alt+Enter fa salt de línia. Suggeriments només en 1 línia.
- Esc atura la feina en curs (com Ctrl+C). El raonament intern
  ja no cau en silenci: comptador "ha pensat N caràcters".

## 0.9.7 — 2026-09-13

- Cancel·lació amb Ctrl+C al TUI: la primera pulsació cancel·la la crida
  activa (xat, agent, revisor, comparació o compactació), la segona surt.
- Comparació paral·lela cloud (`/api/parallel`, TUI, web, Android): mateix
  missatge a tots els rols alhora per triar model amb dades.
- Rol inicial coherent amb el mode a tots els clients (code→code…).
- Escriptura del pla completada: E1 tancada aquí (tots els fronts).

- TUI amb popup central `/settings` (mode, rol, model, revisor, permisos,
  providers i sessions), navegació amb Esc i animació de treball.
- Integració read-only de GitHub: `gh_issue` i `gh_pr` per consultar issues,
  PRs, diffs i checks sense exposar una shell arbitrària.
- Menú de providers amb prova de connexió, models vius i assignació al rol
  actiu; claus sempre emmascarades.
- App desktop 0.9.6: backend gestionat, port dinàmic, token local compatible,
  arrencada sense flaix blanc i pantalla d'error útil.

- Bearer-only a `/api/*`, `gregal --doctor`, rewind segur i clients desktop,
  Android i VS Code actualitzats.
- Router per tasca, pressupost, memòria persistent, multimodalitat, MCP,
  revisor estricte i delegació read-only en paral·lel.

[0.9.6]: https://releases.example.org/gregal

### Added
- **The working folder can be chosen from the phone.** Until now the folder was whatever the server had when it started, and the app had no way to change it: to work on another project you had to go to the computer. Preferences now has a *Working folder* card with the folder in use, its branch and a *Change* button that opens a picker with the remembered projects (the server marks the ones that are gone) and a disk browser that flags git repos and starts at the folder you are already using, plus a field for typing a path. All three calls go through the server's own rules: the folder must exist and be inside your roots, and if a job is running the picker says so plainly instead of failing mid-run.

### Added
- **Add a provider from the phone.** The Setup card only ever offered a fixed list plus a key field: a server of your own, another OpenAI-compatible endpoint — anything missing from the catalogue — could not be added at all, so the model list stayed stuck on whatever the server already had. There is now a *Add a new provider* row with name, URL and key, validated locally with the same rules the server enforces (name of letters/digits/dashes/underscores, URL starting with http:// or https://) so a typo fails instantly instead of on a round trip, and the server's answer — saved, or the reason it refused — is shown as it comes.
