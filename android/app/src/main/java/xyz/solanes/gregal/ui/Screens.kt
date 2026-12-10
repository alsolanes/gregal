package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.material.icons.rounded.Close
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.foundation.layout.wrapContentWidth
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Flag
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.LockOpen
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.material.icons.rounded.VisibilityOff
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Tag
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.automirrored.rounded.Undo
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.CompareArrows
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.ForkRight
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material.icons.rounded.Lightbulb
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.Send
import androidx.compose.material.icons.rounded.TaskAlt
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.Alignment
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.slideInVertically
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.ClickableText
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Mic
import androidx.compose.material.icons.rounded.MoreVert
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.HorizontalDivider
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.LocalUriHandler
import kotlin.math.PI
import kotlin.math.sin
import android.content.Intent
import android.speech.RecognizerIntent
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.lifecycle.Lifecycle
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle

/** Amplada màxima de lectura del xat (tauleta, horitzontal), com a l'escriptori. */
val ChatMaxWidth = 760.dp

/** Identitat Gregal: mar fosc, verd marí (Sea) i sorra (Sand). Mai clons. */
// Paleta: ara a Theme.kt (LocalPal; getters Sea/Ink/… temàtics).

/** Fons degradat de mar profunda. */
/** Fons del mar amb el vel d'escuma de la part alta (identitat: `fons` →
 *  `abisme`). Abans era un degradat pla i l'app no tenia cap to de marca. */
@Composable
fun GregalBg(content: @Composable () -> Unit) = SeaBackdrop(Modifier.fillMaxSize(), content)

@Composable
/** [intro]: la benvinguda dels vents abans del formulari (fals si ja s'ha vist en aquesta obertura). */
fun PairingScreen(vm: GregalViewModel, prefs: Prefs, intro: Boolean = true) {
    val lang by vm.idioma.collectAsState()
    var host by remember { mutableStateOf(prefs.host) }
    var port by remember { mutableStateOf(prefs.port.ifEmpty { "8097" }) }
    var usuari by remember { mutableStateOf(prefs.usuari) }
    var contrasenya by remember { mutableStateOf("") }
    var token by remember { mutableStateOf(prefs.token) }
    // La clau és el camí normal (la mostra el servidor en engegar-se); usuari
    // i contrasenya, per als servidors amb comptes.
    // Els servidors amb comptes (el cas de casa) són el camí normal; la clau,
    // si és el que ja havies fet servir.
    // Un servidor conegut sense usuari és un de clau (la clau rebutjada ja no
    // hi és): torna a la pestanya «Clau», no a «Entra».
    var ambUsuari by remember { mutableStateOf(prefs.usuari.isNotBlank() || (prefs.token.isBlank() && prefs.host.isBlank())) }
    var registre by remember { mutableStateOf(false) }
    var invitacio by remember { mutableStateOf("") }
    val notice by vm.notice.collectAsState()
    val registering by vm.registering.collectAsState()
    val reason by vm.signInReason.collectAsState()
    val local by vm.localState.collectAsState()
    val localOk = remember { vm.localAvailable() }
    // El remot és l'opció: plegat si l'app pot treballar sola, obert si
    // l'havies triat abans o si aquesta build no porta el backend.
    var remot by remember { mutableStateOf(!localOk || prefs.target == Prefs.TARGET_REMOTE) }
    // Els vents de feltre donen la benvinguda (FolkWelcome) a pantalla completa
    // cada cop que s'obre la configuració, llevat que ja s'hagi vist en aquesta
    // obertura; després, el formulari, on ells mateixos demanen cada dada.
    // Si tornes perquè la sessió o la clau han caducat, directe al formulari amb
    // el motiu: la benvinguda de primer cop el tapava. El motiu arriba després
    // (la pantalla ja és a dalt mentre connecta), per això es mira cada cop.
    var welcomed by rememberSaveable { mutableStateOf(!intro) }
    // Una invitació oberta des d'un enllaç (gregal://invite…): el servidor, la
    // pestanya «Tinc invitació» i el codi ja hi són; només falten el nom i la contrasenya.
    val invite by vm.pendingInvite.collectAsState()
    LaunchedEffect(invite) {
        val inv = invite ?: return@LaunchedEffect
        host = inv.server.host
        port = inv.server.port.ifEmpty { "8097" }
        ambUsuari = true
        registre = true
        invitacio = inv.code
        usuari = ""
        remot = true
        welcomed = true
    }
    if (!welcomed && reason.isBlank() && invite == null) {
        FolkWelcome(lang) { welcomed = true }
        return
    }
    GregalBg {
        Column(
            Modifier.fillMaxSize().verticalScroll(rememberScrollState()).imePadding().padding(horizontal = 28.dp, vertical = 36.dp),
            verticalArrangement = Arrangement.Center,
        ) {
            // A dalt, la foto final de la benvinguda: els tres vents i Gregal al fons.
            FolkIntro(lang, play = false, onDone = {}, modifier = Modifier.widthIn(max = 220.dp).align(Alignment.CenterHorizontally))
            androidx.compose.animation.AnimatedVisibility(true,
                enter = androidx.compose.animation.fadeIn(tween(450)) + androidx.compose.animation.slideInVertically(tween(450)) { it / 12 }) {
            Column {
            // La build de Vents es presenta com a Vents; la de codi, com sempre.
            val vents = LocalContext.current.packageName.endsWith(".vents")
            Text(if (vents) tr(lang, "app.pair.title") else "Gregal", style = MaterialTheme.typography.displaySmall, color = Ink,
                textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
            Text(if (vents) tr(lang, "app.pair.subtitle") else if (lang == "ca") "L'agent de codi de casa, al mòbil" else "Your home coding agent, on mobile", color = Muted, style = MaterialTheme.typography.bodyLarge,
                textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
            Spacer(Modifier.height(20.dp))
            FolkSays("minairo", tr(lang, "app.pair.say.hello"))
            Spacer(Modifier.height(18.dp))
            if (localOk) {
                FolkSays("tio", tr(lang, "app.pair.say.device"))
                Spacer(Modifier.height(10.dp))
                // Aquest dispositiu: el mateix backend que l'escriptori, dins l'app.
                GlassCard(Modifier.fillMaxWidth(), hi = !remot) {
                    Column(Modifier.padding(16.dp)) {
                        Text(tr(lang, "app.server.thisDevice"), color = Ink, style = GregalType.heading)
                        Spacer(Modifier.height(4.dp))
                        Text(tr(lang, "app.server.thisDeviceHelp"), color = Muted, style = GregalType.bodySmall)
                        Spacer(Modifier.height(12.dp))
                        val starting = local is LocalState.Starting
                        Button(onClick = { vm.useThisDevice() }, enabled = !starting, shape = RoundedCornerShape(14.dp),
                            modifier = Modifier.fillMaxWidth().height(52.dp)) {
                            Text(tr(lang, if (starting) "app.server.starting" else "app.server.useThisDevice"), fontSize = GregalSize.large)
                        }
                        if (starting) {
                            Spacer(Modifier.height(8.dp))
                            LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea, trackColor = Line)
                        }
                        val failed = local as? LocalState.Failed
                        if (failed != null) {
                            Spacer(Modifier.height(10.dp))
                            Text(tr(lang, "app.local.failed", failed.message), color = Sand, style = GregalType.bodySmall)
                            if (failed.log.isNotBlank()) {
                                Spacer(Modifier.height(6.dp))
                                Text(failed.log.takeLast(1200), color = Muted, fontSize = GregalSize.label,
                                    fontFamily = FontFamily.Monospace)
                            }
                        }
                    }
                }
                Spacer(Modifier.height(14.dp))
                TextButton(onClick = { remot = !remot }, modifier = Modifier.fillMaxWidth()) {
                    Text(tr(lang, if (remot) "app.server.hideRemote" else "app.server.showRemote"),
                        color = Muted, fontSize = GregalSize.small)
                }
            }
            if (remot) {
                invite?.let { inv ->
                    Surface(shape = RoundedCornerShape(16.dp), color = SeaSoft(0.12f), modifier = Modifier.fillMaxWidth().testTag("pair-invite")) {
                        Column(Modifier.padding(14.dp)) {
                            Text(tr(lang, "app.pair.inviteFor", baseUrlOf(inv.server.host, inv.server.port).substringAfter("://")), color = Ink, fontSize = GregalSize.body)
                            if (vm.connected.collectAsState().value) TextButton(onClick = { vm.dismissInvite() }) { Text(tr(lang, "app.pair.inviteLater"), color = Muted) }
                        }
                    }
                    Spacer(Modifier.height(12.dp))
                }
                if (reason.isNotEmpty()) {
                    Surface(shape = RoundedCornerShape(16.dp), color = SeaSoft(0.12f), modifier = Modifier.fillMaxWidth()) {
                        Text(reason, color = Ink, fontSize = GregalSize.body, modifier = Modifier.padding(14.dp))
                    }
                    Spacer(Modifier.height(12.dp))
                }
                FolkSays("minairo", tr(lang, "app.pair.say.host"))
                Spacer(Modifier.height(10.dp))
                Text(tr(lang, "app.server.remoteHelp"), color = Muted, style = GregalType.bodySmall)
                Spacer(Modifier.height(10.dp))
                ServerDiscovery(lang) { address, discoveredPort -> host = address; port = discoveredPort }
                val field = RoundedCornerShape(14.dp)
                // «carla@gregal.example.org»: el servidor surt del que va després de l'@
                // (AccountId, la regla de l'escriptori) i només cal la contrasenya.
                val account = remember(host) { AccountId.parse(host) }
                OutlinedTextField(host, { v -> InviteLinks.parse(v)?.let(vm::openInvite) ?: run { host = v } }, label = { Text(tr(lang, "app.pair.host")) },
                    leadingIcon = { Icon(if (account != null) Icons.Rounded.Person else Icons.Rounded.Dns, null, tint = Muted) }, shape = field,
                    keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(keyboardType = androidx.compose.ui.text.input.KeyboardType.Email),
                    modifier = Modifier.fillMaxWidth().testTag("pair-host"), singleLine = true)
                if (account != null) {
                    AccountSignIn(vm, lang, account)
                } else {
                // Amb un domini https:// el port no cal: el camp només fa nosa.
                if (!host.trim().startsWith("https://")) {
                    Spacer(Modifier.height(10.dp))
                    OutlinedTextField(port, { port = it }, label = { Text(tr(lang, "app.pair.port")) },
                        leadingIcon = { Icon(Icons.Rounded.Tag, null, tint = Muted) }, shape = field,
                        keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(keyboardType = androidx.compose.ui.text.input.KeyboardType.Number),
                        modifier = Modifier.fillMaxWidth(), singleLine = true)
                    Text(tr(lang, "app.pair.httpNote"), color = Muted, style = GregalType.caption, modifier = Modifier.padding(top = 6.dp))
                }
                Spacer(Modifier.height(14.dp))
                // Tres maneres d'entrar, a la vista: compte, invitació o clau.
                PairModeTabs(lang, if (!ambUsuari) "key" else if (registre) "invite" else "login") { m ->
                    ambUsuari = m != "key"; registre = m == "invite"
                }
                Spacer(Modifier.height(12.dp))
                FolkSays(if (ambUsuari) "dona" else "tio", tr(lang, if (ambUsuari) "app.pair.say.user" else "app.pair.say.key"))
                Spacer(Modifier.height(10.dp))
                if (!ambUsuari) {
                    OutlinedTextField(token, { token = it }, label = { Text(tr(lang, "app.pair.key")) },
                        leadingIcon = { Icon(Icons.Rounded.Lock, null, tint = Muted) }, shape = field,
                        modifier = Modifier.fillMaxWidth(), singleLine = true)
                    Spacer(Modifier.height(6.dp))
                    Text(tr(lang, "app.pair.keyHelp"), color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp)
                    Spacer(Modifier.height(14.dp))
                    PairButton(tr(lang, "app.pair.connect"), primary = !localOk, enabled = host.isNotBlank() && token.isNotBlank()) {
                        vm.connectRemote(host.trim(), port.trim(), token.replace(" ", "").trim())
                    }
                } else {
                    var veure by remember { mutableStateOf(false) }
                    OutlinedTextField(usuari, { usuari = it }, label = { Text(tr(lang, "app.pair.user")) },
                        leadingIcon = { Icon(Icons.Rounded.Person, null, tint = Muted) }, shape = field,
                        modifier = Modifier.fillMaxWidth(), singleLine = true)
                    Spacer(Modifier.height(10.dp))
                    OutlinedTextField(contrasenya, { contrasenya = it }, label = { Text(tr(lang, "app.pair.password")) },
                        leadingIcon = { Icon(Icons.Rounded.Lock, null, tint = Muted) }, shape = field,
                        trailingIcon = {
                            IconButton(onClick = { veure = !veure }) {
                                Icon(if (veure) Icons.Rounded.VisibilityOff else Icons.Rounded.Visibility,
                                    tr(lang, if (veure) "app.pair.hidePassword" else "app.pair.showPassword"), tint = Muted)
                            }
                        },
                        modifier = Modifier.fillMaxWidth(), singleLine = true,
                        visualTransformation = if (veure) androidx.compose.ui.text.input.VisualTransformation.None else PasswordVisualTransformation())
                    val curta = registre && contrasenya.isNotEmpty() && contrasenya.length < MIN_PASSWORD
                    if (registre) Text(tr(lang, "app.pair.passwordMin", MIN_PASSWORD), color = if (curta) Sand else Muted, style = GregalType.caption,
                        modifier = Modifier.padding(top = 4.dp))
                    if (registre) {
                        Spacer(Modifier.height(10.dp))
                        OutlinedTextField(invitacio, { invitacio = it.trim() }, label = { Text(tr(lang, "app.pair.invite")) },
                            leadingIcon = { Icon(Icons.Rounded.TaskAlt, null, tint = Muted) }, shape = field,
                            modifier = Modifier.fillMaxWidth(), singleLine = true)
                        Text(tr(lang, "app.pair.inviteHelp"), color = Muted, style = GregalType.caption, modifier = Modifier.padding(top = 6.dp))
                    }
                    Spacer(Modifier.height(14.dp))
                    val ok = !registering && host.isNotBlank() && usuari.isNotBlank() && contrasenya.isNotBlank() &&
                        (!registre || (invitacio.isNotBlank() && contrasenya.length >= MIN_PASSWORD))
                    PairButton(tr(lang, if (registre) "app.pair.createAccount" else "app.pair.login"), primary = !localOk, enabled = ok, busy = registering) {
                        if (registre) vm.registerAccount(host.trim(), port.trim(), invitacio, usuari, contrasenya)
                        else vm.entra(host.trim(), port.trim(), usuari, contrasenya)
                    }
                }
                }
            }
            val ctx = LocalContext.current
            val ver = remember {
                try {
                    @Suppress("DEPRECATION")
                    ctx.packageManager.getPackageInfo(ctx.packageName, 0).versionName
                } catch (_: Exception) { null }
            }
            if (ver != null) {
                Spacer(Modifier.height(16.dp))
                Text("Gregal Android v$ver", color = Muted, fontSize = GregalSize.caption,
                    textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
            }
            if (notice.isNotEmpty()) {
                Spacer(Modifier.height(12.dp))
                ConnectionNotice(notice, lang, onRetry = {
                    // Reintenta allò que s'havia triat: el dispositiu, el compte,
                    // la invitació o la clau (abans sempre era la clau).
                    val account = AccountId.parse(host)
                    when {
                        prefs.target == Prefs.TARGET_LOCAL && localOk && !remot -> vm.useThisDevice()
                        account != null -> vm.entra(account.server.host, account.server.port, account.user, contrasenya)
                        ambUsuari && registre -> vm.registerAccount(host.trim(), port.trim(), invitacio, usuari, contrasenya)
                        ambUsuari -> vm.entra(host.trim(), port.trim(), usuari, contrasenya)
                        else -> vm.connectRemote(host.trim(), port.trim(), token.replace(" ", "").trim())
                    }
                })
            }
            }
            }
        }
    }
}

/**
 * Entrar amb un compte («carla@gregal.example.org»): l'app ja sap el servidor
 * i l'usuari, comprova que el servidor respon i només demana la contrasenya.
 */
@Composable
private fun AccountSignIn(vm: GregalViewModel, lang: String, account: AccountAddress) {
    val field = RoundedCornerShape(14.dp)
    var contrasenya by remember(account) { mutableStateOf("") }
    var veure by remember { mutableStateOf(false) }
    var probe by remember(account) { mutableStateOf("") }
    val busy by vm.signingIn.collectAsState()
    LaunchedEffect(account) {
        probe = ""
        kotlinx.coroutines.delay(450)
        probe = vm.probeServer(account.server.host, account.server.port)
    }
    Spacer(Modifier.height(10.dp))
    Surface(shape = RoundedCornerShape(14.dp), color = SeaSoft(0.10f), modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(14.dp)) {
            Text(tr(lang, "app.pair.asAccount", account.user, account.serverLabel), color = Ink, style = GregalType.body)
            Spacer(Modifier.height(4.dp))
            Text(tr(lang, "app.pair.probe." + probe.ifEmpty { "wait" }), color = if (probe == "locked" || probe.isEmpty()) Muted else Sand,
                style = GregalType.caption, modifier = Modifier.testTag("pair-probe"))
        }
    }
    Spacer(Modifier.height(12.dp))
    FolkSays("dona", tr(lang, "app.pair.say.account"))
    Spacer(Modifier.height(10.dp))
    OutlinedTextField(contrasenya, { contrasenya = it }, label = { Text(tr(lang, "app.pair.password")) },
        leadingIcon = { Icon(Icons.Rounded.Lock, null, tint = Muted) }, shape = field,
        trailingIcon = {
            IconButton(onClick = { veure = !veure }) {
                Icon(if (veure) Icons.Rounded.VisibilityOff else Icons.Rounded.Visibility,
                    tr(lang, if (veure) "app.pair.hidePassword" else "app.pair.showPassword"), tint = Muted)
            }
        },
        modifier = Modifier.fillMaxWidth().testTag("pair-password"), singleLine = true,
        visualTransformation = if (veure) androidx.compose.ui.text.input.VisualTransformation.None else PasswordVisualTransformation())
    Spacer(Modifier.height(14.dp))
    PairButton(tr(lang, "app.pair.login"), primary = true, enabled = contrasenya.isNotEmpty() && probe != "open" && !busy, busy = busy) {
        vm.entra(account.server.host, account.server.port, account.user, contrasenya)
    }
}

/**
 * Els xips sobre el compositor de Codi (pur: testejable): «special» (mode
 * objectiu o depuració) i «readonly» (només lectura), que es desfan d'un toc.
 * Mai l'autonomia total ni el revisor: ja els diu el cadenat del compositor.
 */
internal fun codeModeChips(mode: String): List<String> = buildList {
    if (mode in setOf("goal", "debug")) add("special")
    if (uiModeOf(mode) == "chat") add("readonly")
}

/** El que diu el cadenat del compositor de Codi: el permís i, si hi és, el revisor (pur). */
internal fun permButtonLabel(lang: String, st: ServerState): String =
    tr(lang, "app.perm.title") + ": " + tr(lang, "app.perm." + permSelected(st.mode, st.access)) +
        if (st.autoReview && uiModeOf(st.mode) != "chat") " · " + tr(lang, "prefs.reviewer") else ""

/** El títol de la capçalera del xat de Codi: el projecte obert o, sense, «Codi» (pur: testejable). */
internal fun codeChatTitle(lang: String, project: String): String =
    project.trim().trimEnd('/', '\\').substringAfterLast('/').substringAfterLast('\\').ifBlank { navLabel(lang, NavDest.Code) }

/** Els marges de la llista del xat: fora (s'atura a les barres) o, amb vidre
 *  esmerilat, dins (passa per sota de les barres i s'hi veu desenfocada). */
internal fun chatListPadding(bars: PaddingValues, frosted: Boolean): Pair<PaddingValues, PaddingValues> =
    if (frosted) PaddingValues(0.dp) to PaddingValues(top = bars.calculateTopPadding(), bottom = bars.calculateBottomPadding())
    else bars to PaddingValues(0.dp)

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.ExperimentalFoundationApi::class)
@Composable
fun ChatScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val msgs by vm.msgs.collectAsState()
    val sending by vm.sending.collectAsState()
    // Visor a pantalla completa (Viewer.kt): el que el Gregal ha ensenyat aquí.
    ViewerItemsFrom(msgs.filter { it.role == "assistant" && it.kind == "text" }.map { it.text })
    val st by vm.state.collectAsState()
    val approve by vm.approve.collectAsState()
    val preview by vm.preview.collectAsState()
    val previewOpen by vm.previewOpen.collectAsState()
    val published by vm.published.collectAsState()
    val notice by vm.notice.collectAsState()
    val snack = remember { SnackbarHostState() }
    var input by remember { mutableStateOf("") }
    // L'esborrany viu al ViewModel (i a les prefs): el que has escrit no es
    // perd en girar el mòbil, canviar de pantalla ni morir el procés.
    val draft by vm.draft.collectAsState()
    LaunchedEffect(draft) { if (input != draft) input = draft }
    fun setInput(v: String) { input = v; vm.saveDraft(v) }
    fun consumeInput(): String { val t = input; setInput(""); return t }
    var showModelMenu by remember { mutableStateOf(false) }
    // El diàleg de GitHub viu al ViewModel perquè també s'obre des del
    // calaix (a la barra de dalt ja no hi ha icones d'eines).
    val showGithub by vm.ghObert.collectAsState()
    var ghTool by remember { mutableStateOf("gh_pr") }
    var ghAction by remember { mutableStateOf("list") }
    var ghNumber by remember { mutableStateOf("") }
    var ghQuery by remember { mutableStateOf("") }
    var ghRepo by remember { mutableStateOf("") }
    val queued by vm.queued.collectAsState()
    val plan by vm.plan.collectAsState()
    val planning by vm.planning.collectAsState()
    val ctx = LocalContext.current
    val voice = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { res ->
        res.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull()
            ?.trim()?.takeIf { it.isNotEmpty() }?.let { dit ->
                setInput((input.trim() + " " + dit).trim())
            }
    }
    val pendingImgs by vm.pendingImgs.collectAsState()
    val turnT0 by vm.turnStart.collectAsState()
    val statusLine by vm.statusLine.collectAsState()
    val question by vm.question.collectAsState()
    val showRewind by vm.showRewind.collectAsState()
    val checkpoints by vm.checkpoints.collectAsState()
    val live by vm.live.collectAsState()
    val liveId by vm.liveId.collectAsState()
    val needsProvider by vm.needsProvider.collectAsState()
    val activity by vm.activity.collectAsState()
    var showPlus by remember { mutableStateOf(false) }
    var showPerm by remember { mutableStateOf(false) }
    val pickImgs = rememberLauncherForActivityResult(ActivityResultContracts.GetMultipleContents()) { uris ->
        uris.take(3).forEach { vm.addImage(it) }
    }
    // Documents (PDF, Word, Excel, PowerPoint): es pugen i el missatge en duu la ruta.
    val pickDocs = rememberLauncherForActivityResult(ActivityResultContracts.GetMultipleContents()) { uris ->
        uris.take(3).forEach { uri -> vm.attachDocument(uri) { path -> setInput(appendDocMention(input, path)) } }
    }
    val voiceOk = remember {
        try {
            ctx.packageManager.queryIntentActivities(
                Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH), 0,
            ).isNotEmpty()
        } catch (_: Exception) { false }
    }
    val codeChat by vm.codeChat.collectAsState()
    // Codi no porta hora als missatges: «nou» és el que ha arribat des que vas
    // sortir de la conversa (es compta en entrar-hi i es desa en sortir-ne).
    val codeSeen = remember { CodeSeen() }
    val newFrom = remember(codeChat, msgs.size) { codeSeen.firstNew(codeChat, msgs.size) }
    val listState = rememberChatList(codeChat, msgs.isNotEmpty(), newFrom)
    DisposableEffect(codeChat, msgs.size) { onDispose { codeSeen.mark(codeChat, msgs.size) } }
    val haptic = LocalHapticFeedback.current
    var composerFocused by remember { mutableStateOf(false) }
    val busy = sending || st.agentBusy

    val follow = rememberChatFollow(listState, "code", msgs.lastOrNull { it.role == "user" }?.id)
    LaunchedEffect(notice) { if (notice.isNotEmpty()) { snack.showSnackbar(notice); vm.clearNotice() } }
    LaunchedEffect(showModelMenu) { if (showModelMenu) vm.loadModels() }

    // El compositor i el que l'acompanya (cua, pla, xips). Viu a baix o, amb
    // el xat buit, al mig de la portada; en enviar el primer missatge baixa.
    val opening = msgs.isEmpty() && !needsProvider
    val composerArea: @Composable (Modifier) -> Unit = { areaModifier ->
            Column(areaModifier) {
                if (st.agentBusy && !sending) AgentBusyStrip(lang)
                if (queued) {
                    Surface(
                        color = CodeDark, shape = RoundedCornerShape(14.dp),
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 2.dp),
                    ) {
                        Text(tr(lang, "app.chat.queued"),
                            color = Sea, fontSize = GregalSize.small, textAlign = TextAlign.Center,
                            modifier = Modifier.padding(horizontal = 12.dp, vertical = 7.dp))
                    }
                }
                if (planning || plan != null) {
                    Card(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp),
                        colors = CardDefaults.cardColors(containerColor = PillDark),
                        shape = RoundedCornerShape(18.dp),
                    ) {
                        Column(Modifier.padding(14.dp)) {
                            // Explorant: la marca de Gregal treballant al costat, com al mode Codi.
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                if (planning) GregalWorkingMark(26, Sea)
                                Text(if (planning) tr(lang, "app.chat.planning") else tr(lang, "app.chat.planLabel"),
                                    color = Sea, fontWeight = FontWeight.Bold, fontSize = GregalSize.small)
                            }
                            if (plan != null) {
                                Spacer(Modifier.height(6.dp))
                                val codeBg = CodeDark
                                val rendered = remember(plan) { renderMd(plan!!.take(1500), codeBg) }
                                Text(rendered,
                                    color = Ink, fontSize = GregalSize.small)
                                Spacer(Modifier.height(8.dp))
                                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                    FilledTonalButton(onClick = {
                                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                        vm.runPlan()
                                    }) {
                                        Icon(Icons.Rounded.PlayArrow, tr(lang, "app.chat.execute"))
                                        Spacer(Modifier.width(4.dp))
                                        Text(tr(lang, "app.chat.execute"))
                                    }
                                    OutlinedButton(onClick = { vm.dismissPlan() }) {
                                        Text(tr(lang, "app.chat.discard"), color = Muted)
                                    }
                                }
                            }
                        }
                    }
                }
                // Les imatges que aniran amb el missatge, en miniatura (no «🖼×1 ✕1»).
                DataUrlThumbs(pendingImgs, { i -> vm.removeImage(i) })
                // Mode autònom amb un model de pagament per crida: el sense límits, d'un toc.
                val autonomyHint by vm.autonomyHint.collectAsState()
                autonomyHint?.let { m -> AutonomyHintCard(lang, m.substringAfter('/'), vm::acceptAutonomyHint, vm::dismissAutonomyHint) }
                // La preview tancada es pot tornar a obrir.
                preview?.takeIf { !previewOpen && msgs.isNotEmpty() }?.let { p ->
                    Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 2.dp),
                        verticalAlignment = Alignment.CenterVertically) {
                        ComposerChip(
                            "◱ " + p.title.ifBlank { tr(lang, "app.preview.title") }, Sea, null,
                            onClick = { vm.showPreview(true) },
                            onClose = { vm.clearPreview() },
                        )
                        if (p.kind != "url") TextButton(onClick = {
                            if (published.site == null) vm.publishPreview() else vm.showPublished(true)
                        }) { Text(tr(lang, if (published.site == null) "app.publish.action" else "app.publish.link"), fontSize = GregalSize.small) }
                    }
                }
                // Xips del que no és el normal i es desfà d'un toc: mode avançat i
                // només lectura (codeModeChips). L'autonomia total i el revisor ja
                // no hi són: ocupaven una fila sencera sempre i ja es veuen al
                // cadenat (obert i en sorra) i al «+» → Permisos.
                // A la portada van sota el compositor: entre la salutació i el camp
                // competien amb tots dos.
                val modeChips: @Composable () -> Unit = {
                    val chips = codeModeChips(st.mode)
                    val special = "special" in chips
                    val readOnly = "readonly" in chips
                    if (chips.isNotEmpty()) {
                        Row(
                            Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 2.dp),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            if (special) {
                                ComposerChip(
                                    "◆ " + tr(lang, "app.mode." + st.mode), Lila, null,
                                    onClick = { showPlus = true },
                                    onClose = { vm.setMode("act") },
                                )
                            }
                            if (readOnly) {
                                // Només lectura: es veu i es pot deixar d'un toc (torna a Actua).
                                ComposerChip(
                                    tr(lang, "app.perm.readonly"), Sea,
                                    { PermIcon(false, Sea) }, onClick = { showPerm = true },
                                    onClose = { vm.setMode("act") },
                                )
                            }
                        }
                    }
                }
                if (!opening) modeChips()
                val queued by vm.queue.collectAsState()
                QueuedMessages(queued, lang, canSteer = sending, onSteer = { vm.steerQueued(it) }, onRemove = { vm.removeQueued(it) })
                if (busy && input.isNotBlank()) {
                    Text(tr(lang, "app.steer.hint"), color = Faint, fontSize = GregalSize.label,
                        modifier = Modifier.padding(start = 26.dp, bottom = 2.dp))
                }
                // Mesurador de context fora de la pastilla (estil ChatGPT: el
                // composer només té controls). S'amaga sol si no hi ha res
                // gastat o el rol no declara finestra.
                TideGaugeBar(
                    st.usedTokens, st.contextWindow, cells = 8,
                    modifier = Modifier.padding(start = 26.dp, bottom = 1.dp),
                )
                Surface(
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp)
                        // Sense anell de llum mentre treballa: al mode Codi el senyal
                        // és la targeta de feina (la marca de Gregal i la línia
                        // animada); amb tots dos brillava el doble. El botó ja passa a aturar.
                        // Amb Vidre, sense ombra: es veuria a través de la pastilla translúcida.
                        .shadow(if (LocalPal.current.glass) 0.dp else if (composerFocused) 10.dp else 4.dp, GregalShape.xl),
                    shape = GregalShape.xl, color = PillDark,
                    border = BorderStroke(
                        1.dp,
                        // En escriure, la vora en l'accent: l'únic senyal, com l'escriptori.
                        if (composerFocused) Sea else LineHi,
                    ),
                ) {
                    // En repòs, una sola línia: el camp i el botó d'enviar. El «+», el
                    // cadenat i «Planifica primer» surten en tocar el camp (com la web) i
                    // se'n tornen quan perd el focus buit. El camp no canvia de lloc: si
                    // es mogués en obrir-se, perdria el focus.
                    val controls = composerFocused || input.isNotBlank() || showPlus || pendingImgs.isNotEmpty()
                    val send: @Composable () -> Unit = {
                        SendStopButton(
                            busy = busy, canSend = input.isNotBlank(), voice = voiceOk, lang = lang,
                            onSend = {
                                haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                follow.send(); vm.submit(consumeInput())
                            },
                            onInterrupt = {
                                haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                follow.send(); vm.submit(consumeInput(), interrupt = true)
                            },
                            onStop = {
                                haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                vm.cancelCurrent()
                            },
                            onVoice = {
                                try {
                                    voice.launch(
                                        Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH).apply {
                                            putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
                                            putExtra(RecognizerIntent.EXTRA_LANGUAGE, if (lang == "en") "en-US" else "ca-ES")
                                            putExtra(RecognizerIntent.EXTRA_PROMPT, tr(lang, "app.chat.voicePrompt"))
                                        },
                                    )
                                } catch (_: Exception) {
                                    vm.notify(tr(lang, "app.chat.voiceUnavailable"))
                                }
                            },
                        )
                    }
                    Column(
                        Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                            BasicTextField(
                                value = input,
                                onValueChange = { setInput(it) },
                                modifier = Modifier.weight(1f).padding(horizontal = 4.dp, vertical = 10.dp).testTag("chat-composer-field")
                                    .onFocusChanged { composerFocused = it.isFocused },
                                textStyle = MaterialTheme.typography.bodyLarge.copy(color = Ink),
                                cursorBrush = androidx.compose.ui.graphics.SolidColor(Sea),
                                maxLines = 6,
                                decorationBox = { inner ->
                                    if (input.isEmpty()) Text(composerHint(st.mode, lang), color = Muted,
                                        style = MaterialTheme.typography.bodyLarge, maxLines = 1,
                                        overflow = TextOverflow.Ellipsis)
                                    inner()
                                },
                            )
                            if (!controls) send()
                        }
                        if (controls) Row(
                            Modifier.fillMaxWidth().testTag("chat-composer-controls"),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Box {
                                IconButton(onClick = { showPlus = true }, modifier = Modifier.size(44.dp)) {
                                    Icon(Icons.Rounded.Add, tr(lang, "app.mode.more"), tint = Muted, modifier = Modifier.size(23.dp))
                                }
                                ComposerPlusMenu(
                                    expanded = showPlus, onClose = { showPlus = false }, lang = lang, st = st,
                                    canUseInput = !busy && input.isNotBlank(), canAttach = !sending && pendingImgs.size < 3,
                                    onAttach = { pickImgs.launch("image/*") },
                                    onAttachDoc = { pickDocs.launch("*/*") },
                                    onCompare = { haptic.performHapticFeedback(HapticFeedbackType.LongPress); vm.parallel(consumeInput()) },
                                    onMode = { vm.setMode(it) },
                                )
                            }
                            Spacer(Modifier.width(2.dp))
                            CappedFontScale(1.3f) {
                                // Un sol mode, com els agents actuals: «Planifica primer» i el
                                // cadenat dels permisos (que inclou «Només lectura»).
                                val readOnly = uiModeOf(st.mode) == "chat"
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    IconButton(onClick = { showPerm = true }, enabled = !sending, modifier = Modifier.size(44.dp).testTag("perm-button")) {
                                        // El cadenat diu el permís (abans també una pastilla
                                        // «Autonomia total» o «Revisor» a sobre del camp).
                                        Icon(
                                            if (st.access == "full" && !readOnly) Icons.Rounded.LockOpen else Icons.Rounded.Lock,
                                            permButtonLabel(lang, st),
                                            tint = if (readOnly) Sea else if (st.access == "full" || st.autoReview) Sand else Muted,
                                            modifier = Modifier.size(19.dp),
                                        )
                                    }
                                    // Només quan és encès (per veure-ho i apagar-ho); s'encén des del «+».
                                    if (!readOnly && uiModeOf(st.mode) == "plan") PlanFirstToggle(
                                        on = uiModeOf(st.mode) == "plan", enabled = !sending, lang = lang,
                                        onToggle = {
                                            haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                            vm.setMode(planFirstTarget(st.mode))
                                        },
                                    )
                                }
                            }
                            Spacer(Modifier.weight(1f))
                            send()
                        }
                    }
                }
                if (opening) modeChips()
            }
    }
    // Portada neta: la salutació, la lluïssor i el compositor al mig (com a
    // l'escriptori). Amb el primer missatge, el compositor baixa al seu lloc.
    val flip = remember { ComposerFlip() }
    val flipScope = rememberCoroutineScope()
    val motion = LocalWindMotion.current
    val frost = rememberFrost()

    Scaffold(
        // El full pla de la resta de l'app (com els Vents): sense el vel de dalt
        // ni el degradat del fons, que feien de Codi una altra app. Amb Vidre,
        // transparent perquè el fons esmerilat hi passi.
        containerColor = if (frost != null) Color.Transparent else Pagina,
        topBar = {
            // La capçalera de totes les pantalles (GregalTopBar): el projecte de
            // títol i, a sota, el model (tocar-lo el canvia) i la branca.
            val model = st.modelName.ifEmpty { prettyModelName(st.model) }.ifEmpty { st.currentRole.ifEmpty { "Gregal" } }
            CappedFontScale(1.3f) {
                GregalTopBar(
                    title = codeChatTitle(lang, st.project),
                    lang = lang,
                    onMenu = onMenu,
                    subtitle = listOf(model, st.branch).filter { it.isNotBlank() }.joinToString(" · "),
                    modifier = Modifier.frostGlass(frost).testTag("chat-top-bar"),
                    onTitleClick = { showModelMenu = true },
                    titleAnchor = { ModelMenu(vm, st, showModelMenu, { showModelMenu = false }) },
                    actions = {
                        // Una sola acció: conversa nova. Desfés i GitHub són al
                        // calaix; pla i comparació al desplegable.
                        IconButton(onClick = { vm.codeInVents() }) {
                            Icon(Icons.Rounded.Add, tr(lang, "nav.new"), tint = Ink, modifier = Modifier.size(24.dp))
                        }
                    },
                )
            }
        },
        snackbarHost = { SnackbarHost(snack) },
        bottomBar = {
            // La barra de baix (BottomNav.kt), amb Codi triat, també dins d'una
            // conversa: Codi és una part de l'app com Inici o Xats, i en tocar
            // Codi s'obre l'última conversa, d'on abans no hi havia camí de
            // tornada sense el calaix. Fora mentre escrius (el teclat hi és),
            // com als Vents.
            val typing = rememberKeyboardOpen()
            Column {
                // Mentre falta el proveïdor no hi ha res a enviar, i amb el
                // teclat obert el composer tapava «Desa i comença».
                // A la tauleta, el composer té la mateixa amplada de lectura que el xat.
                if (!(msgs.isEmpty() && needsProvider) && !opening) Box(Modifier.frostGlass(frost).testTag("chat-composer-area")) {
                    composerArea(
                        Modifier.imePadding().fillMaxWidth()
                            .wrapContentWidth(Alignment.CenterHorizontally).widthIn(max = ChatMaxWidth)
                            .landing(flip, flipScope, motion),
                    )
                }
                // Una conversa de Codi és un xat més: la barra hi marca Xats.
                if (bottomBarShown(typing)) GregalBottomBar(lang, NavDest.Chats, onSelect = { dest -> vm.openTab(dest) },
                    work = feinaBadge(vm.windAsks.collectAsState().value.size, vm.windTasks.collectAsState().value), windsName = VentNom.plural.replaceFirstChar { it.uppercase() })
            }
        },
    ) { pad ->
        if (msgs.isEmpty() && needsProvider) {
            // Primer ús en aquest dispositiu: sense cap clau, el primer torn
            // acabava en un 401. Abans d'escriure, connecta un proveïdor.
            // La mateixa portada que el xat buit (lluïssor i salutació gran), amb
            // l'únic pas que falta en un botó ple i centrat; abans era un enllaç
            // petit arraconat a l'esquerra.
            Column(
                Modifier.fillMaxSize().padding(pad).imePadding()
                    .verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Spacer(Modifier.height(96.dp))
                GregalMark(56.dp, alive = true)
                Spacer(Modifier.height(20.dp))
                OpeningGreeting(tr(lang, "app.setup.welcome"))
                Spacer(Modifier.height(12.dp))
                // Què cal fer, dit clar, i el botó porta directament a Models
                // (abans deia «Preferències» i t'havies de buscar la secció).
                Text(tr(lang, "app.setup.connectHelp"), color = Muted, style = GregalType.body, textAlign = TextAlign.Center)
                Spacer(Modifier.height(28.dp))
                Button(
                    onClick = { vm.openPreferences(PrefsPage.Models) }, shape = GregalShape.pill,
                    modifier = Modifier.heightIn(min = 52.dp).widthIn(min = 220.dp).testTag("setup-provider"),
                ) {
                    Icon(Icons.Rounded.Settings, null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(8.dp))
                    Text(tr(lang, "app.setup.connectModel"), style = GregalType.heading)
                }
            }
        } else if (msgs.isEmpty()) {
            val sessions by vm.sessions.collectAsState()
            val conn by vm.conn.collectAsState()
            LaunchedEffect(conn) { vm.loadSessions(quiet = true) }
            // Escrivint, les recents s'aparten (com a Vents): amb el teclat no hi cabrien.
            CodeOpening(
                lang, askGreeting(lang, java.util.Calendar.getInstance().get(java.util.Calendar.HOUR_OF_DAY), vm.usuari.collectAsState().value),
                if (composerFocused || input.isNotBlank()) emptyList() else sessions,
                project = st.cwd,
                onResume = { vm.resumeSession(it.name) },
                modifier = Modifier.fillMaxSize().padding(pad),
            ) { m -> composerArea(m.onGloballyPositioned { flip.from = it.boundsInRoot().bottom }) }
        } else {
            val (outer, inner) = chatListPadding(pad, frosted = frost != null)
            Box(Modifier.fillMaxSize().padding(outer).frostSource(frost)) {
                val rows = remember(msgs, lang) { chatRows(msgs, lang) }
                // A la tauleta les línies de tota l'amplada no es llegien: com a
                // l'escriptori, una columna centrada d'amplada de lectura.
                LazyColumn(
                    Modifier.fillMaxHeight().align(Alignment.TopCenter).widthIn(max = ChatMaxWidth)
                        .fillMaxWidth().padding(horizontal = 12.dp).testTag("chat-list"),
                    state = listState,
                    contentPadding = inner,
                ) {
                    items(
                        count = rows.size,
                        key = { ri -> when (val r = rows[ri]) { is UiRow.Day -> "d:" + r.label + ri; is UiRow.Msg -> r.msg.id } },
                        contentType = { ri -> when (val r = rows[ri]) { is UiRow.Day -> 0; is UiRow.Msg -> r.msg.kind.hashCode() } },
                    ) { ri ->
                        // La fila entra i creix amb la seva animació d'ítem: la
                        // resposta en directe creix suau i la resta no salta.
                        Box(Modifier.animateItem()) {
                        when (val r = rows[ri]) {
                            is UiRow.Day -> DayDivider(r.label)
                            is UiRow.Msg -> {
                                val m = r.msg
                                val index = r.index
                                when {
                                    m.kind == "work" && m.work != null -> WorkGroupCard(
                                        m.work, if (m.work.running) activity else null,
                                        if (m.work.running) statusLine else "", lang,
                                        onRetro = if (m.work.runId > 0) ({ vm.openRetro(m.work.runId) }) else null,
                                        onRetry = if (!m.work.running && m.work.failed) ({ vm.retryLastMainTurn() }) else null,
                                    )
                                    m.kind == "doc" && m.doc != null -> DocCard(m.doc, lang) { vm.openDoc(m.doc) }
                                    m.kind == "activity" -> {
                                        // Avisos sense torn (cua, comparació…): una targeta per tram.
                                        if (index == 0 || msgs[index - 1].kind != "activity") {
                                            val run = remember(msgs, index) { msgs.drop(index).takeWhile { it.kind == "activity" } }
                                            ActivityCluster(run, lang)
                                        }
                                    }
                                    else -> MsgRow(m, index, lang) { vm.notify(tr(lang, "app.chat.copied")) }
                                }
                            }
                        }
                        }
                    }
                    // La mateixa clau que el missatge en què es tancarà: en acabar no salta.
                    if (live.isNotEmpty() && msgs.none { it.id == liveId }) item(key = liveId, contentType = "live") {
                        Box(Modifier.animateItem()) { LiveAnswer(live, lang) }
                    }
                }
                if (follow.behind) {
                    Surface(
                        onClick = { flipScope.launch { follow.toEnd() } },
                        shape = CircleShape, color = SuperficieOpaca, shadowElevation = 4.dp,
                        border = BorderStroke(1.dp, Line),
                        modifier = Modifier.align(Alignment.BottomCenter).padding(inner).padding(10.dp).size(44.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Icon(Icons.Rounded.KeyboardArrowDown, tr(lang, "app.chat.scrollBottom"), tint = Ink)
                        }
                    }
                }
            }
        }
    }

    if (previewOpen) preview?.let { p ->
        val conn by vm.conn.collectAsState()
        PreviewSheet(p, conn, lang, published.site,
            onPublish = { if (published.site == null) vm.publishPreview() else vm.showPublished(true) }) { vm.showPreview(false) }
    }
    if (published.dialog) {
        val conn by vm.conn.collectAsState()
        PublishDialog(published, conn, lang, onRepublish = { vm.publishPreview() },
            onUnpublish = { vm.unpublishPreview() }, onClose = { vm.showPublished(false) })
    }

    approve?.let { a ->
        val summary = remember(a.key, a.args, lang) { toolSummary(a.name, a.args, lang) }
        val pretty = remember(a.key, a.args, lang) { prettyArgs(a.args, lang) }
        AlertDialog(
            onDismissRequest = {},
            title = { Text("🔐 ${toolTitle(a.name, lang)}") },
            text = {
                Column(Modifier.verticalScroll(rememberScrollState())) {
                    Text(summary, color = Ink, fontSize = GregalSize.body)
                    if (a.reason.isNotBlank()) Text(a.reason, color = Muted, fontSize = GregalSize.small)
                    Spacer(Modifier.height(8.dp))
                    Surface(
                        shape = RoundedCornerShape(10.dp), color = CodeDark,
                        modifier = Modifier.fillMaxWidth(),
                    ) {
                        Text(
                            pretty.take(800), color = Sand, fontSize = GregalSize.caption,
                            fontFamily = androidx.compose.ui.text.font.FontFamily.Monospace,
                            modifier = Modifier.padding(10.dp),
                        )
                    }
                }
            },
            // Tres botons apilats a tota l'amplada: amb el text en català no
            // hi cabien en una fila i «Denega» quedava sol a sota.
            confirmButton = {
                Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(onClick = {
                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                        vm.answerApprove(true)
                    }, modifier = Modifier.fillMaxWidth().height(48.dp)) { Text(tr(lang, "btn.allow")) }
                    // Només si el servidor ho deixa recordar: una pregunta forçada
                    // (publicar, el navegador) tornaria a sortir igualment.
                    if (a.canRemember) FilledTonalButton(onClick = {
                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                        vm.answerApprove(true, remember = true)
                    }, modifier = Modifier.fillMaxWidth().height(48.dp).testTag("approve-always")) { Text(tr(lang, "app.approve.always")) }
                    OutlinedButton(onClick = {
                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                        vm.answerApprove(false)
                    }, modifier = Modifier.fillMaxWidth().height(48.dp)) { Text(tr(lang, "btn.deny"), color = Red) }
                }
            },
        )
    }

    // Pregunta de l'agent (`question_request`): la web i el TUI l'esperen i
    // el mòbil ni la veia — el torn es quedava 120 s aturat sense dir res.
    question?.let { q -> QuestionSheet(lang, q) { ans -> vm.answerQuestion(q.key, ans) } }

    if (showPerm) {
        PermissionDialog(st, lang, onPick = { vm.pickPermission(it); showPerm = false },
            onClose = { showPerm = false }, readOnly = true)
    }

    if (showRewind) {
        AlertDialog(
            onDismissRequest = { vm.closeRewind() },
            title = { Text(tr(lang, "rewind.title")) },
            text = {
                Column(Modifier.verticalScroll(rememberScrollState())) {
                    Text(tr(lang, "app.chat.rewindDescription"),
                        color = Muted, fontSize = GregalSize.small)
                    Spacer(Modifier.height(8.dp))
                    if (checkpoints.isEmpty()) {
                        Text(tr(lang, "app.chat.rewindEmpty"), color = Ink, fontSize = GregalSize.body)
                    } else {
                        checkpoints.forEach { c ->
                            TextButton(onClick = { vm.rewindTo(c.seq) }) {
                                Text("#${c.seq} ${c.op} ${c.path}", color = Sea, fontSize = GregalSize.body)
                            }
                        }
                    }
                }
            },
            confirmButton = {
                if (checkpoints.isNotEmpty()) {
                    Button(onClick = { vm.rewindAll() }) { Text(tr(lang, "rewind.all")) }
                }
            },
            dismissButton = {
                TextButton(onClick = { vm.closeRewind() }) { Text(tr(lang, "btn.close")) }
            },
        )
    }

    if (showGithub) {
        val actions = if (ghTool == "gh_issue") listOf(
            "list" to tr(lang, "app.chat.githubList"), "view" to tr(lang, "app.chat.githubView"))
        else listOf("list" to tr(lang, "app.chat.githubList"), "view" to tr(lang, "app.chat.githubView"),
            "diff" to tr(lang, "app.chat.githubDiff"), "checks" to tr(lang, "app.chat.githubChecks"))
        LaunchedEffect(ghTool) { if (actions.none { it.first == ghAction }) ghAction = "list" }
        val gh by vm.github.collectAsState()
        AlertDialog(
            onDismissRequest = { vm.tancaGithub() },
            title = { Text(tr(lang, "app.chat.githubTitle")) },
            text = {
                Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(7.dp)) {
                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        TextButton(onClick = { ghTool = "gh_issue" }) { Text(if (ghTool == "gh_issue") "● Issue" else "Issue", color = Sea) }
                        TextButton(onClick = { ghTool = "gh_pr" }) { Text(if (ghTool == "gh_pr") "● PR" else "PR", color = Sea) }
                    }
                    // FlowRow: amb quatre accions (PR) la quarta no hi cabia i
                    // quedava una píndola buida i aixafada a la dreta.
                    @OptIn(androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
                    androidx.compose.foundation.layout.FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                        verticalArrangement = Arrangement.spacedBy(2.dp),
                    ) {
                        actions.forEach { (value, label) ->
                            OutlinedButton(onClick = { ghAction = value }) { Text(if (ghAction == value) "✓ $label" else label, maxLines = 1) }
                        }
                    }
                    OutlinedTextField(ghNumber, { ghNumber = it }, label = { Text(tr(lang, "app.chat.githubNumber")) }, singleLine = true)
                    OutlinedTextField(ghQuery, { ghQuery = it }, label = { Text(tr(lang, "app.chat.githubSearch")) }, singleLine = true)
                    OutlinedTextField(ghRepo, { ghRepo = it }, label = { Text(tr(lang, "app.chat.githubRepo")) }, singleLine = true)
                    if (gh.error.isNotBlank()) Text("⚠️ ${gh.error}", color = Red, fontSize = GregalSize.caption)
                    if (gh.output.isNotBlank()) Text(gh.output.take(5000), color = Ink, fontSize = GregalSize.label,
                        fontFamily = androidx.compose.ui.text.font.FontFamily.Monospace)
                }
            },
            confirmButton = {
                Button(onClick = { vm.github(ghTool, ghAction, ghNumber.toIntOrNull() ?: 0, ghQuery, ghRepo) }) {
                    Text(tr(lang, "app.chat.githubRun"))
                }
            },
            dismissButton = { TextButton(onClick = { vm.tancaGithub() }) { Text(tr(lang, "btn.close")) } },
        )
    }

}

/** Avís de xarxa comprensible: sense stack traces ni IPs gegants al xat. */
@Composable
fun ConnectionNotice(text: String, lang: String, onRetry: () -> Unit) {
    Surface(shape = RoundedCornerShape(16.dp), color = Red.copy(alpha = 0.14f), modifier = Modifier.fillMaxWidth()) {
        Row(Modifier.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
            Text("!", color = Red, fontWeight = FontWeight.Bold, fontSize = GregalSize.large)
            Spacer(Modifier.width(8.dp))
            Text(text, color = Ink, modifier = Modifier.weight(1f), fontSize = GregalSize.body)
            TextButton(onClick = onRetry) { Text(tr(lang, "app.chat.retry"), color = Sea) }
        }
    }
}

/** El mínim de contrasenya del servidor (minPasswordLen a server_accounts.go). */
const val MIN_PASSWORD = 8

/** Entra / Invitació / Clau: les tres maneres de connectar amb un servidor. */
@Composable
fun PairModeTabs(lang: String, mode: String, onMode: (String) -> Unit) {
    Surface(shape = RoundedCornerShape(16.dp), color = CodeDark, modifier = Modifier.fillMaxWidth()) {
        Row(Modifier.padding(4.dp)) {
            listOf("login" to "app.pair.tabLogin", "invite" to "app.pair.tabInvite", "key" to "app.pair.tabKey").forEach { (m, k) ->
                val on = m == mode
                Surface(shape = RoundedCornerShape(12.dp), color = if (on) SeaSoft(0.22f) else androidx.compose.ui.graphics.Color.Transparent,
                    modifier = Modifier.weight(1f).clickable { onMode(m) }) {
                    Text(tr(lang, k), color = if (on) Ink else Muted, fontSize = GregalSize.body, fontWeight = if (on) FontWeight.SemiBold else FontWeight.Normal,
                        textAlign = TextAlign.Center, modifier = Modifier.padding(vertical = 10.dp))
                }
            }
        }
    }
}

@Composable
fun PairButton(label: String, primary: Boolean, enabled: Boolean, busy: Boolean = false, onClick: () -> Unit) {
    val content: @Composable () -> Unit = {
        if (busy) LinearProgressIndicator(Modifier.width(48.dp), color = Sea, trackColor = Line)
        else Text(label, fontSize = GregalSize.large)
    }
    if (primary) Button(onClick = onClick, enabled = enabled, shape = RoundedCornerShape(14.dp),
        modifier = Modifier.fillMaxWidth().height(52.dp)) { content() }
    else OutlinedButton(onClick = onClick, enabled = enabled, shape = RoundedCornerShape(14.dp),
        modifier = Modifier.fillMaxWidth().height(52.dp)) { content() }
}

@Composable
fun AgentBusyStrip(lang: String) {
    Surface(color = CodeDark, shape = RoundedCornerShape(14.dp),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 2.dp)) {
        Text(tr(lang, "app.chat.busyNotice"),
            color = Sea, fontSize = GregalSize.small, textAlign = TextAlign.Center,
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 7.dp))
    }
}

@Composable
fun ModeBadge(mode: String, modifier: Modifier = Modifier, lang: String = "ca") {
    val label = tr(lang, when (mode) {
        "chat", "inspect" -> "app.modeBadgeChat"
        "plan" -> "app.modeBadgePlan"
        "goal" -> "app.modeBadgeGoal"
        else -> "app.modeBadgeCode"
    })
    Surface(shape = RoundedCornerShape(10.dp), color = CodeDark, modifier = modifier) {
        Text(label, color = Sea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
            modifier = Modifier.padding(horizontal = 8.dp, vertical = 6.dp))
    }
}

private fun composerHint(mode: String, lang: String): String = when (mode) {
    "chat" -> tr(lang, "composer.ph.chat")
    "plan" -> tr(lang, "app.chat.composerPlan")
    "inspect" -> tr(lang, "app.chat.composerInspect")
    "goal" -> tr(lang, "app.chat.composerGoal")
    else -> tr(lang, "app.chat.composerCode")
}


/** Files del xat: divisors de dia i missatges (índex estable per animar). */
sealed interface UiRow {
    data class Day(val label: String) : UiRow
    data class Msg(val msg: ChatMsg, val index: Int) : UiRow
}

/** Agrupa missatges amb divisors de dia (pur, testeable). */
fun chatRows(msgs: List<ChatMsg>, lang: String = "ca"): List<UiRow> {
    val out = mutableListOf<UiRow>()
    msgs.forEachIndexed { i, m ->
        val k = dayKey(m.at)
        // Els missatges recuperats del servidor no porten hora (-1): no
        // posem cap divisor entre ells i el primer missatge amb hora.
        val prev = if (i > 0) dayKey(msgs[i - 1].at) else -2
        if (k >= 0 && (i == 0 || (prev >= 0 && prev != k))) {
            val label = dayLabel(m.at, lang = lang)
            if (label.isNotEmpty()) out += UiRow.Day(label)
        }
        out += UiRow.Msg(m, i)
    }
    return out
}

/** Divisor de dia centrat amb filets. */
@Composable
fun DayDivider(label: String) {
    Row(Modifier.fillMaxWidth().padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically) {
        HorizontalDivider(Modifier.weight(1f), color = Muted.copy(alpha = 0.35f))
        Surface(color = CodeDark, shape = RoundedCornerShape(10.dp),
            modifier = Modifier.padding(horizontal = 8.dp)) {
            Text(label, color = Muted, fontSize = GregalSize.label,
                modifier = Modifier.padding(horizontal = 10.dp, vertical = 3.dp))
        }
        HorizontalDivider(Modifier.weight(1f), color = Muted.copy(alpha = 0.35f))
    }
}

/** Punt viu que respira per a l'agent actiu. */
@Composable
fun PulseDot() {
    val t = rememberInfiniteTransition(label = "pols")
    val a by t.animateFloat(
        initialValue = 1f, targetValue = 0.25f,
        animationSpec = infiniteRepeatable(tween(900)), label = "alfa",
    )
    Box(Modifier.size(10.dp).background(Sea.copy(alpha = a), CircleShape))
}

@Composable
fun AssistantResponse(text: String, lang: String = "ca", streaming: Boolean = false) {
    val codeBg = CodeDark
    val sea = Sea
    // En directe el text es revela a paraules senceres i els blocs ja vistos no es refan.
    val shown = rememberLiveText(text, streaming)
    // Un bloc per paràgraf: el que ja s'ha vist no es refà mentre creix l'últim.
    val blocks = rememberLiveParagraphs(shown, streaming)
    Column(Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 6.dp)) {
        blocks.forEach { b ->
            when (b) {
                is Rich.Inline -> {
                    // Clau: el bloc (igualtat per contingut). Amb el text sencer a la
                    // clau, cada fragment del streaming refeia tots els paràgrafs.
                    val rich = remember(b) { renderSegs(b.segs, codeBg, link = sea) }
                    BodyText(rich)
                }
                is Rich.Code -> if (WebPreviewLogic.kind(b.lang, b.code).isNotEmpty()) CodePreviewBlock(WebPreviewLogic.kind(b.lang, b.code), b.code, lang) else CodeBlock(b.lang, b.code, lang)
                is Rich.Table -> key(b) { MdTable(b.headers, b.rows, lang) }
                is Rich.Result -> key(b) { GregalResultCard(b.spec, Sea) }
                is Rich.Chart -> key(b) { ChartBlock(b.spec, Sea, false) }
                is Rich.Card -> key(b) { RichCardBlock(b.card, Sea, lang) }
                is Rich.Image -> key(b) { MdImage(b.url, b.alt, Sea, lang) }
                is Rich.Keep -> {}
            }
        }
    }
}

/** Cos amb interlineat generós i enllaços clicables. */
@Composable
fun BodyText(t: AnnotatedString) {
    val uri = LocalUriHandler.current
    val linkCtx = androidx.compose.ui.platform.LocalContext.current
    ClickableText(
        t,
        style = MaterialTheme.typography.bodyLarge.copy(
            fontSize = GregalSize.large, lineHeight = 25.sp, color = Ink,
        ),
        onClick = { off ->
            t.getStringAnnotations("URL", off, off).firstOrNull()?.let {
                runCatching { uri.openUri(WebPreviewLogic.serverLink(it.item, WebPreviewLogic.serverBase(linkCtx))) }
            }
        },
    )
}

/** Bloc de codi amb capçalera de llenguatge i còpia. */
@Composable
fun CodeBlock(lang: String, code: String, uiLang: String = "ca") {
    // gregal-plot: el JSON de dades es renderitza com a gràfic natiu interactiu.
    val plot = remember(lang, code) { parsePlot(lang, code) }
    if (plot != null) {
        PlotCard(plot, uiLang)
        return
    }
    val clipboard = LocalClipboardManager.current
    Card(
        modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp),
        shape = RoundedCornerShape(12.dp),
        colors = CardDefaults.cardColors(containerColor = CodeDark),
    ) {
        Column {
            Row(
                Modifier.fillMaxWidth().padding(start = 12.dp, end = 4.dp, top = 2.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    lang.ifEmpty { tr(uiLang, "app.code.language") }, color = Muted, fontSize = GregalSize.caption,
                    fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f),
                )
                TextButton(onClick = { clipboard.setText(AnnotatedString(code)) }) {
                    Icon(Icons.Rounded.ContentCopy, tr(uiLang, "app.code.copy"), tint = Muted, modifier = Modifier.size(14.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(tr(uiLang, "app.code.copy"), color = Muted, fontSize = GregalSize.caption)
                }
            }
            // Cada línia sencera i el bloc es desplaça de costat: partides a
            // l'amplada del mòbil, les línies perdien el sagnat i el codi es
            // llegia com un paràgraf. La capçalera queda fora del desplaçament.
            Text(
                code.trimEnd(), color = Ink, fontFamily = androidx.compose.ui.text.font.FontFamily.Monospace,
                fontSize = GregalSize.small, lineHeight = 19.sp, softWrap = false,
                modifier = Modifier.horizontalScroll(rememberScrollState()).padding(start = 12.dp, end = 12.dp, bottom = 12.dp),
            )
        }
    }
}

/**
 * Taula markdown: capçalera sorra i files amb divisor. Amb dues columnes
 * omple l'amplada; amb més, cada columna té l'amplada que demana el seu
 * text (entre 84 i 210 dp) i la taula es desplaça de costat. Abans totes
 * les columnes s'encongien a parts iguals i, en un mòbil, una taula de
 * cinc columnes partia les paraules per la meitat («Zenbo / ok»).
 */
@Composable
fun MdTable(headers: List<String>, rows: List<List<String>>, lang: String = "ca") {
    val shown = rows.take(12)
    val widths = remember(headers, shown) { if (headers.size <= 2) null else tableColumnWidths(headers, shown) }
    Card(
        modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp),
        shape = RoundedCornerShape(12.dp),
        colors = CardDefaults.cardColors(containerColor = CodeDark),
    ) {
        val body = @Composable {
            Column(Modifier.padding(horizontal = 10.dp, vertical = 8.dp)) {
                TableRow(headers, header = true, widths = widths)
                HorizontalDivider(color = Muted.copy(alpha = 0.4f), modifier = Modifier.padding(vertical = 4.dp)
                    .then(if (widths != null) Modifier.width(widths.sum().dp) else Modifier))
                shown.forEach { TableRow(it, header = false, widths = widths) }
                if (rows.size > 12) {
                    Text(tr(lang, "app.table.moreFiles", rows.size - 12), color = Muted, fontSize = GregalSize.caption,
                        modifier = Modifier.padding(4.dp))
                }
            }
        }
        if (widths == null) body() else {
            // Es desplaça en horitzontal; un degradat a la dreta diu que n'hi ha més (abans semblava tallada).
            val sc = rememberScrollState()
            Box(Modifier.height(IntrinsicSize.Min)) {
                Box(Modifier.horizontalScroll(sc)) { body() }
                if (sc.canScrollForward) Box(Modifier.align(Alignment.CenterEnd).fillMaxHeight().width(32.dp)
                    .background(androidx.compose.ui.graphics.Brush.horizontalGradient(listOf(CodeDark.copy(alpha = 0f), CodeDark))))
            }
        }
    }
}

/**
 * Amplada en dp de cada columna segons el text més llarg: com a mínim la
 * paraula més llarga (perquè no es parteixi) i com a màxim 210 dp (el
 * text llarg baixa de línia dins la cel·la).
 */
fun tableColumnWidths(headers: List<String>, rows: List<List<String>>): List<Int> =
    headers.indices.map { i ->
        val cells = listOf(headers[i]) + rows.mapNotNull { it.getOrNull(i) }
        val plain = cells.map { it.replace(Regex("""\[([^\]]*)]\([^)]*\)"""), "$1").replace(Regex("[*_`]"), "") }
        val longest = plain.maxOf { it.length }
        val word = plain.flatMap { it.split(' ', '/', '-') }.maxOfOrNull { it.length } ?: 0
        (maxOf(word, minOf(longest, 26)) * 8 + 16).coerceIn(84, 210)
    }

@Composable
private fun TableRow(cells: List<String>, header: Boolean, widths: List<Int>? = null) {
    val codeBg = CodeDark
    val sea = Sea
    Row(if (widths == null) Modifier.fillMaxWidth() else Modifier) {
        cells.forEachIndexed { i, c ->
            val rich = remember(c) { renderSegs(parseInline(c), codeBg, link = sea) }
            val w = widths?.getOrNull(i)
            Text(
                rich,
                modifier = (if (w == null) Modifier.weight(1f) else Modifier.width(w.dp)).padding(4.dp),
                fontWeight = if (header) FontWeight.Bold else FontWeight.Normal,
                color = if (header) Sand else Ink,
                fontSize = GregalSize.small,
            )
        }
    }
}

/**
 * Col·lapsa traces internes (eines, resultats, verificació i reasoning).
 * La resposta normal no es barreja amb aquests passos i continua visible.
 */
@Composable
fun ActivityCluster(steps: List<ChatMsg>, lang: String = "ca") {
    var expanded by remember(steps.firstOrNull()?.text, steps.size) { mutableStateOf(false) }
    val calls = steps.count { it.text.startsWith("🔧") }
    val blocked = steps.count { it.text.startsWith("⛔️") }
    val title = when {
        blocked == 1 -> tr(lang, "app.activity.blockedOne")
        blocked > 1 -> tr(lang, "app.activity.blocked", blocked)
        calls == 1 -> tr(lang, "app.activity.toolsOne")
        calls > 1 -> tr(lang, "app.activity.tools", calls)
        steps.size == 1 -> tr(lang, "app.activity.stepsOne")
        else -> tr(lang, "app.activity.steps", steps.size)
    }
    Card(
        onClick = { expanded = !expanded },
        modifier = Modifier.fillMaxWidth().padding(horizontal = 4.dp, vertical = 5.dp),
        colors = CardDefaults.cardColors(containerColor = CodeDark),
    ) {
        Column(Modifier.padding(horizontal = 12.dp, vertical = 10.dp)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(if (expanded) "⌃" else "⌄", color = Sea, fontSize = GregalSize.large)
                Spacer(Modifier.width(8.dp))
                Text(title, color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.Medium,
                    modifier = Modifier.weight(1f))
                Text(tr(lang, if (expanded) "app.activity.hide" else "app.activity.show"), color = Sea, fontSize = GregalSize.caption)
            }
            if (expanded) {
                Spacer(Modifier.height(8.dp))
                steps.forEach { step ->
                    Text(step.text.take(900), color = Ink, fontSize = GregalSize.small,
                        modifier = Modifier.padding(start = 24.dp, bottom = 7.dp))
                }
            }
        }
    }
}

/** Estat buit amb marca marina (sessions, objectius). */
@Composable
fun EmptyBoard(
    icon: androidx.compose.ui.graphics.vector.ImageVector, title: String, subtitle: String,
    actionLabel: String? = null, onAction: (() -> Unit)? = null,
) = EmptyState(icon, title, subtitle, actionLabel = actionLabel, onAction = onAction)

/** Píndola del projecte (carpeta · branca): que sempre quedi clar on treballa. */
@Composable
fun ProjectPill(project: String, branch: String) {
    Surface(shape = RoundedCornerShape(50), color = CodeDark) {
        Row(Modifier.padding(horizontal = 12.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.FolderOpen, null, tint = Sand, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(6.dp))
            Text(project, color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.Medium, maxLines = 1)
            if (branch.isNotBlank()) {
                Spacer(Modifier.width(8.dp))
                Icon(Icons.Rounded.ForkRight, null, tint = Muted, modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(2.dp))
                Text(branch, color = Muted, fontSize = GregalSize.caption, maxLines = 1)
            }
        }
    }
}

@Composable
fun EmptyBoardText(mark: String, title: String, subtitle: String) {
    Column(Modifier.fillMaxWidth().padding(vertical = 48.dp, horizontal = 32.dp),
        horizontalAlignment = Alignment.CenterHorizontally) {
        Text(mark, fontSize = 44.sp, color = Sea.copy(alpha = 0.7f))
        Spacer(Modifier.height(8.dp))
        Text(title, color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold)
        Text(subtitle, color = Muted, fontSize = GregalSize.small, textAlign = TextAlign.Center,
            modifier = Modifier.padding(top = 4.dp))
    }
}

/**
 * Bombolla d'usuari a la dreta; l'assistent en text lliure, sense insígnia ni
 * hora (estil ChatGPT). Per copiar qualsevol resposta, es manté premut.
 */
@Composable
fun MsgRow(m: ChatMsg, stable: Int, lang: String = "ca", onCopyNotice: () -> Unit = {}) {
    val clipboard = LocalClipboardManager.current
    when {
        m.role == "user" -> Row(Modifier.fillMaxWidth().padding(vertical = 4.dp),
            horizontalArrangement = Arrangement.End) {
            // La mateixa bombolla que als Vents: un vel de tinta (l'accent queda
            // per a l'acció), la forma, l'ample i el cos del fil comuns.
            Surface(
                shape = GregalShape.bubble,
                color = userBubbleColor(LocalPal.current),
                modifier = Modifier.fillMaxWidth(GregalChat.userWidth).wrapContentWidth(Alignment.End).testTag("user-bubble"),
            ) {
                Column(Modifier.padding(horizontal = GregalChat.bubblePadH, vertical = GregalChat.bubblePadV)) {
                    Text(m.text, color = Ink, style = GregalType.chatBody)
                }
            }
        }
        m.kind == "activity" -> Text(
            m.text, Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 3.dp),
            color = Muted, fontSize = GregalSize.body, fontStyle = FontStyle.Italic,
        )
        m.kind == "error" -> Text(
            m.text, Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 3.dp),
            color = if (LocalPal.current.dark) Red else LightPal.red, fontSize = GregalSize.body,
        )
        // L'animació corre un sol cop per missatge nou (clau = posició):
        // el streaming actualitza el text al mateix índex sense rellançar-la.
        else -> {
            val vis = remember(stable) {
                MutableTransitionState(false).apply { targetState = true }
            }
            Column(Modifier.fillMaxWidth()) {
                AnimatedVisibility(
                    visibleState = vis,
                    enter = fadeIn() + slideInVertically { it / 4 },
                ) {
                    Row(Modifier.fillMaxWidth()) {
                        // Sense insígnia de l'agent: en un xat 1:1 el text ja
                        // se sap de qui és (com ChatGPT). El que hi havia era
                        // un requadre ≋ a cada resposta.
                        Box(
                            Modifier.fillMaxWidth().pointerInput(m.text, m.at) {
                                detectTapGestures(onLongPress = {
                                    clipboard.setText(AnnotatedString(m.text))
                                    onCopyNotice()
                                })
                            }
                        ) { AssistantResponse(m.text, lang) }
                    }
                }
                // Enllaços del missatge com a pastilles per copiar d'un toc
                // (tocar l'enllaç del text l'obre; això el copia).
                MessageLinks(lang, m.text, readableLink(Sea, LocalPal.current.dark), onCopied = onCopyNotice)
            }
        }
    }
}

/** Desplegable de model/rol/mode sota el títol. */
@Composable
fun ModelMenu(
    vm: GregalViewModel,
    st: ServerState,
    expanded: Boolean,
    onClose: () -> Unit,
    onPlan: (() -> Unit)? = null,
    onParallel: (() -> Unit)? = null,
    potEines: Boolean = false,
) {
    val lang by vm.idioma.collectAsState()
    val models by vm.models.collectAsState()
    val providers by vm.providers.collectAsState()
    val meta by vm.modelMeta.collectAsState()
    LaunchedEffect(expanded) { if (expanded) { vm.loadProviders(); vm.loadModels() } }
    DropdownMenu(expanded = expanded, onDismissRequest = onClose) {
        ModelPickerContent(lang, providers, models, st,
            onSelect = { vm.setModel(it); onClose() },
            onSettings = { onClose(); vm.go(Screen.Prefs) }, meta = meta)
        MenuDivider()
        if (st.thinkOptions.isNotEmpty()) {
            MenuLabel(tr(lang, "app.think.title"))
            val shown = st.think.ifEmpty { "default" }
            st.thinkOptions.forEach { level ->
                DropdownMenuItem(
                    text = { Column {
                        Text(tr(lang, "app.think.$level"), fontSize = GregalSize.body)
                        Text(tr(lang, "app.think.help.$level"), color = Muted, fontSize = GregalSize.label)
                    } },
                    trailingIcon = { if (shown == level) Icon(Icons.Rounded.Check, null, tint = Sea) },
                    onClick = { vm.setThink(level); onClose() })
            }
            MenuDivider()
        }
        st.roles.forEach { role ->
            DropdownMenuItem(text = { Text(roleLabel(role, lang)) },
                trailingIcon = { if (st.currentRole == role) Icon(Icons.Rounded.Check, null, tint = Sea) },
                onClick = { vm.setRole(role); onClose() })
        }
        if (onPlan != null) DropdownMenuItem(
            text = { Text(tr(lang, "app.menu.plan")) }, enabled = potEines,
            onClick = { onPlan(); onClose() })
        if (onParallel != null) DropdownMenuItem(
            text = { Text(tr(lang, "app.menu.compare")) }, enabled = potEines,
            onClick = { onParallel(); onClose() })
        DropdownMenuItem(text = { Text(tr(lang, "app.menu.refresh"), color = Sea) },
            onClick = { vm.refresh(); vm.loadProviders(); vm.loadModels() })
    }
}

/**
 * El xat de Codi buit: la salutació, la lluïssor i el compositor i, a sota,
 * les cinc converses més noves com a la portada de Vents. El model i el projecte ja
 * són a la capçalera.
 */
@Composable
internal fun CodeOpening(
    lang: String,
    greeting: String,
    recents: List<SessionInfo>,
    onResume: (SessionInfo) -> Unit,
    modifier: Modifier = Modifier,
    /** La carpeta del projecte obert: només s'hi ensenyen les seves converses. */
    project: String = "",
    nowMs: Long = System.currentTimeMillis(),
    composer: @Composable (Modifier) -> Unit,
) {
    val mine = recents.filter { !it.missing && sameProject(it.workspace, project) }.take(5)
    Box(modifier.testTag("chat-opening")) {
        BoxWithConstraints(Modifier.fillMaxSize().imePadding()) {
            // Una mica per damunt del centre, com a l'escriptori (abans, pesos
            // 0,8 i 1,2); desplaçable perquè en horitzontal les recents no hi caben.
            Column(
                Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).heightIn(min = maxHeight),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.aligned(BiasAlignment.Vertical(-0.2f)),
            ) {
                OpeningGreeting(greeting)
                Spacer(Modifier.height(24.dp))
                composer(Modifier.fillMaxWidth().widthIn(max = ChatMaxWidth))
                if (mine.isNotEmpty()) {
                    Spacer(Modifier.height(28.dp))
                    Box(Modifier.widthIn(max = ChatMaxWidth).padding(horizontal = 16.dp)) {
                        StartRecents(lang) {
                            mine.forEach { s -> RecentRow(drawerSessionTitle(s, lang), threadWhen(s.at, lang, nowMs), onClick = { onResume(s) }) }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Si una conversa és del projecte obert. Les desades abans que el servidor
 * en recordés la carpeta (buida) i un projecte encara desconegut hi compten:
 * amagar-les les faria desaparèixer de la portada sense motiu.
 */
internal fun sameProject(workspace: String, project: String): Boolean {
    fun norm(p: String) = p.trim().trimEnd('/', '\\')
    val w = norm(workspace); val p = norm(project)
    // Una carpeta de Windows no distingeix majúscules (com runs.WorkspaceKey al servidor).
    return w.isEmpty() || p.isEmpty() || w.equals(p, ignoreCase = '\\' in w || '\\' in p)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SessionsScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val sessions by vm.sessions.collectAsState()
    val active by vm.active.collectAsState()
    var filtre by remember { mutableStateOf("") }
    var confirma by remember { mutableStateOf<String?>(null) }
    val loading by vm.loading.collectAsState()
    val carregant = "sessions" in loading
    LaunchedEffect(Unit) { vm.loadSessions() }
    // L'agent actiu es refresca cada 3 s, però només amb la pantalla visible
    // (RESUMED): en segon pla abans seguia trucant el servidor sense fi.
    val lifecycleOwner = LocalLifecycleOwner.current
    LaunchedEffect(lifecycleOwner) {
        lifecycleOwner.repeatOnLifecycle(Lifecycle.State.RESUMED) {
            while (true) {
                delay(3000)
                vm.loadActive()
            }
        }
    }
    // La mateixa forma que la barra lateral web (sidebarTree a convs.js):
    // projectes plegables a dalt, subsessions sota la mare i, a sota, les
    // converses sense projecte, fixades i per dates. Cada una en un sol lloc.
    val ctx = LocalContext.current
    val folds = remember { SessionFolds(ctx.getSharedPreferences(SessionFolds.PREFS, android.content.Context.MODE_PRIVATE)) }
    var showAll by remember { mutableStateOf(emptySet<String>()) }
    val current = sessions.firstOrNull { it.current }
    val currentProject = current?.let(::projectOf).orEmpty()
    // El projecte que s'obre sol: el d'ara o, sense cap conversa oberta, el primer.
    val openProject = remember(sessions) { defaultOpenProject(sessionTree(sessions), current) }
    LaunchedEffect(sessions, current?.name) {
        folds.keepCurrentOpen(openProject)
        folds.reveal(sessions, current?.name.orEmpty())
    }
    val searching = filtre.isNotBlank()
    val tree = remember(sessions, filtre) { sessionTree(sessions, filtre) }
    // Llegeix els desplegats (estat de Compose): plegar o desplegar torna a pintar.
    val rows = sessionRows(tree, currentProject, { folds.projectOpen(it, openProject) }, folds::groupOpen, searching, showAll)
    GregalBg {
        Scaffold(
            containerColor = Color.Transparent,
            topBar = { GregalTopBar(tr(lang, "nav.convs"), lang, onMenu = onMenu, actions = {
                RefreshAction(lang, carregant) { vm.loadSessions() }
                IconButton(onClick = { vm.codeInVents() }) {
                    Icon(Icons.Rounded.Add, tr(lang, "nav.new"), tint = Sea)
                }
            }) },
            snackbarHost = { NoticeHost(vm) },
        ) { pad ->
            val winds by vm.winds.collectAsState()
            LazyColumn(Modifier.fillMaxSize().padding(pad).pullToRefresh(carregant) { vm.loadSessions() },
                contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 4.dp, bottom = 104.dp)) {
                active?.let { run ->
                    item { ActiveAgentCard(run, lang) }
                    item { Spacer(Modifier.height(12.dp)) }
                }
                if (sessions.isNotEmpty()) item {
                    OutlinedTextField(filtre, { filtre = it }, Modifier.fillMaxWidth(),
                        placeholder = { Text(tr(lang, "app.sess.search"), color = Faint) }, singleLine = true,
                        leadingIcon = { Icon(Icons.Rounded.Search, null, tint = Muted) },
                        shape = RoundedCornerShape(14.dp),
                        colors = OutlinedTextFieldDefaults.colors(
                            focusedContainerColor = Superficie, unfocusedContainerColor = Superficie,
                            unfocusedBorderColor = Color.Transparent, focusedBorderColor = Sea.copy(alpha = 0.6f),
                        ))
                    Spacer(Modifier.height(4.dp))
                }
                if (sessions.isEmpty() && active == null && carregant) item { LoadingBoard(lang) }
                else if (rows.isEmpty() && active == null) item {
                    EmptyBoard(Icons.Rounded.Forum, tr(lang, "app.sess.empty"), "")
                }
                items(rows, key = { it.key }) { row ->
                    when (row) {
                        is SessionRow.Header -> SessionHeaderRow(row, lang)
                        is SessionRow.Project -> SessionProjectRow(row, lang) { folds.toggleProject(row.project.key, openProject) }
                        is SessionRow.More -> SessionMoreRow(row, lang) {
                            showAll = if (row.target in showAll) showAll - row.target else showAll + row.target
                        }
                        is SessionRow.Conv -> {
                            val look = row.s.look()
                            val wind = if (look.kind == ConvKind.WIND) winds.firstOrNull { it.name == look.title } else null
                            SessionConvRow(row, lang, wind,
                                onOpen = { vm.resumeSession(row.s.name) },
                                onToggle = { folds.toggleGroup(row.s.name) },
                                onDelete = { confirma = row.s.name })
                        }
                    }
                }
            }
            confirma?.let { nom ->
                AlertDialog(
                    onDismissRequest = { confirma = null },
                    title = { Text(tr(lang, "app.sess.delete"), color = Ink) },
                    text = { Text(nom, color = Muted, fontSize = GregalSize.body) },
                    confirmButton = {
                        TextButton(onClick = { vm.deleteSession(nom); confirma = null }) {
                            Text(tr(lang, "app.sess.delete"), color = Sea)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { confirma = null }) { Text(tr(lang, "btn.close")) }
                    },
                )
            }
        }
    }
}

/** La feina que ocupa el worker: observable però no resumible mentre corre. */
@Composable
fun ActiveAgentCard(run: ActiveAgent, lang: String = "ca") {
    var expanded by remember(run.id) { mutableStateOf(false) }
    Card(
        onClick = { expanded = !expanded },
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(containerColor = BubbleDark),
    ) {
        Column(Modifier.padding(14.dp)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                PulseDot()
                Spacer(Modifier.width(8.dp))
                Text(tr(lang, "app.sess.activeTitle"), color = Ink, fontWeight = FontWeight.Bold,
                    modifier = Modifier.weight(1f))
                Text(tr(lang, if (expanded) "app.sess.hide" else "app.sess.show"), color = Sea, fontSize = GregalSize.caption)
            }
            val mode = tr(lang, when (run.mode) {
                "chat", "inspect" -> "app.modeLabelChat"
                "plan" -> "app.modeLabelPlan"
                "goal" -> "app.modeLabelGoal"
                else -> "app.modeLabelCode"
            })
            Text("${run.project} · ${run.role} · $mode", color = Sand, fontSize = GregalSize.caption,
                modifier = Modifier.padding(top = 4.dp))
            Text(stripMdForTitle(run.task).take(180), color = Ink, fontSize = GregalSize.body,
                modifier = Modifier.padding(top = 7.dp))
            Text(tr(lang, "app.sess.readOnlyRefresh"), color = Muted, fontSize = GregalSize.caption,
                modifier = Modifier.padding(top = 7.dp))
            if (expanded) {
                Spacer(Modifier.height(9.dp))
                if (run.events.isEmpty()) {
                    Text(tr(lang, "app.sess.noActivity"), color = Muted, fontSize = GregalSize.small)
                } else {
                    val codeBg = CodeDark
                    // Es repinta cada 3 s amb el sondeig: el markdown, només si canvia.
                    val rendered = remember(run.events, codeBg) {
                        run.events.map { renderMd(it.text.take(500), codeBg) }
                    }
                    run.events.forEachIndexed { i, event ->
                        Text(rendered[i], color = if (event.kind == "error") MaterialTheme.colorScheme.error else Ink,
                            fontSize = GregalSize.small, modifier = Modifier.padding(vertical = 3.dp))
                    }
                }
            } else if (run.events.isNotEmpty()) {
                Text(stripMdForTitle(run.events.last().text).take(110), color = Muted, fontSize = GregalSize.caption,
                    modifier = Modifier.padding(top = 8.dp))
            }
        }
    }
}

/** Desa bytes a Descàrregues via MediaStore (scoped storage, sense permisos). Torna missatge. */
fun saveToDownloads(ctx: android.content.Context, name: String, bytes: ByteArray, lang: String = "ca"): String =
    saveStreamToDownloads(ctx, name, lang) { it.write(bytes) }

/** Desa a Descàrregues escrivint a trossos (write rep el flux de sortida). */
fun saveStreamToDownloads(ctx: android.content.Context, name: String, lang: String = "ca", write: (java.io.OutputStream) -> Unit): String {
    // MediaStore.Downloads és d'Android 10; abans no hi ha aquesta via sense permisos.
    if (android.os.Build.VERSION.SDK_INT < android.os.Build.VERSION_CODES.Q) return tr(lang, "app.off.downloadCreateError")
    return try {
        val safe = if (name.isBlank()) "gregal-office" else name.substringAfterLast('/').take(120)
        val values = android.content.ContentValues().apply {
            put(android.provider.MediaStore.Downloads.DISPLAY_NAME, safe)
            put(android.provider.MediaStore.Downloads.MIME_TYPE, when {
                safe.endsWith(".docx", true) -> "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                safe.endsWith(".xlsx", true) -> "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                safe.endsWith(".pptx", true) -> "application/vnd.openxmlformats-officedocument.presentationml.presentation"
                safe.endsWith(".pdf", true) -> "application/pdf"
                safe.endsWith(".zip", true) -> "application/zip"
                safe.endsWith(".apk", true) -> "application/vnd.android.package-archive"
                else -> "application/octet-stream"
            })
            put(android.provider.MediaStore.Downloads.RELATIVE_PATH, android.os.Environment.DIRECTORY_DOWNLOADS)
        }
        val uri = ctx.contentResolver.insert(android.provider.MediaStore.Downloads.EXTERNAL_CONTENT_URI, values)
            ?: return tr(lang, "app.off.downloadCreateError")
        val out = ctx.contentResolver.openOutputStream(uri) ?: return tr(lang, "app.off.downloadCreateError")
        try {
            out.use(write)
        } catch (e: Exception) {
            // Baixada a mitges: que no quedi un fitxer trencat a Descàrregues.
            runCatching { ctx.contentResolver.delete(uri, null, null) }
            throw e
        }
        tr(lang, "app.off.downloadSaved", safe)
    } catch (e: Exception) { tr(lang, "app.off.downloadWriteError", e.message.orEmpty()) }
}

/**
 * Avis d'actualització: surt a l'arrencada quan el manifest publica una
 * versió més nova que la instal·lada (i no l'has silenciada). Es pot
 * actualitzar des d'aquí mateix — baixa, verifica sha256 i obre
 * l'instal·lador —, deixar-ho per a més tard o silenciar aquesta versió.
 */
@Composable
fun UpdateAvis(vm: GregalViewModel) {
    val lang by vm.idioma.collectAsState()
    val obert by vm.avisObert.collectAsState()
    val res by vm.update.collectAsState()
    val prog by vm.updateProg.collectAsState()
    val info = res?.takeIf { it.isAvailable }
    if (!obert || info == null) return
    // Una franja discreta a dalt, no un diàleg: obrir l'app és per parlar amb
    // Gregal, i un modal tapava la portada i bloquejava els tocs (també el menú).
    Box(Modifier.fillMaxSize().statusBarsPadding().padding(top = 56.dp, start = 12.dp, end = 12.dp), contentAlignment = Alignment.TopCenter) {
        Surface(shape = RoundedCornerShape(18.dp), color = Superficie, tonalElevation = 2.dp, shadowElevation = 6.dp,
            border = androidx.compose.foundation.BorderStroke(1.dp, Line), modifier = Modifier.fillMaxWidth().testTag("update-bar")) {
            Column(Modifier.padding(start = 14.dp, end = 4.dp, top = 8.dp, bottom = 8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text("Gregal ${info.latestVersion}", color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 1)
                        Text(info.changelog.ifBlank { tr(lang, "app.update.currentVersion", info.currentVersion) },
                            color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    if (prog < 0) {
                        TextButton(onClick = { vm.baixaIInstalla() }) { Text(tr(lang, "app.update.downloadInstall"), fontSize = GregalSize.small) }
                        IconButton(onClick = { vm.descartaAvis() }, modifier = Modifier.size(40.dp)) {
                            Icon(Icons.Rounded.Close, tr(lang, "app.update.later"), tint = Muted, modifier = Modifier.size(18.dp))
                        }
                    }
                }
                if (prog >= 0) {
                    Spacer(Modifier.height(6.dp))
                    LinearProgressIndicator(progress = { prog / 100f }, modifier = Modifier.fillMaxWidth().padding(end = 10.dp), color = Sea, trackColor = Line)
                    Text(tr(lang, "app.update.downloadProgress", prog), color = Muted, fontSize = GregalSize.label)
                }
            }
        }
    }
}
