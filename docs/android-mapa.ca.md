# Gregal Android: el mapa de pantalles, abans i després

6 de desembre de 2026. Objectiu: menys pantalles i cap mode, sense perdre potència. Amb només els vents s'han de poder
fer feines llargues i bones: encarregar-les, marxar, tornar, veure com van i saber quan acaben o et necessiten.

Identitat sense canvis: «Instrument» (grafit #0D1417, blau #7FB2E5, IBM Plex). A les pantalles amples, la barra d'icones
de 52 px de la web en lloc de la barra de baix.

## 1. Abans (v1.127)

**Dos modes, dues apps dins d'una.** Un selector «Codi | Vents» al capdamunt del calaix. El mode decidia el calaix
(dos calaixos diferents), la portada i l'arrel de l'Enrere, i amagava eines: Explora, la carpeta i el selector de
servidor només hi eren en mode Codi. L'última pantalla de cada mode es desava a part.

| Lloc | Què hi havia | Com s'hi arribava |
|---|---|---|
| Barra de baix (5) | Inici · Avui · Xats · Vents · **Codi** | Codi canviava de mode |
| Calaix de Vents | Nova conversa, Avui, 5 converses, vents, Docs, Automatitzacions, Desat, Configuració, servidor, avatar | mode Vents |
| Calaix de Codi | Projecte, Nova sessió, 5 converses de codi, «Feina» (Encarrega, Backlog, Automatitzacions), «Eines» (Carpeta, Notes, Docs, GitHub), menú de l'avatar | mode Codi |
| Inici (Company) | Portada de Gregal, Avui, Xats i el directori, i 8 panells interns (explore, guide, computer, work…) | barra, calaix, avisos |
| Xat de Codi (Chat) | L'agent de programació | mode Codi |
| Sessions | Arbre de converses de codi per projecte | calaix de Codi, Configuració |
| Feina (diàleg) | T'espera · Ara · Programat · Fet | una franja «en marxa» o Explora |
| Automatitzacions, Jobs, Flows | Rutines, feines programades, grafs | calaix |
| Activitat | El que ha fet un vent | perfil del vent |
| Work, Backlog | Encarregar i backlog de codi | calaix de Codi |
| Configuració (Settings) | Preferències, Ordinador, A prop teu, guia, vents, i un grup «Programar» | calaix de Vents |
| Preferències (Prefs) | 18 pàgines (General, Aparença, Models, Permisos, Connexions, Servidor…) | avatar dels dos calaixos, Configuració, menú del model |
| Carpeta, Preview | Carpeta de treball i la web del projecte | calaix de Codi |
| Docs, Notes, Desat | Documents, notes, el que has desat | calaixos |
| **Sense camí** | Goals, Ventet (només redirigeix), Webs, Office; `PetChatSheet`, `ProgramatsDialog` | — |

**Coses repetides**

- Llistes de converses: 5 (calaix de Codi, Sessions, calaix de Vents, Xats, fils de la portada).
- Llistes de feina en segon pla: unes 9 (Jobs, Automatitzacions, Flows, el diàleg Feina, Activitat, Programats del perfil, Backlog, Work, l'agent actiu de Sessions).
- Configuració: 6 superfícies (Prefs, Settings, ProviderSetup, dues menes de connexions, el model triat a tres llocs, peus de calaix i la xapa del servidor).
- Dues implementacions de xat (Codi: `ChatScreen`/`MsgRow`; Vents: `VentsComposer`/`WindBubble`). La sessió `android-mode-codi-barra` ja els dona la mateixa capçalera i la mateixa bombolla.

## 2. Després

**Una sola app, sense modes.** La portada (Inici) és l'única arrel; qualsevol altra pantalla s'hi apila i Enrere hi torna.
Una conversa de Codi és una conversa més: s'obre a sobre del que tenies i porta la carpeta de treball a la capçalera.

| Lloc | Què hi ha |
|---|---|
| Barra de baix (pantalla estreta) / barra d'icones de 52 px (ampla) | **Inici · Avui · Xats · Feina · Vents** |
| Inici | Començar: parlar amb Gregal, els vents i els fils recents |
| Avui | Agenda, temps i el que cal decidir avui |
| Xats | **Totes** les converses en una llista: vents, rotllanes, compartides i les de codi (amb la carpeta). «+» comença qualsevol: amb un vent, un grup o Codi en una carpeta |
| Feina | Les feines llargues, en directe: T'espera (permisos i preguntes) · Ara (en marxa, amb qui hi treballa i els fitxers) · Programat · Fet. D'aquí, Automatitzacions i l'activitat |
| Vents | El directori: els teus vents, crear-ne, la colla |
| Calaix (un de sol) | La carpeta de treball · Nova conversa · Avui · converses recents · vents · Programar (plegat: nova sessió, xat, converses de codi, encarregar, backlog, GitHub) · Automatitzacions · Docs · Notes · Desat · Explora · al peu Configuració, servidor i tu |
| Configuració | **Un sol lloc**: preferències, models i permisos, connexions i comptes, l'ordinador, el servidor (canviar-lo, sortir) i el que l'app sap de tu |

**Feines llargues, de primera**

- Començar-ne una: des de qualsevol conversa (un vent, una rotllana o Codi).
- Marxar i tornar: la conversa i la Feina es tornen a llegir en tornar a primer pla; la feina en marxa es veu a Feina amb el progrés.
- Avisos: quan acaba o quan et necessita (un permís, una pregunta). Tocar l'avís obre la conversa o la Feina, a sobre del que tenies.

## 3. Com s'hi arriba (pila de PR)

Cada PR és sota el límit de 400 línies del diff guard i deixa l'app sencera i usable.

1. **Una sola app**: aquest mapa; fora els modes, el selector i el segon calaix; la portada és l'arrel; Explora, la carpeta i la verificació, per a tothom.
2. **Xats amb Codi**: les converses de codi a la llista de Xats, amb la carpeta; «+» → Codi en una carpeta; fora la pestanya Codi.
3. **Feina**: la Feina passa de diàleg amagat a destinació de la barra, en directe, amb la insígnia del que t'espera i del que corre.
4. **Configuració en un lloc**: Configuració i Preferències, una sola pàgina d'entrada; el servidor i les connexions hi són.
5. **Pantalles amples**: la barra d'icones de 52 px.
6. **Avisos de feina**: avís quan una feina llarga acaba o et necessita, i tocar-lo hi porta.

Queda per a després (no en aquesta pila): unir els dos compositors i les dues bombolles en un sol component de
conversa; treure les rutes sense camí (Goals, Ventet, Webs, Office) i el codi mort (`PetChatSheet`,
`CompanyRoute`, `ProgramatsDialog`, i `ModeNavigation.kt`/`ModeSwitcher.kt`, que des de la PR 1 ja no es fan servir).
