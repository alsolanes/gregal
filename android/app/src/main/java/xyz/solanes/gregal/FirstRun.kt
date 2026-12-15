package xyz.solanes.gregal

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.rounded.PhoneAndroid
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp

@Composable
internal fun SetupPage(content: @Composable ColumnScope.() -> Unit) {
    GregalBg {
        Box(Modifier.fillMaxSize().imePadding(), contentAlignment = Alignment.Center) {
            Column(
                Modifier.widthIn(max = 480.dp).fillMaxWidth().verticalScroll(rememberScrollState()).padding(24.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(14.dp),
                content = content,
            )
        }
    }
}

@Composable
internal fun OriginWelcome(lang: String, starting: Boolean, onPhone: () -> Unit, onServer: () -> Unit) {
    val ca = lang == "ca"
    var tour by rememberSaveable { mutableStateOf(false) }
    if (tour) {
        FolkWelcome(lang) { tour = false }
        return
    }
    SetupPage {
        GregalMark(124.dp, Modifier.testTag("welcome-logo"), alive = windMotionEnabled())
        Text(if (ca) "Hola, soc en Gregal" else "Hi, I’m Gregal",
            style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold,
            textAlign = TextAlign.Center, color = Ink)
        Text(if (ca) "On vols començar?" else "Where would you like to start?",
            style = GregalType.body, color = Muted)
        Spacer(Modifier.height(2.dp))
        OriginCard("start-phone", Icons.Rounded.PhoneAndroid,
            if (ca) "Al mòbil" else "On this phone",
            if (ca) "Amb la teva clau d’API. No et cal cap ordinador."
            else "Use your API key. No computer needed.", !starting, onPhone)
        OriginCard("start-server", Icons.Rounded.Dns,
            if (ca) "Al meu servidor" else "On my server",
            if (ca) "Connecta el teu PC perquè continuï treballant quan tanquis l’app."
            else "Connect your PC so work continues when you close the app.", !starting, onServer)
        if (starting) {
            LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea, trackColor = Line)
            Text(tr(lang, "app.server.starting"), color = Muted)
        } else {
            TextButton(onClick = { tour = true }) {
                Text(if (ca) "Què puc fer amb Gregal?" else "What can Gregal do?", color = Sea)
            }
        }
    }
}

@Composable
private fun OriginCard(tag: String, icon: ImageVector, title: String, detail: String, enabled: Boolean, action: () -> Unit) {
    GlassCard(Modifier.fillMaxWidth(), radius = 22, hi = true) {
        Row(Modifier.fillMaxWidth().testTag(tag).clickable(enabled = enabled, role = Role.Button, onClick = action)
            .padding(18.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Surface(shape = CircleShape, color = SeaSoft(0.13f)) {
                Icon(icon, null, tint = Sea, modifier = Modifier.padding(12.dp).size(24.dp))
            }
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(title, style = GregalType.heading, color = Ink)
                Text(detail, style = GregalType.bodySmall, color = Muted)
            }
            Icon(Icons.Rounded.ChevronRight, null, tint = Muted)
        }
    }
}

@Composable
internal fun ModelWelcome(vm: GregalViewModel, lang: String, local: Boolean, onDone: () -> Unit) {
    val ca = lang == "ca"
    val busy by vm.providerSetupBusy.collectAsState()
    BackHandler { if (!busy) vm.switchServer() }
    SetupPage {
        GregalMark(52.dp, alive = windMotionEnabled())
        Text(if (local) {
            if (ca) "Gregal al mòbil" else "Gregal on this phone"
        } else tr(lang, "app.where.server"), style = MaterialTheme.typography.headlineSmall, color = Ink)
        Text(if (local) {
            if (ca) "L’historial es desa al mòbil. El proveïdor rep els missatges que envies al model."
            else "History stays on this phone. Your provider receives the messages sent to the model."
        } else {
            if (ca) "La clau d’API s’enviarà al servidor. Configura-la només si hi confies."
            else "Your API key will be sent to the server. Only set it up if you trust this server."
        }, color = Muted, textAlign = TextAlign.Center, style = GregalType.bodySmall)
        ProviderSetup(vm, onDone = onDone)
        TextButton(onClick = onDone, enabled = !busy) {
            Text(if (ca) "Configura-ho més tard" else "Set up later", color = Muted)
        }
    }
}

@Composable
internal fun ServerQuickStart(lang: String) {
    val ca = lang == "ca"
    var open by rememberSaveable { mutableStateOf(false) }
    GlassCard(Modifier.fillMaxWidth(), radius = 18) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(if (ca) "Connecta el teu ordinador" else "Connect your computer", style = GregalType.heading, color = Ink)
            Text(if (ca) "Obre Gregal Server al PC. Amb la càmera del mòbil, escaneja el QR o escriu les dades aquí."
                else "Open Gregal Server on your PC. Scan the QR code with your phone camera or enter the details below.",
                style = GregalType.bodySmall, color = Muted)
            TextButton(onClick = { open = !open }) {
                Text(if (open) (if (ca) "Amaga els passos" else "Hide steps")
                    else (if (ca) "Com l’instal·lo?" else "How do I install it?"), color = Sea)
            }
            if (open) {
                val steps = if (ca) listOf(
                    "Instal·la Gregal per a Windows des de github.com/alsolanes/gregal/releases.",
                    "Tanca Gregal i obre Gregal Server al menú Inici. Tria el número de la xarxa de casa.",
                    "Deixa la finestra oberta. Aquí, tria Clau i copia l’adreça, el port i la clau del servidor.",
                ) else listOf(
                    "Install Gregal for Windows from github.com/alsolanes/gregal/releases.",
                    "Quit Gregal and open Gregal Server from Start. Choose your home network number.",
                    "Keep the window open. Here, select Key and enter the server address, port and key.",
                )
                steps.forEachIndexed { index, step ->
                    Text("${index + 1}. $step", style = GregalType.bodySmall, color = Ink)
                }
                Text(if (ca) "La clau del servidor és diferent de la clau d’API del model."
                    else "The server key is separate from the model API key.", style = GregalType.caption, color = Sea)
            }
        }
    }
}
