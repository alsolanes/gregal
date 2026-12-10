package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * L'ofici d'un vent dit amb paraules, per a les pastilles de les llistes.
 * Mana el rol que escriu la gent; si un vent no en té (els del paquet que
 * només porten l'especialitat), es tradueix l'especialitat clau.
 */
internal fun windTradeLabel(lang: String, wind: Wind): String {
    val rol = wind.role.trim()
    if (rol.isNotBlank()) return rol
    val key = wind.specialty.trim().ifBlank { wind.kit.trim() }
    if (key.isBlank()) return ""
    return (if (lang.startsWith("en")) tradeLabelsEn else tradeLabelsCa)[key] ?: key
}

/** Etiquetes curtes dels oficis del paquet (claus de `windKits`). */
private val tradeLabelsCa = mapOf(
    "shopping" to "compres", "books" to "llibres", "sports" to "esports", "music" to "música",
    "organisation" to "organització", "quality" to "qualitat", "regression" to "regressions",
    "ml" to "aprenentatge automàtic", "timeseries" to "sèries temporals", "research" to "recerca",
    "tech" to "tecnologia", "review" to "revisió", "ux" to "UX", "frontend" to "frontend",
    "backend" to "backend", "testing" to "testeig", "security" to "seguretat", "delivery" to "entregues",
    "cooking" to "cuina", "weather" to "el temps", "travel" to "viatges", "fitness" to "forma física",
    "finance" to "finances", "movies" to "pel·lícules",
)

private val tradeLabelsEn = mapOf(
    "shopping" to "shopping", "books" to "books", "sports" to "sports", "music" to "music",
    "organisation" to "organisation", "quality" to "quality", "regression" to "regression",
    "ml" to "machine learning", "timeseries" to "time series", "research" to "research",
    "tech" to "tech", "review" to "review", "ux" to "UX", "frontend" to "frontend",
    "backend" to "backend", "testing" to "testing", "security" to "security", "delivery" to "delivery",
    "cooking" to "cooking", "weather" to "weather", "travel" to "travel", "fitness" to "fitness",
    "finance" to "finance", "movies" to "movies",
)

/**
 * La pastilla que diu d'un vent la seva especialitat. On la cara és massa
 * petita per portar l'eina de l'ofici (llistes, targetes), la paraula fa el
 * mateix servei: reconèixer el vent pel que sap fer.
 */
@Composable
internal fun WindTradePill(lang: String, wind: Wind, modifier: Modifier = Modifier) {
    val label = windTradeLabel(lang, wind)
    if (label.isBlank()) return
    val accent = Color(wind.argb)
    val dark = LocalPal.current.dark
    Text(
        label,
        color = if (dark) accent else Ink.copy(alpha = .78f),
        fontSize = 11.sp,
        fontWeight = FontWeight.Medium,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        modifier = modifier
            .widthIn(max = 180.dp)
            .clip(GregalShape.pill)
            .background(accent.copy(alpha = .14f))
            .padding(horizontal = 8.dp, vertical = 2.dp)
            .semantics { contentDescription = wind.name + ": " + label }
            .testTag("trade-${wind.id}"),
    )
}
