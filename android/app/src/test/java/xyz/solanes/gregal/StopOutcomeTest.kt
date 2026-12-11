package xyz.solanes.gregal

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

// Aturar un torn només és «aturat» si el servidor diu que n'ha aturat un.
class StopOutcomeTest {
    @Test fun aturatTrueEsAturat() {
        assertTrue(stopOutcome("""{"ok":true,"aturat":true}"""))
    }

    @Test fun aturatFalseNoEsAturat() {
        // Torn encuat o xat compartit: el servidor respon ok però no atura res.
        assertFalse(stopOutcome("""{"ok":true,"aturat":false}"""))
    }

    @Test fun respostaSenseCampOTrencadaNoEsAturat() {
        assertFalse(stopOutcome("""{"ok":true}"""))
        assertFalse(stopOutcome(""))
        assertFalse(stopOutcome("<html>"))
    }
}
