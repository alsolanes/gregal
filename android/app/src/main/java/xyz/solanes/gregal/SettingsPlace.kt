package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * On treballa Gregal, el mateix que Configuració › Compte i connexió a la
 * web (place.js): aquest dispositiu o quin servidor, amb quin compte, i que
 * les converses es queden on es creen.
 */
internal fun placeLines(conn: Conn, lang: String): Pair<String, String> {
    val where = if (conn.local) tr(lang, "app.place.local") else {
        val name = displayServerName(conn.host).ifBlank { conn.host.ifBlank { tr(lang, "app.where.server") } }
        tr(lang, "app.place.server", name) + if (conn.user.isNotBlank()) tr(lang, "app.place.as", conn.user) else ""
    }
    return where to tr(lang, "app.place.help")
}

/** La targeta de dalt de tot de Configuració: verda en aquest dispositiu, de mar en un servidor. */
@Composable
internal fun PlaceCard(conn: Conn, lang: String) {
    val (where, help) = placeLines(conn, lang)
    val tint = if (conn.local) Green else Sea
    val shape = RoundedCornerShape(16.dp)
    Column(
        Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 6.dp).clip(shape)
            .background(tint.copy(alpha = 0.10f)).border(1.dp, tint.copy(alpha = 0.35f), shape)
            .padding(horizontal = 16.dp, vertical = 14.dp).testTag("settings-place"),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.size(9.dp).clip(CircleShape).background(tint))
            Text(where, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, modifier = Modifier.semantics { heading() })
        }
        Text(help, color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
    }
}
