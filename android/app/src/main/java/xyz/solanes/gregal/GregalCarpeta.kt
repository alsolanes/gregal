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

    /**
     * Llegeix les feines. Si una que anava en marxa acaba, ho diu: el mateix
     * avís que el vigilant dona amb l'app tancada.
     */
    internal fun GregalViewModel.loadWindTasks() {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val tasks = withContext(Dispatchers.IO) { source.api().windTasks() }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val before = _windTasks.value.orEmpty()
                _windTasks.value = tasks
                _windTasksError.value = ""
                feinesAcabades(before, tasks).firstOrNull()?.let { t ->
                    val key = when (t.status) {
                        "done" -> "app.feines.finished"
                        "interrupted" -> "app.feines.interruptedNotice"
                        else -> "app.feines.failedNotice"
                    }
                    notify(appText(key, oneLine(t.task, 60)))
                }
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                if (isCompanionOrigin(source, epoch)) {
                    _windTasksError.value = e.message.orEmpty().ifBlank { "error" }.take(160)
                    if (_windTasks.value == null) _windTasks.value = emptyList()
                }
            }
        }
    }

    /**
     * Carrega la carpeta actual i els projectes recents (/api/workspaces).
     * Surt de la pantalla del selector i també la fa servir Preferències per
     * ensenyar on s'està treballant.
     */
    internal fun GregalViewModel.loadWorkspaces() {
        val source = _conn.value
        viewModelScope.launch {
            try {
                val info = withContext(Dispatchers.IO) { source.api().workspaces() }
                if (_conn.value != source) return@launch
                _workspaces.value = info
                _carpetaError.value = null
            } catch (e: Exception) {
                if (_conn.value == source) _carpetaError.value = e.message ?: ""
            }
        }
    }

