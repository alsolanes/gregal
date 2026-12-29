package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class WindNoticesTest {
    @Test fun distinguishesScheduledMessagesFromReplies() {
        assertEquals("Cita propera", automaticLabel("ca", "auto-prep"))
        assertEquals("Informe programat", automaticLabel("ca", "auto-job"))
        assertEquals("Reminder", automaticLabel("en", "auto-remind"))
        assertNull(automaticLabel("ca", ""))
        assertNull(automaticLabel("ca", "memory"))
    }

    @Test fun hidesOnlyEmptyMemoryMarkers() {
        assertTrue(visibleMemoryFacts("- NONE\n**None**").isEmpty())
        assertEquals(listOf("El gat es diu None."), visibleMemoryFacts("NONE\nEl gat es diu None."))
    }
}
