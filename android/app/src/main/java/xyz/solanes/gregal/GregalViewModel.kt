package xyz.solanes.gregal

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

/** Pantalles de l'app. */
enum class Screen { Pairing, Chat, Sessions, Goals, Backlog, Jobs, Office, Flows, Automatitzacions, Desat, Notes, Prefs, Retro, Company, Work, Ventet, Carpeta, Preview, Webs, Docs, Activitat, Settings, Feina }

/**
 * On parla l'app. `local` és el servidor d'aquest mateix dispositiu (el
 * backend Go dins l'APK): el port i el token els posa LocalServer.
 */
data class Conn(val host: String, val port: String, val token: String, val user: String = "",
                val local: Boolean = false) {
    /**
     * L'API d'aquesta connexió, a l'adreça que toca: a casa la LAN, fora el
     * domini del túnel (vegeu ServerPick).
     */
    fun api() = api("")
    fun api(language: String) = GregalApi(
        ServerPick.base(host, port, ServerNet.lanIp, ServerNet.exteriorHost, ServerPick.deviceIpsCached()),
        token, language,
    )
}

/** Mirror trimFailedRetry while the server is working, including after a reconnect. */
internal fun windBeforeSend(messages: List<GregalViewModel.PetMsg>, text: String): List<GregalViewModel.PetMsg> {
    val last = messages.lastOrNull() ?: return messages
    val i = if (last.kind == "error") messages.indexOfLast { it.from == "user" } else messages.lastIndex
    val item = messages.getOrNull(i) ?: return messages
    return if (item.from == "user" && item.kind.isEmpty() && item.speakerId.isEmpty() && !item.streaming &&
        text.isNotBlank() && item.text.trim() == text.trim()) messages.take(i) else messages
}

/** Follow-up instructions and document cards belong before the live answer.
 * Updating a stream always replaces its last row, including after a steer. */
internal fun List<GregalViewModel.PetMsg>.beforeLiveAnswer(item: GregalViewModel.PetMsg): List<GregalViewModel.PetMsg> =
    if (lastOrNull()?.streaming == true) toMutableList().apply { add(lastIndex, item) } else this + item

class GregalViewModel(app: Application) : AndroidViewModel(app) {
    internal val engineStatus = MutableStateFlow("")
    internal val engineBusy = MutableStateFlow(false)
    internal val appContext = app.applicationContext
    internal val ventsRecency = VentsRecency(app.getSharedPreferences("vents-observed-receipts", 0))
    internal val _screen = MutableStateFlow(Screen.Pairing)
    val screen: StateFlow<Screen> = _screen

    internal val _conn = MutableStateFlow(Conn("", "", ""))
    val conn: StateFlow<Conn> = _conn

    internal val _connected = MutableStateFlow(false)
    val connected: StateFlow<Boolean> = _connected

    // Negociació del protocol: la cua durable només s'activa si també pot
    // transportar interaccions estructurades; altrament /api/agent conserva
    // les aprovacions i preguntes SSE amb el payload complet.
    internal val _v2Runs = MutableStateFlow(false)
    val v2Runs: StateFlow<Boolean> = _v2Runs
    internal var eventCursor: Long = 0L
    internal var activeRunId: Long? = null

    internal val _state = MutableStateFlow(ServerState())
    val state: StateFlow<ServerState> = _state

    internal val _msgs = MutableStateFlow<List<ChatMsg>>(emptyList())
    val msgs: StateFlow<List<ChatMsg>> = _msgs

    internal val _sending = MutableStateFlow(false)
    val sending: StateFlow<Boolean> = _sending

    internal val _approve = MutableStateFlow<ApproveReq?>(null)
    val approve: StateFlow<ApproveReq?> = _approve

    internal val _question = MutableStateFlow<QuestionReq?>(null)
    val question: StateFlow<QuestionReq?> = _question

    /**
     * L'última preview que l'agent ha obert amb l'eina preview i si es veu.
     * Abans el mòbil la ignorava: el treball deia «Previsualitza» i no
     * s'obria res.
     */
    internal val _preview = MutableStateFlow<PreviewReq?>(null)
    val preview: StateFlow<PreviewReq?> = _preview
    internal val _previewOpen = MutableStateFlow(false)
    val previewOpen: StateFlow<Boolean> = _previewOpen
    /** Arguments de les crides preview en curs: el registre durable retalla la sortida. */
    internal val previewArgs = mutableMapOf<String, String>()
    fun showPreview(open: Boolean) { _previewOpen.value = open && _preview.value != null }
    fun clearPreview() { _previewOpen.value = false; _preview.value = null; _published.value = PublishState() }

    /**
     * Publica la preview al servidor amb un enllaç que obre qualsevol, sense
     * l'app ni el token (share_site.go). Tornar a publicar fa servir el mateix
     * id: l'enllaç es queda, el contingut passa a ser el d'ara.
     */
    private val _published = MutableStateFlow(PublishState())
    val published: StateFlow<PublishState> = _published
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
    private val _loading = MutableStateFlow<Set<String>>(emptySet())
    val loading: StateFlow<Set<String>> = _loading
    internal inline fun <T> loadingOf(key: String, block: () -> T): T {
        _loading.value = _loading.value + key
        try { return block() } finally { _loading.value = _loading.value - key }
    }

    internal val _sessions = MutableStateFlow<List<SessionInfo>>(emptyList())
    val sessions: StateFlow<List<SessionInfo>> = _sessions

    internal val _active = MutableStateFlow<ActiveAgent?>(null)
    val active: StateFlow<ActiveAgent?> = _active

    internal val _jobs = MutableStateFlow<List<JobItem>>(emptyList())
    val jobs: StateFlow<List<JobItem>> = _jobs
    internal val _programats = MutableStateFlow<WindsProgramats?>(null)
    val programats: StateFlow<WindsProgramats?> = _programats
    internal val _programatsError = MutableStateFlow<String?>(null)
    val programatsError: StateFlow<String?> = _programatsError
    /** Salut del segon pla (mode local): alarmes exactes, notificacions, bateria. */
    internal val _bgHealth = MutableStateFlow<BackgroundHealth?>(null)
    val bgHealth: StateFlow<BackgroundHealth?> = _bgHealth
    internal val _runs = MutableStateFlow<List<RunItem>>(emptyList())
    val runs: StateFlow<List<RunItem>> = _runs

    internal val _models = MutableStateFlow<Map<String, List<String>>>(emptyMap())
    val models: StateFlow<Map<String, List<String>>> = _models
    /** El model de la feina: el que fan servir els vents si no se n'ha triat cap per a ells. */
    internal val _workModel = MutableStateFlow("")
    val workModel: StateFlow<String> = _workModel
    /** Model triat al compositor per al xat amb cada vent (id del vent → «provider/model»). Buit = el per defecte. */
    internal val _windChatModel = MutableStateFlow<Map<String, String>>(emptyMap())
    val windChatModel: StateFlow<Map<String, String>> = _windChatModel
    fun setWindChatModel(windId: String, model: String) {
        _windChatModel.value = if (model.isBlank()) _windChatModel.value - windId else _windChatModel.value + (windId to model)
    }
    /** Tipus i capacitats dels models (buit amb servidors antics: tot és xat). */
    internal val _modelMeta = MutableStateFlow(ModelMeta())
    val modelMeta: StateFlow<ModelMeta> = _modelMeta
    /** D'on surten les imatges; null si el servidor no ho diu (antic). */
    internal val _imagesSetting = MutableStateFlow<ImagesSetting?>(null)
    val imagesSetting: StateFlow<ImagesSetting?> = _imagesSetting

    /** «A fons»: el model de cada agent i la síntesi ("" = automàtic); null mentre no se sap. */
    internal val _tempestaModels = MutableStateFlow<Map<String, String>?>(null)
    val tempestaModels: StateFlow<Map<String, String>?> = _tempestaModels
    internal val _gabinetModels = MutableStateFlow<Map<String, String>?>(null)
    val gabinetModels: StateFlow<Map<String, String>?> = _gabinetModels

    internal val _windsModel = MutableStateFlow("")
    val windsModel: StateFlow<String> = _windsModel

    internal val _usuari = MutableStateFlow("")
    val usuari: StateFlow<String> = _usuari

    internal val _notice = MutableStateFlow("")
    val notice: StateFlow<String> = _notice

    // Actualitzacions (OTA). Sistema portat del de Marea: manifest públic →
    // caché 6 h → avís → descàrrega amb sha256 → instal·lador. La versió
    // silenciada es recorda i la comprovació de l'arrencada no molesta.
    private val _update = MutableStateFlow<UpdateCheckResult?>(null)
    val update: StateFlow<UpdateCheckResult?> = _update
    private val _updateMsg = MutableStateFlow("")
    val updateMsg: StateFlow<String> = _updateMsg
    private val _updateProg = MutableStateFlow(-1)   // -1 aturat, 0..100 baixant
    val updateProg: StateFlow<Int> = _updateProg
    private val _avisObert = MutableStateFlow(false)
    val avisObert: StateFlow<Boolean> = _avisObert

    /** versionCode instal·lat (per comparar amb el manifest). */
    fun versionCodeInstalada(): Int = try {
        @Suppress("DEPRECATION")
        appContext.packageManager.getPackageInfo(appContext.packageName, 0).versionCode
    } catch (_: Exception) { 0 }

    fun versionNameInstalada(): String = try {
        appContext.packageManager.getPackageInfo(appContext.packageName, 0).versionName ?: "?"
    } catch (_: Exception) { "?" }

    fun descartaAvis() { _avisObert.value = false }

    /** No tornar a avisar d'aquesta versió (es recorda entre arrencades). */
    fun ignoraAquestaVersio() {
        val r = _update.value ?: return
        prefsStore?.updateSkipped = r.latestVersionCode
        _avisObert.value = false
        cancelAvisActualitzacio(appContext)
        _updateMsg.value = appText("app.update.skipped", r.latestVersion)
    }

    private fun aplicaResultat(r: UpdateCheckResult, silent: Boolean, repeated: Boolean) {
        _update.value = r
        if (!r.isAvailable) {
            _updateMsg.value = if (r.latestVersion.isBlank()) appText("app.update.unavailable")
            else appText("app.update.current", r.latestVersion)
            return
        }
        _updateMsg.value = appText("app.update.availableStatus", r.latestVersion, r.currentVersion)
        val skipped = prefsStore?.updateSkipped ?: 0
        if (repeated || (silent && avisAmagat(r.latestVersionCode, skipped))) return
        avisaActualitzacio(appContext, r.latestVersion, r.changelog)
        _avisObert.value = true
    }

    private val otaUrl: String get() = androidOtaUrl(appContext.packageName)

    private var lastUpdateCheckMs = 0L
    private var updateFailed = false
    private var updateJob: Job? = null
    private var manualCheck = false

    fun checkUpdateIfStale() {
        if (tocaComprovarDeNou(lastUpdateCheckMs, System.currentTimeMillis(), updateFailed)) checkUpdate(silent = true)
    }

    fun checkUpdate(silent: Boolean = false) {
        val url = otaUrl
        if (url.isBlank() || _updateProg.value >= 0) return
        if (!silent) {
            manualCheck = true
            _updateMsg.value = appText("app.update.checking")
        }
        if (updateJob?.isActive == true) return
        updateJob = viewModelScope.launch {
            val actual = versionCodeInstalada()
            var error = ""
            val (info, online) = withContext(Dispatchers.IO) {
                val abis = abisDelMobil()
                for (attempt in 0 until 3) {
                    try {
                        val text = fetchTextAbsolut(url)
                        val fresh = resolveUpdate(parseGregalUpdate(text, abis, !localAvailable()), null, actual, url)
                        if (fresh != null) {
                            desaCache(appContext.cacheDir, text, System.currentTimeMillis())
                            return@withContext fresh to true
                        }
                        error = ""
                        break
                    } catch (e: CancellationException) {
                        throw e
                    } catch (e: Exception) {
                        error = e.message.orEmpty()
                        if (attempt < 2) delay(2000L shl attempt)
                    }
                }
                val cache = llegeixCache(appContext.cacheDir, System.currentTimeMillis(), abis, !localAvailable())
                resolveUpdate(null, cache, actual, url) to false
            }
            lastUpdateCheckMs = System.currentTimeMillis()
            updateFailed = !online
            val automatic = !manualCheck
            manualCheck = false
            if (info == null) {
                _updateMsg.value = if (error.isBlank()) appText("app.update.unavailable")
                    else appText("app.update.checkFailed", error)
                return@launch
            }
            val repeated = automatic && _update.value?.latestVersionCode == info.versionCode
            if (!info.hiHaNova(actual)) _avisObert.value = false
            aplicaResultat(UpdateCheckResult(
                isAvailable = info.hiHaNova(actual), latestVersion = info.versionName,
                currentVersion = versionNameInstalada(), changelog = info.changelog,
                downloadUrl = info.downloadUrl, latestVersionCode = info.versionCode,
                sha256 = info.sha256, sizeBytes = info.midaDeclarada(),
            ), automatic, repeated)
            if (automatic && online && info.hiHaNova(actual) && info.sha256 != null &&
                !avisAmagat(info.versionCode, prefsStore?.updateSkipped ?: 0) &&
                appContext.getSystemService(android.net.ConnectivityManager::class.java)?.isActiveNetworkMetered == false
            ) baixaIInstalla(prepareOnly = true)
        }
    }

    /** Baixa l'APK verificat i obre l'instal·lador del sistema. */
    fun baixaIInstalla() = baixaIInstalla(false)

    private fun baixaIInstalla(prepareOnly: Boolean) {
        val r = _update.value ?: return
        if (!r.isAvailable || r.downloadUrl.isBlank()) return
        if (_updateProg.value >= 0) return   // ja baixant
        viewModelScope.launch {
            _updateMsg.value = appText("app.update.downloading", r.latestVersion)
            _updateProg.value = 0
            val apk = withContext(Dispatchers.IO) {
                baixaApk(
                    appContext, r.downloadUrl, otaUrl,
                    r.sha256, r.sizeBytes,
                ) { p -> _updateProg.value = p }
            }
            _updateProg.value = -1
            if (apk == null) {
                _updateMsg.value = appText("app.update.downloadFailed")
                return@launch
            }
            netejaCache(appContext.cacheDir)
            _updateMsg.value = appText("app.update.verified")
            cancelAvisActualitzacio(appContext)
            avisaBaixada(appContext, apk, r.latestVersion)
            if (!prepareOnly && !installaApk(appContext, apk)) {
                _updateMsg.value = appText("app.update.allowUnknown")
            }
        }
    }

    // Rellotge del torn i línia d'estat. La web i el TUI diuen quant fa que
    // l'agent hi és i què està passant (reintent, compactació, ampliació de
    // pressupost); el mòbil només deia «treballant…» i no s'hi veia res més.
    internal val _turnStart = MutableStateFlow(0L)
    val turnStart: StateFlow<Long> = _turnStart
    internal val _statusLine = MutableStateFlow("")
    val statusLine: StateFlow<String> = _statusLine

    // Esborrany del composer: el que has escrit sobreviu a girar el mòbil, a
    // canviar de pantalla i a morir el procés (com `gregal_draft` a la web).
    internal val _draft = MutableStateFlow("")
    val draft: StateFlow<String> = _draft

    /** Desa l'esborrany (cada tecla; SharedPreferences ja ho agrupa). */
    fun saveDraft(v: String) {
        _draft.value = v
        if (::prefsStore.isInitialized) prefsStore.esborrany = v
    }

    // Aparença i llengua (paritat amb les prefs de la web). El ViewModel
    // exposa flows perquè el tema es repinti sol en canviar-lo.
    internal lateinit var prefsStore: Prefs

    /** Les extensions (GregalVm*.kt) no poden preguntar-ho al camp directament. */
    internal val prefsReady: Boolean get() = ::prefsStore.isInitialized
    private val _tema = MutableStateFlow("sistema")
    val tema: StateFlow<String> = _tema
    /** Quin tema (paleta) vol l'usuari: gregal, nit, calma, paper o grafit. */
    private val _temaApp = MutableStateFlow(TemaPerDefecte)
    val temaApp: StateFlow<String> = _temaApp
    /** El color d'accent: «tema» (el del tema) o un id de `GregalAccents`. */
    private val _accent = MutableStateFlow("tema")
    val accent: StateFlow<String> = _accent
    internal val _idioma = MutableStateFlow("en")
    val idioma: StateFlow<String> = _idioma
    private val _idiomaChoice = MutableStateFlow("system")
    val idiomaChoice: StateFlow<String> = _idiomaChoice
    private val _glass = MutableStateFlow(false)
    val glass: StateFlow<Boolean> = _glass
    private val _expressiveMotion = MutableStateFlow(true)
    val expressiveMotion: StateFlow<Boolean> = _expressiveMotion

    /**
     * L'arrencada (reconnexió automàtica) ja s'ha
     * fet amb aquest ViewModel: girar la pantalla recrea l'activitat però no
     * l'ha de repetir (ni treure't al Pairing si la reconnexió fallés).
     */
    var startupDone = false
    internal val restoringSession = MutableStateFlow(false)

    /** Enllaça el magatzem de prefs (tema/idioma/esborrany desats). */
    fun attachPrefs(p: Prefs) {
        prefsStore = p
        // Com es diuen els vents en aquest mòbil: si la persona els ha posat un
        // altre nom, tots els textos en fan servir el mot.
        VentNom.singular = p.ventSingular
        VentNom.plural = p.ventPlural
        // Les adreces que el servidor va dir de si mateix el darrer cop: la
        // tria LAN/domini ha de valer ja en obrir l'app, no quan arribi health.
        ServerNet.hydrate(p.lanIp, p.hostExterior)
        _capHome.value = p.capHome
        _tema.value = p.tema
        _temaApp.value = p.temaApp
        _accent.value = p.accent
        _chatLook.value = p.chatLook
        _windAutonomous.value = p.autonomousFor(_conn.value)
        _idioma.value = p.idioma
        _idiomaChoice.value = p.idiomaChoice
        _expressiveMotion.value = p.expressiveMotion
        _glass.value = p.glass
        lookSnapshot = AccountPrefs.encode(currentLook())
        _usuari.value = p.usuari
        if (p.esborrany.isNotEmpty()) _draft.value = p.esborrany
        // A partir d'aquí totes les peticions van a la sessió del mòbil, no a
        // la `default` (la pestanya «principal» de la web).
        sessioApp = p.appSession.ifBlank { "mobil" }
        // Un 401 de la connexió d'ara vol dir que la sessió ja no val
        // (contrasenya canviada, compte esborrat, sessió tancada): cap a entrar.
        GregalApi.onUnauthorized = { base, token -> viewModelScope.launch { sessionExpired(base, token) } }
    }

    /** Desa com es diuen els vents (buit = els noms de sempre). */
    fun desaNomsDelVent(singular: String, plural: String) {
        prefsStore?.desaNomsDelVent(singular, plural)
        prefsStore?.collectiveAsked = true
        _askCollective.value = false
        _suggestedNames.value = emptyList()
        // El servidor també ho ha de saber: els noms que proposa (creador,
        // colles) s'hi adapten.
        val c = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { c.api().setWindCollective(singular.trim(), plural.trim()) }
                if (_conn.value == c) loadSuggestedNames()
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    private val _askCollective = MutableStateFlow(false)
    /** Cal preguntar (un sol cop) com es diuen els ajudants. */
    val askCollective: StateFlow<Boolean> = _askCollective.asStateFlow()

    /** «Ara no»: no es torna a preguntar; es pot canviar a la configuració. */
    fun skipCollective() {
        prefsStore?.collectiveAsked = true
        _askCollective.value = false
        notify(appText("collective.later"))
        // El servidor també ho recorda: la web no tornarà a preguntar.
        val c = _conn.value
        viewModelScope.launch {
            try { withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) } }
            catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /**
     * En connectar: el nom triat al mòbil mana i el servidor l'aprèn; si al
     * mòbil no n'hi ha i al servidor sí (un altre dispositiu), s'adopta.
     * Si no n'hi ha enlloc i encara no s'ha preguntat, es pregunta.
     */
    internal suspend fun syncCollective() {
        val p = prefsStore ?: return
        val c = _conn.value
        try {
            val server = withContext(Dispatchers.IO) { c.api().getWindCollective() }
            when {
                // El servidor ja ho sap (triat aquí, a la web o a un altre mòbil): mana ell.
                server.asked -> {
                    if (server.plural != VentNom.plural || server.singular != VentNom.singular) p.desaNomsDelVent(server.singular, server.plural)
                    p.collectiveAsked = true
                }
                // Triat en aquest mòbil abans que el servidor ho sabés: l'hi diem.
                VentNom.plural.isNotBlank() ->
                    withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) }
            }
        } catch (e: Exception) { if (e is CancellationException) throw e }
        if (VentNom.plural.isNotBlank()) p.collectiveAsked = true
        _askCollective.value = !p.collectiveAsked
    }

    internal val _suggestedNames = MutableStateFlow<List<String>>(emptyList())
    /** Noms proposats al creador, al gust del nom col·lectiu (buit = els de sempre). */
    val suggestedNames: StateFlow<List<String>> = _suggestedNames.asStateFlow()

    fun loadSuggestedNames() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val names = withContext(Dispatchers.IO) { c.api().getWindNames(WindSuggestions.all.size, _idioma.value) }
                if (_conn.value == c) _suggestedNames.value = names
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    fun setTema(v: String) {
        _tema.value = v
        if (::prefsStore.isInitialized) prefsStore.tema = v
        lookChanged()
    }

    // --- Preferències del compte (AccountPrefs.kt): l'aparença viatja amb l'usuari ---

    private val accountTimes by lazy { AccountPrefsTimes(appContext.getSharedPreferences("gregal_profile_meta", android.content.Context.MODE_PRIVATE)) }
    /** Com era l'aparença l'últim cop que se'n va fer la foto: el que canvia d'aquí és un canvi teu. */
    private var lookSnapshot: Map<String, String?> = emptyMap()
    private var lookPush: kotlinx.coroutines.Job? = null
    private val lookSync = kotlinx.coroutines.sync.Mutex()

    private fun currentLook() = AccountLook(_tema.value, _temaApp.value, _accent.value, _idiomaChoice.value,
        _glass.value, _expressiveMotion.value, _capHome.value, _chatLook.value)

    /** De qui són les hores dels canvis: el servidor i el compte (un altre usuari comença de zero). */
    private fun lookOwner(c: Conn) = baseUrlOf(c.host, c.port) + "|" + c.user

    /**
     * Has canviat l'aparença en aquest mòbil: les claus que han canviat porten
     * l'hora d'ara i, al cap d'un moment, es desen al compte.
     */
    private fun lookChanged() {
        val now = AccountPrefs.encode(currentLook())
        val changed = AccountPrefs.changed(lookSnapshot, now)
        lookSnapshot = now
        val c = _conn.value
        if (changed.isEmpty() || c.local || c.host.isBlank()) return
        val owner = lookOwner(c)
        val t = System.currentTimeMillis()
        accountTimes.save(owner, accountTimes.forOwner(owner) + changed.associateWith { t })
        lookPush?.cancel()
        lookPush = viewModelScope.launch {
            kotlinx.coroutines.delay(1500)
            syncAccountLook()
        }
    }

    /** Posa al mòbil l'aparença que arriba del compte, sense comptar-la com a canvi teu. */
    private fun applyLook(l: AccountLook) {
        if (::prefsStore.isInitialized) {
            prefsStore.tema = l.tema; prefsStore.temaApp = l.paleta; prefsStore.accent = l.accent
            prefsStore.glass = l.glass; prefsStore.expressiveMotion = l.motion; prefsStore.capHome = l.capHome
            prefsStore.chatLook = l.chat
        }
        _tema.value = l.tema; _temaApp.value = l.paleta; _accent.value = l.accent
        _glass.value = l.glass; _expressiveMotion.value = l.motion; _capHome.value = l.capHome
        _chatLook.value = l.chat
        if (::prefsStore.isInitialized && l.idioma != prefsStore.idiomaChoice) {
            prefsStore.idioma = l.idioma
            _idiomaChoice.value = prefsStore.idiomaChoice
            _idioma.value = prefsStore.idioma
            syncAgentLanguage()
        }
        lookSnapshot = AccountPrefs.encode(currentLook())
    }

    /**
     * En entrar (i després de cada canvi): el que el compte té més nou s'aplica
     * aquí, i el que aquest mòbil té més nou es desa al compte. Un servidor
     * antic sense aquestes claus les ignora; sense xarxa, es reprova al proper cop.
     */
    internal suspend fun syncAccountLook() {
        val c = _conn.value
        if (c.local || c.host.isBlank() || !::prefsStore.isInitialized) return
        lookSync.withLock {
            try {
                val owner = lookOwner(c)
                val remote = withContext(Dispatchers.IO) { c.api().profileEntries() }
                if (_conn.value != c) return
                val plan = AccountPrefs.plan(AccountPrefs.encode(currentLook()), accountTimes.forOwner(owner), remote, System.currentTimeMillis())
                if (plan.apply.isNotEmpty()) applyLook(AccountPrefs.apply(currentLook(), plan.apply))
                accountTimes.save(owner, plan.times)
                if (plan.push.isNotEmpty()) withContext(Dispatchers.IO) { c.api().saveProfileEntries(plan.push) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
            }
        }
    }

    private val _ventsPanel = MutableStateFlow<String?>(null)
    /** Un panell de la portada dels Vents que s'ha demanat des de fora (el calaix):
     *  "directory" (els teus vents) o "explore". La portada l'obre i el buida. */
    val ventsPanel: StateFlow<String?> = _ventsPanel
    /** Obert des de Configuració: en tancar-lo, Enrere hi torna en lloc de quedar-se a la portada. */
    private var panelFromSettings = false

    fun openVentsPanel(panel: String?) {
        panelFromSettings = panel != null && _screen.value == Screen.Settings
        _ventsPanel.value = panel
        // «A prop teu» s'obre a Automatitzacions (qui la crida hi va), no a la portada.
        if (panel != null && panel != "local") go(Screen.Company)
    }

    /** La portada tanca el panell (Enrere, o el full s'ha tancat). */
    fun closeVentsPanel() {
        val fromSettings = panelFromSettings && _ventsPanel.value != null
        openVentsPanel(null)
        if (fromSettings) back()
    }

    fun setGlass(v: Boolean) {
        _glass.value = v
        if (::prefsStore.isInitialized) prefsStore.glass = v
        lookChanged()
    }

    fun setExpressiveMotion(v: Boolean) {
        _expressiveMotion.value = v
        if (::prefsStore.isInitialized) prefsStore.expressiveMotion = v
        lookChanged()
    }

    /** Canvia la paleta sense tocar el mode clar/fosc. */
    fun setTemaApp(v: String) {
        _temaApp.value = v
        if (::prefsStore.isInitialized) prefsStore.temaApp = v
        lookChanged()
    }

    /** Canvia el color d'accent sense tocar el tema ni el mode. */
    fun setAccent(v: String) {
        _accent.value = v
        if (::prefsStore.isInitialized) prefsStore.accent = v
        lookChanged()
    }

    // --- Com es veuen els xats dels vents i qui treballa sol (WindChatLook.kt, WindAutonomy.kt) ---

    private val _chatLook = MutableStateFlow(ChatLook())
    /** Fons, vel, bombolles, mida del text i aire dels xats dels vents; es desa al mòbil. */
    val chatLook: StateFlow<ChatLook> = _chatLook
    private val _wallpaperStamp = MutableStateFlow(0L)
    /** Canvia cada cop que es desa una foto de fons nova: el xat la torna a llegir. */
    val wallpaperStamp: StateFlow<Long> = _wallpaperStamp

    fun setChatLook(v: ChatLook) {
        val s = ChatLooks.sanitize(v)
        _chatLook.value = s
        if (::prefsStore.isInitialized) prefsStore.chatLook = s
        lookChanged()
    }

    /** El fons d'un sol vent; buit torna al de tots els xats. */
    fun setWindWallpaper(windId: String, id: String) = setChatLook(ChatLooks.withWindWallpaper(_chatLook.value, windId, id))

    /**
     * Desa a l'app una foto de la galeria com a fons (la de tots amb [windId]
     * null, o la d'un vent) i la tria. La foto no surt del mòbil.
     */
    fun setWallpaperPhoto(uri: Uri, windId: String?) {
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) {
                val bmp = decodePickedPhoto(appContext, uri) ?: return@withContext false
                val file = ChatLooks.photoFile(appContext.filesDir, windId)
                runCatching {
                    file.parentFile?.mkdirs()
                    val tmp = java.io.File(file.path + ".tmp")
                    tmp.outputStream().use { bmp.compress(android.graphics.Bitmap.CompressFormat.JPEG, 88, it) }
                    if (!tmp.renameTo(file)) { file.delete(); tmp.renameTo(file) }
                    file.exists()
                }.getOrDefault(false)
            }
            if (!ok) { notify(appText("app.prefs.userPhotoBad")); return@launch }
            _wallpaperStamp.value = System.currentTimeMillis()
            if (windId == null) setChatLook(_chatLook.value.copy(wallpaper = "photo"))
            else setWindWallpaper(windId, "photo")
        }
    }

    internal val _windAutonomous = MutableStateFlow<Set<String>>(emptySet())
    /** Els vents que treballen sols: els seus torns van amb autonomous:true. */
    val windAutonomous: StateFlow<Set<String>> = _windAutonomous

    fun setWindAutonomous(windId: String, on: Boolean) {
        val next = WindAutonomy.toggle(_windAutonomous.value, windId, on)
        _windAutonomous.value = next
        if (::prefsStore.isInitialized) prefsStore.saveAutonomous(_conn.value, next)
    }

    /**
     * The person's choice, never replaced by the server's default language; it
     * travels with the account (gregal_idioma), where the newest choice wins.
     */
    fun setIdioma(v: String) {
        if (!::prefsStore.isInitialized) return
        prefsStore.idioma = v
        _idiomaChoice.value = prefsStore.idiomaChoice
        _idioma.value = prefsStore.idioma
        syncAgentLanguage()
        lookChanged()
    }

    fun refreshSystemLanguage() {
        if (!::prefsStore.isInitialized || prefsStore.idiomaChoice != "system") return
        val resolved = prefsStore.idioma
        if (_idioma.value != resolved) {
            _idioma.value = resolved
            syncAgentLanguage()
        }
    }

    internal fun syncAgentLanguage() {
        if (!_connected.value) return
        val c = _conn.value
        val language = _idioma.value
        viewModelScope.launch {
            try { withContext(Dispatchers.IO) {
                if (_conn.value == c) c.api().post("/api/lang", JSONObject().put("lang", language))
            } } catch (_: Exception) {}
        }
    }

    internal val _github = MutableStateFlow(GithubResult())
    val github: StateFlow<GithubResult> = _github

    internal val _queued = MutableStateFlow(false)
    val queued: StateFlow<Boolean> = _queued

    // El backend pot emetre molts tokens/segon: els agrupem a ~20 fps per no
    // fer saltar el LazyColumn mentre es llegeix una resposta llarga.
    internal val tokenLock = Any()
    internal val tokenBuffer = StringBuilder()
    internal var tokenFlush: Job? = null

    // --- Pila de navegació: enrere ha de tirar enrere, no matar l'app ---

    /** Pantalles per on has passat (sense l'actual). La primera és l'arrel (Vents). */
    internal val _backStack = MutableStateFlow<List<Screen>>(emptyList())
    val backStack: StateFlow<List<Screen>> = _backStack
    internal val areaHistory = AreaHistory()

    private val _prefsPage = MutableStateFlow(PrefsPage.Index)
    val prefsPage: StateFlow<PrefsPage> = _prefsPage

    /** Preferències: l'índex és la pàgina de Configuració (un sol lloc); les pàgines s'hi apilen. */
    fun openPreferences(page: PrefsPage = PrefsPage.Index) {
        if (page == PrefsPage.Index) { go(Screen.Settings); return }
        go(Screen.Prefs)
        _prefsPage.value = page
    }

    /**
     * Una part de la barra de baix (BottomNav.kt) des de qualsevol pantalla:
     * torna a la portada, l'arrel, amb aquella part oberta.
     */
    /** El text amb què s'obre el formulari de Persistent (del compositor); null = cap petició pendent. */
    internal val persistentChats = MutableStateFlow<Map<String, ChatPersistence>>(emptyMap())
    private val _persistentSeed = MutableStateFlow<String?>(null)
    internal val persistentSeed: StateFlow<String?> = _persistentSeed.asStateFlow()
    internal var persistentTaskId = ""
        private set
    internal fun openPersistent(task: String, id: String = "") {
        persistentTaskId = id.takeIf(persistentId::matches).orEmpty()
        _persistentSeed.value = task.trim()
        go(Screen.Feina)
    }
    internal fun persistentSeedUsed() { _persistentSeed.value = null; persistentTaskId = "" }

    internal fun openTab(dest: String) {
        if (dest == NavDest.Code) { codeInVents(); return }
        _backStack.value = emptyList()
        // Feina és una pantalla pròpia; la resta són parts de la portada.
        if (dest == NavDest.Projects) { _screen.value = Screen.Webs; return }
        if (dest == NavDest.Work) { _screen.value = Screen.Feina; return }
        _ventsOpen.value = null
        _screen.value = Screen.Company
        _ventsPanel.value = if (dest == NavDest.Winds) "directory" else dest
    }

    /**
     * Per programar amb un vent (Gregal, si hi és) a la carpeta triada.
     * Obre el seu xat i, a sobre, la carpeta;
     * Enrere hi torna. Les converses de Codi velles es poden continuar obrint.
     */
    fun codeInVents() {
        val ws = _winds.value
        val wind = (ws.firstOrNull { it.id == "gregal" } ?: ws.firstOrNull())?.id
        _backStack.value = emptyList()
        _ventsPanel.value = null
        _screen.value = Screen.Company
        openVentsChat(wind?.let { "wind:$it" })
        go(Screen.Carpeta)
    }

    internal fun switchArea(area: AppArea) {
        val (screen, stack) = areaHistory.switch(_screen.value, _backStack.value, area)
        _backStack.value = stack
        _screen.value = screen
    }

    fun go(s: Screen) {
        val cur = _screen.value
        if (s != cur) {
            if (s == Screen.Prefs) _prefsPage.value = PrefsPage.Index
            _backStack.value = if (cur == Screen.Pairing || s == Screen.Pairing) emptyList() else _backStack.value + cur
            _screen.value = s
        }
    }

    /** Hi ha alguna pantalla a la qual tornar (o no som a l'arrel)? */
    val canGoBack: Boolean get() = _backStack.value.isNotEmpty() || _screen.value != home

    /** L'arrel: la portada (Inici). Tota la resta s'hi apila. */
    internal val home: Screen get() = Screen.Company

    /** Neteja la pila (només per a proves). */
    fun resetBackStackForTest() { _backStack.value = emptyList(); areaHistory.clear() }

    /** Conversa oberta dins els Vents ("wind:<id>" / "rot:<id>"), perquè l'enrere la tanqui. */
    /** El Ventet a dalt dels Vents (a Preferències). Per defecte té secció pròpia. */
    private val _capHome = MutableStateFlow(false)
    val capHome: StateFlow<Boolean> = _capHome

    fun setCapHome(v: Boolean) {
        if (::prefsStore.isInitialized) prefsStore.capHome = v
        _capHome.value = v
        lookChanged()
    }

    internal val _ventsOpen = MutableStateFlow<String?>(null)
    val ventsOpen: StateFlow<String?> = _ventsOpen
    /** El Ventet és una conversa dels Vents: la secció del menú i els avisos hi porten. */
    fun showVentet() {
        _ventsOpen.value = "cap"
        if (_screen.value == Screen.Ventet) {
            _screen.value = Screen.Company
        } else go(Screen.Company)
    }

    fun openVentsChat(id: String?) {
        // El que es pinta en el mateix fotograma del toc: la insígnia baixa i,
        // si el fil encara no és a la mà, l'esquelet. Sense això la pantalla
        // ensenyava un estat buit i els missatges apareixien de cop.
        if (id == null) {
            _ventsOpen.value = null
            return
        }
        val bare = id.substringAfter(':')
        if (id.startsWith("wind:")) {
            val thread = shownWindThread(bare)
            windNew.opened(bare, _windPending.value.count { it.forThread(bare, thread) })
            // Amb el fil a la mà no hi ha esquelet: refrescar-lo per darrere no ha
            // de fer parpellejar la pantalla. El fil que s'està creant (enviament
            // optimista) tampoc no en porta: la teva bombolla ja hi és, o hi serà.
            if (_windChat.value[bare].isNullOrEmpty() && bare !in windNewPending) _windChatLoading.value = _windChatLoading.value + bare
        } else if (id.startsWith("rot:")) {
            if (_rotllanaChat.value[bare].isNullOrEmpty()) _rotllanaChatLoading.value = _rotllanaChatLoading.value + bare
        }
        _ventsOpen.value = id
        // Obrir una conversa és anar endavant: el panell que es tanca ara no torna a Configuració.
        panelFromSettings = false
        if (id.startsWith("rot:")) followCrew(bare)
        // Tocar una notificació ha d'obrir la conversa que l'ha provocada: si
        // només desàvem el vent, l'app es quedava a la pantalla on era i
        // semblava que no fes res.
        if (_connected.value) go(Screen.Company)
    }

    /**
     * Enrere: torna a la pantalla anterior si n'hi ha; si no tens pila, torna a
     * la portada del mode (Vents o el xat de Codi); retorna false només quan ja
     * ets a la portada i no hi ha on tornar (l'app pot sortir).
     */
    fun back(): Boolean {
        if (_screen.value == Screen.Prefs && _prefsPage.value.parent != PrefsPage.Index) {
            _prefsPage.value = _prefsPage.value.parent
            return true
        }
        if (_screen.value == Screen.Company && _ventsPanel.value != null) {
            closeVentsPanel()
            return true
        }
        val stack = _backStack.value
        if (stack.isNotEmpty()) {
            _screen.value = stack.last()
            _backStack.value = stack.dropLast(1)
            return true
        }
        if (_screen.value != home) {
            _screen.value = home
            return true
        }
        return false
    }

    fun disconnect() {
        _connected.value = false
        resetServerState()
        go(Screen.Pairing)
    }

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
    internal val selectedWindThreads = androidx.compose.runtime.mutableStateMapOf<String, String>()
    private val draftStore = androidx.compose.runtime.mutableStateOf(ThreadDrafts())
    internal var windDrafts: ThreadDrafts
        get() = draftStore.value
        set(value) { draftStore.value = value }
    internal val windHistoryRequests = mutableMapOf<String, Long>()
    internal var windListRevision = 0L
    internal val deletingWindSessions = mutableSetOf<String>()
    internal val rotllanaHistoryRequests = mutableMapOf<String, Long>()
    /** Torna a la pantalla de connexió per triar un altre servidor. */
    var choosingServer = false
        internal set

    internal val _connections = MutableStateFlow<GregalApi.Connections?>(null)
    /** Calendari, correu i resum del matí d'aquest compte (null mentre carrega). */
    val connections: StateFlow<GregalApi.Connections?> = _connections
    internal val _connectionsMsg = MutableStateFlow("")
    val connectionsMsg: StateFlow<String> = _connectionsMsg

    /**
     * Aprovacions i preguntes que els vents esperen (flux de la conversa +
     * /api/winds/pending). El torn del vent està aturat fins que respons.
     */
    internal var decisions = WindDecisionGate()
    internal val consultationParents = androidx.compose.runtime.mutableStateMapOf<Pair<String, String>, String>()
    internal val _deferredNotices = MutableStateFlow<List<NotificationDestination>>(emptyList())
    internal var connectionAttempt: Job? = null
    internal val openingNotice = MutableStateFlow<NotificationDestination?>(null)
    val deferredNotices = _deferredNotices.asStateFlow()
    internal val _windAsks = MutableStateFlow<List<GregalApi.WindAsk>>(emptyList())
    val windAsks: StateFlow<List<GregalApi.WindAsk>> = _windAsks.asStateFlow()

    // Diverses feines alhora: el que ha arribat tard al torn (steer_unread)
    // surt sol com a missatge nou quan el torn acaba (flushLateSteer).
    internal val lateSteer = java.util.concurrent.ConcurrentHashMap<String, List<String>>()

    // Encàrrecs de cada vent (la franja del seu xat, Encarrecs.kt).
    internal val _encarrecs = MutableStateFlow<Map<String, List<WindEncarrec>>>(emptyMap())
    val encarrecs: StateFlow<Map<String, List<WindEncarrec>>> = _encarrecs.asStateFlow()

    /**
     * El rastre de cada encàrrec que s'ha mirat, per id: el que pensa i les
     * eines que fa servir mentre treballa en segon pla (Encarrecs.kt). Només a
     * memòria; el servidor el guarda fins a 30 minuts després que acabi.
     */
    /** Els que s'han eliminat en aquest mòbil: una lectura que ja venia de camí no els torna a ensenyar. */
    internal val removedEncarrecs = HashSet<String>()
    internal val _encarrecTraces = MutableStateFlow<Map<String, EncarrecTrace>>(emptyMap())
    val encarrecTraces: StateFlow<Map<String, EncarrecTrace>> = _encarrecTraces.asStateFlow()
    internal val encarrecTraceLoading = HashSet<String>()

    /** Vents amb un torn reprès al servidor després d'una decisió (B4): el fil diu que treballen. */
    internal val _windResuming = MutableStateFlow<Set<String>>(emptySet())
    val windResuming: StateFlow<Set<String>> = _windResuming

    /** «Webs i apps»: el que els vents han publicat, el que corre al servidor i els túnels. */
    internal val _focusedProject = MutableStateFlow("")
    internal val focusedProject: StateFlow<String> = _focusedProject.asStateFlow()
    internal val _webs = MutableStateFlow(WebsState())
    // Maleta (GregalMaleta.kt): fitxers que t'envies a tu mateix pel servidor.
    internal val _maletaOpen = MutableStateFlow(false)
    val maletaOpen: StateFlow<Boolean> = _maletaOpen.asStateFlow()
    internal val _maleta = MutableStateFlow<List<MaletaFile>>(emptyList())
    val maleta: StateFlow<List<MaletaFile>> = _maleta.asStateFlow()
    internal val _maletaBusy = MutableStateFlow(false)
    val maletaBusy: StateFlow<Boolean> = _maletaBusy.asStateFlow()
    internal val _maletaError = MutableStateFlow<String?>(null)
    val maletaError: StateFlow<String?> = _maletaError.asStateFlow()
    internal val webs: StateFlow<WebsState> = _webs.asStateFlow()

    internal var websRequest = 0L

    /** El resum del matí d'avui, si ja ha sortit: va a dalt d'«Avui» a l'inici dels Vents. */
    data class TodayBrief(val windId: String, val windName: String, val at: String, val text: String)
    internal val _todayBrief = MutableStateFlow<TodayBrief?>(null)
    val todayBrief: StateFlow<TodayBrief?> = _todayBrief.asStateFlow()

    // --- «Avui»: la safata dels vents (VentsAvui.kt) ---
    internal val _avui = MutableStateFlow<AvuiView?>(null)
    val avui: StateFlow<AvuiView?> = _avui.asStateFlow()
    internal val _avuiError = MutableStateFlow(false)
    val avuiError: StateFlow<Boolean> = _avuiError.asStateFlow()

    internal val _avuiGlanceMsg = MutableStateFlow<String?>(null)
    /** Per què no s'ha pogut desar el lloc o un seguiment; null si l'últim canvi ha anat bé. */
    val avuiGlanceMsg: StateFlow<String?> = _avuiGlanceMsg.asStateFlow()
    internal var avuiPoll: Job? = null
    internal var avuiPolls = 0

    // --- «A prop teu» (VentsLocal.kt) ---
    internal val _local = MutableStateFlow<LocalInfo?>(null)
    val local: StateFlow<LocalInfo?> = _local.asStateFlow()
    internal val _localMsg = MutableStateFlow<String?>(null)
    val localMsg: StateFlow<String?> = _localMsg.asStateFlow()
    internal val _localFound = MutableStateFlow<LocalPlace?>(null)
    val localFound: StateFlow<LocalPlace?> = _localFound.asStateFlow()

    internal val _localTry = MutableStateFlow<LocalTryResult?>(null)
    val localTry: StateFlow<LocalTryResult?> = _localTry.asStateFlow()
    internal var localTryJob: kotlinx.coroutines.Job? = null

    internal val _serverPowers = MutableStateFlow<GregalApi.ServerPowers?>(null)
    /** Poders de servidor (només l'admin): null mentre no se sap o si no n'hi ha. */
    val serverPowers: StateFlow<GregalApi.ServerPowers?> = _serverPowers

    internal val _signInReason = MutableStateFlow("")
    /**
     * Per què tornes a la pantalla d'entrar (has sortit, la sessió ha caducat).
     * No va pel snackbar: la pantalla que marxa se l'enduia abans de mostrar-lo.
     */
    val signInReason: StateFlow<String> = _signInReason

    // Les preferències encara no hi són en els tests de pantalla (i abans de
    // MainActivity): el selector no ha de petar per això.
    internal val prefsOrNull: Prefs? get() = if (::prefsStore.isInitialized) prefsStore else null

    internal val _serverReach = MutableStateFlow<Boolean?>(null)
    /** Si el servidor desat respon (null = no n'hi ha cap o encara no se sap). */
    val serverReach: StateFlow<Boolean?> = _serverReach
    internal val _switchingWhere = MutableStateFlow(false)
    val switchingWhere: StateFlow<Boolean> = _switchingWhere

    internal val _needsProvider = MutableStateFlow(false)
    /** En local i sense cap clau: el xat buit ensenya la configuració del proveïdor. */
    val needsProvider: StateFlow<Boolean> = _needsProvider
    internal val _catalog = MutableStateFlow<List<CatalogEntry>>(emptyList())
    val catalog: StateFlow<List<CatalogEntry>> = _catalog
    internal val _providerSetupBusy = MutableStateFlow(false)
    val providerSetupBusy: StateFlow<Boolean> = _providerSetupBusy

    internal val _phonePairing = MutableStateFlow<PhonePairLink?>(null)
    internal val phonePairing: StateFlow<PhonePairLink?> = _phonePairing

    internal val _pendingInvite = MutableStateFlow<InviteLink?>(null)
    /** Una invitació oberta des d'un enllaç (gregal://invite…): la pantalla de connexió s'hi posa. */
    val pendingInvite: StateFlow<InviteLink?> = _pendingInvite

    internal val _signingIn = MutableStateFlow(false)
    /** S'està entrant amb usuari i contrasenya (el botó «Entra» espera). */
    val signingIn: StateFlow<Boolean> = _signingIn

    internal val _registering = MutableStateFlow(false)
    val registering: StateFlow<Boolean> = _registering
    internal val _me = MutableStateFlow(MeInfo())
    /** Qui ets en aquest servidor (GET /api/me): el nom del compte, o cap sense comptes. */
    val me: StateFlow<MeInfo> = _me

    internal val _userName = MutableStateFlow("")
    /** El nom que t'has posat (`gregal_user_name` del perfil); buit = el del compte. */
    val userName: StateFlow<String> = _userName
    internal val _userColor = MutableStateFlow(USER_DEFAULT_COLOR)
    /** El color del teu avatar (`gregal_user_color`), un dels dels vents. */
    val userColor: StateFlow<String> = _userColor

    internal val _userPhoto = MutableStateFlow<ImageBitmap?>(null)
    /** La foto de l'avatar ja baixada; null = les inicials (sense foto, o no ha carregat). */
    val userPhoto: StateFlow<ImageBitmap?> = _userPhoto

    internal val _isAdmin = MutableStateFlow(true)
    /** Aquest compte administra el servidor (en local i amb la clau, sempre). */
    val isAdmin: StateFlow<Boolean> = _isAdmin

    internal val _pendingImgs = MutableStateFlow<List<String>>(emptyList())
    val pendingImgs: StateFlow<List<String>> = _pendingImgs

    internal val _projectIcons = MutableStateFlow<Map<String, ImageBitmap>>(emptyMap())
    val projectIcons: StateFlow<Map<String, ImageBitmap>> = _projectIcons
    internal val projectIconsTried = mutableSetOf<String>()

    internal val _retro = MutableStateFlow<RetroChannel?>(null)
    val retro: StateFlow<RetroChannel?> = _retro
    /** "" en repòs; "loading" | "starting" | "replying"; o un avís per mostrar. */
    internal val _retroState = MutableStateFlow("")
    val retroState: StateFlow<String> = _retroState
    internal val _retroEmojis = MutableStateFlow(RETRO_DEFAULT_EMOJIS)
    val retroEmojis: StateFlow<List<String>> = _retroEmojis
    internal var retroKey = ""

    internal val _office = MutableStateFlow(OfficeDoc())
    val office: StateFlow<OfficeDoc> = _office

    /** El fitxer baixat que encara no s'ha pogut obrir (vegeu PendingOpen). */
    internal var pendingOpen: PendingOpen? = null

    internal val _providers = MutableStateFlow(listOf<ProviderInfo>())
    val providers: StateFlow<List<ProviderInfo>> = _providers
    internal val _provMsg = MutableStateFlow("")
    val provMsg: StateFlow<String> = _provMsg

    internal var providerRead = 0L
    internal var modelRead = 0L
    internal var selectionLock = kotlinx.coroutines.sync.Mutex()
    internal var thinkRevision = 0L

    /** Text que el model escriu ara (fora de _msgs: no copia la llista a cada token). */
    internal val _live = MutableStateFlow("")
    val live: StateFlow<String> = _live
    /** L'id que tindrà el missatge quan el text en directe s'hi tanqui: la llista no canvia de clau. */
    internal val _liveId = MutableStateFlow(nextMsgId())
    val liveId: StateFlow<Long> = _liveId
    /** Què fa l'agent ara mateix, i des de quan (capçalera del treball). */
    internal val _activity = MutableStateFlow<Activity?>(null)
    val activity: StateFlow<Activity?> = _activity
    internal var workId = 0L          // ChatMsg "work" del torn en curs
    internal var answerId = 0L        // resposta pintada aquest torn (pot ser narració)
    internal var turnErrorShown = false
    /** El servidor ja ha acceptat el torn (v2): un error posterior no vol dir que no s'hagi enviat. */
    internal var turnAccepted = false
    /** S'ha premut Atura en aquest torn: els errors que en vinguin no són errors. */
    @Volatile internal var stopRequested = false

    // Cua de missatges escrits mentre un altre client ocupa l'agent (via
    // antiga): no se'n perd cap i hi ha un sol vigilant.
    internal data class QueuedTurn(val text: String, val persistent: Boolean)
    internal val queuedTasks = ArrayDeque<QueuedTurn>()
    internal var waiter: Job? = null

    /** La conversa de Codi que es veu (sessió reemprès o nova): la llista en recorda la posició. */
    internal val _codeChat = MutableStateFlow("code")
    val codeChat: StateFlow<String> = _codeChat

    /**
     * El nom desat de la conversa de Codi d'aquest fil (el que obre /api/resume).
     * El servidor el diu a «done» i a les aprovacions; els avisos el porten
     * perquè tocar-los obri aquesta conversa i no la que hi hagi oberta.
     */
    @Volatile internal var codiConversa: String = ""

    internal val _checkpoints = MutableStateFlow<List<CheckpointInfo>>(emptyList())
    val checkpoints: StateFlow<List<CheckpointInfo>> = _checkpoints
    internal val _showRewind = MutableStateFlow(false)
    val showRewind: StateFlow<Boolean> = _showRewind
    // Diàleg de GitHub: viu aquí perquè s'obre des del calaix (la barra de
    // dalt ja no té icones d'eines).
    internal val _ghObert = MutableStateFlow(false)
    val ghObert: StateFlow<Boolean> = _ghObert

    // El mode autònom itera sol i pot fer moltes crides: si el model és de
    // pagament per crida i n'hi ha un de local o sense límits, es recomana.
    internal val _autonomyHint = MutableStateFlow<String?>(null)
    val autonomyHint: StateFlow<String?> = _autonomyHint

    /** Cua de missatges escrits mentre l'agent treballa: surten sols en acabar el torn. */
    internal val _queue = MutableStateFlow<List<QueuedTurn>>(emptyList())
    internal val queue: StateFlow<List<QueuedTurn>> = _queue

    /** Missatges que el torn ja no ha pogut llegir: s'envien en acabar. */
    internal val afterTurn = mutableListOf<String>()

    internal val _flows = MutableStateFlow<List<FlowSummary>>(emptyList())
    val flows: StateFlow<List<FlowSummary>> = _flows
    internal val _flow = MutableStateFlow<FlowDetail?>(null)
    val flow: StateFlow<FlowDetail?> = _flow
    internal val _flowLog = MutableStateFlow<List<FlowStep>>(emptyList())
    val flowLog: StateFlow<List<FlowStep>> = _flowLog
    internal val _flowRunning = MutableStateFlow(false)
    val flowRunning: StateFlow<Boolean> = _flowRunning
    internal val _flowAnswer = MutableStateFlow("")
    val flowAnswer: StateFlow<String> = _flowAnswer

    // Each endpoint returns the whole group. Order its reads and writes so
    // an older response cannot undo another slot's change on screen.
    internal var tempestaLock = kotlinx.coroutines.sync.Mutex()
    internal var gabinetLock = kotlinx.coroutines.sync.Mutex()

    internal val _plan = MutableStateFlow<String?>(null)
    val plan: StateFlow<String?> = _plan
    internal val _planning = MutableStateFlow(false)
    val planning: StateFlow<Boolean> = _planning
    // La tasca del pla: «Executa el pla» l'envia al davant perquè l'agent
    // d'Actua sàpiga què li van demanar (com al web).
    internal var planTask = ""

    internal val _company = MutableStateFlow(CompanyState())
    val company: StateFlow<CompanyState> = _company
    internal val _checkin = MutableStateFlow<CompanyCheckin?>(null)
    val checkin: StateFlow<CompanyCheckin?> = _checkin

    // ---- Vents: companions personals amb nom de vent ----
    internal val _winds = MutableStateFlow<List<Wind>>(emptyList())
    val winds: StateFlow<List<Wind>> = _winds

    // --- La foto de cada vent (/api/winds/photo, WindPhoto.kt) ---

    internal val _windPhotos = MutableStateFlow<Map<String, ImageBitmap>>(emptyMap())
    /** Les fotos dels vents ja baixades (id → imatge); WindFace les pinta en lloc de la cara. */
    val windPhotos: StateFlow<Map<String, ImageBitmap>> = _windPhotos
    /** La ruta (amb ?v=) de cada foto baixada: només es torna a baixar si canvia. */
    internal val windPhotoPaths = java.util.concurrent.ConcurrentHashMap<String, String>()

    init {
        // Cada cop que arriba el catàleg, les fotos noves o canviades es baixen i les que ja no hi són es treuen.
        viewModelScope.launch { _winds.collect { syncWindPhotos(it) } }
    }

    internal val _avatarTheme = MutableStateFlow("pelut")
    /** El tema d'avatars del compte (`avatarTheme` de GET /api/winds): un paquet per a tots els vents, o "free". */
    val avatarTheme: StateFlow<String> = _avatarTheme

    internal val _windChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val windChat: StateFlow<Map<String, List<PetMsg>>> = _windChat
    /**
     * Fils que s'estan demanant al servidor sense cap missatge a la mà. És el
     * que permet obrir un xat amb l'esquelet en lloc d'un «comença la
     * conversa» fals que desapareix mig segon després.
     */
    internal val _windChatLoading = MutableStateFlow<Set<String>>(emptySet())
    val windChatLoading: StateFlow<Set<String>> = _windChatLoading

    /** Sessions (fils) de cada vent: llista + la que és oberta. */
    internal val _windSessions = MutableStateFlow<Map<String, List<WindSessionInfo>>>(emptyMap())
    val windSessions: StateFlow<Map<String, List<WindSessionInfo>>> = _windSessions
    internal val _windSessionsLoading = MutableStateFlow<Set<String>>(emptySet())
    val windSessionsLoading: StateFlow<Set<String>> = _windSessionsLoading

    internal val _windBusy = MutableStateFlow<Set<String>>(emptySet())
    val windBusy: StateFlow<Set<String>> = _windBusy

    /** Les converses recents de la portada d'inici de Vents. */
    internal val _windThreads = MutableStateFlow<List<WindThread>>(emptyList())
    val windThreads: StateFlow<List<WindThread>> = _windThreads

    /** Torn en directe per xat (id del vent o de la rotllana): la cara en mostra l'estat. */
    internal val _windLive = MutableStateFlow<Map<String, WindLive>>(emptyMap())
    val windLive: StateFlow<Map<String, WindLive>> = _windLive
    /** El rastre del torn en marxa per vent (TurnTrace.kt): el que s'obre tocant el punt. */
    internal val _windTrace = MutableStateFlow<Map<String, TurnTrace>>(emptyMap())
    val windTrace: StateFlow<Map<String, TurnTrace>> = _windTrace
    /** El rastre de les respostes acabades (TurnTraceLogic.key): «N passos». Només a memòria. */
    internal val _windTraceDone = MutableStateFlow<Map<String, TurnTrace>>(emptyMap())
    val windTraceDone: StateFlow<Map<String, TurnTrace>> = _windTraceDone

    internal val skillOffers = MutableStateFlow<Map<String, Pair<String, String>>>(emptyMap())
    internal val _lastWindReply = MutableStateFlow<Pair<String, Long>?>(null)
    internal val lastWindReply = _lastWindReply.asStateFlow()
    internal data class StoppedWind(val id: String, val thread: String, val message: PetMsg) {
        fun matches(wind: String, shown: String, history: List<PetMsg>): Boolean {
            if (id != wind || thread != shown) return false
            // The server can replace an optimistic message with its stored
            // copy (timestamp rounded to seconds, new ID and page metadata).
            val sent = history.lastOrNull { it.from == "user" && it.kind != "steer" } ?: return false
            return sent.text == message.text &&
                (message.id.isBlank() || sent.id.isBlank() || message.id == sent.id)
        }
    }
    internal val _stoppedWind = MutableStateFlow<StoppedWind?>(null)
    internal val stoppedWind = _stoppedWind.asStateFlow()
    /** Vents amb una veu proactiva que encara no has obert (cor, recordatoris). */
    internal val _windNews = MutableStateFlow<Set<String>>(emptySet())
    val windNews: StateFlow<Set<String>> = _windNews
    /** Quants missatges pendents té cada vent: la insígnia diu quants, no només que n'hi ha. */
    internal val _windNewsCount = MutableStateFlow<Map<String, Int>>(emptyMap())
    val windNewsCount: StateFlow<Map<String, Int>> = _windNewsCount
    internal val _windPending = MutableStateFlow<List<WindNovetat>>(emptyList())
    val windPending: StateFlow<List<WindNovetat>> = _windPending

    internal val newsPrefs get() = getApplication<Application>().getSharedPreferences("gregal_winds_seen", android.content.Context.MODE_PRIVATE)

    /** Novetats pendents ja vistes per aquesta connexió; null fins a la primera lectura (les d'abans no fan bàner). */
    internal var knownNews: Set<String>? = null
    internal val _windArrival = MutableStateFlow<WindArrival?>(null)
    /** L'última novetat arribada amb l'app oberta: el bàner de dalt i el salt de la cara del vent. */
    val windArrival: StateFlow<WindArrival?> = _windArrival

    /** Les novetats que tenia cada vent just abans d'obrir-lo (i marcar-les llegides): el fil s'hi obre. */
    internal val windNew = WindNewMarks()

    /** El vent actiu al botó flotant (null = cap). */
    internal val _activeWind = MutableStateFlow<Wind?>(null)
    val activeWind: StateFlow<Wind?> = _activeWind

    internal var windsRequest = 0L

    // --- El servidor mana, el mòbil fa de reserva (VentsOffline.kt) ---

    internal val _offline = MutableStateFlow(false)
    /** El servidor no respon: el que es veu és la còpia del mòbil. */
    val offline: StateFlow<Boolean> = _offline.asStateFlow()
    internal val _offlineCopyAt = MutableStateFlow(0L)
    /** Quan es va desar la còpia que es mostra (ms). */
    val offlineCopyAt: StateFlow<Long> = _offlineCopyAt.asStateFlow()
    internal val _outbox = MutableStateFlow<List<OutboxItem>>(emptyList())
    internal val outboxElsewhere = mutableSetOf<String>()
    /** Missatges escrits sense connexió que esperen el servidor. */
    val outbox: StateFlow<List<OutboxItem>> = _outbox.asStateFlow()
    internal var probeJob: Job? = null
    internal val _probing = MutableStateFlow(false)
    internal var probeWake = Channel<Unit>(Channel.CONFLATED)
    internal var netCallback: android.net.ConnectivityManager.NetworkCallback? = null
    /** Quan es va entrar en la còpia del mòbil (ms); 0 si no hi som. */
    internal var offlineSince = 0L

    internal var offlineCheck: Job? = null
    internal var falseAlarms = emptyList<Long>()

    override fun onCleared() {
        netCallback?.let { cb ->
            try { appContext.getSystemService(android.net.ConnectivityManager::class.java)?.unregisterNetworkCallback(cb) } catch (_: Exception) {}
        }
        netCallback = null
        super.onCleared()
    }

    data class WindLibraryState(
        val generation: Long = 0L,
        val items: List<GregalApi.WindLibraryItem>? = null,
        val loading: Boolean = false, val pending: String? = null,
        val error: String? = null, val success: Boolean = false,
        val requiresReview: Boolean = false,
    )
    internal val _windLibrary = MutableStateFlow(WindLibraryState())
    val windLibrary: StateFlow<WindLibraryState> = _windLibrary
    internal var libraryRequest = 0L

    internal val _windProfile = MutableStateFlow<WindProfile?>(null)
    val windProfile: StateFlow<WindProfile?> = _windProfile
    internal val _windProfileBusy = MutableStateFlow(false)
    val windProfileBusy: StateFlow<Boolean> = _windProfileBusy
    internal val _windProfileError = MutableStateFlow<String?>(null)
    val windProfileError: StateFlow<String?> = _windProfileError
    internal var profileRequest = 0L

    // Named conversations: one member is an individual thread, 2+ a rotllana.
    internal val _rotllanes = MutableStateFlow<List<Rotllana>>(emptyList())
    val rotllanes: StateFlow<List<Rotllana>> = _rotllanes
    internal val _rotllanaChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val rotllanaChat: StateFlow<Map<String, List<PetMsg>>> = _rotllanaChat
    internal val _rotllanaChatLoading = MutableStateFlow<Set<String>>(emptySet())
    val rotllanaChatLoading: StateFlow<Set<String>> = _rotllanaChatLoading
    internal val _rotllanaBusy = MutableStateFlow<Set<String>>(emptySet())
    val rotllanaBusy: StateFlow<Set<String>> = _rotllanaBusy

    /** Activitat dels vents (el que faran sols), per vent; "" = tots. */
    internal val _automations = MutableStateFlow<Map<String, WindAutomations>>(emptyMap())
    val automations: StateFlow<Map<String, WindAutomations>> = _automations.asStateFlow()

    /** Targetes de l'últim torn de cada vent: avisos i seguiments que ha programat de debò. */
    internal val _turnActions = MutableStateFlow<Map<String, List<WindTurnAction>>>(emptyMap())
    val turnActions: StateFlow<Map<String, List<WindTurnAction>>> = _turnActions.asStateFlow()

    /** El xat (`rot:id` / `wind:id`) on l'app acaba de dir el teu missatge en nom teu: la seva llista ha de seguir el final. */
    internal val _jumpSent = MutableStateFlow<String?>(null)
    val jumpSent: StateFlow<String?> = _jumpSent
    /** El que han fet els vents (documents, webs, gràfics, imatges, fitxes, fonts). */
    internal val _saved = MutableStateFlow<Map<String, List<WindSaved>>>(emptyMap())
    val saved: StateFlow<Map<String, List<WindSaved>>> = _saved.asStateFlow()

    /** El que els vents han fet en segon pla (WindActivityScreen.kt); `wind` buit = tots. */
    internal val _windActivity = MutableStateFlow(WindActivityFeed())
    val windActivity: StateFlow<WindActivityFeed> = _windActivity.asStateFlow()

    // ---- Notes (Notes.kt): el quadern de l'usuari, compartit amb els vents ----
    internal val _notes = MutableStateFlow<NotesPage?>(null)
    val notes: StateFlow<NotesPage?> = _notes.asStateFlow()
    internal val _openNote = MutableStateFlow<NoteDetail?>(null)
    val openNote: StateFlow<NoteDetail?> = _openNote.asStateFlow()
    var notesQuery = NotesQuery()
        internal set

    // Desat: les respostes guardades són notes amb tipus (kind), a part del filtre de Notes.
    internal val _savedNotes = MutableStateFlow<NotesPage?>(null)
    val savedNotes: StateFlow<NotesPage?> = _savedNotes.asStateFlow()
    internal var savedNotesQuery = NotesQuery()

    /** Les respostes desades en aquesta sessió: «Desa» i el xip diuen «Desat ✓» tots dos. */
    internal val _savedReplies = MutableStateFlow<Map<String, Note>>(emptyMap())
    val savedReplies: StateFlow<Map<String, Note>> = _savedReplies.asStateFlow()

    /** Text que arriba de fora (Comparteix, drecera): Notes l'obre a l'editor. */
    internal val _noteCapture = MutableStateFlow<String?>(null)
    val noteCapture: StateFlow<String?> = _noteCapture.asStateFlow()

    /** Wiki de l'espai vents: pàgines de resum. */
    internal val _wikiPages = MutableStateFlow<List<GregalApi.WikiPage>?>(null)
    val wikiPages: StateFlow<List<GregalApi.WikiPage>?> = _wikiPages.asStateFlow()
    internal val _wikiBusy = MutableStateFlow(false)
    val wikiBusy: StateFlow<Boolean> = _wikiBusy.asStateFlow()

    /** Darrer error en carregar la wiki; null vol dir cap error conegut. */
    internal val _wikiError = MutableStateFlow<String?>(null)
    val wikiError: StateFlow<String?> = _wikiError.asStateFlow()

    // --- Feines dels vents (servidor o mòbil) ---

    internal val _windTasks = MutableStateFlow<List<WindTask>?>(null)
    val windTasks: StateFlow<List<WindTask>?> = _windTasks.asStateFlow()
    internal val _windTasksError = MutableStateFlow("")
    /** Per què no s'han pogut llegir les feines ("" si tot bé): una llista buida no ho ha d'amagar. */
    val windTasksError: StateFlow<String> = _windTasksError.asStateFlow()

    // --- Carpeta de treball: on treballen els vents ---
    internal val _workspaces = MutableStateFlow<WorkspacesInfo?>(null)
    val workspaces: StateFlow<WorkspacesInfo?> = _workspaces.asStateFlow()

    /** La carpeta que s'està mirant al navegador (no és la triada fins que es toca). */
    internal val _carpeta = MutableStateFlow<DirsInfo?>(null)
    val carpeta: StateFlow<DirsInfo?> = _carpeta.asStateFlow()

    internal val _carpetaBusy = MutableStateFlow(false)
    val carpetaBusy: StateFlow<Boolean> = _carpetaBusy.asStateFlow()

    /** Error de l'última acció amb carpeta, amb el que cal repetir si es reintenta. */
    internal val _carpetaError = MutableStateFlow<String?>(null)
    val carpetaError: StateFlow<String?> = _carpetaError.asStateFlow()

    /** Darrera carpeta demanada: el botó de reintentar-la torna a obrir. */
    internal var ultimaCarpeta: String? = null

    internal val _webInfo = MutableStateFlow(PreviewInfo())
    val webInfo: StateFlow<PreviewInfo> = _webInfo.asStateFlow()
    internal val _webUrl = MutableStateFlow("")
    val webUrl: StateFlow<String> = _webUrl.asStateFlow()
    internal val _webTitle = MutableStateFlow("")
    val webTitle: StateFlow<String> = _webTitle.asStateFlow()
    internal val _webError = MutableStateFlow("")
    val webError: StateFlow<String> = _webError.asStateFlow()

    /** Rutines de vent: feines programades que obren un torn real del vent. */
    internal val _rutines = MutableStateFlow<List<GregalApi.WindRutina>?>(null)
    val rutines: StateFlow<List<GregalApi.WindRutina>?> = _rutines.asStateFlow()
    internal val _rutinesError = MutableStateFlow<String?>(null)
    val rutinesError: StateFlow<String?> = _rutinesError.asStateFlow()
    internal val _rutinaBusy = MutableStateFlow(false)
    val rutinaBusy: StateFlow<Boolean> = _rutinaBusy.asStateFlow()

    /** Organització de la llista de converses: favorits i seccions (desades al servidor). */
    // Plugins del servidor: id → encès. Buit = no se sap (tot visible).
    internal val _plugins = MutableStateFlow<Map<String, Boolean>>(emptyMap())
    val plugins: StateFlow<Map<String, Boolean>> = _plugins.asStateFlow()

    internal val _windsMeta = MutableStateFlow<GregalApi.WindsMeta>(GregalApi.WindsMeta(emptyList(), emptyList()))
    val windsMeta: StateFlow<GregalApi.WindsMeta> = _windsMeta.asStateFlow()

    /** Estudi «fes-te expert»: estat per vent (fase, pas) i engegar-la. */
    internal val _windExpert = MutableStateFlow<Map<String, GregalApi.WindExpert>>(emptyMap())
    val windExpert: StateFlow<Map<String, GregalApi.WindExpert>> = _windExpert.asStateFlow()
    internal val expertPolling = mutableMapOf<String, Job>()

    /** Memòria del vent sobre l'usuari + els seus coneixements (perfil). */
    internal val _ventDetall = MutableStateFlow<Map<String, Pair<String, List<GregalApi.Coneixement>>>>(emptyMap())
    val ventDetall: StateFlow<Map<String, Pair<String, List<GregalApi.Coneixement>>>> = _ventDetall.asStateFlow()

    /** Resum de tots els vents (rol + de què és expert) per al selector de membres. */
    internal val _windsResum = MutableStateFlow<Map<String, GregalApi.WindResum>>(emptyMap())
    val windsResum: StateFlow<Map<String, GregalApi.WindResum>> = _windsResum.asStateFlow()

    internal val _squads = MutableStateFlow<List<GregalApi.Squad>>(emptyList())
    val squads: StateFlow<List<GregalApi.Squad>> = _squads.asStateFlow()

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
    internal val _cap = MutableStateFlow(CapUi())
    val cap: StateFlow<CapUi> = _cap.asStateFlow()

    /** Una colla convocada des del Ventet: quan arrenca, el fil hi apunta l'enllaç. */
    internal var crewFromCap: String? = null

    internal val _summaries = MutableStateFlow<Map<String, ConvoSummary>>(emptyMap())
    val summaries: StateFlow<Map<String, ConvoSummary>> = _summaries.asStateFlow()

    internal val _remoteWorking = MutableStateFlow(RemoteWorking())
    /** Qui treballa segons el servidor (RemoteWorking.kt): també el que no ha engegat aquest mòbil. */
    val remoteWorking: StateFlow<RemoteWorking> = _remoteWorking.asStateFlow()

    /** Full de «Convoca una colla»: encàrrec, proposta i estat. null = tancat. */
    data class CrewUi(val task: String = "", val loading: Boolean = false, val proposal: CrewProposal? = null,
                      val starting: Boolean = false, val error: Boolean = false,
                      /** Per què ha fallat (l'error del servidor o de la xarxa), per dir-ho a la pantalla. */
                      val errorText: String = "")
    internal val _crew = MutableStateFlow<CrewUi?>(null)
    val crew: StateFlow<CrewUi?> = _crew
    /** Pas de les colles convocades que treballen ara (id de rotllana -> pas). */
    internal val _crewStep = MutableStateFlow<Map<String, String>>(emptyMap())
    val crewStep: StateFlow<Map<String, String>> = _crewStep
    /** Progrés (volta, temps, silenci, agents, fitxers) de les colles que treballen, per sondeig; s'esborra amb el pas. */
    internal val _crewProgress = MutableStateFlow<Map<String, CrewProgress>>(emptyMap())
    val crewProgress: StateFlow<Map<String, CrewProgress>> = _crewProgress

    internal val crewPolling = mutableMapOf<String, Job>()

    // --- El calaix i el temps de cada vent (WindCalaix.kt) ---
    internal val _calaix = MutableStateFlow<Map<String, List<CalaixShelf>>>(emptyMap())
    val calaix: StateFlow<Map<String, List<CalaixShelf>>> = _calaix.asStateFlow()
    internal val _weather = MutableStateFlow<Map<String, WeatherForecast>>(emptyMap())
    val weather: StateFlow<Map<String, WeatherForecast>> = _weather.asStateFlow()

    internal val _windCreator = MutableStateFlow<Pair<Boolean, Wind?>>(false to null)
    val windCreator: StateFlow<Pair<Boolean, Wind?>> = _windCreator
    /**
     * Vents amb una sessió nova en curs (enviament optimista des de la portada):
     * mentre hi són, obrir el xat no llegeix el fil del servidor, que encara és
     * el de la sessió vella.
     */
    internal val windNewPending = androidx.compose.runtime.mutableStateMapOf<String, Boolean>()

    // Torns aturats per la persona: el que tanca no és cap error i no ha de
    // sortir la targeta de «torn interromput».
    internal val aturats = java.util.Collections.synchronizedSet(mutableSetOf<String>())

    /** «A fons» (Tempesta): els missatges següents als vents els treballen diversos agents alhora. */
    internal val _tempesta = MutableStateFlow(false)
    val tempesta: StateFlow<Boolean> = _tempesta.asStateFlow()
    internal val _transferBusy = MutableStateFlow(false)
    /** S'està copiant una conversa al servidor (export + import + verificació). */
    val transferBusy: StateFlow<Boolean> = _transferBusy

    /**
     * La conversa clonada viu a l'altra banda: cap endavant, mai enrere.
     * Reté l'últim transferId + bundle per conversa: reintentar el mateix
     * traspàs no clona dues vegades (el servidor el reprodueix).
     */
    internal val transferAttempts = mutableMapOf<String, Pair<String, String>>()

    internal val _pets = MutableStateFlow<List<Pet>>(emptyList())
    val pets: StateFlow<List<Pet>> = _pets

    internal val _petCheckins = MutableStateFlow<Map<String, PetCheckin>>(emptyMap())
    val petCheckins: StateFlow<Map<String, PetCheckin>> = _petCheckins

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
                      val by: MsgBy? = null,
                      /** El que ha fet per arribar a la resposta: «Ha treballat 12s · 6 passos». */
                      val work: MsgWork? = null, val pageStart: Int = 0) {
        val proactive: Boolean get() = from != "user" && id.isNotBlank() && (relatedRunId > 0 || resultRefs.isNotEmpty())
        /**
         * La resposta d'un vent, no l'avís «Memòria actualitzada» que arriba just
         * després (kind "memory", winds_apres.go): és el que diu la notificació
         * d'un torn acabat amb l'app tancada.
         */
        val isReply: Boolean get() = from == "pet" && kind != "memory"
    }

    internal val _petChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val petChat: StateFlow<Map<String, List<PetMsg>>> = _petChat

    internal val _petChatBusy = MutableStateFlow<Set<String>>(emptySet())
    val petChatBusy: StateFlow<Set<String>> = _petChatBusy

    internal val _backlog = MutableStateFlow<BacklogState?>(null)
    val backlog: StateFlow<BacklogState?> = _backlog

    internal val _docs = MutableStateFlow(listOf<DocRef>())
    val docs: StateFlow<List<DocRef>> = _docs
    internal val _myDocs = MutableStateFlow(listOf<DocRef>())
    val myDocs: StateFlow<List<DocRef>> = _myDocs
    internal val _docOpen = MutableStateFlow<DocRef?>(null)
    val docOpen: StateFlow<DocRef?> = _docOpen
    internal val _doc = MutableStateFlow<LiveDoc?>(null)
    val doc: StateFlow<LiveDoc?> = _doc

    internal var docsProject = false

    // Execució a obrir (s'ha tocat la notificació d'un job).
    internal val _openRun = MutableStateFlow<String?>(null)
    val openRun: StateFlow<String?> = _openRun

    /** Pantalla pendent que ha demanat una notificació. */
    internal val _openScreen = MutableStateFlow<String?>(null)

    /** Conversa de Codi que ha demanat un avís tocat abans de connectar. */
    internal val _openCode = MutableStateFlow<String?>(null)

}
