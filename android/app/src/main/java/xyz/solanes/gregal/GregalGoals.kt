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

    /** Demana un pla read-only (/api/plan): explora sense actuar. */
    internal fun GregalViewModel.requestPlan(task: String) {
        val t = task.trim()
        if (t.isEmpty() || _planning.value || _sending.value) return
        if (_state.value.agentBusy) {
            notify(appText("app.status.planBusy"))
            return
        }
        _planning.value = true
        planTask = t
        viewModelScope.launch {
            try {
                val p = withContext(Dispatchers.IO) {
                    _conn.value.api().postPlan(t)
                }
                if (p.isBlank()) notify(appText("app.status.planEmpty"))
                else _plan.value = p
            } catch (e: Exception) { notify(appText("app.status.plan", e.message.orEmpty())) }
            _planning.value = false
            refresh()
        }
    }

    internal fun GregalViewModel.dismissPlan() { _plan.value = null }

    /** Executa el pla: passa a Actua (amb el seu permís) i fa el torn d'agent. */
    internal fun GregalViewModel.runPlan() {
        val p = _plan.value ?: return
        _plan.value = null
        setMode("act")
        val task = planTask.also { planTask = "" }
        val prompt = if (task.isBlank()) p else task + "\n\n" + appText("app.runPlanTask") + "\n" + p
        send(prompt, forceAgent = true)
    }

