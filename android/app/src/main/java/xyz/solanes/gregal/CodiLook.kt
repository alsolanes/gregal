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
 * Una idea guia tot el mode: la conversa és text, no targetes.
 * - Grisos neutres (sense el to blau de la resta de l'app): un fons, dues
 *   superfícies i filets de 8 %/13 % que només hi són quan separen alguna cosa.
 * - L'accent és la tinta: el botó d'enviar, el cursor i els botons plens.
 * - La feina d'un torn és una fila de text; les edicions, un diff amb números.
 *
 * Només el tema de casa es repinta: els altres temes (Calma, Paper…) i Vents
 * conserven la seva paleta.
 */

/** Codi en fosc: fons #1C1C1B, superfícies #262625/#30302E, tinta #F4F3F0. */
val CodiFosc = GregalPalette(
    sea = Color(0xFFF4F3F0), seaClara = Color(0xFFFFFFFF),
    sand = Color(0xFFE5A867), onada = Color(0xFF8FC7C2), algua = Color(0xFF30302E),
    deepTop = Color(0xFF1C1C1B), deepBottom = Color(0xFF161615),
    surface = Color(0xFF262625), surfaceHi = Color(0xFF30302E),
    ink = Color(0xFFF4F3F0), text = Color(0xFFE2E1DC), muted = Color(0xFFA8A6A0), faint = Color(0xFF9A9891),
    green = Color(0xFF7DD38A), red = Color(0xFFF38B82), lila = Color(0xFFC3ACF5), lilaFons = Color(0xFF2E2C38),
    line = Color(0x14FFFFFF), lineHi = Color(0x21FFFFFF),
    abyss = Color(0xFF161615), onSea = Color(0xFF1C1C1B), dark = true,
)

/** Codi en clar: fons blanc, barra #F7F7F5, superfícies #F3F3F1/#EAEAE7, tinta #1A1A19. */
val CodiClar = GregalPalette(
    sea = Color(0xFF1A1A19), seaClara = Color(0xFF000000),
    sand = Color(0xFF9A4B12), onada = Color(0xFF0E6670), algua = Color(0xFFEAEAE7),
    deepTop = Color(0xFFFFFFFF), deepBottom = Color(0xFFF7F7F5),
    surface = Color(0xFFFFFFFF), surfaceHi = Color(0xFFF3F3F1),
    ink = Color(0xFF1A1A19), text = Color(0xFF2B2B29), muted = Color(0xFF5E5D59), faint = Color(0xFF6A6964),
    green = Color(0xFF1A7F37), red = Color(0xFFCF222E), lila = Color(0xFF6B3FC7), lilaFons = Color(0xFFEFEBF8),
    line = Color(0x14000000), lineHi = Color(0x21000000),
    abyss = Color(0xFFF7F7F5), onSea = Color(0xFFFFFFFF), dark = false,
)

/** La paleta de Codi per a la de l'app: la neutra amb el tema de casa, la mateixa amb qualsevol altre. */
fun codiPaletteFor(temaId: String?, base: GregalPalette): GregalPalette =
    if (temaPerId(temaId).id == TemaPerDefecte) (if (base.dark) CodiFosc else CodiClar) else base

/** Les pantalles de Codi amb la seva paleta (i els components de Material amb el seu esquema). */
@Composable
fun CodiTheme(pal: GregalPalette, content: @Composable () -> Unit) {
    if (pal == LocalPal.current) return content()
    CompositionLocalProvider(LocalPal provides pal) {
        MaterialTheme(colorScheme = pal.scheme(), content = content)
    }
}

/** Si és la paleta de Codi (per als components compartits amb Vents). */
val GregalPalette.isCodi: Boolean get() = this == CodiFosc || this == CodiClar
/** El fons del codi dins del text (Md.kt l'aplica a un 55 %). */
val GregalPalette.inlineCode: Color get() = if (dark) Color(0x24FFFFFF) else Color(0x1A000000)
/** El fons dels blocs de codi, de la sortida d'una eina i del diff: un pèl separat del fons. */
val GregalPalette.codiFons: Color get() = if (dark) Color(0xFF1F1F1E) else Color(0xFFF8F8F6)
/** La bombolla del teu missatge: gris, sense vora. */
val GregalPalette.userBubble: Color get() = if (dark) Color(0xFF30302E) else Color(0xFFF0F0EE)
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
