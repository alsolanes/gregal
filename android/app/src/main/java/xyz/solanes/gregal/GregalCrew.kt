package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.GregalViewModel.CrewUi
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

    /** Últim missatge de cada conversa: la portada ja no carrega tots els fils. */
    internal fun GregalViewModel.loadSummaries() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val m = withContext(Dispatchers.IO) { source.api().summaries() }
                if (isCompanionOrigin(source, epoch)) _summaries.value = m
            } catch (_: Exception) { }
        }
    }

    internal fun GregalViewModel.renameCap(name: String) {
        val n = name.trim()
        if (n.isEmpty()) return
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val st = withContext(Dispatchers.IO) { source.api().capRename(n) }
                if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(state = _cap.value.state.copy(name = st.name))
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        }
    }

    internal fun GregalViewModel.openCrew(task: String = "") { _crew.value = CrewUi(task) }
    internal fun GregalViewModel.closeCrew() { _crew.value = null }

    /** L'error en paraules curtes: el codi i el que diu el servidor, o la xarxa. */
    internal fun GregalViewModel.crewErrorText(e: Exception): String {
        val m = (e.message ?: e.javaClass.simpleName).replace(Regex("\\s+"), " ").trim()
        return when (e) {
            is java.net.SocketTimeoutException -> appText("app.crew.errTimeout")
            is java.net.UnknownHostException, is java.net.ConnectException -> appText("app.crew.errNetwork")
            else -> m.take(180)
        }
    }

    internal fun GregalViewModel.proposeCrew(task: String, autoStart: Boolean = false) {
        if (task.isBlank()) return
        val source = _conn.value; val epoch = companionEpoch
        _crew.value = CrewUi(task, loading = true)
        viewModelScope.launch {
            try {
                val p = withContext(Dispatchers.IO) { source.api().crewPropose(task.trim(), idioma.value) }
                if (isCompanionOrigin(source, epoch) && _crew.value?.task == task) {
                    _crew.value = CrewUi(task, proposal = p)
                    if (autoStart) startCrew()
                }
            } catch (e: Exception) {
                if (_crew.value?.task == task) _crew.value = CrewUi(task, error = true, errorText = crewErrorText(e))
            }
        }
    }

    internal fun GregalViewModel.startCrew() {
        val ui = _crew.value ?: return
        val p = ui.proposal ?: return
        val source = _conn.value; val epoch = companionEpoch
        _crew.value = ui.copy(starting = true, error = false, errorText = "")
        viewModelScope.launch {
            val id = try {
                withContext(Dispatchers.IO) { source.api().crewStart(ui.task.trim(), idioma.value, p) }
            } catch (e: Exception) {
                _crew.value = ui.copy(starting = false, error = true, errorText = crewErrorText(e))
                return@launch
            }
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (id.isBlank()) {
                _crew.value = ui.copy(starting = false, error = true, errorText = "no rotllana id")
                return@launch
            }
            // Ja ha començat al servidor: a partir d'aquí res no és «no s'ha
            // pogut fer» (tornar-hi crearia els vents nous dues vegades).
            _crew.value = null
            followCrew(id)
            crewFromCap?.let { task ->
                crewFromCap = null
                viewModelScope.launch {
                    try {
                        withContext(Dispatchers.IO) { source.api().capLink("rot:$id", appText("app.cap.crewLink", oneLine(task, 60))) }
                        loadCap()
                    } catch (_: Exception) { }
                }
            }
            // El fil ha de ser a la llista abans d'obrir-lo: la pantalla de
            // Vents tanca un id que no coneix.
            val list = try { withContext(Dispatchers.IO) { source.api().getRotllanes() } } catch (_: Exception) { null }
            if (!isCompanionOrigin(source, epoch)) return@launch
            loadWinds()
            if (list != null && list.any { it.id == id }) {
                _rotllanes.value = list
                loadRotllanaChat(id)
                openVentsChat("rot:$id")
            } else {
                loadRotllanes()
                notify(appText("app.crew.startedElsewhere"))
            }
        }
    }

    /** Follow only server-reported progress; retry transient failures without clearing it. */
    internal fun GregalViewModel.followCrew(id: String) {
        if (id.isBlank() || crewPolling[id]?.isActive == true) return
        val source = _conn.value; val epoch = companionEpoch
        val job = viewModelScope.launch(start = kotlinx.coroutines.CoroutineStart.LAZY) {
            try {
                while (true) {
                    val status = try {
                        withContext(Dispatchers.IO) { source.api().crewStatus(id) }
                    } catch (e: CancellationException) { throw e } catch (_: Exception) { null }
                    if (!isCompanionOrigin(source, epoch)) return@launch
                    if (status != null) {
                        val step = status.step
                        // Mentre la colla treballa el pas no s'esborra: si el
                        // servidor en diu un sense text propi (o encara no en
                        // diu cap) es queda l'últim conegut. Esborrar-lo feia
                        // caure la capçalera a «hi pensa» i tornar al pas, un
                        // flaix cada pols.
                        _crewStep.value = when {
                            !status.running -> _crewStep.value - id
                            step in setOf("discussing", "waiting", "working") -> _crewStep.value + (id to step)
                            else -> _crewStep.value
                        }
                        _crewProgress.value = if (status.running)
                            _crewProgress.value + (id to CrewProgress(status.round, status.maxRounds, status.elapsedS, status.idleS, status.agents, status.files))
                        else _crewProgress.value - id
                        loadRotllanaChat(id)
                        if (!status.running) return@launch
                    }
                    delay(4000)
                }
            } finally {
                if (crewPolling[id] === kotlinx.coroutines.currentCoroutineContext()[Job]) crewPolling.remove(id)
            }
        }
        crewPolling[id] = job
        job.start()
    }

