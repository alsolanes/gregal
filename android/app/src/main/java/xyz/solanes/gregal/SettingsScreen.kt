package xyz.solanes.gregal

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.material.icons.rounded.WbSunny
import androidx.compose.material.icons.rounded.Palette
import androidx.compose.material.icons.rounded.Wallpaper
import androidx.compose.material.icons.rounded.Tune
import androidx.compose.material.icons.rounded.AdminPanelSettings
import androidx.compose.material.icons.rounded.Computer
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.material3.Text
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

/**
 * Configuració: l'únic lloc per configurar l'app, en una sola pàgina i sense
 * submenús (2026-12: abans hi havia Configuració i Preferències, i pàgines dins
 * de pàgines fins a tres nivells). Primer el compte i la connexió (on treballa
 * Gregal: aquest dispositiu o quin servidor); després els comptes connectats,
 * amb Google; Gregal (model i permisos); l'aparença; i l'app (idioma, avisos,
 * versió i administració). El que es tria d'un toc es tria aquí mateix; només
 * el que necessita espai (el model, la paleta, el fons del xat, la resta de
 * personalització) obre una pàgina, i Enrere hi torna.
 */
@Composable
fun SettingsScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val conn by vm.conn.collectAsState()
    val admin by vm.isAdmin.collectAsState()
    val user by vm.usuari.collectAsState()
    val st by vm.state.collectAsState()
    val tema by vm.tema.collectAsState()
    val temaApp by vm.temaApp.collectAsState()
    val chatLook by vm.chatLook.collectAsState()
    val idiomaChoice by vm.idiomaChoice.collectAsState()
    val offline by vm.offline.collectAsState()
    val en = lang == "en"
    fun t(k: String) = tr(lang, k)
    fun open(page: PrefsPage) = vm.openPreferences(page)
    Scaffold(containerColor = Color.Transparent, snackbarHost = { NoticeHost(vm) }, topBar = {
        GregalTopBar(t("app.settings.title"), lang, onMenu = onMenu)
    }) { pad ->
        Column(Modifier.fillMaxSize().padding(pad).verticalScroll(rememberScrollState()).padding(bottom = 32.dp).testTag("settings")) {
            // Primer qui ets i on treballes (com Configuració › Compte i connexió a la web):
            // aquest dispositiu o quin servidor, i canviar-lo o afegir-ne un des d'aquí.
            PrefsSection(t("app.settings.accountSection"))
            PlaceCard(conn, lang)
            if (!conn.local && offline) WhereStatus(vm, lang)
            SettingsRow(Icons.Rounded.Dns, t(if (conn.local) "app.server.add" else "app.server.switch"),
                if (conn.local) t("app.server.thisDevice") else "${conn.host}:${conn.port}", onClick = { vm.switchServer() })
            if (vm.signedInWithAccount()) SettingsRow(Icons.AutoMirrored.Rounded.Logout, tr(lang, "app.server.signOut", user), onClick = { vm.signOut() })
            UserAvatarRow(vm, lang, inset = 16.dp, size = 36.dp) { open(PrefsPage.General) }

            PrefsSection(t("app.settings.connected"))
            GoogleCard(conn, lang, onNoGoogle = { open(PrefsPage.CalendarMail) }, modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp),
                onConnectServer = { vm.switchServer() })
            OtherAccountsRow(conn, lang)
            SettingsRow(Icons.Rounded.Computer, t("app.computer.name"), t("app.settings.computerAbout"), onClick = { vm.openVentsPanel("computer") })
            SettingsRow(Icons.Rounded.WbSunny, PrefsPage.Briefing.title(lang), t("app.conn.briefHelp"), onClick = { open(PrefsPage.Briefing) })

            PrefsSection("Gregal")
            SettingsRow(Icons.Rounded.Palette, if (en) "Image model" else "Model d’imatges",
                if (en) "For the image studio" else "Per a l’Estudi d’imatge",
                onClick = { open(PrefsPage.Images) })
            SettingsRow(Icons.Rounded.AutoAwesome, t("app.prefs.model"),
                st.provider.ifBlank { "—" } + if (st.model.isNotBlank()) " · " + st.model else "", onClick = { open(PrefsPage.Models) })
            InlineChoice(t("app.perm.menu"), listOf("ask", "edits", "full").map { it to t("app.perm.${it}Short") },
                st.access.ifBlank { "edits" }, help = t("app.perm.${st.access.ifBlank { "edits" }}Help"), tag = "settings-perm") { vm.setAccess(it) }
            PreferenceSwitchRow(t("prefs.reviewer"), t("prefs.reviewer.help"), st.autoReview) { vm.setReviewer(it) }
            // Treballar sol (abans un interruptor al calaix, entre les pantalles): és una preferència.
            val auto by vm.windAutonomous.collectAsState()
            var confirmAuto by remember { mutableStateOf(false) }
            PreferenceSwitchRow("Gregal · " + t("app.autonomous.menu"), t("app.drawer.autonomousHelp"), "gregal" in auto) {
                if (it) confirmAuto = true else vm.setWindAutonomous("gregal", false)
            }
            if (confirmAuto) AutonomyConfirmDialog(lang, "Gregal",
                onConfirm = { confirmAuto = false; vm.setWindAutonomous("gregal", true) },
                onDismiss = { confirmAuto = false })

            PrefsSection(if (en) "Appearance" else "Aparença")
            InlineChoice(t("prefs.theme"), listOf("sistema" to t("prefs.theme.system"), "fosc" to t("prefs.theme.dark"), "clar" to t("prefs.theme.light")),
                tema, tag = "settings-theme") { vm.setTema(it) }
            SettingsRow(Icons.Rounded.Palette, PrefsPage.Palette.title(lang), t("prefs.tema." + temaApp), onClick = { open(PrefsPage.Palette) })
            SettingsRow(Icons.Rounded.Wallpaper, PrefsPage.Chats.title(lang), t("app.look.wallpaper.${chatLook.wallpaper}") + " · " + t("app.look.text.${chatLook.text}"), onClick = { open(PrefsPage.Chats) })
            SettingsRow(Icons.Rounded.Tune, PrefsPage.Appearance.title(lang), if (en) "Avatars, names and effects" else "Avatars, noms i efectes", onClick = { open(PrefsPage.Appearance) })

            PrefsSection("App")
            InlineChoice(t("prefs.lang"), listOf("system" to t("app.prefs.languageSystem"), "ca" to "Català", "en" to "English"),
                idiomaChoice, tag = "settings-lang") { vm.setIdioma(it) }
            PushStatusRow(conn, lang)
            Spacer(Modifier.height(4.dp))
            AppVersionBlock(vm, lang)

            // L'administració del servidor, com a la web: amb l'app, al final.
            if (admin) SettingsRow(Icons.Rounded.AdminPanelSettings, if (en) "Administration" else "Administració", if (en) "Invite people and server powers" else "Convida gent i poders del servidor", onClick = { open(PrefsPage.Server) })

            PrefsSection(if (en) "Help" else "Ajuda")
            SettingsRow(Icons.Rounded.AutoAwesome, guideIntro(lang).first, t("app.settings.guideAbout"), onClick = { vm.openVentsPanel("guide") })
        }
    }
}

/** Una tria d'un toc a Configuració: el títol, les pastilles i, a sota, què vol dir la triada. */
@Composable
private fun InlineChoice(title: String, options: List<Pair<String, String>>, selected: String, help: String? = null, tag: String, onSelect: (String) -> Unit) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 10.dp).testTag(tag)) {
        Text(title, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
        Spacer(Modifier.height(8.dp))
        ChoicePills(options, selected, onSelect)
        if (!help.isNullOrBlank()) {
            Spacer(Modifier.height(6.dp))
            Text(help, color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
        }
    }
}
