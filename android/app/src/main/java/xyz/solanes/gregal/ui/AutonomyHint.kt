package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/**
 * Al mode autònom (accés complet), amb un model que es paga per crida: el
 * recomanat és un de local o sense límits, perquè pot iterar molt. Com a la web.
 */
@Composable
internal fun AutonomyHintCard(lang: String, model: String, onUse: () -> Unit, onKeep: () -> Unit) {
    Surface(shape = RoundedCornerShape(16.dp), color = Superficie, border = BorderStroke(1.dp, Line),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp).testTag("autonomy-hint")) {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(tr(lang, "app.autonomy.title"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
            Text(tr(lang, "app.autonomy.body"), color = Muted, fontSize = GregalSize.small)
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Button(onClick = onUse, modifier = Modifier.testTag("autonomy-use")) { Text(tr(lang, "app.autonomy.use", model)) }
                TextButton(onClick = onKeep) { Text(tr(lang, "app.autonomy.keep"), color = Muted) }
            }
        }
    }
}
