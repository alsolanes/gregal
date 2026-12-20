# Gregal Android: UI a nivell professional — exploració i maqueta

19 de desembre de 2026. Maqueta interactiva: [`mockups/android-pro.html`](../mockups/android-pro.html)
(sis pantalles, temas fosc i clar, mesures en dp). Documents de referència:
[`identitat.md`](identitat.md) (paleta i lletra), [`android-gregal-direccio.ca.md`](android-gregal-direccio.ca.md)
(direcció visual vigent), [`android-assistent-experiencia-v2.ca.md`](android-assistent-experiencia-v2.ca.md)
(producte) i [`navigation.md`](navigation.md).

**Avís d'honestedat:** l'«estat actual» de la taula de sota es deriva dels documents i del codi
llegits en aquesta revisió (2.1.27), no d'una auditoria exhaustiva sobre emulador. Allò marcat
❓ cal verificar-ho contra la build actual abans de planificar feina.

## 1. Què vol dir «nivell professional» aquí

Les apps de referència (Material 3 ben aplicat, assistants com dots o Duet) no destaquen per
efectes, sinó per disciplina. Per a Gregal, que té una identitat pròpia («Instrument»:
grafit, accent blau serè, IBM Plex, sense glow, elevació per to), el salt professional vol dir:

1. **La identitat no es toca.** Res de l'estètica per defecte de les eines d'IA (slate blau-negre,
   accent periwinkle, glow ambiental, Inter). El que es millora és l'execució, no la paleta.
2. **Edge-to-edge de veritat.** Barra d'estat i de navegació transparents, contingut que passa per
   sota amb degradats, `WindowInsets` gestionats a tot arreu (inclòs el teclat: el compositor hi puja
   sense salts).
3. **Tots els estats dissenyats.** Carregant (esquelets), buit, sense connexió, error amb recuperació,
   treballant en segon pla. Una app professional no té pantalles «no previstes».
4. **Moviment amb física i amb fre.** Transicions curtes basades en molla, elements compartits entre
   llista i detall, i respecte absolut a «moviment reduït» del sistema.
5. **Accessibilitat mesurable.** Contrast AA a tot (ja hi ha tests a `internal/tema`), objectius de
   48 dp, etiquetes de contingut, escalat de lletra del sistema sense trencar les pantalles.
6. **Una acció principal per pantalla i res de modals inoportuns.** Decisions en línia al fil;
   actualitzacions i avisos discrets, mai diàlegs en obrir l'app.
7. **Enrere predictiu i navegació del sistema.** Gestos coherents amb Android 14+ i transicions
   «back to home».

## 2. On som i quin salt falta

| Principi | Què fan les professionals | Gregal avui (segons docs/codi) | Salt a fer |
|---|---|---|---|
| Capçalera edge-to-edge | Transparent, el contingut hi passa per sota | Especifica `android-gregal-direccio.ca.md` §4; implementació per verificar ❓ | Auditar pantalla per pantalla amb captures al costat de la maqueta |
| Resultats al fil | Targetes amb files, recomanada i fonts | ✅ Targetes de resultat segons direccio §6 | Verificar taules amb desplaçament i degradat (`Md.kt`) ❓ |
| Aprovacions | Targeta en línia amb «què faré» i dos botons | ✅ Decisions de B4; format en línia segons direccio §6 | Uniformar el component a Vents i Codi |
| Resum del matí | Al fil principal | 🟡 Existeix el briefing, va a Avui (direccio §6) | Projectar el resum canònic al fil de Gregal |
| Actualitzacions | Fila discreta o notificació | ❓ `Updater.kt` era modal en obrir a v1.75 (direccio §1) | Verificar; si continua modal, passar-ho al calaix |
| Carregant | Esquelets amb l'estructura real | ❓ No consten esquelets als docs | Component `Skeleton` comú + shimmer que respecte «moviment reduït» |
| Sense connexió | Bàner + passes + reintent automàtic | 🟡 `VentsOffline.kt` i avis de «sense servidor» (captures A-12) | Unificar el patró de la maqueta 6a a totes les pantalles |
| Errors | En línia, amb causa i acció de reintent | ❓ | Patró de targeta d'error (maqueta 6c) al fil i a les pantalles |
| Moviment | Molla, elements compartits, 150–300 ms | 🟡 `BottomNav.kt` ja anima amb molla; `ModeSwitcher.kt` amb tween 160 ms | Transició compartida llista → fil; compositor que es transforma en «Atura» |
| Enrere predictiu | Animació del sistema cap a home | ❓ No consta als docs | Activar `android:enableOnBackInvokedCallback` i provar els gestos |
| Tipografia | Escala coherent + escalat del sistema | ✅ Plex Sans/Mono incloses; `GregalSize`/`GregalType` | Provar amb la lletra del sistema al màxim i corregir desbordaments ❓ |
| Accessibilitat | AA + objectius 48 dp + semantics | ✅ Contrast AA amb tests (`internal/tema`); objectius de 48 dp a la spec de direccio | Test de captures d'accessibilitat i `contentDescription` a icones soles ❓ |
| Tauletes i plegables | Rail de navegació adaptatiu | 🟡 Existeix `NavRail.kt` | Verificar punts de tall i plec ❓ |
| Notificacions | Obren el punt exacte del fil | 🟡 Push de Firebase amb «acabat» i permisos (direccio §6) | Deep-link al missatge concret, sense popups intermedis ❓ |

## 3. Les sis pantalles de la maqueta

| # | Pantalla | Què ha de quedar clar |
|---|---|---|
| 1 | `Inici` | Capçalera flotant, salutació amb nom, targeta Avui al fil, xips curts, compositor com a única acció principal, navegació inferior amb píndola de 3 dp i badge |
| 2 | `Fil` | Bombolla pròpia en `superficieAlta`, resposta sense bombolla, targeta de resultat amb recomanada i «3 fonts · fa 5 min», aprovació en línia, franja de feina amb miniatura en directe i «Atura» |
| 3 | `Codi` | Accent arena del mode, diff en Plex Mono amb desplaçament i degradat, xecs visibles, checkpoint abans d'aplicar |
| 4 | `Feina` | Filtres amb comptadors, files de 56 dp amb punt d'estat, etiquetes discretes, estat buit dissenyat |
| 5 | `Calaix` | Grups personal · Canals · Recursos · peu, badges només amb decisió, actualització com a fila discreta |
| 6 | `Estats` | 6a sense servidor (bàner + passes + QR), 6b carregant (esquelets), 6c error en línia amb recuperació |

Cada pantalla porta al lateral de la maqueta les decisions i l'especificació en dp.

## 4. Camí d'implementació proposat (Compose)

- **Fase 0 — auditoria amb captures.** Reproduir les sis pantalles a l'emulador (Medium_Phone_API_36)
  contra un servidor de proves i comparar-les amb la maqueta, com es va fer a
  `docs/design/gregal-android/`. Això converteix els ❓ de la taula en fets.
- **Fase 1 — fonaments.** `enableEdgeToEdge()` i insets a totes les pantalles; components comuns:
  `FloatingHeader`, `ResultCard`, `ApprovalCard`, `WorkStrip`, `Skeleton`, `ErrorCard`, `OfflineBanner`.
  Tokens de forma i mida centralitzats (com `GregalShape`/`GregalSize`) perquè Vents i Codi no divergeixin.
- **Fase 2 — moviment.** Molles coherents (mateixos paràmetres que `BottomNav.kt`), transició
  compartida llista → fil, compositor → «Atura»; tot condicionat a `windMotionEnabled()` i a
  «moviment reduït».
- **Fase 3 — estats i accessibilitat.** Esquelets, errors en línia, offline unificat; repàs de
  `contentDescription`, objectius de 48 dp i escalat de lletra; enrere predictiu.
- **Fase 4 — verificació.** `./gradlew testDebugUnitTest` i tests de dispositiu (com
  `StreamingSmoothDeviceTest` i `ProjectCoverDeviceTest`), captures al costat de la maqueta en fosc
  i clar, i contrast AA verificat amb els tests de `internal/tema`.

**Fora d'abast d'aquesta proposta:** canviar la paleta, la tipografia o la marca (ho prohibeix la
pròpia `identitat.md`), i afegir functionalitat de producte (OAuth de comptes, cartera, etc.), que
ja es segueix a `android-gregal-direccio.ca.md` §6.
