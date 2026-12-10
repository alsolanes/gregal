package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/** La llista de tasques del torn surt de la sortida de todowrite, línia a línia. */
class TodoParseTest {
    @Test fun readsMarksAndIgnoresOtherLines() {
        val t = parseTodos("Llista:\n✓ Llegir\n  ◌ Editar el fitxer \n☐ Passar els tests\n- res")
        assertEquals(listOf('✓', '◌', '☐'), t.map { it.mark })
        assertEquals("Editar el fitxer", t[1].text)
        assertEquals(listOf(true, false, false), t.map { it.done })
    }
}
