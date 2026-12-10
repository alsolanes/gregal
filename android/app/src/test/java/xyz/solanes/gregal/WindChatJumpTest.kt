package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

/** Quan en Gregal obre un xat (eina `wind`, `group`), la resposta diu a l'app on anar i què dir-hi. */
@RunWith(RobolectricTestRunner::class)
class WindChatJumpTest {
    private fun reply(raw: String): WindReply {
        val m = GregalApi::class.java.getDeclaredMethod("windReplyOf", String::class.java).apply { isAccessible = true }
        return m.invoke(GregalApi("http://x", ""), raw) as WindReply
    }

    @Test
    fun aGroupOpenedByGregalCarriesItsLinkNameAndOpeningMessage() {
        val r = reply("""{"reply":"Fet","actions":[{"kind":"chat","id":"a-b-1","link":"rot:a-b-1","name":"Xaloc, Garbí","message":"Parlem de la Champions"}]}""")
        assertEquals(WindChatJump("rot:a-b-1", "Xaloc, Garbí", "Parlem de la Champions"), r.chat)
        // No és cap avís: no surt entre les targetes de seguiment.
        assertEquals(emptyList<WindTurnAction>(), r.actions)
    }

    @Test
    fun aSingleWindIsAPlainChatWithIt() {
        val r = reply("""{"reply":"Fet","actions":[{"kind":"chat","link":"wind:xaloc","name":"Xaloc"}]}""")
        assertEquals(WindChatJump("wind:xaloc", "Xaloc", ""), r.chat)
    }

    @Test
    fun aReplyWithoutAChatActionOrWithAnUnknownLinkMovesNobody() {
        assertNull(reply("""{"reply":"Fet","actions":[{"kind":"remind","at":"02/11 16:53","at_iso":"2026-11-02T16:53:27+01:00","text":"x"}]}""").chat)
        assertNull(reply("""{"reply":"Fet","actions":[{"kind":"chat","link":"https://example.com/x"}]}""").chat)
        assertNull(reply("""{"reply":"Fet"}""").chat)
    }
}
