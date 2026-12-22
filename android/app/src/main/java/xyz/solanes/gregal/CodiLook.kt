package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

/*
 * L'aspecte del mode Codi, el mateix que la web (internal/web/app/codi.css).
 *
 * Una idea guia tot el mode: la conversa és text, no targetes. La feina d'un
 * torn és una fila de text; les edicions, un diff amb números.
 *
 * Codi no té paleta pròpia: fa servir la de casa (grafit i el blau de la
 * marca, Theme.kt) amb l'accent que tries a Configuració. Abans hi havia uns
 * grisos neutres amb la tinta com a accent només per al tema de casa, i
 * l'accent triat s'hi perdia.
 */

/** La paleta de casa en fosc i en clar: noms que encara fan servir les proves i les captures. */
val CodiFosc: GregalPalette get() = DarkPal
val CodiClar: GregalPalette get() = LightPal

/** Les pantalles de Codi amb la seva paleta (i els components de Material amb el seu esquema). */
@Composable
fun CodiTheme(pal: GregalPalette, content: @Composable () -> Unit) {
    if (pal == LocalPal.current) return content()
    CompositionLocalProvider(LocalPal provides pal) {
        MaterialTheme(colorScheme = pal.scheme(), content = content)
    }
}

/** Si és la paleta de Codi (per als components compartits amb Vents). */
val GregalPalette.isCodi: Boolean get() = true
/** El fons del codi dins del text (Md.kt l'aplica a un 55 %). */
val GregalPalette.inlineCode: Color get() = if (dark) Color(0x24FFFFFF) else Color(0x1A000000)
/** El fons dels blocs de codi, de la sortida d'una eina i del diff: un pèl separat del fons. */
val GregalPalette.codiFons: Color get() = abyss
/** La bombolla del teu missatge: gris, sense vora. */
val GregalPalette.userBubble: Color get() = surfaceHi
/** El fons d'una fila tocada o oberta (el :hover de la web). */
val GregalPalette.hover: Color get() = if (dark) Color(0x0EFFFFFF) else Color(0x0B000000)
val GregalPalette.diffAdd: Color get() = if (dark) Color(0x1C57AB5A) else Color(0x1F2EA043)
val GregalPalette.diffAddInk: Color get() = if (dark) Color(0xFF7DD38A) else Color(0xFF1A7F37)
val GregalPalette.diffDel: Color get() = if (dark) Color(0x1FE5534B) else Color(0x1ACF222E)
val GregalPalette.diffDelInk: Color get() = if (dark) Color(0xFFF38B82) else Color(0xFFCF222E)

val CodiFons @Composable @ReadOnlyComposable get() = LocalPal.current.codiFons
val Hover @Composable @ReadOnlyComposable get() = LocalPal.current.hover

/** La caixa del compositor i la bombolla del teu missatge. */
val CodiComposerShape = androidx.compose.foundation.shape.RoundedCornerShape(18.dp)
val CodiBubbleShape = androidx.compose.foundation.shape.RoundedCornerShape(18.dp)

internal val DotsLime = Color(0xFFCEFA58)
internal val DotsDark = CodiFosc.copy(
    sea = DotsLime, seaClara = Color(0xFFE0FF96), onSea = Color(0xFF111508),
    deepTop = Color(0xFF0B0C0D), deepBottom = Color(0xFF101113), abyss = Color(0xFF101113),
    surface = Color(0xFF1B1C1E), surfaceHi = Color(0xFF242628),
)
internal val DotsLight = CodiClar.copy(
    sea = Color(0xFF386509), seaClara = Color(0xFF30580B), onSea = Color.White,
    surface = Color.White, surfaceHi = Color(0xFFF1F3EF),
)
internal val GregalPalette.dots: Boolean get() = sea == DotsLime || sea == DotsLight.sea
