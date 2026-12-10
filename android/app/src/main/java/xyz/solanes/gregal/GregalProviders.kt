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

    internal fun GregalViewModel.loadProviders() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val (entries, images) = withContext(Dispatchers.IO) { c.api().getProvidersAndImages() }
                if (_conn.value == c) {
                    _providers.value = entries
                    _imagesSetting.value = images
                    _needsProvider.value = entries.none { it.hasKey() }
                }
            } catch (e: Exception) {
                if (_conn.value == c) _provMsg.value = appText("app.status.providers", e.message.orEmpty())
            }
        }
    }

    internal fun GregalViewModel.setProviderKey(name: String, key: String) {
        val c = _conn.value
        _provMsg.value = appText("app.status.providerSaving")
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { if (_conn.value == c) c.api().setProviderKey(name, key) }
                if (_conn.value != c) return@launch
                _provMsg.value = appText("app.menu.keySaved")
                loadProviders()
                loadModels()
            } catch (e: Exception) {
                if (_conn.value == c) _provMsg.value = appText("app.menu.providerSaveError", e.message.orEmpty())
            }
        }
    }

    /**
     * Tria d'on surten les imatges: "" = automàtic (treu el rol), "off" =
     * desactivades, o «proveïdor/model» d'un model d'imatges.
     */
    internal fun GregalViewModel.setImageModel(ref: String) {
        val c = _conn.value
        val (provider, model) = when (ref) {
            "" -> "" to ""
            // «off» no necessita proveïdor, però se n'envia un de conegut per si el servidor el demana.
            "off" -> (_imagesSetting.value?.provider?.ifBlank { null }
                ?: _providers.value.firstOrNull()?.name.orEmpty()) to "off"
            else -> ref.substringBefore('/') to ref.substringAfter('/')
        }
        // Optimista: la fila canvia de seguida; la recàrrega diu la veritat.
        _imagesSetting.value?.let { prev ->
            _imagesSetting.value = when (ref) {
                "" -> ImagesSetting("auto")
                "off" -> ImagesSetting("off")
                else -> prev.copy(mode = "model", provider = provider, model = model)
            }
        }
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { if (_conn.value == c) c.api().setImageModel(provider, model) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (_conn.value == c) notify(appText("app.images.saveError", e.message.orEmpty()))
            }
            if (_conn.value == c) loadProviders()
        }
    }

    internal fun GregalViewModel.testProvider(name: String) {
        val c = _conn.value
        _provMsg.value = appText("app.status.providerTesting")
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { if (_conn.value == c) c.api().testProvider(name) }
                if (_conn.value == c) _provMsg.value = appText("app.menu.providerTested")
            } catch (e: Exception) {
                if (_conn.value == c) _provMsg.value = appText("app.menu.providerTestError", e.message.orEmpty())
            }
        }
    }

