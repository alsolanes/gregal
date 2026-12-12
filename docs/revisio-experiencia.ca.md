# Revisió del mode General, Codi, Vents i Android

Per reproduir les portades amb un projecte buit, executa `node scripts/preview-isolated.cjs` des de l'arrel. El procés crea una carpeta temporal i hi deixa el binari, les dades i la configuració de prova. És un perfil separat, sense aïllament del sistema de fitxers. No hi introdueixis claus reals. Atura'l amb Ctrl+C.

## Recorreguts revisats

Al navegador, `/` obre General i el selector porta a `/codi/` o `/vents/`. La finestra d'Electron conserva la navegació de l'escriptori. General fa servir el compositor, l'historial i el motor de sessions de Gregal. En el mode predeterminat el client envia els torns a `/api/v2/runs`. Les eines disponibles depenen del model, el mode actiu i els permisos del projecte. El selector canvia la vista i manté els permisos. Les converses es desen al servidor. Abans d'enviar informació sensible, comprova la carpeta i el model actius.

1. **Codi.** Amb canvis locals, la portada mostrava quants fitxers havien canviat però deixava a l'usuari la redacció del primer encàrrec. Les tres dreceres preparen un text editable. Comprova amb Tab que el recompte de canvis conserva el focus mentre s'actualitzen les dades. Prova les dreceres amb text ja escrit.
2. **Vents.** La portada amagava el destinatari quan hi havia Gregal. Ara es pot triar un especialista després de redactar el missatge. Amb dos vents configurats, comprova que s'obre una sessió nova del destinatari triat i que si falla la creació es conserva l'esborrany. Els fils existents mantenen els seus participants.
3. **Android.** Una única app incorpora el selector Vents i Codi al menú lateral. A la portada de Vents, la mascota reflecteix l'estat de Gregal i els suggeriments afegeixen text a l'esborrany sense enviar-lo. Les captures de Robolectric cobreixen el tema clar i el fosc. Cal validar amb teclat real, TalkBack, text ampliat i pantalla horitzontal.
4. **Atura.** La prova de regressió cancel·la el torn durant la primera de dues escriptures. El bucle conserva el resultat de la primera, marca la segona com a pendent sense executar i evita la síntesi final. Cancel·lar no desfà cap operació ja executada.

## Prova amb model real

En una carpeta temporal i amb un perfil de prova, DeepSeek V4.1 Flash via OpenCode Go ha respost tres peticions des de General a la mateixa conversa. Al primer torn ha calculat 57 unitats lliures a partir d'un inventari fictici i ha demanat `web_search` amb «Museu Picasso Barcelona web oficial». Al segon ha cridat `read` i recuperat el contingut d'un fitxer nou. Al tercer ha respost 37 a la suma de 14 i 23 sense cridar eines. Les escriptures i la terminal estaven desactivades en aquest perfil. La comprovació de la interfície de les tres lectures de Codi s'ha fet amb un model simulat.

DeepSeek V4.1 Flash via OpenCode Go, en mode d'inspecció amb un límit de tres passos. En un directori temporal, un inventari fictici contenia 43 unitats, 17 reserves i el codi FAR-82. El primer pas va fer una lectura i el segon va donar el codi i les 26 unitats lliures. Temps total de la CLI de 20,9 segons. Una sola mostra no permet atribuir la latència al proveïdor ni estimar el rendiment de tasques llargues.

## Comprovacions de l'espai de treball a Windows

Amb un perfil temporal, l'aplicació Electron ha obert una pestanya amb una pàgina local, ha canviat el zoom i ha minimitzat i restaurat el navegador. El terminal PowerShell ha executat `echo GREGAL_OK`. La cerca amb `Ctrl+Maj+F` permet localitzar la línia de resposta i saltar entre coincidències amb Retorn i Maj+Retorn.

El visor ha ampliat un PNG al 200 % amb doble clic i ha saltat a la tercera de quatre diapositives d'un PPTX. A la web, la càrrega per blocs d'un PDF de sis pàgines ha permès arribar a la darrera pàgina. El selector ha filtrat un catàleg simulat per capacitat i per nom. Una lectura simulada ha permès desplegar els arguments i veure el resultat.

Per repetir la prova de represa després d'una pregunta, executeu `go test ./internal/web -run '^TestCrewAsksAndResumes$' -count=10`. Si hi ha una lectura simultània a Windows, el servidor torna a provar d'esborrar l'estat quan rep un error de compartició. El resultat ja s'ha lliurat i no s'ha de publicar dues vegades.

## Validació pendent per ordre de prioritat

1. **Continuïtat.** Tallar la connexió mentre una eina està en marxa, reconnectar i recuperar el mateix torn. Verificar que no es repeteixen escriptures ni es perden les peticions de permís.
2. **Resultats del model.** Repetir les mateixes tasques petites i llargues amb proveïdors reals. Mesurar temps fins al primer text útil, proporció de tasques amb proves superades, reintents i cost per tasca resolta. Separar les esperes d'aprovació de la latència del model.
3. **Vents en segon pla.** Comprovar amb dos fils simultanis que cada avís torna al fil correcte, que les instruccions noves arriben al destinatari visible i que l'usuari pot aturar una feina sense afectar l'altra.
4. **Qualitat visual.** Revisar amb historial llarg, noms extensos i ampliació al 200 %. Al projecte buit de Codi la barra lateral repeteix el text d'estat buit a Projectes i Converses. Cal mantenir una sola explicació quan coincideixin els dos estats.
