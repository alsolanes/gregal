package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Un error del torn: un títol que es llegeix i el text cru als detalls. */
class CodiErrorTest {
    @Test fun anErrorWithAHintSplitsTitleAndDetails() {
        val (t, d) = splitError("El servidor no ha pogut contactar amb el proveïdor.\nagent: error: dial tcp 127.0.0.1:9", "ca")
        assertEquals("El servidor no ha pogut contactar amb el proveïdor.", t)
        assertEquals("agent: error: dial tcp 127.0.0.1:9", d)
    }

    @Test fun aRawErrorGetsAReadableTitle() {
        val (t, d) = splitError("agent: error: provider returned 500: upstream", "ca")
        assertEquals(tr("ca", "app.chat.errorTitle"), t)
        assertEquals("agent: error: provider returned 500: upstream", d)
        assertEquals("S'ha aturat." to "", splitError("S'ha aturat.", "ca"))
    }
}
