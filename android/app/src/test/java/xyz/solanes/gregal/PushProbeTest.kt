package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class PushProbeTest {
    @Test fun onlyThisAccountThisChallengeAndThisTimeCanConfirmDelivery() {
        val c = PushChallenge("server-account-a", "ab12", 200L)
        val data = mapOf("k" to "push_test", "id" to "ab12")
        assertTrue(c.matches(c.origin, data, 200))
        assertTrue(c.matches(c.origin, data, 30_199))
        assertFalse(c.matches(c.origin, data, 199))
        assertFalse(c.matches(c.origin, data, 30_200))
        assertFalse(c.matches("server-account-b", data, 220))
        assertFalse(c.matches(c.origin, data + ("id" to "second"), 220))
        assertFalse(c.matches(c.origin, data + ("k" to "novetat"), 220))
        assertNull(PushLogic.novetatId(data))
        assertFalse(c.result.isCompleted)
        assertTrue(c.result.complete(PushCheck.RECEIVED))
        assertFalse(c.matches(c.origin, data, 225))
    }

    @Test fun serverAcceptanceNeverMeansTheNotificationArrived() {
        for (en in listOf(true, false)) {
            val text = PushCheck.entries.map { it.text(en) }
            assertTrue(text.none(String::isBlank))
            assertEquals(text.size, text.distinct().size)
            assertNotEquals(PushCheck.WAITING.text(en), PushCheck.RECEIVED.text(en))
        }
        assertEquals(listOf(PushCheck.REQUESTING, PushCheck.WAITING), PushCheck.entries.filter { it.running })
    }
}
