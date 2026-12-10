package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

// F2b: l'estat viu a SettingsState. Aquests àlies mantenen els noms de sempre
// per a la UI i la resta de fitxers d'àmbit.

internal val GregalViewModel._tema get() = settings.tema
val GregalViewModel.tema: StateFlow<String> get() = settings.tema
internal val GregalViewModel._temaApp get() = settings.temaApp
val GregalViewModel.temaApp: StateFlow<String> get() = settings.temaApp
internal val GregalViewModel._accent get() = settings.accent
val GregalViewModel.accent: StateFlow<String> get() = settings.accent
internal val GregalViewModel._idioma get() = settings.idioma
val GregalViewModel.idioma: StateFlow<String> get() = settings.idioma
internal val GregalViewModel._idiomaChoice get() = settings.idiomaChoice
val GregalViewModel.idiomaChoice: StateFlow<String> get() = settings.idiomaChoice
internal val GregalViewModel._glass get() = settings.glass
val GregalViewModel.glass: StateFlow<Boolean> get() = settings.glass
internal val GregalViewModel._expressiveMotion get() = settings.expressiveMotion
val GregalViewModel.expressiveMotion: StateFlow<Boolean> get() = settings.expressiveMotion
internal val GregalViewModel._askCollective get() = settings.askCollective
val GregalViewModel.askCollective: StateFlow<Boolean> get() = settings.askCollective
internal val GregalViewModel._suggestedNames get() = settings.suggestedNames
val GregalViewModel.suggestedNames: StateFlow<List<String>> get() = settings.suggestedNames
internal val GregalViewModel._chatLook get() = settings.chatLook
val GregalViewModel.chatLook: StateFlow<ChatLook> get() = settings.chatLook
internal val GregalViewModel._wallpaperStamp get() = settings.wallpaperStamp
val GregalViewModel.wallpaperStamp: StateFlow<Long> get() = settings.wallpaperStamp
internal val GregalViewModel._windAutonomous get() = settings.windAutonomous
val GregalViewModel.windAutonomous: StateFlow<Set<String>> get() = settings.windAutonomous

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
    settings.applyPrefs(p)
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

internal fun GregalViewModel.desaNomsDelVent(singular: String, plural: String) =
    settings.desaNomsDelVent(singular, plural)

internal fun GregalViewModel.skipCollective() = settings.skipCollective()

internal suspend fun GregalViewModel.syncCollective() = settings.syncCollective()

internal fun GregalViewModel.loadSuggestedNames() = settings.loadSuggestedNames()

internal fun GregalViewModel.setTema(v: String) {
    settings.setTema(v)
    lookChanged()
}
