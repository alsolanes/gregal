package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * La notificació d'un torn acabat amb l'app tancada diu la resposta del vent,
 * no l'avís «Memòria actualitzada» que el servidor afegeix just després.
 */
class ReplyNotMemoryTest {
    private fun msg(from: String, text: String, kind: String = "") = GregalViewModel.PetMsg(from, text, kind = kind)

    @Test fun theMemoryNoticeIsNotAReply() {
        assertTrue(msg("pet", "N'he trobat tres a Girona.").isReply)
        assertFalse(msg("pet", "Li agrada el jazz", kind = "memory").isReply)
        assertFalse(msg("user", "Quins concerts hi ha?").isReply)
    }

    @Test fun theLastReplySkipsTheMemoryNoticeThatComesAfterIt() {
        val hist = listOf(
            msg("user", "Quins concerts hi ha dissabte?"),
            msg("pet", "N'he trobat tres a Girona."),
            msg("pet", "Li agrada el jazz", kind = "memory"),
        )
        assertEquals("N'he trobat tres a Girona.", hist.lastOrNull { it.isReply }?.text)
    }
}
