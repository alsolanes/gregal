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

    /** URL completa (servidor + clau + fitxer) d'una web de la carpeta. */
    internal fun GregalViewModel.previewUrlOf(path: String): String {
        val c = _conn.value
        val base = _webInfo.value.base
        // Sense clau encara no hi ha res a obrir: millor buit que l'arrel del
        // servidor, que ensenyaria la pàgina d'entrada de Gregal.
        if (base.isBlank()) return ""
        return baseUrlOf(c.host, c.port).trimEnd('/') + base + path.trimStart('/')
    }

    /** Demana al servidor quines webs hi ha a la carpeta de treball. */
    internal fun GregalViewModel.loadPreview() {
        val source = _conn.value
        viewModelScope.launch {
            try {
                val info = withContext(Dispatchers.IO) { source.api().preview() }
                if (_conn.value != source) return@launch
                _webInfo.value = info
                _webError.value = ""
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                if (_conn.value == source) _webError.value = e.message ?: ""
            }
        }
    }

    /** Obre la previsualització d'un fitxer (sense path, l'índex de la carpeta). */
    internal fun GregalViewModel.openPreview(path: String = "", title: String = "") {
        _webUrl.value = previewUrlOf(path)
        _webTitle.value = title.ifBlank {
            path.substringAfterLast('/').ifBlank { appText("app.preview.title") }
        }
        go(Screen.Preview)
        if (_webInfo.value.base.isNotBlank()) return
        // La clau encara no la tenim: es demana i, quan arriba, s'omple la URL.
        val source = _conn.value
        viewModelScope.launch {
            runCatching { withContext(Dispatchers.IO) { source.api().preview() } }
                .onSuccess { info ->
                    if (_conn.value != source) return@onSuccess
                    _webInfo.value = info
                    _webError.value = ""
                    _webUrl.value = previewUrlOf(path)
                }
                .onFailure { if (_conn.value == source) _webError.value = it.message ?: "" }
        }
    }

    /**
     * Obre una carpeta al navegador (/api/dirs). Sense path obre la que ja
     * tens triada; és el que fa la pantalla en entrar-hi.
     */
    internal fun GregalViewModel.obrirCarpeta(path: String? = null) {
        val source = _conn.value
        ultimaCarpeta = path
        _carpetaBusy.value = true
        viewModelScope.launch {
            try {
                val info = withContext(Dispatchers.IO) { source.api().dirs(path) }
                if (_conn.value != source) return@launch
                _carpeta.value = info
                _carpetaError.value = null
            } catch (e: Exception) {
                if (_conn.value == source) _carpetaError.value = e.message ?: ""
            } finally {
                if (_conn.value == source) _carpetaBusy.value = false
            }
        }
    }

    /** Tria la carpeta on han de treballar els vents (POST /api/workspaces). */
    internal fun GregalViewModel.triarCarpeta(path: String) {
        val source = _conn.value
        _carpetaBusy.value = true
        viewModelScope.launch {
            try {
                val info = withContext(Dispatchers.IO) { source.api().setWorkspace(path) }
                if (_conn.value != source) return@launch
                _workspaces.value = info
                _carpetaError.value = null
                // El servidor mana: si ha normalitzat el camí, el navegador
                // ha d'ensenyar el de debò i no el que s'ha escrit.
                obrirCarpeta(info.current)
                notify(appText("app.carpeta.changed", info.project.ifBlank { info.current }))
                refresh()
            } catch (e: Exception) {
                if (_conn.value == source) {
                    // L'error del servidor sol ser català; si és el del torn en
                    // curs, s'explica què cal fer en lloc de deixar-lo cru.
                    val msg = (e.message ?: "").removePrefix("HTTP 400: ")
                    _carpetaError.value = msg
                }
            } finally {
                if (_conn.value == source) _carpetaBusy.value = false
            }
        }
    }

    /** Reintenta l'última acció de carpeta que ha fallat. */
    internal fun GregalViewModel.reintentarCarpeta() {
        _carpetaError.value = null
        obrirCarpeta(ultimaCarpeta)
    }

    internal fun GregalViewModel.readTaskFile(path: String, done: (String?, String?) -> Unit) {
        val source = _conn.value
        viewModelScope.launch {
            try {
                val (text, why) = withContext(Dispatchers.IO) { source.api().readTextFile(path) }
                done(text, when (why) {
                    null -> null
                    "binary" -> appText("app.feines.binary")
                    else -> appText("app.feines.tooBig")
                })
            } catch (e: Exception) {
                done(null, e.message ?: "error")
            }
        }
    }

    internal fun GregalViewModel.loadWiki() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val pages = withContext(Dispatchers.IO) { source.api().getWikiPages() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _wikiError.value = null
                _wikiPages.value = pages
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                // Mai spinner etern: si la càrrega falla, la pantalla ha de poder
                // sortir i tornar-hi. Guardem el missatge i aixequem el null.
                _wikiError.value = e.message ?: "error"
                if (_wikiPages.value == null) _wikiPages.value = emptyList()
            }
        }
    }

    /** Llegeix una pàgina sencera (el cos no ve a la llista). */
    internal suspend fun GregalViewModel.lecturaDePagina(nom: String): GregalApi.WikiPage? {
        val source = _conn.value
        return withContext(Dispatchers.IO) { runCatching { source.api().getWikiPage(nom) }.getOrNull() }
    }

    /** Desa una pàgina editada. */
    internal fun GregalViewModel.saveWikiPage(p: GregalApi.WikiPage, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching { source.api().saveWikiPage(p) }.getOrDefault(false) }
            if (isCompanionOrigin(source, epoch)) { _wikiBusy.value = false; onDone(ok) }
            if (ok) loadWiki()
        }
    }

    internal fun GregalViewModel.deleteWikiPage(nom: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            withContext(Dispatchers.IO) { runCatching { source.api().deleteWikiPage(nom) } }
            if (isCompanionOrigin(source, epoch)) loadWiki()
        }
    }

    internal fun GregalViewModel.loadRutines() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val rs = withContext(Dispatchers.IO) { source.api().getWindRutines() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _rutinesError.value = null
                _rutines.value = rs
            } catch (e: Exception) {
                if (!isCompanionOrigin(source, epoch)) return@launch
                // Cap spinner etern: error visible i «Torna-hi».
                _rutinesError.value = e.message ?: "error"
                if (_rutines.value == null) _rutines.value = emptyList()
            }
        }
    }

    internal fun GregalViewModel.createRutina(windId: String, kind: String, time: String, intervalH: Double, prompt: String, name: String, onDone: (Boolean) -> Unit) {
        val source = _conn.value; val epoch = companionEpoch
        _rutinaBusy.value = true
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching { source.api().createWindRutina(windId, kind, time, intervalH, prompt, name) }.getOrDefault(false) }
            if (isCompanionOrigin(source, epoch)) {
                _rutinaBusy.value = false
                if (ok) { loadRutines(); refreshAutomations() } else notify(appText("app.rutines.createFail", ""))
                onDone(ok)
            }
        }
    }

    internal fun GregalViewModel.deleteRutina(id: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            withContext(Dispatchers.IO) { runCatching { source.api().deleteWindRutina(id) } }
            if (isCompanionOrigin(source, epoch)) loadRutines()
        }
    }

    internal fun GregalViewModel.loadPlugins() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            val m = withContext(Dispatchers.IO) { runCatching { source.api().getPlugins() }.getOrNull() }
            if (m != null && isCompanionOrigin(source, epoch)) _plugins.value = m
        }
    }

    internal fun GregalViewModel.loadWindsMeta() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val m = withContext(Dispatchers.IO) { source.api().getWindsMeta() }
                if (isCompanionOrigin(source, epoch)) _windsMeta.value = m
            } catch (_: Exception) { /* keep the last acknowledged organization; the UI can retry */ }
        }
    }

    /** Desa la meta sencera; si el servidor no respon, no toca l'estat local. */
    internal fun GregalViewModel.pushWindsMeta(m: GregalApi.WindsMeta, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching { source.api().saveWindsMeta(m) }.getOrDefault(false) }
            if (isCompanionOrigin(source, epoch)) {
                if (ok) _windsMeta.value = m
                onDone(ok)
            }
        }
    }

    /** Marca o desmarca una conversa com a favorita (clau «wind:<id>»/«rot:<id>»). */
    internal fun GregalViewModel.toggleFavorite(key: String) {
        val m = _windsMeta.value
        val favs = if (key in m.favorites) m.favorites - key else m.favorites + key
        pushWindsMeta(GregalApi.WindsMeta(favs, m.sections))
    }

    /** Afegeix una conversa a una secció; si ja hi era, la treu. */
    internal fun GregalViewModel.toggleSectionItem(sectionId: String, key: String) {
        val m = _windsMeta.value
        val sections = m.sections.map { s ->
            if (s.id != sectionId) s
            else GregalApi.VentSection(s.id, s.name, if (key in s.items) s.items - key else s.items + key)
        }
        pushWindsMeta(GregalApi.WindsMeta(m.favorites, sections))
    }

    /** Crea una secció nova (id curt a partir del nom) i hi posa la conversa. */
    internal fun GregalViewModel.createSection(name: String, firstItem: String? = null, onDone: (Boolean) -> Unit = {}) {
        val m = _windsMeta.value
        val id = name.trim().lowercase().replace(Regex("[^a-z0-9àèéíòóúçñïü-]+"), "-").trim('-').take(40).ifBlank { "seccio" }
        if (m.sections.any { it.id == id }) { onDone(false); return }
        val items = if (firstItem != null) listOf(firstItem) else emptyList()
        pushWindsMeta(GregalApi.WindsMeta(m.favorites, m.sections + GregalApi.VentSection(id, name.trim(), items)), onDone)
    }

    /** Esborra una secció sencera (les converses tornen a la llista general). */
    internal fun GregalViewModel.deleteSection(sectionId: String) {
        val m = _windsMeta.value
        pushWindsMeta(GregalApi.WindsMeta(m.favorites, m.sections.filter { it.id != sectionId }))
    }

    /** Resumeix l'última conversa (vent o rotllana) a una pàgina de wiki. */
    internal fun GregalViewModel.summarizeToWiki(wind: String? = null, rotllana: String? = null, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        _wikiBusy.value = true
        viewModelScope.launch {
            val page = withContext(Dispatchers.IO) { runCatching { source.api().summarizeToWiki(wind, rotllana) }.getOrNull() }
            if (isCompanionOrigin(source, epoch)) {
                _wikiBusy.value = false
                if (page != null) { loadWiki(); onDone(true) } else { notify(appText("app.wiki.summarizeFail", "")); onDone(false) }
            }
        }
    }

    internal fun GregalViewModel.startWindExpert(windId: String, tema: String, onError: () -> Unit = {}) {
        val source = _conn.value
        val epoch = companionEpoch
        viewModelScope.launch {
            val ok = runCatching { withContext(Dispatchers.IO) { source.api().startWindExpert(windId, tema) } }.getOrDefault(false)
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (ok) { expertPolling[windId]?.cancel(); expertPolling[windId] = pollWindExpert(windId, source, epoch) }
            else onError()
        }
    }

    internal fun GregalViewModel.pollWindExpert(windId: String, source: Conn, epoch: Long): Job = viewModelScope.launch {
        while (isCompanionOrigin(source, epoch)) {
            val est = runCatching { withContext(Dispatchers.IO) { source.api().getWindExpert(windId) } }.getOrNull()
            if (est != null) {
                if (!isCompanionOrigin(source, epoch)) break
                _windExpert.update { it + (windId to est) }
                if (est.actiu) {
                    delay(2000)
                } else {
                    expertPolling.remove(windId)
                    if (est.exit) {
                        // Ja és expert: refresca coneixements i marcador de novetats.
                        loadVentDetall(windId)
                        refreshWindNews()
                    }
                    break
                }
            } else {
                delay(3000)
            }
        }
    }

    internal fun GregalViewModel.loadWindExpertOnce(windId: String) {
        val source = _conn.value
        val epoch = companionEpoch
        viewModelScope.launch {
            val est = runCatching { withContext(Dispatchers.IO) { source.api().getWindExpert(windId) } }.getOrNull() ?: return@launch
            if (!isCompanionOrigin(source, epoch)) return@launch
            _windExpert.update { it + (windId to est) }
            if (est.actiu && windId !in expertPolling) expertPolling[windId] = pollWindExpert(windId, source, epoch)
        }
    }

    /** Encén el cor d'un vent: un job que vigila el seu tema amb cerques web
     *  i parla només si troba novetats que valguin la pena. El vent es
     *  reprograma ell sol per quan acabi el proper esdeveniment del seu
     *  tema (partit, llançament…): el primer cop corre ara i ell decideix
     *  quan mirar altra vegada. L'id el tria el backend (amb comptes, un cor
     *  per compte): aquí es fa servir el que torna. */
    internal fun GregalViewModel.ensureWindHeartbeat(wind: Vent, on: Boolean, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val api = source.api()
                val jobs = withContext(Dispatchers.IO) { api.getJobs() }
                val existing = jobs.firstOrNull { it.isHeartbeatOf(wind.id) }
                if (on && existing == null) {
                    withContext(Dispatchers.IO) {
                        val saved = api.saveJob(JobItem(
                            id = "", wind = wind.id,
                            name = appText("app.company.windHeartbeatName", wind.name),
                            prompt = "Cor de " + wind.name + ": vigila el tema «" + wind.role + "» i parla només si trobes novetats que valguin la pena.",
                            kind = "event", time = "",
                            enabled = true, notify = true,
                        ))
                        // Primera mirada ara: el mateix vent programa la següent.
                        api.runJob(saved.id)
                    }
                } else if (on && existing != null && !existing.enabled) {
                    withContext(Dispatchers.IO) { api.saveJob(existing.copy(enabled = true)) }
                } else if (!on && existing != null) {
                    withContext(Dispatchers.IO) { api.deleteJob(existing.id) }
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val current = withContext(Dispatchers.IO) { api.getJobs() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                check(if (on) current.any { it.isHeartbeatOf(wind.id) && it.enabled } else current.none { it.isHeartbeatOf(wind.id) }) {
                    "Heartbeat state could not be verified"
                }
                _jobs.value = current
                if (source.local) JobAlarms.sync(appContext, current)
                refreshAutomations(); onDone(true)
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) { companyError(e); onDone(false) }
            }
        }
    }

    /** A failed suggestion must also finish the creator's pending state. */
    internal fun GregalViewModel.suggestWind(name: String, role: String, onError: () -> Unit = {}, onDone: (persona: String, style: String) -> Unit) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val (persona, style) = withContext(Dispatchers.IO) { source.api().suggestWind(name, role) }
                if (isCompanionOrigin(source, epoch)) onDone(persona, style)
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) { companyError(e); onError() }
            }
        }
    }

    internal fun GregalViewModel.describeWind(description: String, onError: () -> Unit, onDone: (SuggestDto) -> Unit) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val wind = withContext(Dispatchers.IO) { source.api().describeWind(description) }
                if (isCompanionOrigin(source, epoch)) onDone(wind)
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) { companyError(e); onError() }
            }
        }
    }

    internal fun GregalViewModel.loadWindsResum() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val resum = withContext(Dispatchers.IO) { source.api().getWindsResum() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _windsResum.value = resum.associateBy { it.id }
            } catch (_: Exception) { }
        }
    }

    internal fun GregalViewModel.loadSquads() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val sq = withContext(Dispatchers.IO) { source.api().getSquads() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _squads.value = sq
            } catch (_: Exception) { }
        }
    }

