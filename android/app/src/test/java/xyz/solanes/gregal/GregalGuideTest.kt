package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertTrue
import org.junit.Test

/** La guia «Què pot fer Gregal» diu el mateix en català i anglès i té exemples per provar. */
class GregalGuideTest {
    @Test fun examplesAreReadyToSend() {
        // Cap exemple porta forats per omplir: s'envien tal qual al fil de Gregal.
        for (lang in listOf("ca", "en")) for (t in guideTopics(lang)) for (ex in t.examples)
            assertTrue(ex, !ex.contains("<") && !ex.contains("…"))
    }
}
