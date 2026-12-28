# Coneixement dels vents

## Crear l’Ada des d’un perfil propi

1. Al web, a l’escriptori o a Android, obre l’equip de Vents. Prem **Importa un agent**, al costat de **Crea un vent**. Si ja veus l’avís de l’Ada a l’inici, també pots començar per allà.
2. Tria el perfil d’Hermes detectat al servidor connectat. Si en falten, prem **Torna a buscar** i comprova que el teu compte tingui accés al perfil. La tria manual de carpetes a **Altres opcions** és opcional.
3. Revisa la selecció. Les skills personals i apreses d’Hermes es premarquen en crear un vent. Pots filtrar pel nom i el tema o prémer **Cerca dins les instruccions**. Obre una fitxa per llegir-la sencera. Canviar el filtre conserva la selecció. La casella **Visibles** compta les skills marcades dins del filtre actual. Una ratlla indica una selecció parcial. Marca la casella per afegir-les totes o desmarca-la per treure només les visibles. **Tria les apreses** afegeix les apreses visibles i conserva la resta de la selecció. El total indica quantes en queden amagades pel filtre. **Desmarca-ho tot** també treu les skills que no es veuen.
4. Escull **Un vent nou**, escriu **Ada** i prem **Revisa la importació**. Si ja tens l’Ada, tria **Vents concrets** per actualitzar-la. Només comparteixis les instruccions amb tot el compte si vols que també estiguin disponibles per a Codi i la resta de vents.
5. Comprova el destí, els avisos sobre eines d’Hermes, els noms repetits i les diferències de versió. Prem **Importa** per copiar les noves. Si el perfil o el destí han canviat durant la revisió, torna a obrir la llista i revisa-la de nou. Quan hi hagi un sol vent de destí, pots obrir-ne la conversa o les skills.

En perfils detectats, primer s’obren les capçaleres. Gregal llegeix les instruccions en desplegar una fitxa, cercar dins del contingut o revisar la selecció. Aquestes operacions es fan al servidor sense consultar el model. Si puges fitxers des del dispositiu, les instruccions seleccionades s’envien al servidor en revisar la importació.

Pots importar fins a 500 skills per operació, 256 KiB per fitxa i 8 MiB en total. Amb **Selecciona un lot**, crea l’Ada amb el primer lot i afegeix els següents al mateix vent. Si dos fitxers tenen el mateix nom, tria’n un. Gregal conserva les versions que ja té el destí.

La importació visual copia el nom, la descripció i el cos de cada `SKILL.md`. Si el perfil del servidor conté un fitxer SOUL.md de fins a 16 KiB, també pots revisar i editar les instruccions de personalitat abans de marcar que les vols copiar al vent nou. No se sincronitzen fitxers adjunts, credencials, records ni converses. Si el text inclou secrets, també es copiaran. L’Ada és un vent nou. Personalitza’n el perfil a El meu equip. Per copiar carpetes de skills d’Hermes amb recursos locals, consulta primer `gregal skills import --dry-run`. Aquesta ordre opera sobre les skills generals de la instal·lació.

## Com es consulta el coneixement

### Comprovar si l’Ada ha obert una skill

1. A **Skills** del vent, obre una fitxa activa i prem **Prova al xat**. Revisa el missatge preparat i envia’l. També pots escriure «Fes servir la skill conciliacio-bancaria».
2. Mira **Ha consultat** a la resposta. Si hi ha més d’una lectura, desplega els passos per consultar els noms. La lectura confirma que el vent ha obert la fitxa. Per saber si ha seguit els passos, comprova el resultat i les proves.
3. Si la consulta directa funciona però amb les teves paraules no la troba, desa una **Frase d’activació**. Per exemple, associa «tancar la caixa» a `monthly-close` i pregunta «M’ajudes a tancar la caixa avui?». La frase ha de tenir almenys dues paraules i un màxim de 96 caràcters. És privada del vent i cal tornar-la a configurar si canvies el contingut o copies la fitxa.
4. Si la fitxa continua sense aparèixer, revisa el vent, el compte i l’estat de la skill. Una fitxa caducada o pendent de revisió pot estar bloquejada. Una skill que indica com fer servir una eina externa necessita que aquesta eina sigui accessible i autoritzada.

### Què arriba al model

L’índex curt prioritza les skills del vent. Està limitat a 4.000 caràcters per defecte. El servidor admet `GREGAL_SKILL_INDEX_CHARS` entre 512 i 32.000. El cost en tokens varia segons el model.

En una consulta directa, una delegació o una rotllana, Gregal compara les paraules de la petició amb les fitxes del vent i del compte, incloses les que no caben a l’índex. Demanar una skill pel nom té prioritat sobre una frase d’activació. Gregal pot consultar automàticament fins a dues fitxes amb un límit conjunt d’uns 8 KiB. Respecta els permisos i exclou els esborranys, les versions arxivades i els fitxers del projecte de la lectura automàtica. Una correcció durant l’encàrrec pot fer que el vent obri una altra fitxa.

El vent pot demanar la versió sencera amb `skill(name="nom")`. La cerca `skill(action="search", name="termes")` revisa noms, descripcions i contingut de skills habilitades i mostra fins a vuit coincidències. Les guies internes de Gregal es recuperen segons la pregunta. Per exemple, el Bibliotecari és un servei per consultar i revisar el coneixement de cada vent.

## Revisió

Al perfil del vent, obre **Bibliotecari → Suggeriments de skills**. La revisió compara textos normalitzats, busca peticions repetides i assenyala preguntes que mencionen Gregal i no coincideixen amb cap fitxa. Examina com a màxim 80 peticions breus del fil actual. Les coincidències són pistes que cal revisar. Per consolidar dues fitxes, edita la que vols conservar abans d’arxivar l’altra.

## Avisos de perfils del servidor

A l’inici apareix un perfil cada vegada. El comptador **Següent perfil** recorre la llista. Els avisos de perfils vinculats van davant dels nous. **Revisa les skills** proposa el vent vinculat al perfil. Si coincideix el nom però encara no hi ha vincle, tria expressament el destí. **Descarta** amaga l’avís fins que canviï el perfil i conserva el vincle.

El servidor compara els noms, la mida i la data de modificació. El recompte inicial pot incloure fitxers arxivats o no vàlids que es filtren en obrir el perfil. L’avís apareix dins l’aplicació.

Gregal detecta Hermes a HERMES_HOME, ~/.hermes i les ubicacions hermes de LOCALAPPDATA i APPDATA a Windows, tant per al perfil principal com per als agents de profiles/. En un servidor personal també hi accedeix el client autenticat amb el token del propietari. En comptes amb nom es comproven les ubicacions autoritzades, incloses .hermes i hermes dins del directori personal i de les arrels permeses. Un perfil amb SOUL.md es pot importar sense skills si es marca explícitament la còpia de la personalitat. Si un perfil queda fora d’aquestes ubicacions, l’administrador pot establir la variable d’entorn `GREGAL_AGENT_PROFILES` abans d’iniciar el servidor. El valor és un objecte JSON amb el nom exacte del compte i les arrels absolutes dels perfils autoritzats. Exemple fictici per a un servidor Windows:

```json
{"carla":{"Hermes · Ada":"C:/Agents/Hermes/profiles/ada"}}
```

L’arrel ha de contenir una carpeta de skills o un SOUL.md. L’assignació concedeix al compte accés de lectura als SKILL.md del perfil i a SOUL.md si existeix. No la configuris per a perfils que no pertanyin a la persona. No s’associa cap compte només perquè coincideixi el nom.

## Crear i mantenir skills

Al web, tria **El meu equip → Skills → Crea una skill**. A Android, toca el llibre al costat del vent o ves a **Perfil → Skills → Crea una skill**. Amb **Escriu-la a mà**, redacta el nom, el criteri d’ús i les instruccions sense enviar-los al model. També pots explicar el procediment i prémer **Genera** per demanar un esborrany al model configurat. Revisa el nom, el criteri d’ús i les instruccions abans de desar-les. Al web també pots convertir una petició repetida de **Suggeriments de skills** en un esborrany.

Per adaptar una skill existent, tria **Millora la skill** en una fitxa sense fixar. El model rep la petició de canvi i la fitxa actual, fins a 16.000 bytes. En desar la revisió es conserva la versió anterior a l’arxiu durant 30 dies. Si una altra persona o sessió l’ha modificada, torna a obrir la fitxa abans de desar.

Després d’una tasca complexa al xat directe del web o Android pot aparèixer «Converteix-ho en una skill». El vent té en compte la varietat d’eines i els errors resolts en un mínim de cinc passos. No ho proposa en mode autònom ni en torns parcials, represos o derivats a segon pla. «Ara no» descarta la proposta. Revisa la petició, els noms de les eines i la resposta resumida abans de generar l’esborrany. Treu-ne qualsevol dada privada. La skill només es desa per a aquest vent quan ho confirmes.

## Aprenentatge del vent

Al Bibliotecari, obre les opcions d’aprenentatge de la secció **Skills**. A Android, usa el selector de secció per veure també les notes, les versions arxivades i l’activitat. Els esborranys automàtics estan desactivats d’entrada. Si els actives, després d’un torn complex del xat directe el vent pot enviar al model fragments filtrats de la petició i la resposta i els noms de les eines. Una segona consulta revisa el procediment. Els filtres poden deixar passar dades privades. Evita aquesta opció en converses sensibles. Com a màxim s’intenta un esborrany per hora i vent. Se’n conserven cinc fins a 30 dies. Revisa, edita i desa o descarta cadascun. El vent no pot usar-los abans que els desis. Desactivar l’opció atura noves propostes i impedeix desar les que estan en curs.

A cada skill del Bibliotecari, «Valora o comparteix» permet indicar si ha funcionat o copiar-la a un altre vent del mateix compte. Cal confirmar la còpia completa. Revisa si conté informació privada. La còpia conserva les instruccions i és independent. No sobreescriu noms existents, ni transfereix converses, valoracions o memòria.

La cerca de skills del vent retorna fins a tres coincidències per text i qualitat. Si hi ha un proveïdor de vectors configurat pots activar la cerca semàntica per vent. Envia la consulta i noms i descripcions filtrats de fins a 256 skills pròpies al proveïdor. La cerca textual continua si falla.

A «Revisa les skills» o de matinada, el Bibliotecari resumeix les darreres 24 hores a partir de les 80 activitats més recents. Assenyala còpies, temes per reforçar i fitxes que cal verificar. «Consolida» arxiva una còpia si en queda una altra amb instruccions idèntiques. Les versions anteriors es poden recuperar durant 30 dies. Les mètriques d’una versió compten les consultes al xat directe, les proves automàtiques posteriors, les valoracions i les edicions. L’èxit d’una prova del torn no garanteix que la skill sigui correcta.

Si demanes al vent que aprengui un procediment al xat, revisa les instruccions de la targeta abans de prémer **Desa**. Pots rebutjar la proposta. El vent no pot substituir una fitxa personal, importada o fixada per aquesta via.

## Biblioteca de vents

A l’equip, **Biblioteca** permet consultar els vents actius i arxivats i les còpies conservades. Tria una fitxa, quina informació vols transferir i el vent de destí. Revisa i confirma. Si la versió ha canviat, torna a obrir la fitxa. El servidor conserva una còpia del destí abans de modificar-lo. Si la resposta es perd, comprova primer el resultat. Al web, **Comprova** torna a llegir el destí sense repetir la transferència. L’exportació des del web pot contenir dades privades.
