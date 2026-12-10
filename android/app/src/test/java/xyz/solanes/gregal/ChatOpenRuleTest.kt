package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/**
 * On s'obre un fil en entrar-hi, com a qualsevol missatgeria: on el vas deixar,
 * al primer missatge nou o al final. És la regla que fa que obrir un xat amb
 * els vents no et deixi a mitges.
 */
class ChatOpenRuleTest {

    private fun msg(ts: Long) = GregalViewModel.PetMsg("pet", "hola", ts = ts)

    @Test fun `sense res desat i sense novetats, al final`() {
        assertEquals(-1, ChatOpen.target(null, focus = false, firstNew = null))
    }

    @Test fun `amb missatges nous, al primer de nou`() {
        assertEquals(12, ChatOpen.target(null, focus = false, firstNew = 12))
    }

    @Test fun `si ja hi has estat, on el vas deixar`() {
        assertEquals(7, ChatOpen.target(7 to 120, focus = false, firstNew = 3))
    }

    @Test fun `un avis amb missatge mana sobre el final`() {
        assertNull(ChatOpen.target(null, focus = true, firstNew = null))
    }

    @Test fun `el primer missatge nou es busca per hora`() {
        val msgs = listOf(msg(1_000), msg(2_000), msg(3_000), msg(4_000))
        assertEquals(2, firstUnseen(msgs, seenAt = 2_000))
    }

    @Test fun `sense res vist mai, no hi ha nous`() {
        assertNull(firstUnseen(listOf(msg(1_000), msg(2_000)), seenAt = 0))
    }

    @Test fun `si nomes es nou l'ultim, tambe s'obre a ell`() {
        val msgs = listOf(msg(1_000), msg(2_000), msg(3_000))
        assertEquals(2, firstUnseen(msgs, seenAt = 2_500))
    }

    @Test fun `sense missatges nous, al final`() {
        assertNull(firstUnseen(listOf(msg(1_000), msg(2_000)), seenAt = 5_000))
    }

    @Test fun `el Ventet compara en segons`() {
        val h = listOf(CapMsg("user", "hola", ts = 1_000), CapMsg("cap", "ei", ts = 2_000), CapMsg("user", "què tal", ts = 3_000))
        assertEquals(2, firstUnseenCap(h, seenAt = 2_000_000))
        assertNull(firstUnseenCap(h, seenAt = 0))
    }

    @Test fun `Codi compta el que ha arribat des que vas sortir`() {
        val seen = CodeSeen()
        assertNull("el primer cop, al final", seen.firstNew("code:a", 20))
        seen.mark("code:a", 20)
        assertEquals(20, seen.firstNew("code:a", 24))
        assertNull("una sessió nova no té res de nou", seen.firstNew("code:b", 3))
    }
}
