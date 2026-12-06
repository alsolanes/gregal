package xyz.solanes.gregal

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.material.icons.rounded.Computer
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.rounded.Place
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

/**
 * Configuració: l'únic lloc per configurar l'app. Abans hi havia aquesta
 * pàgina, l'índex de Preferències a part i el servidor al peu del calaix (i a
 * la xapa de la portada). Ara: tu, l'app, l'agent, les connexions (comptes,
 * l'ordinador, a prop teu), el servidor i la guia. Cada fila obre el mateix
 * lloc que obria, i Enrere hi torna.
 */
@Composable
fun SettingsScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val conn by vm.conn.collectAsState()
    val admin by vm.isAdmin.collectAsState()
    val user by vm.usuari.collectAsState()
    val en = lang == "en"
    fun open(page: PrefsPage) = vm.openPreferences(page)
    Scaffold(containerColor = Color.Transparent, snackbarHost = { NoticeHost(vm) }, topBar = {
        GregalTopBar(tr(lang, "app.settings.title"), lang, onMenu = onMenu)
    }) { pad ->
        Column(Modifier.fillMaxSize().padding(pad).verticalScroll(rememberScrollState()).padding(bottom = 32.dp)) {
            UserAvatarRow(vm, lang) { open(PrefsPage.General) }
            PrefsSection(if (en) "Application" else "Aplicació")
            PrefsLink(PrefsPage.General, lang, if (en) "Language, notifications and updates" else "Idioma, avisos i actualitzacions", ::open)
            PrefsLink(PrefsPage.Appearance, lang, if (en) "Theme and personalisation" else "Tema i personalització", ::open)
            PrefsSection("Agent")
            PrefsLink(PrefsPage.Models, lang, if (en) "Current model and provider" else "Model actual i proveïdor", ::open)
            PrefsLink(PrefsPage.Permissions, lang, if (en) "Approvals and reviewer" else "Aprovacions i revisor", ::open)
            PrefsSection(if (en) "Connected to" else "Connectat amb")
            PrefsLink(PrefsPage.Connections, lang, if (en) "Accounts, calendar and email" else "Comptes, calendari i correu", ::open)
            SettingsRow(Icons.Rounded.Computer, tr(lang, "app.computer.name"), tr(lang, "app.settings.computerAbout"), onClick = { vm.openVentsPanel("computer") })
            SettingsRow(Icons.Rounded.Place, tr(lang, "app.local.title"), tr(lang, "app.settings.localAbout"),
                onClick = { vm.openVentsPanel("local"); vm.go(Screen.Automatitzacions) })
            // El servidor: on treballen, si respon (o la còpia del mòbil), canviar-lo i sortir.
            PrefsSection(if (en) "Server" else "Servidor")
            if (!conn.local) WhereStatus(vm, lang)
            SettingsRow(Icons.Rounded.Dns, tr(lang, "app.server.switch"),
                if (conn.local) tr(lang, "app.server.thisDevice") else "${conn.host}:${conn.port}", onClick = { vm.switchServer() })
            if (admin) PrefsLink(PrefsPage.Server, lang, if (en) "Server administration" else "Administració del servidor", ::open)
            if (vm.signedInWithAccount()) SettingsRow(Icons.AutoMirrored.Rounded.Logout, tr(lang, "app.server.signOut", user), onClick = { vm.signOut() })
            PrefsSection(if (en) "Help" else "Ajuda")
            SettingsRow(Icons.Rounded.AutoAwesome, guideIntro(lang).first, tr(lang, "app.settings.guideAbout"), onClick = { vm.openVentsPanel("guide") })
        }
    }
}
