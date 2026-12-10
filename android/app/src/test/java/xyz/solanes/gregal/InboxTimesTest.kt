package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

class InboxTimesTest {
    @Test fun `les hores del servidor en segons passen a mil-lisegons`() {
        assertEquals(1_793_111_239_000L, msgMillis(1_793_111_239L))
        assertEquals(1_793_111_239_000L, msgMillis(1_793_111_239_000L))
        assertEquals(0L, msgMillis(0L))
    }

    @Test fun `la llista fa servir el resum si el fil no s'ha carregat`() {
        val w = Vent("m1", "Marinada", "#EFC69A", "compres")
        val sum = mapOf("wind:m1" to ConvoSummary("wind:m1", "pet", "", "Bon dia!", 5_000L, 2))
        val row = ventsInbox(listOf(w), emptyList(), emptyMap(), emptyMap(), "", sum).single()
        assertEquals("Bon dia!", row.preview)
        assertEquals(5_000L, row.timestamp)
        assertEquals(true, row.hasMessages)
        // Sense resum ni fil: és un vent amb qui encara no has parlat.
        val idle = ventsInbox(listOf(w), emptyList(), emptyMap(), emptyMap()).single()
        assertEquals(false, idle.hasMessages)
    }

    @Test fun `el debat de la colla es plega per tirades`() {
        fun m(kind: String) = GregalViewModel.PetMsg("pet", "x", kind = kind)
        val msgs = listOf(m(""), m("debate"), m("debate"), m("question"), m("debate"), m("result"))
        assertEquals(listOf(-1, 1, 1, -1, 4, -1), msgs.indices.map { debateRunStart(msgs, it) })
    }
}
