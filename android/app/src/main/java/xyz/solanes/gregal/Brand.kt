package xyz.solanes.gregal

import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.keyframes
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Typography
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/*
 * Identitat visual: la marca (la ratxa de vent amb ulls de ventet.svg, la
 * mateixa de l'escriptori i de la icona) i una tipografia més ajustada que la
 * de Material per defecte, que té un espaiat de lletra pensat per a botons.
 */

private const val MARK_D = "M89 737C245 696 357 631 410 567C307 558 217 529 154 487C131 471 138 440 165 434C464 374 637 253 754 105C772 82 801 84 819 110C905 234 958 398 905 566C837 779 602 911 296 886C270 884 264 854 288 843C378 805 459 758 501 718C383 769 225 798 93 786C64 783 62 744 89 737Z"
private const val WING_D = "M162 455C419 407 673 254 778 109C731 297 568 442 410 567C306 557 217 529 154 487C143 478 145 461 162 455Z"

private val VentetTop = Color(0xFFB8D8F7)
private val VentetMid = Color(0xFF7FB2E5)
private val VentetEye = Color(0xFF0D1417)

/**
 * La marca Gregal. `alive`: sura suaument i parpelleja (estats buits i
 * benvinguda); si no, és estàtica (capçaleres).
 */
@Composable
fun GregalMark(size: Dp, modifier: Modifier = Modifier, alive: Boolean = false) {
    val path = remember { PathParser().parsePathString(MARK_D).toPath() }
    val wing = remember { PathParser().parsePathString(WING_D).toPath() }
    // Sempre el Ventet ambre de la icona (ventet.svg): no segueix el tema.
    val top = VentetTop
    val mid = VentetMid
    val eye = VentetEye
    // Els valors animats es llegeixen dins el Canvas (fase de dibuix): llegits
    // a la composició, la marca es recomponia a cada fotograma.
    var float: State<Float>? = null
    var blink: State<Float>? = null
    if (alive) {
        val t = rememberInfiniteTransition(label = "marca")
        float = t.animateFloat(-1f, 1f, infiniteRepeatable(tween(2600, easing = FastOutSlowInEasing), RepeatMode.Reverse), label = "sura")
        blink = t.animateFloat(1f, 1f, infiniteRepeatable(keyframes {
            durationMillis = 4200
            1f at 3800; 0.1f at 3900; 1f at 4000
        }), label = "parpella")
    }
    Canvas(modifier.size(size)) {
        val float = float?.value ?: 0f
        val blink = blink?.value ?: 1f
        val s = this.size.minDimension / 1024f
        translate(top = float * this.size.height * 0.025f) {
            scale(s, s, pivot = Offset.Zero) {
                drawPath(path, Brush.linearGradient(listOf(Color(0xFFE6F2FF), top, mid, Color(0xFF4A7FC0)), Offset(750f, 90f), Offset(320f, 900f)))
                drawPath(wing, Color(0x8AF2F8FF))
                rotate(13f, Offset(652f, 526f)) {
                    drawOval(eye, topLeft = Offset(614f, 526f - 64f * blink), size = androidx.compose.ui.geometry.Size(76f, 128f * blink))
                }
                rotate(13f, Offset(792f, 490f)) {
                    drawOval(eye, topLeft = Offset(754f, 490f - 64f * blink), size = androidx.compose.ui.geometry.Size(76f, 128f * blink))
                }
            }
        }
    }
}

/** Icona dins d'un cercle tintat suau: estats buits i capçaleres de secció. */
@Composable
fun TintedIcon(icon: ImageVector, tint: Color, box: Dp = 64.dp, glyph: Dp = 30.dp) = EmptyArt(icon, tint, box, glyph)

internal val Cala = FontFamily(
    Font(R.font.cala_400, FontWeight.Normal),
    Font(R.font.cala_500, FontWeight.Medium),
    Font(R.font.cala_600, FontWeight.SemiBold),
    Font(R.font.cala_700, FontWeight.Bold),
)

/**
 * Tipografia Gregal: la de Material sense l'espaiat de lletra ample del cos
 * (0.5 sp feia el text del xat airejat i poc dens) i títols més ferms.
 */
fun gregalTypography(): Typography {
    val base = Typography()
    fun TextStyle.tight(ls: Double = 0.0) = copy(fontFamily = Cala, letterSpacing = ls.sp)
    return base.copy(
        displayLarge = base.displayLarge.tight(-0.7),
        displayMedium = base.displayMedium.tight(-0.6),
        headlineLarge = base.headlineLarge.tight(-0.5),
        displaySmall = base.displaySmall.copy(fontFamily = Cala, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.5).sp),
        headlineMedium = base.headlineMedium.copy(fontFamily = Cala, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.4).sp),
        headlineSmall = base.headlineSmall.copy(fontFamily = Cala, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.3).sp),
        titleLarge = base.titleLarge.copy(fontFamily = Cala, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.2).sp),
        titleMedium = base.titleMedium.copy(fontWeight = FontWeight.SemiBold).tight(),
        titleSmall = base.titleSmall.tight(),
        bodyLarge = base.bodyLarge.tight(),
        bodyMedium = base.bodyMedium.tight(),
        bodySmall = base.bodySmall.tight(0.1),
        labelLarge = base.labelLarge.copy(fontWeight = FontWeight.SemiBold).tight(0.1),
        labelMedium = base.labelMedium.tight(0.2),
        labelSmall = base.labelSmall.tight(0.3),
    )
}
