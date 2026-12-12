package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/**
 * «Treballa sol» d'un vent (POST /api/winds/chat{,/stream} amb autonomous:true):
 * la conversa amb aquest vent no demana permís per a cada pas, i el vent no fa
 * preguntes (tria i ho diu al final). Les portes dures del servidor (instal·lar,
 * esborrar fora del projecte, publicar en públic per primer cop, obrir un túnel,
 * les regles «Mai» i «Pregunta'm») continuen preguntant. Es desa per vent al
 * mòbil (Prefs.windAutonomous).
 */
object WindAutonomy {
    fun isOn(set: Set<String>, windId: String): Boolean = windId in set
    fun toggle(set: Set<String>, windId: String, on: Boolean): Set<String> = if (on) set + windId else set - windId
}

/** L'avís abans d'activar-ho: què fa, què continua preguntant i que es pot aturar sempre. */
@Composable
internal fun AutonomyConfirmDialog(lang: String, windName: String, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        icon = { Icon(Icons.Rounded.Bolt, null, tint = Sand) },
        title = { Text(tr(lang, "app.autonomous.title", windName)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(if (lang == "en") "For all chats with $windName on this connection, routine steps run without asking. You can turn this off at any time."
                    else "A tots els xats amb $windName en aquesta connexió, farà els passos habituals sense demanar permís. Ho pots desactivar quan vulguis.",
                    color = Ink, style = GregalType.body)
                Text(tr(lang, "app.autonomous.still"), color = Muted, style = GregalType.bodySmall)
                Text(tr(lang, "app.autonomous.cost"), color = Muted, style = GregalType.bodySmall)
            }
        },
        confirmButton = {
            Button(onClick = onConfirm, modifier = Modifier.testTag("autonomous-confirm")) { Text(tr(lang, "app.autonomous.on")) }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text(tr(lang, "app.photo.cancel")) } },
        modifier = Modifier.testTag("autonomous-dialog"),
    )
}

/**
 * Si la franja de «Treballa sol» va sobre el compositor (pur: testejable):
 * només amb un torn en marxa, quan «Atura» cal a la vista. Parat, el llamp de
 * la capçalera ja diu que treballa sol i el «…» del xat ho desactiva.
 */
internal fun autonomyStripShown(autonomous: Boolean, working: Boolean): Boolean = autonomous && working

/**
 * La franja sobre el compositor mentre el vent treballa sol: diu que
 * treballa sense preguntar i porta a la vista «Atura» (amb un torn en
 * marxa) o «Desactiva» (sense; al xat només surt treballant, autonomyStripShown).
 */
@Composable
internal fun AutonomyStrip(lang: String, accent: Color, working: Boolean, onStop: () -> Unit, onOff: () -> Unit) {
    val warm = Sand
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp)
            .background(warm.copy(alpha = .14f).compositeOver(Pagina), GregalShape.pill)
            .padding(start = 12.dp, end = 4.dp, top = 2.dp, bottom = 2.dp)
            .heightIn(min = 40.dp).testTag("autonomy-strip")
            .semantics { liveRegion = LiveRegionMode.Polite },
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Icon(Icons.Rounded.Bolt, null, tint = warm, modifier = Modifier.size(18.dp))
        Text(tr(lang, if (working) "app.autonomous.working" else "app.autonomous.ready"), color = Ink,
            style = GregalType.chatMeta, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f))
        if (working) {
            Button(onClick = onStop, contentPadding = PaddingValues(horizontal = 14.dp), modifier = Modifier.heightIn(min = 36.dp).testTag("autonomy-stop"),
                colors = ButtonDefaults.buttonColors(containerColor = Ink, contentColor = Pagina)) {
                Icon(Icons.Rounded.Stop, null, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(4.dp))
                Text(tr(lang, "app.vents.stop"), fontWeight = FontWeight.SemiBold)
            }
        } else {
            OutlinedButton(onClick = onOff, contentPadding = PaddingValues(horizontal = 12.dp), modifier = Modifier.heightIn(min = 36.dp).testTag("autonomy-off"),
                border = BorderStroke(1.dp, Line)) {
                Text(tr(lang, "app.autonomous.off"), color = Ink)
            }
        }
    }
}
