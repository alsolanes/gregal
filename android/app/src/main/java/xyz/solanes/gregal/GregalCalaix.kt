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

    internal fun GregalViewModel.loadCalaix(windId: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val got = withContext(Dispatchers.IO) { source.api().getCalaix(windId) }
                if (isCompanionOrigin(source, epoch)) _calaix.update { it + (windId to got) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
            }
        }
    }

    /** remove / clear / primary / add. Afegir un lloc el fa principal i torna a llegir el temps. */
    internal fun GregalViewModel.calaixAction(windId: String, shelf: String, action: String, key: String? = null, item: Map<String, Any?>? = null) {
        val source = _conn.value; val epoch = companionEpoch
        // Treure una fila es veu al moment.
        if (action == "remove" && key != null) _calaix.update { m ->
            m + (windId to m[windId].orEmpty().map { sh -> if (sh.name == shelf) sh.copy(items = sh.items.filterNot { CalaixJson.rowKey(it) == key }) else sh })
        }
        viewModelScope.launch {
            try {
                val got = withContext(Dispatchers.IO) {
                    val api = source.api()
                    var d = api.calaixAction(windId, shelf, action, key, item)
                    if (action == "add" && item?.get("primary") == true) d = api.calaixAction(windId, shelf, "primary", key, null)
                    d
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _calaix.update { it + (windId to got) }
                if (got.any { it.kind == "places" }) loadWeather(windId)
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (isCompanionOrigin(source, epoch)) { companyError(e); loadCalaix(windId) }
            }
        }
    }

    internal fun GregalViewModel.loadWeather(windId: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val got = withContext(Dispatchers.IO) { source.api().getWeather(windId) }
                if (isCompanionOrigin(source, epoch)) _weather.update { if (got.place == null) it - windId else it + (windId to got) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
            }
        }
    }

    internal suspend fun GregalViewModel.searchWeatherPlaces(q: String): List<WeatherPlace> {
        val source = _conn.value
        return withContext(Dispatchers.IO) { source.api().searchWeatherPlaces(q) }
    }

    internal fun GregalViewModel.activateSquad(id: String, lang: String, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().activateSquad(id, lang) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                loadWinds(); loadWindsResum()
                onDone(true)
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                if (isCompanionOrigin(source, epoch)) { companyError(e); onDone(false) }
            }
        }
    }

    internal fun GregalViewModel.loadVentDetall(windId: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val mem = withContext(Dispatchers.IO) { source.api().getWindMemoria(windId) }
                val coneix = withContext(Dispatchers.IO) { source.api().listConeixements(windId) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _ventDetall.value = _ventDetall.value + (windId to (mem to coneix))
            } catch (_: Exception) { }
        }
    }

    internal fun GregalViewModel.saveVentMemoria(windId: String, memoria: String, onDone: (Boolean) -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val readback = withContext(Dispatchers.IO) {
                    val api = source.api()
                    api.saveWindMemoria(windId, memoria)
                    api.getWindMemoria(windId)
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                check(readback == memoria) { "Memory readback does not match" }
                val (_, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
                _ventDetall.value = _ventDetall.value + (windId to (readback to coneix))
                onDone(true)
            } catch (e: Exception) {
                if (isCompanionOrigin(source, epoch)) {
                    companyError(e)
                    onDone(false)
                }
            }
        }
    }

    internal fun GregalViewModel.saveConeixement(windId: String, c: GregalApi.Coneixement, onDone: () -> Unit = {}) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                val nom = withContext(Dispatchers.IO) { source.api().saveConeixement(windId, c) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val (mem, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
                val nou = c.copy(nom = nom)
                _ventDetall.value = _ventDetall.value + (windId to (mem to (coneix.filterNot { it.nom == nom } + nou)))
                onDone()
            } catch (_: Exception) { }
        }
    }

    /** Llegeix un coneixement sencer (per a l'editor del perfil). */
    internal suspend fun GregalViewModel.apiConeixement(windId: String, nom: String): GregalApi.Coneixement =
        withContext(Dispatchers.IO) { _conn.value.api().getConeixement(windId, nom) }

    internal fun GregalViewModel.deleteConeixement(windId: String, nom: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().deleteConeixement(windId, nom) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                val (mem, coneix) = _ventDetall.value[windId] ?: ("" to emptyList())
                _ventDetall.value = _ventDetall.value + (windId to (mem to coneix.filterNot { it.nom == nom }))
            } catch (_: Exception) { }
        }
    }

    /** Buida el xat amb un vent (DELETE /api/winds/chat): el vent es queda. */
    internal fun GregalViewModel.clearWindChat(id: String) {
        val source = _conn.value; val epoch = companionEpoch
        val thread = selectedWindThreads[id].orEmpty()
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().clearWindChat(id, thread) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _windChat.value = _windChat.value + (id to emptyList())
                ventsRecency.clear(source, "wind", id)
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        }
    }

    /** Canvia el nom d'un vent (el xat es queda amb el mateix id). */
    internal fun GregalViewModel.renameWind(wind: Wind, name: String) {
        val clean = name.trim()
        if (clean.isEmpty() || clean == wind.name) return
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) {
                    source.api().saveWind(clean, wind.color, wind.role, wind.style, wind.persona, id = wind.id)
                }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _winds.value = _winds.value.map { if (it.id == wind.id) it.copy(name = clean) else it }
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        }
    }

    /** Canvia el títol d'una rotllana (mateix id i membres). */
    internal fun GregalViewModel.renameRotllana(rot: Rotllana, name: String) {
        val clean = name.trim()
        if (clean.isEmpty() || clean == rot.name) return
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().saveRotllana(clean, rot.members, id = rot.id) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                _rotllanes.value = _rotllanes.value.map { if (it.id == rot.id) it.copy(name = clean) else it }
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        }
    }

    internal fun GregalViewModel.deleteWind(id: String) {
        val source = _conn.value; val epoch = companionEpoch
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { source.api().deleteWind(id) }
                if (!isCompanionOrigin(source, epoch)) return@launch
                if (_activeWind.value?.id == id) _activeWind.value = null
                _windChat.value = _windChat.value - id
                ventsRecency.clear(source, "wind", id)
                if (_ventsOpen.value == "wind:$id") _ventsOpen.value = null
                loadWinds(); loadRotllanes()
            } catch (e: Exception) { if (isCompanionOrigin(source, epoch)) companyError(e) }
        }
    }

    internal fun GregalViewModel.setActiveWind(w: Wind?) { _activeWind.value = w }

    internal fun GregalViewModel.showWindCreator(show: Boolean, wind: Wind? = null) { _windCreator.value = show to wind }

