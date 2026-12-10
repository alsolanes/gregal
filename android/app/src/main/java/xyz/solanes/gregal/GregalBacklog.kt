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

    internal fun GregalViewModel.loadBacklog() {
        viewModelScope.launch {
            try {
                _backlog.value = loadingOf("backlog") {
                    withContext(Dispatchers.IO) { BacklogJson.parse(_conn.value.api().get("/api/backlog").toString()) }
                }
            } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
        }
    }

    /** Una acció del backlog; les regles són del servidor i el seu error es mostra tal qual. */
    internal fun GregalViewModel.backlogAct(body: JSONObject, ok: String = "") {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().post("/api/backlog", body) }
                if (ok.isNotBlank()) notify(ok)
                loadBacklog()
            } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
        }
    }

    /** Comença la tasca i la dona a l'agent en la conversa d'aquest dispositiu. */
    internal fun GregalViewModel.workOnBacklog(id: Int) {
        viewModelScope.launch {
            try {
                val r = withContext(Dispatchers.IO) {
                    _conn.value.api().post("/api/backlog", JSONObject().put("action", "work").put("id", id).put("session", "android"))
                }
                go(Screen.Chat)
                send(r.optString("task"), forceAgent = true)
                loadBacklog()
            } catch (e: Exception) { notify(BacklogJson.errorText(e.message)) }
        }
    }

