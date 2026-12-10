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

    internal fun GregalViewModel.loadFlows() {
        viewModelScope.launch {
            try {
                _flows.value = loadingOf("flows") { withContext(Dispatchers.IO) { _conn.value.api().getFlows() } }
            } catch (e: Exception) {
                notify(appText("app.status.flows", e.message.orEmpty()))
            }
        }
    }

    internal fun GregalViewModel.openFlow(name: String) {
        _flowLog.value = emptyList()
        _flowAnswer.value = ""
        viewModelScope.launch {
            try {
                _flow.value = withContext(Dispatchers.IO) { _conn.value.api().getFlow(name) }
            } catch (e: Exception) {
                notify(appText("app.status.flowOpen", e.message.orEmpty()))
            }
        }
    }

    internal fun GregalViewModel.closeFlow() {
        _flow.value = null
        _flowLog.value = emptyList()
        _flowAnswer.value = ""
    }

    /** Executa el graf (GET SSE: start/step/done). El resultat queda al xat. */
    internal fun GregalViewModel.runFlow(name: String, input: String) {
        if (_flowRunning.value) return
        _flowRunning.value = true
        _flowLog.value = emptyList()
        _flowAnswer.value = ""
        viewModelScope.launch {
            try {
                val q = "name=" + java.net.URLEncoder.encode(name, "UTF-8") + "&auto=1" +
                    (if (input.isBlank()) "" else "&input=" + java.net.URLEncoder.encode(input, "UTF-8"))
                withContext(Dispatchers.IO) {
                    _conn.value.api().streamGet("/api/flows/run?$q") { ev ->
                        try {
                            val o = JSONObject(ev.data)
                            when (ev.name) {
                                "step" -> _flowLog.value = _flowLog.value + FlowStep(
                                    o.optString("node"), o.optString("title"),
                                    o.optString("error"), o.optLong("ms"))
                                "done" -> {
                                    _flowAnswer.value = o.optString("answer")
                                    if (o.optString("error").isNotBlank()) {
                                        _flowLog.value = _flowLog.value + FlowStep(
                                            "", "", o.optString("error"), 0)
                                    }
                                }
                            }
                        } catch (_: Exception) {
                        }
                    }
                }
            } catch (e: Exception) {
                notify(appText("app.status.flowRun", e.message.orEmpty()))
            } finally {
                _flowRunning.value = false
            }
        }
    }

    internal fun GregalViewModel.deleteFlow(name: String) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().deleteFlow(name) }
                closeFlow()
                loadFlows()
            } catch (e: Exception) {
                notify(appText("app.status.flowDelete", e.message.orEmpty()))
            }
        }
    }
    /** Canvia només a un model anunciat pel servidor i confirma l'estat final. */
    /** Nivell de raonament (think): el servidor el desa per usuari. */
    internal fun GregalViewModel.setThink(level: String) {
        val cur = _state.value
        _state.value = cur.copy(think = if (level == "default") "" else level)
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().post("/api/think", JSONObject().put("level", level)) }
                _state.value = withContext(Dispatchers.IO) { _conn.value.api().getState() }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                _state.value = cur
                notify(requestMessage(e))
            }
        }
    }

    internal fun GregalViewModel.setModel(model: String) {
        viewModelScope.launch {
            try {
                val selected = withContext(Dispatchers.IO) {
                    _conn.value.api().post("/api/model", JSONObject().put("model", model))
                }
                val expectedProvider = selected.optString("provider")
                val expectedModel = selected.optString("model")
                val after = withContext(Dispatchers.IO) { _conn.value.api().getState() }
                if (after.provider != expectedProvider || after.model != expectedModel) {
                    throw ApiException(appText("app.status.modelNotConfirmed"))
                }
                _state.value = after
                notify(appText("app.status.modelSelected", after.model))
            } catch (e: Exception) {
                notify(appText("app.status.modelChange", e.message.orEmpty()))
            }
        }
    }

    internal fun GregalViewModel.simplePost(path: String, payload: JSONObject) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().post(path, payload) }
                refresh()
            } catch (e: Exception) { notify(appText("app.status.error", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.loadModels() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val info = withContext(Dispatchers.IO) { c.api().getModels() }
                if (_conn.value == c) {
                    _models.value = info.models
                    _modelMeta.value = info.meta
                    _windsModel.value = info.windsSelected
                }
            } catch (e: Exception) {
                if (_conn.value == c) notify(appText("app.status.models", e.message.orEmpty()))
            }
        }
    }

    internal fun GregalViewModel.loadTempestaModels() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val m = withContext(Dispatchers.IO) { c.api().getTempestaModels() }
                if (_conn.value == c) _tempestaModels.value = m
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) notify(appText("app.tempesta.loadFailed", e.message.orEmpty()))
            }
        }
    }

    /** El servidor valida el model (400 si no el coneix) i torna la tria sencera. */
    internal fun GregalViewModel.setTempestaModel(slot: String, model: String) {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val m = withContext(Dispatchers.IO) { c.api().setTempestaModel(slot, model) }
                if (_conn.value == c) _tempestaModels.value = m
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                notify(appText("app.status.modelChange", e.message.orEmpty()))
            }
        }
    }

    /** Model per defecte dels vents: el tria l'usuari, el valida el servidor. */
    internal fun GregalViewModel.setWindsModel(model: String) {
        viewModelScope.launch {
            try {
                val selected = withContext(Dispatchers.IO) { _conn.value.api().setWindsModel(model) }
                val winds = selected.optString("selection")
                if (winds.isNotBlank()) _windsModel.value = winds
                loadModels()
                notify(appText("app.vents.modelSelected", winds.ifBlank { model }))
            } catch (e: Exception) {
                notify(appText("app.status.modelChange", e.message.orEmpty()))
            }
        }
    }

