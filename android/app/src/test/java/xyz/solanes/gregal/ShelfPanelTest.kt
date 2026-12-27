package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Test

class ShelfPanelTest {
    @Test fun distinguishesRetirementFromDeletion() {
        assertEquals("Arxiva", shelfLabel("ca", "archive"))
        assertEquals("Elimina definitivament", shelfLabel("ca", "delete"))
        assertEquals("Restaura", shelfLabel("ca", "restore"))
        assertEquals("Needs verification", shelfLabel("en", "conflict"))
        assertEquals("En seguiment", shelfLabel("ca", "watch"))
    }
}
