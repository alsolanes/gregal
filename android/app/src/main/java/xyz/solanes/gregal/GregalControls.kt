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

    // --- controls: rol, mode, model ---

    internal fun GregalViewModel.setRole(role: String) = simplePost("/api/role", JSONObject().put("role", role))
    /**
     * Canvia el mode. «act» torna a l'últim mode d'Actua amb el seu permís
     * (el servidor el recorda); la resta són ids interns (chat, plan, goal…).
     */
    internal fun GregalViewModel.setMode(mode: String) {
        // Optimista: el composer canvia a l'instant; refresh() ho confirma.
        val cur = _state.value
        val optimistic = when {
            mode != "act" -> mode
            uiModeOf(cur.mode) == "act" -> cur.mode
            cur.access == "full" -> "autonomous"
            else -> "code"
        }
        _state.value = cur.copy(mode = optimistic)
        simplePost("/api/mode", JSONObject().put("mode", mode))
    }

    /** Permís d'Actua (com la web i el TUI): ask, edits o full. Hi passa. */
    internal fun GregalViewModel.setAccess(access: String) {
        val cur = _state.value
        val mode = if (access == "full") "autonomous" else if (cur.mode == "debug") "debug" else "code"
        _state.value = cur.copy(access = access, mode = mode, permissive = access == "full")
        simplePost("/api/access", JSONObject().put("access", access))
        if (access == "full") checkAutonomyModel()
    }

    internal fun GregalViewModel.checkAutonomyModel() {
        val c = _conn.value
        viewModelScope.launch {
            val tria = runCatching { withContext(Dispatchers.IO) { c.api().unlimitedSuggestion() } }.getOrNull()
            if (_conn.value == c) _autonomyHint.value = tria
        }
    }

    internal fun GregalViewModel.acceptAutonomyHint() {
        val m = _autonomyHint.value ?: return
        _autonomyHint.value = null
        setModel(m)
    }

    internal fun GregalViewModel.dismissAutonomyHint() { _autonomyHint.value = null }

    /**
     * El menú de permisos de Codi (com la web): «Només lectura» passa a mode
     * chat; un altre permís des de només lectura passa primer a act i després
     * desa el permís, en ordre.
     */
    internal fun GregalViewModel.pickPermission(pick: String) {
        val steps = permSteps(_state.value.mode, pick)
        if (steps.none { it.first == "access" }) { setMode("chat"); return }
        val cur = _state.value
        val mode = if (pick == "full") "autonomous" else if (cur.mode == "debug") "debug" else "code"
        _state.value = cur.copy(access = pick, mode = mode, permissive = pick == "full")
        if (pick == "full") checkAutonomyModel()
        val c = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) {
                    val api = c.api()
                    steps.forEach { (k, v) -> api.post(if (k == "mode") "/api/mode" else "/api/access", JSONObject().put(k, v)) }
                }
                refresh()
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                notify(appText("app.status.error", e.message.orEmpty()))
            }
        }
    }

    /** Revisor de permisos (Preferències): no toca el permís d'Actua. */
    internal fun GregalViewModel.setReviewer(on: Boolean) {
        val cur = _state.value
        _state.value = cur.copy(autoReview = on)
        simplePost("/api/permissive", JSONObject().put("on", cur.permissive && !on).put("review", on))
    }

    /** Envia segons el composer: a Planifica, primer el pla.
     *  Si l'agent ja treballa, el missatge li arriba ara (steer). */
    internal fun GregalViewModel.submit(text: String, interrupt: Boolean = false) {
        when {
            // Amb l'agent treballant, escriure posa el missatge a la cua (com a la web amb
            // Alt+Enter); toca'l o prem «Ara» per dir-li ja (steer). Mantenir premut interromp.
            _sending.value && interrupt && workId != 0L -> steer(text, true)
            _sending.value -> enqueue(text)
            _state.value.mode == "plan" -> requestPlan(text)
            else -> send(text)
        }
    }

    /**
     * Missatge per al torn en curs (com els altres agents de codi): entra al
     * següent punt segur i el model el té en compte; amb interrupt, talla la
     * crida al model que estigui fent. Si el torn acabava just ara, s'envia
     * com un missatge nou en acabar.
     */
    internal fun GregalViewModel.steer(text: String, interrupt: Boolean = false) {
        val t = text.trim()
        if (t.isEmpty()) return
        updateWork { it.add(WorkStep("u${nextMsgId()}", StepKind.User,
            appText(if (interrupt) "app.steer.tagInterrupt" else "app.steer.tag"), oneLine(t, 200),
            appText("app.steer.pending"), t, StepState.Running)) }
        setActivity("steer", appText("app.steer.applying"))
        viewModelScope.launch {
            val ok = try {
                withContext(Dispatchers.IO) { _conn.value.api().steer(t, interrupt) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                notify(requestMessage(e)); null
            }
            if (ok == false) afterTurn += t
        }
    }

    internal fun GregalViewModel.enqueue(text: String) {
        val t = text.trim()
        if (t.isEmpty()) return
        _queue.value = _queue.value + t
    }

    internal fun GregalViewModel.removeQueued(index: Int) {
        _queue.value = _queue.value.filterIndexed { i, _ -> i != index }
    }

    /** «Ara»: el missatge de la cua passa a ser un steer del torn en curs. */
    internal fun GregalViewModel.steerQueued(index: Int) {
        val t = _queue.value.getOrNull(index) ?: return
        if (!_sending.value || workId == 0L) return // sense torn viu es queda a la cua
        removeQueued(index)
        steer(t, false)
    }

    internal fun GregalViewModel.steerDelivered(text: String) {
        updateWork { w ->
            val i = w.steps.indexOfLast { it.kind == StepKind.User && it.state == StepState.Running && it.detail == text }
            if (i < 0) w.add(WorkStep("u${nextMsgId()}", StepKind.User, appText("app.steer.tag"), oneLine(text, 200), appText("app.steer.read"), text, StepState.Ok))
            else w.copy(steps = w.steps.toMutableList().also { it[i] = it[i].copy(state = StepState.Ok, meta = appText("app.steer.read")) })
        }
    }
    /** Revisor automàtic on/off (la web: auto/manual; aquí interruptor). */
    internal fun GregalViewModel.setVerify(auto: Boolean) = simplePost("/api/verify", JSONObject().put("mode", if (auto) "auto" else "manual"))

    /** Esborra una conversa i refresca la llista. */
    internal fun GregalViewModel.deleteSession(name: String) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().deleteSession(name) }
                loadSessions()
            } catch (e: Exception) {
                notify(appText("app.status.sessionDelete", e.message.orEmpty()))
            }
        }
    }

