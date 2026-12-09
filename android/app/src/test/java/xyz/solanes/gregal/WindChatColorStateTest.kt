package xyz.solanes.gregal

import androidx.compose.ui.graphics.Color
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/**
 * La conversa d'un vent es tenyeix del seu color (fons i bombolles) i la
 * capçalera en diu l'estat. Colors: els de les colles (winds_squads.go) i el
 * blau de Gregal.
 */
class WindChatColorStateTest {
    private val colors = listOf(
        0xFFF4B6C2, 0xFFEACF87, 0xFF9ED3C5, 0xFFEFA68F, 0xFFF6C7A1, 0xFFA9D3F0, 0xFFC1B4DE,
        0xFFA8CDE2, 0xFFBFCFA4, 0xFFB9C6F2, 0xFFF5C99B, 0xFFD7B8E6,
        0xFFF2B8A2, 0xFFA8D8EA, 0xFFC7C2F0, 0xFFCFE3A6, 0xFF9CC4E8, 0xFFE8D3A3,
        0xFF3D7BFF,
    ).map { Color(it) }

    private fun ask(wind: String) = GregalApi.WindAsk(key = "k-$wind", type = "approve", wind = wind)

    @Test fun `treballant quan el vent te un torn en marxa`() =
        assertEquals("winds.state.working", windChatState("xaloc", setOf("xaloc"), emptyList(), done = false))

    @Test fun `t'espera quan el vent te una pregunta per a tu`() {
        assertEquals("winds.state.waiting", windChatState("xaloc", emptySet(), listOf(ask("garbi"), ask("xaloc")), done = false))
        // Una pregunta en un torn en marxa: el que importa és que t'espera.
        assertEquals("winds.state.waiting", windChatState("xaloc", setOf("xaloc"), listOf(ask("xaloc")), done = true))
    }

    @Test fun `fet quan s'ha acabat el torn`() =
        assertEquals("winds.state.done", windChatState("xaloc", setOf("garbi"), listOf(ask("garbi")), done = true))

    // Un torn que acaba amb l'avís «Torn interromput» (kind "error") no està fet.
    @Test fun `un torn fallit no diu fet`() =
        assertNull(windChatState("xaloc", emptySet(), emptyList(), done = true, failed = true))

    // Un encàrrec en segon pla: la capçalera no diu «Fet» mentre continua.
    @Test fun aTaskInTheBackgroundIsNotDone() {
        assertEquals("winds.state.background", windChatState("xaloc", emptySet(), emptyList(), done = true, background = true))
        assertEquals("winds.state.working", windChatState("xaloc", setOf("xaloc"), emptyList(), done = false, background = true))
        assertEquals(WindMood.WORKING, windPresenceMood("winds.state.background", null))
    }
}
