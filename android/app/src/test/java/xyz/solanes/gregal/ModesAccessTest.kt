package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

/**
 * Els mateixos tres modes i tres permisos que la web i el TUI
 * (internal/agent/access.go), amb el text a tots dos idiomes.
 */
class ModesAccessTest {
    @Test
    fun elsModesInternsEsVeuenComPreguntaPlanificaOActua() {
        mapOf(
            "chat" to "chat", "inspect" to "chat",
            "plan" to "plan", "goal" to "plan",
            "code" to "act", "autonomous" to "act", "debug" to "act",
        ).forEach { (mode, ui) -> assertEquals(mode, ui, uiModeOf(mode)) }
    }

    @Test
    fun nomesLecturaEsElPrimerPermisIPlanificaPrimerCommuta() {
        assertEquals(listOf("readonly", "ask", "edits", "full"), PERM_CHOICES)
        assertEquals("readonly", permSelected("chat", "edits"))
        assertEquals("edits", permSelected("code", "edits"))
        assertEquals(listOf("mode" to "chat"), permSteps("code", "readonly"))
        // Des de només lectura: primer torna a Actua i després el permís, en ordre.
        assertEquals(listOf("mode" to "act", "access" to "full"), permSteps("chat", "full"))
        assertEquals(listOf("access" to "ask"), permSteps("plan", "ask"))
        assertEquals("plan", planFirstTarget("code"))
        assertEquals("act", planFirstTarget("plan"))
        for (lang in listOf("ca", "en")) for (key in listOf("app.perm.readonly", "app.perm.readonlyHelp", "app.mode.planFirst", "app.mode.planFirstHelp"))
            assertNotEquals(key, tr(lang, key))
        assertEquals("Només lectura", tr("ca", "app.perm.readonly"))
        assertEquals("Plan first", tr("en", "app.mode.planFirst"))
    }
}
