package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Test

class ShelfPanelTest {
    @Test fun learningEventsUseTheSelectedLanguage() {
        assertEquals("Esborrany preparat", shelfLabel("ca", "skill-draft"))
        assertEquals("Skill opened", shelfLabel("en", "skill-use"))
        assertEquals("Ha funcionat", shelfLabel("ca", "skill-good"))
    }

    @Test fun distinguishesRetirementFromDeletion() {
        assertEquals("Arxiva", shelfLabel("ca", "archive"))
        assertEquals("Elimina definitivament", shelfLabel("ca", "delete"))
        assertEquals("Restaura", shelfLabel("ca", "restore"))
        assertEquals("Needs verification", shelfLabel("en", "conflict"))
        assertEquals("En seguiment", shelfLabel("ca", "watch"))
    }
}
