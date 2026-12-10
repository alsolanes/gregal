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

    /** Enllaça el magatzem de prefs (tema/idioma/esborrany desats). */
    internal fun GregalViewModel.attachPrefs(p: Prefs) {
        prefsStore = p
        // Com es diuen els vents en aquest mòbil: si la persona els ha posat un
        // altre nom, tots els textos en fan servir el mot.
        VentNom.singular = p.ventSingular
        VentNom.plural = p.ventPlural
        // Les adreces que el servidor va dir de si mateix el darrer cop: la
        // tria LAN/domini ha de valer ja en obrir l'app, no quan arribi health.
        ServerNet.hydrate(p.lanIp, p.hostExterior)
        _capHome.value = p.capHome
        _tema.value = p.tema
        _temaApp.value = p.temaApp
        _accent.value = p.accent
        _chatLook.value = p.chatLook
        _windAutonomous.value = p.windAutonomous
        _idioma.value = p.idioma
        _idiomaChoice.value = p.idiomaChoice
        _expressiveMotion.value = p.expressiveMotion
        _glass.value = p.glass
        lookSnapshot = AccountPrefs.encode(currentLook())
        _usuari.value = p.usuari
        if (p.esborrany.isNotEmpty()) _draft.value = p.esborrany
        // A partir d'aquí totes les peticions van a la sessió del mòbil, no a
        // la `default` (la pestanya «principal» de la web).
        sessioApp = p.appSession.ifBlank { "mobil" }
        // Un 401 de la connexió d'ara vol dir que la sessió ja no val
        // (contrasenya canviada, compte esborrat, sessió tancada): cap a entrar.
        GregalApi.onUnauthorized = { base, token -> viewModelScope.launch { sessionExpired(base, token) } }
    }

    /** Desa com es diuen els vents (buit = els noms de sempre). */
    internal fun GregalViewModel.desaNomsDelVent(singular: String, plural: String) {
        prefsStore?.desaNomsDelVent(singular, plural)
        prefsStore?.collectiveAsked = true
        _askCollective.value = false
        _suggestedNames.value = emptyList()
        // El servidor també ho ha de saber: els noms que proposa (creador,
        // colles) s'hi adapten.
        val c = _conn.value
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) { c.api().setWindCollective(singular.trim(), plural.trim()) }
                if (_conn.value == c) loadSuggestedNames()
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /** «Ara no»: no es torna a preguntar; es pot canviar a la configuració. */
    internal fun GregalViewModel.skipCollective() {
        prefsStore?.collectiveAsked = true
        _askCollective.value = false
        notify(appText("collective.later"))
        // El servidor també ho recorda: la web no tornarà a preguntar.
        val c = _conn.value
        viewModelScope.launch {
            try { withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) } }
            catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /**
     * En connectar: el nom triat al mòbil mana i el servidor l'aprèn; si al
     * mòbil no n'hi ha i al servidor sí (un altre dispositiu), s'adopta.
     * Si no n'hi ha enlloc i encara no s'ha preguntat, es pregunta.
     */
    internal suspend fun GregalViewModel.syncCollective() {
        val p = prefsStore ?: return
        val c = _conn.value
        try {
            val server = withContext(Dispatchers.IO) { c.api().getWindCollective() }
            when {
                // El servidor ja ho sap (triat aquí, a la web o a un altre mòbil): mana ell.
                server.asked -> {
                    if (server.plural != VentNom.plural || server.singular != VentNom.singular) p.desaNomsDelVent(server.singular, server.plural)
                    p.collectiveAsked = true
                }
                // Triat en aquest mòbil abans que el servidor ho sabés: l'hi diem.
                VentNom.plural.isNotBlank() ->
                    withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) }
            }
        } catch (e: Exception) { if (e is CancellationException) throw e }
        if (VentNom.plural.isNotBlank()) p.collectiveAsked = true
        _askCollective.value = !p.collectiveAsked
    }

    internal fun GregalViewModel.loadSuggestedNames() {
        val c = _conn.value
        viewModelScope.launch {
            try {
                val names = withContext(Dispatchers.IO) { c.api().getWindNames(WindSuggestions.all.size, _idioma.value) }
                if (_conn.value == c) _suggestedNames.value = names
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    internal fun GregalViewModel.setTema(v: String) {
        _tema.value = v
        if (prefsAttached) prefsStore.tema = v
        lookChanged()
    }

