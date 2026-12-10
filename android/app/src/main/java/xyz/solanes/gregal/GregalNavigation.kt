package xyz.solanes.gregal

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

    /** Preferències: l'índex és la pàgina de Configuració (un sol lloc); les pàgines s'hi apilen. */
    internal fun GregalViewModel.openPreferences(page: PrefsPage = PrefsPage.Index) {
        if (page == PrefsPage.Index) { go(Screen.Settings); return }
        go(Screen.Prefs)
        _prefsPage.value = page
    }

    /**
     * Una part de la barra de baix (BottomNav.kt) des de qualsevol pantalla:
     * torna a la portada, l'arrel, amb aquella part oberta. Ja no hi ha modes
     * Codi i Vents: una conversa de Codi és una conversa més i Enrere hi porta.
     */
    internal fun GregalViewModel.openTab(dest: String) {
        if (dest == NavDest.Code) { codeInVents(); return }
        _backStack.value = emptyList()
        // Feina és una pantalla pròpia; la resta són parts de la portada.
        if (dest == NavDest.Work) { _screen.value = Screen.Feina; return }
        _ventsOpen.value = null
        _screen.value = Screen.Company
        _ventsPanel.value = if (dest == NavDest.Winds) "directory" else dest
    }

    /**
     * Codi ja no és un mode a part: programar és parlar amb un vent (Gregal,
     * si hi és) a la carpeta triada. Obre el seu xat i, a sobre, la carpeta;
     * Enrere hi torna. Les converses de Codi velles es poden continuar obrint.
     */
    internal fun GregalViewModel.codeInVents() {
        val ws = _winds.value
        val wind = (ws.firstOrNull { it.id == "gregal" } ?: ws.firstOrNull())?.id
        _backStack.value = emptyList()
        _ventsPanel.value = null
        _screen.value = Screen.Company
        openVentsChat(wind?.let { "wind:$it" })
        go(Screen.Carpeta)
    }

    internal fun GregalViewModel.go(s: Screen) {
        val cur = _screen.value
        if (s != cur) {
            if (s == Screen.Prefs) _prefsPage.value = PrefsPage.Index
            _backStack.value = if (cur == Screen.Pairing || s == Screen.Pairing) emptyList() else _backStack.value + cur
            _screen.value = s
        }
    }

    /** Neteja la pila (només per a proves). */
    internal fun GregalViewModel.resetBackStackForTest() { _backStack.value = emptyList() }

    internal fun GregalViewModel.setCapHome(v: Boolean) {
        if (prefsAttached) prefsStore.capHome = v
        _capHome.value = v
        lookChanged()
    }

    /** El Ventet és una conversa dels Vents: la secció del menú i els avisos hi porten. */
    internal fun GregalViewModel.showVentet() {
        _ventsOpen.value = "cap"
        if (_screen.value == Screen.Ventet) {
            _screen.value = Screen.Company
        } else go(Screen.Company)
    }

    internal fun GregalViewModel.openVentsChat(id: String?) {
        // El que es pinta en el mateix fotograma del toc: la insígnia baixa i,
        // si el fil encara no és a la mà, l'esquelet. Sense això la pantalla
        // ensenyava un estat buit i els missatges apareixien de cop.
        if (id == null) {
            _ventsOpen.value = null
            return
        }
        val bare = id.substringAfter(':')
        if (id.startsWith("wind:")) {
            windNew.opened(bare, _windNewsCount.value[bare] ?: 0)
            markWindNewsSeen(bare)
            if (_windChat.value[bare].isNullOrEmpty()) _windChatLoading.value = _windChatLoading.value + bare
        } else if (id.startsWith("rot:")) {
            if (_rotllanaChat.value[bare].isNullOrEmpty()) _rotllanaChatLoading.value = _rotllanaChatLoading.value + bare
        }
        _ventsOpen.value = id
        // Obrir una conversa és anar endavant: el panell que es tanca ara no torna a Configuració.
        panelFromSettings = false
        if (id.startsWith("rot:")) followCrew(bare)
        // Tocar una notificació ha d'obrir la conversa que l'ha provocada: si
        // només desàvem el vent, l'app es quedava a la pantalla on era i
        // semblava que no fes res.
        if (_connected.value) go(Screen.Company)
    }

    /**
     * Enrere: torna a la pantalla anterior si n'hi ha; si no tens pila, torna a
     * la portada del mode (Vents o el xat de Codi); retorna false només quan ja
     * ets a la portada i no hi ha on tornar (l'app pot sortir).
     */
    internal fun GregalViewModel.back(): Boolean {
        if (_screen.value == Screen.Prefs && _prefsPage.value.parent != PrefsPage.Index) {
            _prefsPage.value = _prefsPage.value.parent
            return true
        }
        if (_screen.value == Screen.Company && _ventsPanel.value != null) {
            closeVentsPanel()
            return true
        }
        val stack = _backStack.value
        if (stack.isNotEmpty()) {
            _screen.value = stack.last()
            _backStack.value = stack.dropLast(1)
            return true
        }
        if (_screen.value != home) {
            _screen.value = home
            return true
        }
        return false
    }

    internal fun GregalViewModel.newChat() {
        _msgs.value = emptyList()
        go(Screen.Chat)
    }

    internal fun GregalViewModel.disconnect() {
        _connected.value = false
        resetServerState()
        go(Screen.Pairing)
    }

