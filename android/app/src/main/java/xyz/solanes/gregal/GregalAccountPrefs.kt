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

    internal fun GregalViewModel.currentLook() = AccountLook(_tema.value, _temaApp.value, _accent.value, _idiomaChoice.value,
        _glass.value, _expressiveMotion.value, _capHome.value, _chatLook.value)

    /** De qui són les hores dels canvis: el servidor i el compte (un altre usuari comença de zero). */
    internal fun GregalViewModel.lookOwner(c: Conn) = baseUrlOf(c.host, c.port) + "|" + c.user

    /**
     * Has canviat l'aparença en aquest mòbil: les claus que han canviat porten
     * l'hora d'ara i, al cap d'un moment, es desen al compte.
     */
    internal fun GregalViewModel.lookChanged() {
        val now = AccountPrefs.encode(currentLook())
        val changed = AccountPrefs.changed(lookSnapshot, now)
        lookSnapshot = now
        val c = _conn.value
        if (changed.isEmpty() || c.local || c.host.isBlank()) return
        val owner = lookOwner(c)
        val t = System.currentTimeMillis()
        accountTimes.save(owner, accountTimes.forOwner(owner) + changed.associateWith { t })
        lookPush?.cancel()
        lookPush = viewModelScope.launch {
            kotlinx.coroutines.delay(1500)
            syncAccountLook()
        }
    }

    /** Posa al mòbil l'aparença que arriba del compte, sense comptar-la com a canvi teu. */
    internal fun GregalViewModel.applyLook(l: AccountLook) {
        if (prefsAttached) {
            prefsStore.tema = l.tema; prefsStore.temaApp = l.paleta; prefsStore.accent = l.accent
            prefsStore.glass = l.glass; prefsStore.expressiveMotion = l.motion; prefsStore.capHome = l.capHome
            prefsStore.chatLook = l.chat
        }
        _tema.value = l.tema; _temaApp.value = l.paleta; _accent.value = l.accent
        _glass.value = l.glass; _expressiveMotion.value = l.motion; _capHome.value = l.capHome
        _chatLook.value = l.chat
        if (prefsAttached && l.idioma != prefsStore.idiomaChoice) {
            prefsStore.idioma = l.idioma
            _idiomaChoice.value = prefsStore.idiomaChoice
            _idioma.value = prefsStore.idioma
            syncAgentLanguage()
        }
        lookSnapshot = AccountPrefs.encode(currentLook())
    }

    /**
     * En entrar (i després de cada canvi): el que el compte té més nou s'aplica
     * aquí, i el que aquest mòbil té més nou es desa al compte. Un servidor
     * antic sense aquestes claus les ignora; sense xarxa, es reprova al proper cop.
     */
    internal suspend fun GregalViewModel.syncAccountLook() {
        val c = _conn.value
        if (c.local || c.host.isBlank() || !prefsAttached) return
        lookSync.withLock {
            try {
                val owner = lookOwner(c)
                val remote = withContext(Dispatchers.IO) { c.api().profileEntries() }
                if (_conn.value != c) return
                val plan = AccountPrefs.plan(AccountPrefs.encode(currentLook()), accountTimes.forOwner(owner), remote, System.currentTimeMillis())
                if (plan.apply.isNotEmpty()) applyLook(AccountPrefs.apply(currentLook(), plan.apply))
                accountTimes.save(owner, plan.times)
                if (plan.push.isNotEmpty()) withContext(Dispatchers.IO) { c.api().saveProfileEntries(plan.push) }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
            }
        }
    }

    internal fun GregalViewModel.openVentsPanel(panel: String?) {
        panelFromSettings = panel != null && _screen.value == Screen.Settings
        _ventsPanel.value = panel
        // «A prop teu» s'obre a Automatitzacions (qui la crida hi va), no a la portada.
        if (panel != null && panel != "local") go(Screen.Company)
    }

    /** La portada tanca el panell (Enrere, o el full s'ha tancat). */
    internal fun GregalViewModel.closeVentsPanel() {
        val fromSettings = panelFromSettings && _ventsPanel.value != null
        openVentsPanel(null)
        if (fromSettings) back()
    }

    internal fun GregalViewModel.setGlass(v: Boolean) {
        _glass.value = v
        if (prefsAttached) prefsStore.glass = v
        lookChanged()
    }

    internal fun GregalViewModel.setExpressiveMotion(v: Boolean) {
        _expressiveMotion.value = v
        if (prefsAttached) prefsStore.expressiveMotion = v
        lookChanged()
    }

    /** Canvia la paleta sense tocar el mode clar/fosc. */
    internal fun GregalViewModel.setTemaApp(v: String) {
        _temaApp.value = v
        if (prefsAttached) prefsStore.temaApp = v
        lookChanged()
    }

    /** Canvia el color d'accent sense tocar el tema ni el mode. */
    internal fun GregalViewModel.setAccent(v: String) {
        _accent.value = v
        if (prefsAttached) prefsStore.accent = v
        lookChanged()
    }

