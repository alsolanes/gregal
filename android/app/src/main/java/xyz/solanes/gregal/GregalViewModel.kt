package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.job
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

/** ID estable del job diari de check-in del company (backend: jobs.json). */
const val CompanyJobId = "company-checkin-daily"

/** Prompt del job de check-in: el company resumeix i pregunta, curt. */
const val COMPANY_CHECKIN_PROMPT = "Fes una revisió proactiva i de només lectura del projecte actiu. Consulta els objectius oberts, l’estat documentat dels serveis i les darreres proves o canvis que puguis verificar. No inventis observacions: inclou el fitxer, prova, estat o font que sosté cada afirmació, i acaba amb un únic pas següent recomanat. No modifiquis fitxers, no reiniciïs ni despleguis serveis. Si cal actuar, proposa-ho i espera aprovació explícita. Respon en català, breu i útil."

/** Pantalles de l'app. */
enum class Screen { Pairing, Chat, Sessions, Goals, Backlog, Jobs, Office, Flows, Automatitzacions, Desat, Notes, Prefs, Retro, Company, Work, Ventet, Carpeta, Preview, Webs, Docs, Activitat, Settings, Feina }

/**
 * On parla l'app. `local` és el servidor d'aquest mateix dispositiu (el
 * backend Go dins l'APK): el port i el token els posa LocalServer.
 */
data class Conn(val host: String, val port: String, val token: String, val user: String = "",
                val local: Boolean = false)

class GregalViewModel(app: Application) : AndroidViewModel(app) {
    internal val appContext = app.applicationContext
    internal val ventsRecency = VentsRecency(app.getSharedPreferences("vents-observed-receipts", 0))



    // Negociació del protocol: la cua durable només s'activa si també pot
    // transportar interaccions estructurades; altrament /api/agent conserva
    // les aprovacions i preguntes SSE amb el payload complet.
    internal var eventCursor: Long = 0L
    internal var activeRunId: Long? = null






    /**
     * L'última preview que l'agent ha obert amb l'eina preview i si es veu.
     * Abans el mòbil la ignorava: el treball deia «Previsualitza» i no
     * s'obria res.
     */
    /** Arguments de les crides preview en curs: el registre durable retalla la sortida. */
    internal val previewArgs = mutableMapOf<String, String>()
    fun showPreview(open: Boolean) { _previewOpen.value = open && _preview.value != null }
    fun clearPreview() { _previewOpen.value = false; _preview.value = null; _published.value = PublishState() }

    /**
     * Publica la preview al servidor amb un enllaç que obre qualsevol, sense
     * l'app ni el token (share_site.go). Tornar a publicar fa servir el mateix
     * id: l'enllaç es queda, el contingut passa a ser el d'ara.
     */
    fun showPublished(open: Boolean) { _published.value = _published.value.copy(dialog = open, error = if (open) _published.value.error else "") }
    fun publishPreview() {
        val req = _preview.value?.takeIf { it.kind != "url" } ?: return
        val cur = _published.value
        if (cur.busy) return
        _published.value = cur.copy(busy = true, error = "", dialog = true)
        viewModelScope.launch {
            _published.value = try {
                val site = withContext(Dispatchers.IO) { publishPreviewSite(_conn.value, req, cur.site?.id.orEmpty()) }
                PublishState(site = site, dialog = true)
            } catch (e: CancellationException) { throw e } catch (e: Exception) {
                cur.copy(busy = false, error = requestMessage(e), dialog = true)
            }
        }
    }
    fun unpublishPreview() {
        val site = _published.value.site ?: return
        _published.value = _published.value.copy(busy = true, error = "")
        viewModelScope.launch {
            _published.value = try {
                withContext(Dispatchers.IO) { _conn.value.api().deleteShare(site.id) }
                PublishState()
            } catch (e: CancellationException) { throw e } catch (e: Exception) {
                _published.value.copy(busy = false, error = requestMessage(e))
            }
        }
    }

    // Càrregues de llistes en curs ("sessions", "goals", "jobs", "runs",
    // "flows"): les pantalles no ensenyen el tauler buit mentre arriben.
    internal inline fun <T> loadingOf(key: String, block: () -> T): T {
        _loading.value = _loading.value + key
        try { return block() } finally { _loading.value = _loading.value - key }
    }



    /** Salut del segon pla (mode local): alarmes exactes, notificacions, bateria. */

    /** Tipus i capacitats dels models (buit amb servidors antics: tot és xat). */
    /** D'on surten les imatges; null si el servidor no ho diu (antic). */

    /** «A fons»: el model de cada agent i la síntesi ("" = automàtic); null mentre no se sap. */




    // Actualitzacions (OTA). Sistema portat del de Marea: manifest públic →
    // caché 6 h → avís → descàrrega amb sha256 → instal·lador. La versió
    // silenciada es recorda i la comprovació de l'arrencada no molesta.

    /** versionCode instal·lat (per comparar amb el manifest). */
    /**
     * Comprova si hi ha versió nova. `silent` = arrencada: no diu res si no
     * n'hi ha o si l'has silenciada, però avisa per notificació si en surt.
     */
    internal val otaUrl: String get() = androidOtaUrl(appContext.packageName)

    internal var lastUpdateCheckMs = 0L

    // Rellotge del torn i línia d'estat. La web i el TUI diuen quant fa que
    // l'agent hi és i què està passant (reintent, compactació, ampliació de
    // pressupost); el mòbil només deia «treballant…» i no s'hi veia res més.

    // Esborrany del composer: el que has escrit sobreviu a girar el mòbil, a
    // canviar de pantalla i a morir el procés (com `gregal_draft` a la web).

    /** Desa l'esborrany (cada tecla; SharedPreferences ja ho agrupa). */
    fun saveDraft(v: String) {
        _draft.value = v
        if (prefsAttached) prefsStore.esborrany = v
    }

    fun clearDraft() {
        _draft.value = ""
        if (prefsAttached) prefsStore.esborrany = ""
    }

    // Aparença i llengua (paritat amb les prefs de la web). El ViewModel
    // exposa flows perquè el tema es repinti sol en canviar-lo.
    internal lateinit var prefsStore: Prefs
    internal val prefsAttached: Boolean get() = ::prefsStore.isInitialized
    internal val shell = ShellState()
    internal val connection = ConnectionState()
    internal val content = ContentState()
    internal val companyState = CompanyStateHolder()

    /** Xat de l'agent (F2b): l'estat viu a ChatState. */
    internal val chat = ChatState()

    /** Vents (F2b): l'estat viu a VentsState. */
    internal val vents = VentsState()

    /** Feina de fons (F2b): l'estat viu a WorkState. */
    internal val work = WorkState()

    /** Configuració i aparença (F2b): l'estat viu a SettingsState. */
    internal val settings by lazy {
        SettingsState(
            appContext = appContext,
            scope = viewModelScope,
            prefs = { if (prefsAttached) prefsStore else null },
            conn = { _conn.value },
            connected = { _connected.value },
            notifyUser = { msg -> notify(msg) },
            text = { key -> appText(key) },
        )
    }

    /**
     * L'arrencada (reconnexió automàtica) ja s'ha
     * fet amb aquest ViewModel: girar la pantalla recrea l'activitat però no
     * l'ha de repetir (ni treure't al Pairing si la reconnexió fallés).
     */
    var startupDone = false

    // --- Preferències del compte (AccountPrefs.kt): l'aparença viatja amb l'usuari ---

    internal val accountTimes by lazy { AccountPrefsTimes(appContext.getSharedPreferences("gregal_profile_meta", android.content.Context.MODE_PRIVATE)) }
    /** Com era l'aparença l'últim cop que se'n va fer la foto: el que canvia d'aquí és un canvi teu. */
    internal var lookSnapshot: Map<String, String?> = emptyMap()
    internal var lookPush: kotlinx.coroutines.Job? = null
    internal val lookSync = kotlinx.coroutines.sync.Mutex()

    /** Un panell de la portada dels Vents que s'ha demanat des de fora (el calaix):
     *  "directory" (els teus vents) o "explore". La portada l'obre i el buida. */
    /** Obert des de Configuració: en tancar-lo, Enrere hi torna en lloc de quedar-se a la portada. */
    internal var panelFromSettings = false

    // --- Com es veuen els xats dels vents i qui treballa sol (VentChatLook.kt, VentAutonomy.kt) ---



    // El backend pot emetre molts tokens/segon: els agrupem a ~20 fps per no
    // fer saltar el LazyColumn mentre es llegeix una resposta llarga.
    internal val tokenLock = Any()
    internal val tokenBuffer = StringBuilder()
    internal var tokenFlush: Job? = null

    // --- Pila de navegació: enrere ha de tirar enrere, no matar l'app ---

    /** Pantalles per on has passat (sense l'actual). La primera és l'arrel (Vents). */


    /** Hi ha alguna pantalla a la qual tornar (o no som a l'arrel)? */
    val canGoBack: Boolean get() = _backStack.value.isNotEmpty() || _screen.value != home

    /** L'arrel: la portada (Inici). Tota la resta s'hi apila. */
    internal val home: Screen get() = Screen.Company

    /** La navegació: l'estat viu aquí; la lògica, a Navigator.kt. */
    internal val navigator by lazy {
        Navigator(_screen, _backStack, _prefsPage, { home }, {
            if (_ventsPanel.value != null) { closeVentsPanel(); true } else false
        })
    }

    /** Conversa oberta dins els Vents ("wind:<id>" / "rot:<id>"), perquè l'enrere la tanqui. */
    /** El Ventet a dalt dels Vents (a Preferències). Per defecte té secció pròpia. */

    // --- On corre Gregal: aquest dispositiu o un servidor remot ---

    /** Estat del backend local (per a la pantalla de connexió). */
    val localState: StateFlow<LocalState> = LocalServer.state

    /**
     * Canviar de servidor és canviar de món: converses, cursor d'events i
     * estat són de l'altre. Res del que es veia ha de passar a l'altre.
     */
    // Identifies a connection generation, including switching away and back.
    internal var companionEpoch = 0L
    // Per conversation: each GET supersedes older GETs; sending invalidates them
    // before optimistic history is published, even if they arrive after busy clears.
    internal val selectedWindThreads = mutableMapOf<String, String>()
    internal val windHistoryRequests = mutableMapOf<String, Long>()
    internal val rotllanaHistoryRequests = mutableMapOf<String, Long>()
    /** Calendari, correu i resum del matí d'aquest compte (null mentre carrega). */

    /**
     * Aprovacions i preguntes que els vents esperen (flux de la conversa +
     * /api/winds/pending). El torn del vent està aturat fins que respons.
     */

    // Diverses feines alhora: el que ha arribat tard al torn (steer_unread)
    // surt sol com a missatge nou quan el torn acaba (flushLateSteer).
    internal val lateSteer = java.util.concurrent.ConcurrentHashMap<String, List<String>>()

    // Encàrrecs de cada vent (la franja del seu xat, Encarrecs.kt).

    /** Vents amb un torn reprès al servidor després d'una decisió (B4): el fil diu que treballen. */

    /** «Webs i apps»: el que els vents han publicat, el que corre al servidor i els túnels. */

    /** El resum del matí d'avui, si ja ha sortit: va a dalt d'«Avui» a l'inici dels Vents. */
    data class TodayBrief(val windId: String, val windName: String, val at: String, val text: String)

    // --- «Avui»: la safata dels vents (VentsAvui.kt) ---

    /** Per què no s'ha pogut desar el lloc o un seguiment; null si l'últim canvi ha anat bé. */
    internal var avuiPoll: Job? = null
    internal var avuiPolls = 0

    // --- «A prop teu» (VentsLocal.kt) ---

    internal var localTryJob: kotlinx.coroutines.Job? = null

    /** Poders de servidor (només l'admin): null mentre no se sap o si no n'hi ha. */

    /**
     * Per què tornes a la pantalla d'entrar (has sortit, la sessió ha caducat).
     * No va pel snackbar: la pantalla que marxa se l'enduia abans de mostrar-lo.
     */

    // --- Mòbil o servidor, d'un toc ---

    // Les preferències encara no hi són en els tests de pantalla (i abans de
    // MainActivity): el selector no ha de petar per això.
    internal val prefsOrNull: Prefs? get() = if (prefsAttached) prefsStore else null

    /** Si el servidor desat respon (null = no n'hi ha cap o encara no se sap). */

    // --- Primer ús: connectar un proveïdor ---

    /** En local i sense cap clau: el xat buit ensenya la configuració del proveïdor. */

    /** Una invitació oberta des d'un enllaç (gregal://invite…): la pantalla de connexió s'hi posa. */

    /** S'està entrant amb usuari i contrasenya (el botó «Entra» espera). */

    /** Qui ets en aquest servidor (GET /api/me): el nom del compte, o cap sense comptes. */

    /** El nom que t'has posat (`gregal_user_name` del perfil); buit = el del compte. */
    /** El color del teu avatar (`gregal_user_color`), un dels dels vents. */

    /** La foto de l'avatar ja baixada; null = les inicials (sense foto, o no ha carregat). */

    /** Aquest compte administra el servidor (en local i amb la clau, sempre). */


    // --- #retro ---

    /** "" en repòs; "loading" | "starting" | "replying"; o un avís per mostrar. */
    internal var retroKey = ""

    // --- office: puja, llegeix, edita, baixa (el fitxer viu al mòbil) ---


    /** El fitxer baixat que encara no s'ha pogut obrir (vegeu PendingOpen). */
    internal var pendingOpen: PendingOpen? = null

    // --- proveïdors: claus api ---


    // --- Torn en curs: treball plegable, text en viu, activitat ---

    /** Text que el model escriu ara (fora de _msgs: no copia la llista a cada token). */
    /** L'id que tindrà el missatge quan el text en directe s'hi tanqui: la llista no canvia de clau. */
    /** Què fa l'agent ara mateix, i des de quan (capçalera del treball). */
    internal var workId = 0L          // ChatMsg "work" del torn en curs
    internal var answerId = 0L        // resposta pintada aquest torn (pot ser narració)
    internal var turnErrorShown = false
    /** El servidor ja ha acceptat el torn (v2): un error posterior no vol dir que no s'hagi enviat. */
    internal var turnAccepted = false
    // Cua de missatges escrits mentre un altre client ocupa l'agent (via
    // antiga): no se'n perd cap i hi ha un sol vigilant.
    internal val queuedTasks = ArrayDeque<String>()
    internal var waiter: Job? = null

    /** La conversa de Codi que es veu (sessió reemprès o nova): la llista en recorda la posició. */

    // --- rewind: desfés canvis de l'agent (paritat amb el web) ---

    // Diàleg de GitHub: viu aquí perquè s'obre des del calaix (la barra de
    // dalt ja no té icones d'eines).

    // El mode autònom itera sol i pot fer moltes crides: si el model és de
    // pagament per crida i n'hi ha un de local o sense límits, es recomana.

    /** Cua de missatges escrits mentre l'agent treballa: surten sols en acabar el torn. */

    /** Missatges que el torn ja no ha pogut llegir: s'envien en acabar. */
    internal val afterTurn = mutableListOf<String>()

    // ---- Grafs: llista, detall, execució SSE i esborrat. ----


    // --- objectius ---

    // La tasca del pla: «Executa el pla» l'envia al davant perquè l'agent
    // d'Actua sàpiga què li van demanar (com al web).
    internal var planTask = ""

    // ---- Mode company (estil Dot): memòria personal + check-ins ----


    // ---- Mascotes del company ----

    // ---- Vents: companions personals amb nom de vent ----

    // --- La foto de cada vent (/api/winds/photo, VentPhoto.kt) ---

    /** Les fotos dels vents ja baixades (id → imatge); VentFace les pinta en lloc de la cara. */
    /** La ruta (amb ?v=) de cada foto baixada: només es torna a baixar si canvia. */
    internal val windPhotoPaths = java.util.concurrent.ConcurrentHashMap<String, String>()

    init {
        // Cada cop que arriba el catàleg, les fotos noves o canviades es baixen i les que ja no hi són es treuen.
        viewModelScope.launch { _winds.collect { syncWindPhotos(it) } }
    }

    /** El tema d'avatars del compte (`avatarTheme` de GET /api/winds): un paquet per a tots els vents, o "free". */

    /**
     * Fils que s'estan demanant al servidor sense cap missatge a la mà. És el
     * que permet obrir un xat amb l'esquelet en lloc d'un «comença la
     * conversa» fals que desapareix mig segon després.
     */

    /** Sessions (fils) de cada vent: llista + la que és oberta. */


    /** Les converses recents de la portada d'inici de Vents. */

    /** Torn en directe per xat (id del vent o de la rotllana): la cara en mostra l'estat. */
    /** El rastre del torn en marxa per vent (TurnTrace.kt): el que s'obre tocant el punt. */
    /** El rastre de les respostes acabades (TurnTraceLogic.key): «N passos». Només a memòria. */

    internal val lastWindReply = _lastWindReply.asStateFlow()

    /** Vents amb una veu proactiva que encara no has obert (cor, recordatoris). */
    /** Quants missatges pendents té cada vent: la insígnia diu quants, no només que n'hi ha. */
    internal val newsPrefs get() = getApplication<Application>().getSharedPreferences("gregal_winds_seen", android.content.Context.MODE_PRIVATE)

    /**
     * Quan vas mirar per última vegada el fil d'un vent (ms). És el que fa que
     * obrir-lo t'ensenyi el primer missatge nou i no el final: la insígnia
     * només compta les novetats que el servidor encara no ha llegit, i un
     * missatge que ja era al fil quan el vas obrir no en deixa cap.
     */
    internal fun windSeenAt(windId: String): Long = newsPrefs.getLong("t:$windId", 0L)

    internal fun markWindSeen(windId: String, at: Long) {
        if (at > windSeenAt(windId)) newsPrefs.edit().putLong("t:$windId", at).apply()
    }

    /** El mateix per al fil del Ventet (l'últim missatge que hi havia en sortir-ne). */
    internal fun capSeenAt(): Long = newsPrefs.getLong("t:cap", 0L)

    internal fun markCapSeen(at: Long) {
        if (at > capSeenAt()) newsPrefs.edit().putLong("t:cap", at).apply()
    }

    /** I per a una rotllana: el fil de la colla s'obre pel primer missatge que no hi era. */
    internal fun rotllanaSeenAt(id: String): Long = newsPrefs.getLong("t:rot:$id", 0L)

    internal fun markRotllanaSeen(id: String, at: Long) {
        if (at > rotllanaSeenAt(id)) newsPrefs.edit().putLong("t:rot:$id", at).apply()
    }

    /** Novetats pendents ja vistes per aquesta connexió; null fins a la primera lectura (les d'abans no fan bàner). */
    internal var knownNews: Set<String>? = null
    /** L'última novetat arribada amb l'app oberta: el bàner de dalt i el salt de la cara del vent. */

    /** Les novetats que tenia cada vent just abans d'obrir-lo (i marcar-les llegides): el fil s'hi obre. */
    internal val windNew = VentNewMarks()

    /** El vent actiu al botó flotant (null = cap). */

    internal var windsRequest = 0L

    // --- El servidor mana, el mòbil fa de reserva (VentsOffline.kt) ---

    /** El servidor no respon: el que es veu és la còpia del mòbil. */
    /** Quan es va desar la còpia que es mostra (ms). */
    /** Missatges escrits sense connexió que esperen el servidor. */
    internal var probeJob: Job? = null
    internal var netCallback: android.net.ConnectivityManager.NetworkCallback? = null
    /** Errors de xarxa seguits: calen dos per donar el servidor per perdut. */
    internal var offlineStrikes = 0
    /** Quan es va entrar en la còpia del mòbil (ms); 0 si no hi som. */
    internal var offlineSince = 0L

    data class VentLibraryState(
        val generation: Long = 0L,
        val items: List<GregalApi.VentLibraryItem>? = null,
        val loading: Boolean = false, val pending: String? = null,
        val error: String? = null, val success: Boolean = false,
    )
    internal var libraryRequest = 0L

    internal var profileRequest = 0L

    // Named conversations: one member is an individual thread, 2+ a rotllana.

    /** Activitat dels vents (el que faran sols), per vent; "" = tots. */

    /** Targetes de l'últim torn de cada vent: avisos i seguiments que ha programat de debò. */

    /** El que han fet els vents (documents, webs, gràfics, imatges, fitxes, fonts). */

    /** El que els vents han fet en segon pla (VentActivityScreen.kt); `wind` buit = tots. */

    // ---- Notes (Notes.kt): el quadern de l'usuari, compartit amb els vents ----
    var notesQuery = NotesQuery()
        internal set

    // Desat: les respostes guardades són notes amb tipus (kind), a part del filtre de Notes.
    internal var savedNotesQuery = NotesQuery()

    /** Les respostes desades en aquesta sessió: «Desa» i el xip diuen «Desat ✓» tots dos. */

    /** Text que arriba de fora (Comparteix, drecera): Notes l'obre a l'editor. */

    /** Wiki de l'espai vents: pàgines de resum. */

    /** Darrer error en carregar la wiki; null vol dir cap error conegut. */

    // --- Feines dels vents (servidor o mòbil) ---

    /** Per què no s'han pogut llegir les feines ("" si tot bé): una llista buida no ho ha d'amagar. */

    // --- Carpeta de treball: on treballen els vents ---

    /** La carpeta que s'està mirant al navegador (no és la triada fins que es toca). */


    /** Error de l'última acció amb carpeta, amb el que cal repetir si es reintenta. */

    /** Darrera carpeta demanada: el botó de reintentar-la torna a obrir. */
    internal var ultimaCarpeta: String? = null

    // --- Previsualització: la web que el vent acaba de fer ---
    // El servidor publica la carpeta de treball en lectura; aquí només es
    // munta la URL del servidor on ja s'està connectat (el mateix host que
    // fa servir l'API), així funciona igual a casa i al servidor.


    /** Rutines de vent: feines programades que obren un torn real del vent. */

    /** Organització de la llista de converses: favorits i seccions (desades al servidor). */
    // Plugins del servidor: id → encès. Buit = no se sap (tot visible).


    /** Estudi «fes-te expert»: estat per vent (fase, pas) i engegar-la. */
    internal val expertPolling = mutableMapOf<String, Job>()

    /** Memòria del vent sobre l'usuari + els seus coneixements (perfil). */

    /** Resum de tots els vents (rol + de què és expert) per al selector de membres. */


    // --- La mascota, cap de gabinet ---

    /** El que hi ha pendent de dir «endavant»: el missatge i la decisió. */
    data class CapPending(val message: String, val decision: CapDecision)
    data class CapUi(val state: CapState = CapState(), val loaded: Boolean = false, val busy: Boolean = false,
                     val pending: CapPending? = null, val asked: String = "", val error: Boolean = false,
                     /** Quan vas enviar [asked]: la bombolla en directe porta la mateixa hora que al fil. */
                     val askedAt: Long = 0L,
                     /** El que acaba de dir jugant (té prioritat uns segons a la bombolla). */
                     val say: String = "", val sayAt: Long = 0L,
                     /** Curs accelerat per als que no en saben (proposat, l'usuari el pot treure). */
                     val course: Boolean = true,
                     /** Moment de l'última pujada de nivell: l'app hi fa confeti. */
                     val levelUpAt: Long = 0L, val unlocked: List<String> = emptyList(), val going: Boolean = false,
                     /** No s'ha pogut carregar el Ventet (es diu, amb «torna-ho a provar»). */
                     val loadError: Boolean = false,
                     /** El missatge que no s'ha pogut enviar: torna al camp per no perdre'l. */
                     val failedText: String = "",
                     /** L'hora de l'última proposta deixada per a «ara no» (no torna a sortir). */
                     val dismissedTs: Long = 0L,
                     /** La resposta que s'escriu en directe (buida fora del torn). */
                     val live: String = "")

    /** Una colla convocada des del Ventet: quan arrenca, el fil hi apunta l'enllaç. */
    internal var crewFromCap: String? = null

    // --- Resums de les converses (la llista de Vents) ---


    /** Full de «Convoca una colla»: encàrrec, proposta i estat. null = tancat. */
    data class CrewUi(val task: String = "", val loading: Boolean = false, val proposal: CrewProposal? = null,
                      val starting: Boolean = false, val error: Boolean = false,
                      /** Per què ha fallat (l'error del servidor o de la xarxa), per dir-ho a la pantalla. */
                      val errorText: String = "")
    /** Pas de les colles convocades que treballen ara (id de rotllana -> pas). */
    /** Progrés (volta, temps, silenci, agents, fitxers) de les colles que treballen, per sondeig; s'esborra amb el pas. */

    internal val crewPolling = mutableMapOf<String, Job>()

    // --- El calaix i el temps de cada vent (VentCalaix.kt) ---

    // Torns aturats per la persona: el que tanca no és cap error i no ha de
    // sortir la targeta de «torn interromput».
    internal val aturats = java.util.Collections.synchronizedSet(mutableSetOf<String>())

    /** «A fons» (Tempesta): els missatges següents als vents els treballen diversos agents alhora. */
    /** S'està copiant una conversa al servidor (export + import + verificació). */

    /**
     * La conversa clonada viu a l'altra banda: cap endavant, mai enrere.
     * Reté l'últim transferId + bundle per conversa: reintentar el mateix
     * traspàs no clona dues vegades (el servidor el reprodueix).
     */
    internal val transferAttempts = mutableMapOf<String, Pair<String, String>>()



    // Xat amb mascota: missatges en memòria + enviament
    data class PetMsg(val from: String, val text: String, val speakerId: String = "", val speakerName: String = "", val streaming: Boolean = false, val parcial: Boolean = false, val ts: Long = 0L,
                      /** Fil d'una colla: "debate" (es plega), "question" (espera resposta), "result". */
                      val kind: String = "",
                      /** Id estable del missatge al servidor (buit en servidors antics o missatges locals). */
                      val id: String = "",
                      /** B6: run i resultats d'un missatge proactiu; obren «per què ho has fet?». */
                      val relatedRunId: Long = 0L,
                      val resultRefs: List<String> = emptyList(),
                      /** Captures del que ha fet a l'ordinador en aquest torn («Ho he fet així»). */
                      val shots: List<MsgShot> = emptyList(),
                      /** kind "doc": el document que el vent ha escrit, per a la targeta. */
                      val doc: DocRef? = null,
                      /** Un encàrrec que un altre vent ha passat a aquest: qui el demana. */
                      val by: MsgBy? = null) {
        val proactive: Boolean get() = from != "user" && id.isNotBlank() && (relatedRunId > 0 || resultRefs.isNotEmpty())
    }



    // --- backlog del projecte (Backlog.kt, BacklogScreen.kt) ---


    // --- Gregal Docs: documents vius (Docs.kt, DocScreen.kt) ---


    internal var docsProject = false

    // Execució a obrir (s'ha tocat la notificació d'un job).

    /** Pantalla pendent que ha demanat una notificació. */

    /** Conversa de Codi que ha demanat un avís tocat abans de connectar. */


    override fun onCleared() {
        netCallback?.let { cb ->
            try { appContext.getSystemService(android.net.ConnectivityManager::class.java)?.unregisterNetworkCallback(cb) } catch (_: Exception) {}
        }
        netCallback = null
        super.onCleared()
    }

}
