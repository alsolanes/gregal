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

    internal fun GregalViewModel.obreGithub() { _ghObert.value = true }
    internal fun GregalViewModel.tancaGithub() { _ghObert.value = false }

    internal fun GregalViewModel.openRewind() {
        viewModelScope.launch {
            try {
                _checkpoints.value = withContext(Dispatchers.IO) { _conn.value.api().getCheckpoints() }
                _showRewind.value = true
            } catch (e: Exception) { notify(appText("app.status.checkpoints", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.closeRewind() { _showRewind.value = false }

    internal fun GregalViewModel.rewindAll() {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().postRewind() }
                _showRewind.value = false
                notify(appText("app.status.rewindAllDone"))
                refresh()
            } catch (e: Exception) { notify(appText("app.status.rewind", e.message.orEmpty())) }
        }
    }

    internal fun GregalViewModel.rewindTo(seq: Int) {
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { _conn.value.api().postRewindTo(seq) }
                _showRewind.value = false
                notify(appText("app.status.rewindToDone", seq))
                refresh()
            } catch (e: Exception) { notify(appText("app.status.rewind", e.message.orEmpty())) }
        }
    }

