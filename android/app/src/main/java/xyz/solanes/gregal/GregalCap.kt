package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.GregalViewModel.CapPending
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

    internal fun GregalViewModel.loadCap() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val st = withContext(Dispatchers.IO) { source.api().cap(idioma.value) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val dismissed = capPrefs()?.getLong("dismissed", 0L) ?: 0L
                // Una proposta pendent es refà del fil: es pot acceptar també
                // després de tornar a obrir l'app.
                val pending = if (_cap.value.busy || _cap.value.going) _cap.value.pending
                    else capPendingOf(st.history, dismissed)?.let { CapPending(it.first, it.second) }
                _cap.value = _cap.value.copy(state = st, loaded = true, loadError = false, dismissedTs = dismissed, pending = pending)
            } catch (_: Exception) {
                if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(loaded = true, loadError = true)
            }
        }
    }

    /** Li diu una cosa a la mascota; amb force, l'usuari tria un altre camí per al mateix missatge. */
    internal fun GregalViewModel.askCap(rawMessage: String, force: String = "") {
        val message = rawMessage.trim()
        if (message.isEmpty() || _cap.value.busy) return
        val source = _conn.value; val epoch = companionEpoch
        // L'hora del toc: la teva bombolla la porta des del primer fotograma,
        // no des que arriba la resposta (abans l'hora saltava en acabar).
        _cap.value = _cap.value.copy(busy = true, asked = message, askedAt = System.currentTimeMillis(),
            pending = null, error = false, failedText = "", live = "")
        viewModelScope.launch {
            try {
                // En directe: la resposta creix a la bombolla mentre s'escriu
                // (abans, 8-10 s de punts i el text sencer de cop). Un servidor
                // sense la ruta respon pel POST de sempre.
                val d = withContext(Dispatchers.IO) {
                    val buf = VentStreamText()
                    try {
                        source.api().capAskStream(message, idioma.value, force) { t ->
                            buf.append(t)?.let { text ->
                                if (isCompanionOrigin(source, epoch)) _cap.update { if (it.busy) it.copy(live = text) else it }
                            }
                        }
                    } catch (_: VentStreamUnavailable) {
                        source.api().capAsk(message, idioma.value, force)
                    }
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val st = _cap.value.state.copy(history = d.history, brief = "", briefCount = 0, pet = d.pet ?: _cap.value.state.pet)
                _cap.value = _cap.value.copy(state = st, busy = false, say = "", course = true, live = "",
                    pending = if (d.delegates) CapPending(d.message.ifBlank { message }, d) else null)
                // «Endavant»: la proposta d'abans es fa ara, sense un altre botó.
                if (d.delegates && d.confirm) capGo()
            } catch (_: Exception) {
                if (isCompanionOrigin(source, epoch)) _cap.value = _cap.value.copy(busy = false, error = true, live = "",
                    failedText = if (force.isBlank()) message else _cap.value.failedText)
            }
        }
    }

    internal fun GregalViewModel.capPrefs(): android.content.SharedPreferences? =
        try { appContext.getSharedPreferences("gregal_cap", android.content.Context.MODE_PRIVATE) } catch (_: Exception) { null }

    /** Endavant: fa el que la mascota ha decidit (o l'usuari ha triat). */
    internal fun GregalViewModel.capGo() {
        val ui = _cap.value
        val p = ui.pending ?: return
        if (ui.going) return
        val d = p.decision
        if (d.action == "crew") {
            // «Endavant» ja és la confirmació: la colla es proposa i es convoca
            // sola (la fitxa ensenya qui hi és mentre arrenca).
            _cap.value = ui.copy(pending = null)
            crewFromCap = d.task.ifBlank { p.message }
            openCrew(d.task.ifBlank { p.message }); proposeCrew(d.task.ifBlank { p.message }, autoStart = true)
            return
        }
        val source = _conn.value; val epoch = companionEpoch
        _cap.value = ui.copy(going = true)
        viewModelScope.launch {
            try {
                val r = withContext(Dispatchers.IO) { source.api().capGo(p.message, idioma.value, d.winds, d.create, ui.course) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                // Els vents nous i la rotllana han de ser a la llista abans d'obrir-los:
                // la pantalla tanca un xat que no coneix.
                val ws = withContext(Dispatchers.IO) { source.api().getWinds() }
                val rots = withContext(Dispatchers.IO) { source.api().getRotllanes() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _winds.value = ws; _rotllanes.value = rots
                _cap.value = _cap.value.copy(pending = null, going = false)
                loadCap() // el fil ja porta l'enllaç a la conversa
                if (r.wind.isNotBlank()) { openVentsChat("wind:" + r.wind); sendWindMessage(r.wind, p.message) }
                else if (r.rotllana.isNotBlank()) { openVentsChat("rot:" + r.rotllana); sendRotllanaMessage(r.rotllana, p.message) }
                if (r.studying.isNotEmpty()) {
                    val names = r.studying.mapNotNull { id -> ws.firstOrNull { it.id == id }?.name }
                    notify(appText("app.cap.studying", capRotllanaName(names, idioma.value)))
                }
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) {
                    _cap.value = _cap.value.copy(going = false)
                    companyError(e)
                }
            }
        }
    }

    internal fun GregalViewModel.capToggleCourse() { _cap.value = _cap.value.copy(course = !_cap.value.course) }

    /** Cuidar-la i jugar-hi: l'estat ve del servidor, les animacions són de l'app. */
    internal fun GregalViewModel.capPlay(act: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val (pet, say, unlocked) = withContext(Dispatchers.IO) { source.api().capPlay(act, idioma.value) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val before = _cap.value.state.pet.level
                val now = System.currentTimeMillis()
                _cap.value = _cap.value.copy(state = _cap.value.state.copy(pet = pet), say = say, sayAt = now,
                    levelUpAt = if (pet.level > before) now else _cap.value.levelUpAt,
                    unlocked = if (unlocked.isNotEmpty()) unlocked else _cap.value.unlocked)
            } catch (_: Exception) { }
        }
    }

    /** «Ara no»: la proposta queda al fil però no torna a demanar resposta. */
    internal fun GregalViewModel.capDismiss() {
        val ts = _cap.value.state.history.lastOrNull()?.ts ?: 0L
        capPrefs()?.edit()?.putLong("dismissed", ts)?.apply()
        _cap.value = _cap.value.copy(pending = null, dismissedTs = ts)
    }

    /** Torna a enviar el missatge que no ha arribat. */
    internal fun GregalViewModel.capRetry() {
        val text = _cap.value.failedText.ifBlank { _cap.value.asked }
        if (text.isNotBlank()) askCap(text)
    }

