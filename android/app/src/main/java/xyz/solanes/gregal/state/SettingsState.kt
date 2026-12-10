package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import android.content.Context
import android.net.Uri
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

/**
 * L'estat de configuració i aparença de l'app (pla de refactor 2026-12-09, F2b):
 * tema, idioma, noms dels vents, fons dels xats i autonomia per defecte.
 *
 * Viu fora del ViewModel; el ViewModel hi delega i exposa els flows amb el
 * mateix nom de sempre, així la UI no canvia.
 */
internal class SettingsState(
    private val appContext: Context,
    private val scope: CoroutineScope,
    private val prefs: () -> Prefs?,
    private val conn: () -> Conn,
    private val connected: () -> Boolean,
    private val notifyUser: (String) -> Unit,
    private val text: (String) -> String,
) {
    val tema = MutableStateFlow("sistema")
    val temaApp = MutableStateFlow(TemaPerDefecte)
    val accent = MutableStateFlow("tema")
    val idioma = MutableStateFlow("en")
    val idiomaChoice = MutableStateFlow("system")
    val glass = MutableStateFlow(false)
    val expressiveMotion = MutableStateFlow(true)
    val askCollective = MutableStateFlow(false)
    val suggestedNames = MutableStateFlow<List<String>>(emptyList())
    val chatLook = MutableStateFlow(ChatLook())
    val wallpaperStamp = MutableStateFlow(0L)
    val windAutonomous = MutableStateFlow<Set<String>>(emptySet())

    /** Sembra els flows amb el que hi ha desat al mòbil. */
    fun applyPrefs(p: Prefs) {
        tema.value = p.tema
        temaApp.value = p.temaApp
        accent.value = p.accent
        chatLook.value = p.chatLook
        windAutonomous.value = p.windAutonomous
        idioma.value = p.idioma
        idiomaChoice.value = p.idiomaChoice
        expressiveMotion.value = p.expressiveMotion
        glass.value = p.glass
    }

    /** Desa com es diuen els vents (buit = els noms de sempre). */
    fun desaNomsDelVent(singular: String, plural: String) {
        prefs()?.desaNomsDelVent(singular, plural)
        prefs()?.collectiveAsked = true
        askCollective.value = false
        suggestedNames.value = emptyList()
        // El servidor també ho ha de saber: els noms que proposa s'hi adapten.
        val c = conn()
        scope.launch {
            try {
                withContext(Dispatchers.IO) { c.api().setWindCollective(singular.trim(), plural.trim()) }
                if (conn() == c) loadSuggestedNames()
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /** «Ara no»: no es torna a preguntar; es pot canviar a la configuració. */
    fun skipCollective() {
        prefs()?.collectiveAsked = true
        askCollective.value = false
        notifyUser(text("collective.later"))
        val c = conn()
        scope.launch {
            try { withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) } }
            catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    /**
     * En connectar: el nom triat al mòbil mana i el servidor l'aprèn; si al
     * mòbil no n'hi ha i al servidor sí (un altre dispositiu), s'adopta.
     */
    suspend fun syncCollective() {
        val p = prefs() ?: return
        val c = conn()
        try {
            val server = withContext(Dispatchers.IO) { c.api().getWindCollective() }
            when {
                server.asked -> {
                    if (server.plural != VentNom.plural || server.singular != VentNom.singular) p.desaNomsDelVent(server.singular, server.plural)
                    p.collectiveAsked = true
                }
                VentNom.plural.isNotBlank() ->
                    withContext(Dispatchers.IO) { c.api().setWindCollective(VentNom.singular, VentNom.plural) }
            }
        } catch (e: Exception) { if (e is CancellationException) throw e }
        if (VentNom.plural.isNotBlank()) p.collectiveAsked = true
        askCollective.value = !p.collectiveAsked
    }

    fun loadSuggestedNames() {
        val c = conn()
        scope.launch {
            try {
                val names = withContext(Dispatchers.IO) { c.api().getWindNames(VentSuggestions.all.size, idioma.value) }
                if (conn() == c) suggestedNames.value = names
            } catch (e: Exception) { if (e is CancellationException) throw e }
        }
    }

    fun setTema(v: String) {
        tema.value = v
        prefs()?.let { it.tema = v }
    }

    fun setChatLook(v: ChatLook) {
        val s = ChatLooks.sanitize(v)
        chatLook.value = s
        prefs()?.let { it.chatLook = s }
    }

    /** El fons d'un sol vent; buit torna al de tots els xats. */
    fun setWindWallpaper(windId: String, id: String) =
        setChatLook(ChatLooks.withWindWallpaper(chatLook.value, windId, id))

    /**
     * Desa a l'app una foto de la galeria com a fons (la de tots amb [windId]
     * null, o la d'un vent) i la tria. La foto no surt del mòbil.
     */
    fun setWallpaperPhoto(uri: Uri, windId: String?) {
        scope.launch {
            val ok = withContext(Dispatchers.IO) {
                val bmp = decodePickedPhoto(appContext, uri) ?: return@withContext false
                val file = ChatLooks.photoFile(appContext.filesDir, windId)
                runCatching {
                    file.parentFile?.mkdirs()
                    val tmp = java.io.File(file.path + ".tmp")
                    tmp.outputStream().use { bmp.compress(android.graphics.Bitmap.CompressFormat.JPEG, 88, it) }
                    if (!tmp.renameTo(file)) { file.delete(); tmp.renameTo(file) }
                    file.exists()
                }.getOrDefault(false)
            }
            if (!ok) { notifyUser(text("app.prefs.userPhotoBad")); return@launch }
            wallpaperStamp.value = System.currentTimeMillis()
            if (windId == null) setChatLook(chatLook.value.copy(wallpaper = "photo"))
            else setWindWallpaper(windId, "photo")
        }
    }

    fun setWindAutonomous(windId: String, on: Boolean) {
        val next = VentAutonomy.toggle(windAutonomous.value, windId, on)
        windAutonomous.value = next
        prefs()?.let { it.windAutonomous = next }
    }

    /** La preferència local mana; el servidor no la substitueix. */
    fun setIdioma(v: String) {
        val p = prefs() ?: return
        p.idioma = v
        idiomaChoice.value = p.idiomaChoice
        idioma.value = p.idioma
        syncAgentLanguage()
    }

    fun refreshSystemLanguage() {
        val p = prefs() ?: return
        if (p.idiomaChoice != "system") return
        val resolved = p.idioma
        if (idioma.value != resolved) {
            idioma.value = resolved
            syncAgentLanguage()
        }
    }

    fun syncAgentLanguage() {
        if (!connected()) return
        val c = conn()
        val language = idioma.value
        scope.launch {
            try { withContext(Dispatchers.IO) {
                if (conn() == c) c.api().post("/api/lang", JSONObject().put("lang", language))
            } } catch (_: Exception) {}
        }
    }
}
