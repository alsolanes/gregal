package xyz.solanes.gregal

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.compose.setContent
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.FastOutLinearInEasing
import androidx.compose.animation.core.LinearOutSlowInEasing
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.ui.unit.IntOffset
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.activity.viewModels
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.runtime.key
import androidx.compose.runtime.produceState
import androidx.compose.ui.platform.LocalContext
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.Row
import androidx.compose.ui.Alignment
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Construction
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Tag
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.AccountTree
import androidx.compose.material.icons.rounded.Schedule
import androidx.compose.material.icons.rounded.Flag
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.automirrored.rounded.Undo
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.DateRange
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.ForkRight
import androidx.compose.material.icons.rounded.List
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Share
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.DrawerValue
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalDrawerSheet
import androidx.compose.material3.ModalNavigationDrawer
import androidx.compose.material3.NavigationDrawerItem
import androidx.compose.material3.Text
import androidx.compose.material3.rememberDrawerState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.activity.compose.BackHandler
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.launch
import androidx.lifecycle.lifecycleScope

/** Cap on va el canvi de pantalla, segons com ha canviat la pila d'enrere. */
internal enum class NavDirection { Forward, Back, None }

internal fun navDirection(fromDepth: Int, toDepth: Int): NavDirection = when {
    toDepth > fromDepth -> NavDirection.Forward
    toDepth < fromDepth -> NavDirection.Back
    else -> NavDirection.None
}

/** Les corbes «emphasized» de Material 3: arrenca ràpid i s'assenta a poc a poc (entrar), o al revés (sortir). */
internal val EmphasizedDecelerate = CubicBezierEasing(.05f, .7f, .1f, 1f)
internal val EmphasizedAccelerate = CubicBezierEasing(.3f, 0f, .8f, .15f)

/** El canvi d'espai és lateral i curt. Les dues superfícies coincideixen
 * mentre es tanca el calaix, sense descobrir el fons entre pantalles. */
internal fun areaTransition(shift: Int): ContentTransform {
    val glide = CubicBezierEasing(.22f, .72f, .18f, 1f)
    return (slideInHorizontally(tween(370, easing = glide)) { shift * it / 13 } +
        fadeIn(tween(230, easing = LinearOutSlowInEasing))) togetherWith
        (slideOutHorizontally(tween(300, easing = glide)) { -shift * it / 24 } +
            fadeOut(tween(190, easing = FastOutLinearInEasing)))
}

/**
 * Endavant, la pantalla nova entra per la dreta (un terç, no sencera: llisca i
 * s'assenta) i la vella recula una mica i s'apaga; enrere, al revés. Amb la pila
 * igual (canviar de pestanya) és un «fade through»: la vella se'n va de pressa i
 * la nova creix del 96 % mentre apareix, sense cap lliscament lateral que digui
 * una direcció que no hi és.
 */
internal fun screenTransition(dir: NavDirection): ContentTransform {
    val slide = tween<IntOffset>(380, easing = EmphasizedDecelerate)
    return when (dir) {
        NavDirection.Forward -> (slideInHorizontally(slide) { it / 3 } + fadeIn(tween(220, 40, LinearOutSlowInEasing))) togetherWith
            (slideOutHorizontally(tween(260, easing = EmphasizedAccelerate)) { -it / 10 } + fadeOut(tween(120)) +
                scaleOut(tween(260, easing = EmphasizedAccelerate), targetScale = .97f))
        NavDirection.Back -> (slideInHorizontally(slide) { -it / 4 } + fadeIn(tween(220, 40, LinearOutSlowInEasing)) +
                scaleIn(tween(380, easing = EmphasizedDecelerate), initialScale = .97f)) togetherWith
            (slideOutHorizontally(tween(260, easing = EmphasizedAccelerate)) { it / 3 } + fadeOut(tween(160)))
        NavDirection.None -> (fadeIn(tween(210, 90, LinearOutSlowInEasing)) +
                scaleIn(tween(300, 90, EmphasizedDecelerate), initialScale = .96f)) togetherWith
            fadeOut(tween(90, easing = FastOutLinearInEasing))
    }
}

/**
 * Canvia de pantalla amb direcció. La profunditat viatja amb la pantalla:
 * go() i back() canvien la pila i la pantalla en ordre diferent, i la
 * transició ha de comparar la d'abans amb la de després. La clau és la
 * pantalla sola, perquè buidar la pila no torni a crear la que es veu.
 * Sense moviment no hi ha AnimatedContent: fins i tot amb transicions
 * buides deixa la pantalla vella un fotograma de més.
 */
@Composable
internal fun ScreenSwitcher(screen: Screen, depth: Int, content: @Composable (Screen) -> Unit) {
    // Cada pantalla guarda el seu estat (la pestanya, on eres de la llista):
    // Enrere des d'una conversa de Codi torna a Xats, no a la portada de nou.
    val saved = androidx.compose.runtime.saveable.rememberSaveableStateHolder()
    if (!windMotionEnabled()) {
        saved.SaveableStateProvider(screen.name) { content(screen) }
        return
    }
    AnimatedContent(
        targetState = screen to depth,
        transitionSpec = {
            val shift = areaShift(initialState.first, targetState.first)
            if (shift != 0) areaTransition(shift) else screenTransition(navDirection(initialState.second, targetState.second))
        },
        contentKey = { it.first },
        label = "pantalla",
    ) { (s, _) -> saved.SaveableStateProvider(s.name) { content(s) } }
}

/** Connexió desada (SharedPreferences: host, port, token). */
class Prefs(val ctx: Context) {
    private val p = ctx.getSharedPreferences("gregal", Context.MODE_PRIVATE)
    val host: String get() = p.getString("host", "") ?: ""
    val port: String get() = p.getString("port", "8097") ?: "8097"
    val token: String get() = p.getString("token", "") ?: ""
    /**
     * Nom de l'usuari que ha entrat. Amb el servidor multiusuari el token
     * pertany a algu, i la salutacio i les carpetes depenen de qui sigui.
     */
    var usuari: String
        get() = p.getString("usuari", "") ?: ""
        set(v) { p.edit().putString("usuari", v.trim()).apply() }
    /**
     * On més es pot trobar aquest servidor, segons ell mateix (`/api/health`):
     * la IP de la LAN i el domini del túnel. Amb això l'app tria sola quan ets
     * fora de casa en lloc de no respondre.
     */
    var lanIp: String
        get() = p.getString("lanIp", "") ?: ""
        set(v) { p.edit().putString("lanIp", v.trim()).apply() }
    var hostExterior: String
        get() = p.getString("hostExterior", "") ?: ""
        set(v) { p.edit().putString("hostExterior", v.trim()).apply() }
    /** Com es diuen els vents en aquest mòbil (buit = Vent/Vents). */
    val ventSingular: String get() = p.getString("ventSingular", "") ?: ""
    val ventPlural: String get() = p.getString("ventPlural", "") ?: ""
    fun desaNomsDelVent(sing: String, plur: String) = VentNom.desa(p, sing, plur)
    /** Ja s'ha preguntat com es diuen els ajudants (el primer cop que obres l'app). */
    var collectiveAsked: Boolean
        get() = p.getBoolean("collectiveAsked", false)
        set(v) { p.edit().putBoolean("collectiveAsked", v).apply() }

    fun save(host: String, port: String, token: String, usuari: String = "") {
        p.edit().putString("host", host.trim()).putString("port", port.trim())
            .putString("token", token.trim())
            .putString("usuari", usuari.trim()).apply()
    }
    // Aparença i llengua, com les prefs de la web (gregal_tema/gregal_lang).
    var tema: String
        get() = p.getString("tema", "sistema") ?: "sistema"
        set(v) { p.edit().putString("tema", v).apply() }
    /** Tema de l'app: un id de `GregalTemes`. Sense triar, [TemaPerDefecte]. */
    var temaApp: String
        get() = p.getString("temaApp", TemaPerDefecte) ?: TemaPerDefecte
        set(v) { p.edit().putString("temaApp", v).apply() }
    /** Color d'accent: un id de `GregalAccents`, o «tema» per al del tema. */
    var accent: String
        get() = p.getString("accent", "tema") ?: "tema"
        set(v) { p.edit().putString("accent", v).apply() }
    /** Com es veuen els xats dels vents: fons, vel, bombolles, text i aire (WindChatLook.kt). */
    var chatLook: ChatLook
        get() = ChatLooks.sanitize(ChatLook(
            wallpaper = p.getString("chatWallpaper", "none") ?: "none",
            veil = p.getFloat("chatVeil", ChatLooks.DEFAULT_VEIL),
            bubbles = p.getString("chatBubbles", "suau") ?: "suau",
            text = p.getString("chatText", "normal") ?: "normal",
            dense = p.getBoolean("chatDense", false),
            perWind = ChatLooks.decodePerWind(p.getString("chatWallpaperWinds", "{}")),
        ))
        set(v) {
            val s = ChatLooks.sanitize(v)
            p.edit().putString("chatWallpaper", s.wallpaper).putFloat("chatVeil", s.veil).putString("chatBubbles", s.bubbles)
                .putString("chatText", s.text).putBoolean("chatDense", s.dense)
                .putString("chatWallpaperWinds", ChatLooks.encodePerWind(s.perWind)).apply()
        }
    /** Els vents que treballen sols, sense demanar permís per a cada pas (WindAutonomy). */
    internal fun autonomousFor(conn: Conn): Set<String> =
        p.getStringSet("auto." + conn.notificationOrigin().id, emptySet())?.toSet().orEmpty()

    internal fun saveAutonomous(conn: Conn, ids: Set<String>) {
        p.edit().putStringSet("auto." + conn.notificationOrigin().id, ids.toSet()).apply()
    }

    var windAutonomous: Set<String>
        get() = p.getStringSet("windAutonomous", emptySet())?.toSet() ?: emptySet()
        set(v) { p.edit().putStringSet("windAutonomous", v.toSet()).apply() }
    /** Missing/automatic preference follows only the device's primary locale. */
    val idiomaChoice: String
        get() = p.getString("idioma", "system").let { if (it == "ca" || it == "en") it else "system" }
    var idioma: String
        get() = when (idiomaChoice) {
            "ca" -> "ca"
            "en" -> "en"
            else -> if (ctx.resources.configuration.locales[0]?.language == "ca") "ca" else "en"
        }
        set(v) { p.edit().putString("idioma", if (v == "ca" || v == "en") v else "system").apply() }
    /** El Ventet també a dalt dels Vents (per defecte té secció pròpia). */
    var capHome: Boolean
        get() = p.getBoolean("capHome", false)
        set(v) { p.edit().putBoolean("capHome", v).apply() }
    /** Estil Vidre (superfícies translúcides i fons amb llum); apagat per defecte. */
    var glass: Boolean
        get() = p.getBoolean("glass", false)
        set(v) { p.edit().putBoolean("glass", v).apply() }
    /** Decorative face/composer motion is opt-in; event motion follows real work. */
    var expressiveMotion: Boolean
        // Activat per defecte: amb la cara quieta els vents semblaven dibuixos.
        // Android «Elimina les animacions» continua aturant-ho (windMotionEnabled).
        get() = p.getBoolean("expressiveMotion", true)
        set(v) { p.edit().putBoolean("expressiveMotion", v).apply() }
    /** Esborrany del composer: el que havies escrit no es perd. */
    var esborrany: String
        get() = p.getString("esborrany", "") ?: ""
        set(v) { p.edit().putString("esborrany", v).apply() }
    /** versionCode d'una actualització que has decidit silenciar (0 = cap). */
    var updateSkipped: Int
        get() = p.getInt("updateSkipped", 0)
        set(v) { p.edit().putInt("updateSkipped", v).apply() }
    /**
     * Sessió del servidor pròpia d'aquest mòbil. Sense això l'app anava a la
     * sessió `default`, que és la pestanya «principal» de la web: veies la
     * conversa de l'escriptori i «nova conversa» esborrava la seua.
     */
    var appSession: String
        get() = p.getString("appSession", "mobil") ?: "mobil"
        set(v) { p.edit().putString("appSession", v).apply() }

    // Existing installations can predate the explicit target preference.
    val hasOrigin: Boolean get() = p.contains("target") || host.isNotBlank() || localToken.isNotBlank()
    var setupLocalModel: Boolean
        get() = p.getBoolean("setupLocalModel", false)
        set(value) { p.edit().putBoolean("setupLocalModel", value).apply() }

    var target: String
        get() = p.getString("target", null) ?: if (host.isNotBlank()) TARGET_REMOTE else TARGET_LOCAL
        set(v) { p.edit().putString("target", v).apply() }
    /** Port i token del servidor local: es reutilitzen entre arrencades. */
    var localPort: Int
        get() = p.getInt("localPort", 0)
        set(v) { p.edit().putInt("localPort", v).apply() }
    var localToken: String
        get() = p.getString("localToken", "") ?: ""
        set(v) { p.edit().putString("localToken", v).apply() }
    /** Conversa on era l'app en local, per reprendre-la si el backend es reinicia. */
    var localSession: String
        get() = p.getString("localSession", "") ?: ""
        set(v) { p.edit().putString("localSession", v).apply() }

    companion object {
        const val TARGET_LOCAL = "local"
        const val TARGET_REMOTE = "remote"
    }
}

/** Checking a saved account never reveals cached conversations. */
@Composable
internal fun RestoringServer(lang: String, switchServer: () -> Unit) {
    Column(Modifier.fillMaxSize().padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center) {
        WindFlow(Sea, Modifier.fillMaxWidth().height(80.dp), busy = true)
        Text(LocalContext.current.applicationInfo.nonLocalizedLabel?.toString() ?: "Gregal", style = MaterialTheme.typography.headlineSmall, color = Ink, fontWeight = FontWeight.SemiBold)
        Spacer(Modifier.height(8.dp))
        Text(tr(lang, "app.work.reconnecting"), color = Muted)
        Spacer(Modifier.height(16.dp))
        androidx.compose.material3.TextButton(onClick = switchServer) { Text(tr(lang, "app.server.switch")) }
    }
}

/** Mentre es comprova el compte només es pot llegir la còpia d'aquest avís.
 * La conversa normal i les accions esperen la connexió, com sempre. */
@Composable
private fun ConnectingNotice(dest: NotificationDestination, lang: String) = key(dest) {
    val ctx = LocalContext.current
    val page by produceState<List<GregalViewModel.PetMsg>>(emptyList()) {
        val saved = NoticePage.forTap(ctx.cacheDir, dest.originId, dest.session, dest.messageId)
        if (NotificationOrigins.current(Prefs(ctx))?.id == dest.originId) value = saved.orEmpty()
    }
    GregalBg {
        Column(Modifier.fillMaxSize().padding(16.dp)) {
            Text(tr(lang, "app.work.reconnecting"), color = Muted, fontSize = GregalSize.small)
            Spacer(Modifier.height(8.dp))
            LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
            val at = page.indexOfLast { it.id == dest.messageId }
            if (at < 0) ChatSkeleton(Sea, Modifier.fillMaxSize())
            else {
                val list = rememberLazyListState(initialFirstVisibleItemIndex = at)
                LazyColumn(Modifier.fillMaxSize().padding(top = 12.dp), state = list,
                    verticalArrangement = Arrangement.spacedBy(12.dp, Alignment.Bottom)) {
                    items(at + 1) { index ->
                        val m = page[index]
                        val mine = m.from == "user"
                        // Cap enllaç, previsualització activa ni botó abans d'autenticar.
                        Text(if (mine) m.text else windVisibleText(m.text, false), color = Ink,
                            style = GregalType.chatBody, modifier = Modifier.fillMaxWidth().padding(
                                start = if (mine) 44.dp else 0.dp, end = if (mine) 0.dp else 20.dp))
                    }
                }
            }
        }
    }
}

class MainActivity : ComponentActivity() {
    private val vm: GregalViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // El tema real es pinta al setContent; aquí `fons` (negre) per al
        // flaix inicial.
        window.statusBarColor = AtmosferaFosc.deepTop.toArgb()
        window.navigationBarColor = AtmosferaFosc.deepTop.toArgb()
        // El teclat no redimensiona la finestra de cop (abans s'hi veia el fons negre mentre pujava):
        // els marges del sistema arriben al Compose, que els segueix fotograma a fotograma.
        WindowCompat.setDecorFitsSystemWindows(window, false)
        // Context d'aplicació: el ViewModel sobreviu a l'activitat (girar).
        val prefs = Prefs(applicationContext)
        // El permís d'avisos no es demana a l'arrencada (B7): NotifPermission.kt
        // el demana una vegada quan l'usuari fa una cosa que el justifica.
        // Només la primera vegada per a aquest ViewModel: en girar la pantalla
        // l'activitat es recrea però l'estat (connexió, xat) segueix viu.
        // Notificació d'un job tocada: s'obre aquella execució (abans de
        // connectar, perquè la primera pantalla ja sigui la d'activitat).
        if (!vm.startupDone) {
            vm.startupDone = true
            vm.attachPrefs(prefs)
            if (prefs.hasOrigin) vm.startSaved(prefs)
            vm.prepareLauncher()
        }
        // Després d'attachPrefs: abans d'això l'origen de l'avís no es podia
        // resoldre (sense Prefs) i, amb l'app tancada, tocar-lo no obria res.
        if (savedInstanceState == null) { openRunFrom(intent); captureFrom(intent); inviteFrom(intent) }
        setContent {
            val tema by vm.tema.collectAsState()
            val temaApp by vm.temaApp.collectAsState()
            val foscSistema = isSystemInDarkTheme()
            val glass by vm.glass.collectAsState()
            val accent by vm.accent.collectAsState()
            // Tota l'app (Codi i Vents inclosos) fa servir la paleta de casa amb l'accent triat.
            val pal = paletteFor(temaApp, tema, foscSistema).let { base ->
                if (temaApp != TemaPerDefecte) base else if (base.dark) DotsDark else DotsLight
            }.withAccent(accent).let { if (glass) it.glassy() else it }
            val scheme = pal.scheme()
            val dark = esFosc(tema, foscSistema)
            val view = LocalView.current
            val codiPal = pal
            val inCode = vm.screen.collectAsState().value.appArea() == AppArea.Code
            val barPal = if (inCode) codiPal else pal
            // Colors de barra i icones fora de la composició, i icones fosques
            // sobre el tema clar (abans quedaven blanques sobre blanc).
            SideEffect {
                // El color del fil (direcció visual §2): cap franja entre la barra d'estat i la capçalera flotant.
                window.statusBarColor = barPal.page.compositeOver(barPal.deepTop).toArgb()
                window.navigationBarColor = barPal.deepTop.toArgb()
                WindowCompat.getInsetsController(window, view).apply {
                    isAppearanceLightStatusBars = !dark
                    isAppearanceLightNavigationBars = !dark
                }
            }
            // Els enllaços a documents de Gregal (/api/winds/doc…, el PDF que
            // ha fet un vent) no són webs: es baixen amb la clau de l'app.
            val webUris = androidx.compose.ui.platform.LocalUriHandler.current
            val linkScope = rememberCoroutineScope()
            val uris = androidx.compose.runtime.remember(webUris, vm, linkScope) {
                object : androidx.compose.ui.platform.UriHandler {
                    override fun openUri(uri: String) {
                        // Un fitxer que l'agent t'envia (send_file /f/, un APK d'una web
                        // publicada /share/) o un document de Gregal: es baixa i s'obre
                        // o s'instal·la aquí. Abans anaven al navegador. Només els
                        // del servidor connectat: els d'una altra web hi continuen anant.
                        if (vm.isDeliveredFile(uri)) vm.downloadFile(uri)
                        else if (!vm.openChatWebsite(linkScope, uri, webUris::openUri)) webUris.openUri(uri)
                    }
                }
            }
            CompositionLocalProvider(LocalOffline provides vm.offline.collectAsState().value, LocalSpeechInput provides rememberSpeechInput(), LocalPal provides pal, LocalWindMotion provides (vm.expressiveMotion.collectAsState().value && systemWindMotion()), LocalAvatarTheme provides vm.avatarTheme.collectAsState().value, LocalWindPhotos provides vm.windPhotos.collectAsState().value, androidx.compose.ui.platform.LocalUriHandler provides uris) {
            MaterialTheme(colorScheme = scheme, typography = gregalTypography(), shapes = gregalShapes(),
                motionScheme = if (windMotionEnabled()) androidx.compose.material3.MotionScheme.expressive()
                    else androidx.compose.material3.MotionScheme.standard()) {
                val screen by vm.screen.collectAsState()
                val connected by vm.connected.collectAsState()
                val conn by vm.conn.collectAsState()
                val lang by vm.idioma.collectAsState()
                val st by vm.state.collectAsState()
                // L'avis d'actualització viu per sobre de qualsevol pantalla:
                // si l'has silenciada o no n'hi ha, no es veu res.
                // Els marges de les barres i del teclat, un sol cop i per a totes les pantalles.
                Box(Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.safeDrawing).windTouch()) {
                val firstLaunch = androidx.compose.runtime.saveable.rememberSaveable { !prefs.hasOrigin }
                androidx.compose.runtime.LaunchedEffect(firstLaunch) {
                    if (firstLaunch) prefs.ctx.getSharedPreferences("gregal_guide", Context.MODE_PRIVATE)
                        .edit().putBoolean("seen", true).apply()
                }
                val invite by vm.pendingInvite.collectAsState()
                val missingModel by vm.needsProvider.collectAsState()
                val admin by vm.isAdmin.collectAsState()
                var skipped by androidx.compose.runtime.saveable.rememberSaveable(conn.host, conn.local) {
                    androidx.compose.runtime.mutableStateOf(false)
                }
                val pairing by vm.phonePairing.collectAsState()
                val opening by vm.openingNotice.collectAsState()
                val restoring by vm.restoringSession.collectAsState()
                if (pairing != null) {
                    PhonePairingScreen(vm, lang, pairing!!)
                } else if (!connected && invite == null && opening != null && !conn.local &&
                    opening?.originId == conn.notificationOrigin().id) {
                    ConnectingNotice(opening!!, lang)
                } else if (!connected && restoring && invite == null) {
                    RestoringServer(lang, vm::switchServer)
                } else if (!connected || invite != null) {
                    PairingScreen(vm, prefs, intro = false)
                } else if (!skipped && ((conn.local && prefs.setupLocalModel) ||
                        (missingModel && (conn.local || admin)))) {
                    ModelWelcome(vm, lang, conn.local) {
                        if (conn.local) prefs.setupLocalModel = false
                        skipped = true
                    }
                } else {
                    val drawer = rememberDrawerState(DrawerValue.Closed)
                    val scope = rememberCoroutineScope()
                    fun nav(s: Screen) {
                        scope.launch { drawer.close() }
                        vm.go(s)
                    }
                    // Les pantalles amb navegació pròpia poden interceptar
                    // aquest Enrere. El calaix és modal i té prioritat a sota.
                    val backDepth by vm.backStack.collectAsState()
                    val screenState by vm.screen.collectAsState()
                    val ventsOpen by vm.ventsOpen.collectAsState()
                    val ventsPanel by vm.ventsPanel.collectAsState()
                    // L'arrel és la portada (com `vm.back()`): des d'allà Enrere surt.
                    val home = Screen.Company
                    val askCollective by vm.askCollective.collectAsState()
                    // Pregunta-ho a la portada en una visita posterior. No tapis el fil obert per un avís.
                    if (askCollective && !firstLaunch && screenState == home && ventsOpen == null && ventsPanel == null) {
                        CollectivePickerDialog(vm, lang)
                    }
                    BackHandler(
                        enabled = (screenState == Screen.Company && (ventsOpen != null || ventsPanel != null)) || backDepth.isNotEmpty() || screenState != home,
                    ) {
                        when {
                            screenState == Screen.Company && ventsOpen != null -> vm.openVentsChat(null)
                            else -> vm.back()
                        }
                    }
                    val maletaOpen by vm.maletaOpen.collectAsState()
                    if (maletaOpen) MaletaSheet(vm, lang) { vm.closeMaleta() }
                    ModalNavigationDrawer(
                        drawerState = drawer,
                        // El calaix s'obre amb ☰ i només es tanca lliscant. Amb el gest
                        // sempre actiu, Material el posa a tota la pantalla: qualsevol
                        // lliscament de costat (un bloc de codi o una taula al seu límit,
                        // una fila de xips, un scroll una mica en diagonal) obria el calaix
                        // a sobre del xat, i a la vora esquerra es barallava amb el gest
                        // d'enrere del sistema.
                        gesturesEnabled = drawer.isOpen,
                        drawerContent = {
                            ModalDrawerSheet(drawerContainerColor = SuperficieOpaca) {
                                GregalDrawerContent(
                                    vm, lang, screen, conn.local, "${conn.host}:${conn.port}", st.project, st.branch,
                                    nav = { nav(it) }, close = { scope.launch { drawer.close() } },
                                )
                            }
                        },
                    ) {
                        GregalBg {
                            // Visor a pantalla completa (Viewer.kt): fotos, webs i gràfics.
                            ViewerOverlay(lang, conn)
                            WideNavFrame(lang, onSelect = { vm.openTab(it) }, onSettings = { nav(Screen.Settings) }) {
                            ScreenSwitcher(screenState, backDepth.size) { s ->
                                when (s) {
                                    Screen.Chat -> CodiTheme(codiPal) { ChatScreen(vm) { scope.launch { drawer.open() } } }
                                    Screen.Company -> androidx.compose.runtime.key(conn) { CompanyScreen(vm) { scope.launch { drawer.open() } } }
                                    Screen.Ventet -> VentetScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Work -> CodiTheme(codiPal) { WorkScreen(vm) { scope.launch { drawer.open() } } }
                                    Screen.Sessions -> CodiTheme(codiPal) { SessionsScreen(vm) { scope.launch { drawer.open() } } }
                                    // Els objectius ara són tasques del backlog.
                                    Screen.Goals -> BacklogScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Backlog -> BacklogScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Jobs -> JobsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Office -> OfficeScreen(vm, { scope.launch { drawer.open() } }) { nav(Screen.Chat) }
                                    Screen.Flows -> FlowsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Automatitzacions -> AutomatitzacionsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Desat -> DesatScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Activitat -> WindActivityScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Notes -> NotesScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Webs -> WebsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Docs -> DocScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Prefs -> PrefsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Settings -> SettingsScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Feina -> FeinaScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Carpeta -> CodiTheme(codiPal) { CarpetaScreen(vm) { scope.launch { drawer.open() } } }
                                    Screen.Preview -> PreviewScreen(vm) { scope.launch { drawer.open() } }
                                    Screen.Retro -> RetroScreen(vm, { scope.launch { drawer.open() } }) { nav(Screen.Chat) }
                                    Screen.Pairing -> ChatScreen(vm) { scope.launch { drawer.open() } }
                                }
                            }
                            }
                        }
                    }
                    // Register on opening, after the current screen's own
                    // handlers. Back must never navigate behind a modal drawer.
                    if (drawer.isOpen || drawer.targetValue == DrawerValue.Open) {
                        BackHandler { scope.launch { drawer.close() } }
                    }
                }
                UpdateAvis(vm)
                }
            }
            }
        }
    }
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        openRunFrom(intent)
        captureFrom(intent)
        inviteFrom(intent)
    }

    /** L'enllaç d'una invitació (gregal://invite?server=…&code=…, InviteLink.kt). */
    private fun inviteFrom(intent: Intent?) {
        if (intent?.action != Intent.ACTION_VIEW) return
        val raw = intent.dataString.orEmpty()
        val pairing = PhonePairLink.parse(raw)
        if (pairing != null) vm.offerPhonePairing(pairing)
        else InviteLinks.parse(raw)?.let(vm::openInvite)
    }

    /** Text compartit des d'una altra app, o la drecera «Nota ràpida»: a Notes. */
    private fun captureFrom(intent: Intent?) {
        val text = noteCaptureText(intent?.action, intent?.getStringExtra(Intent.EXTRA_SUBJECT), intent?.getStringExtra(Intent.EXTRA_TEXT)) ?: return
        vm.startNoteCapture(text)
    }

    private fun openRunFrom(intent: Intent?) {
        // Cada avís porta el seu origen (mòbil o servidor desat): obre la
        // conversa a la instància que la va provocar, mai a l'actual per
        // defecte. Els avisos antics sense origen s'avisen i no s'obren.
        val dest = NotificationNavigation.consume(intent) ?: return
        vm.openConversationFromNotification(dest.originId, dest.target, dest.session, dest.messageId)
    }

    private var otaPolling: kotlinx.coroutines.Job? = null

    override fun onStart() {
        super.onStart()
        AppVisibility.foreground = true
        vm.refreshSystemLanguage()
        // En tornar de segon pla, l'estat pot haver canviat mentrestant:
        // una passada immediata recupera feines i notícies sense esperar
        // el primer tic de cap sondeig.
        vm.onForegrounded()
        // «A prop teu» amb la ubicació del mòbil: si t'has mogut, el servidor ho sap.
        vm.refreshDeviceLocation(applicationContext)
        // Comprovació silenciosa d'actualitzacions (arrencada inclosa): si n'hi
        // ha i no l'has silenciada, surt la targeta; si no, no diu res.
        if (androidOtaUrl(packageName).isNotBlank()) {
            otaPolling = lifecycleScope.launch {
                while (true) {
                    vm.checkUpdateIfStale()
                    kotlinx.coroutines.delay(UPDATE_RETRY_MS)
                }
            }
        }
        // Tornes dels ajustos «instal·lar apps desconegudes»: l'APK que esperava s'instal·la ara.
        vm.resumePendingInstall(this)
    }

    override fun onConfigurationChanged(newConfig: android.content.res.Configuration) {
        super.onConfigurationChanged(newConfig)
        vm.refreshSystemLanguage()
    }

    override fun onStop() {
        otaPolling?.cancel()
        otaPolling = null
        AppVisibility.foreground = false
        vm.onBackgrounded()
        super.onStop()
    }
}
