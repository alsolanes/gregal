package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class PartialTurnTest {
    @Test fun repeatedIsNotExhausted() {
        val msg = partialTurnText("ca", "repeated", 58, 150, 119)
        assertTrue(msg.contains("repetia"))
        assertTrue(msg.contains("58/150 passos · 119"))
        assertFalse(partialTurnText("ca", "", 0, 0, -1).contains("0 passos"))
        assertFalse(partialTurnText("en", "", 0, 150, -1).contains("reached"))
    }

    @Test fun onlyResumeLatestSummary() {
        val partial = listOf(ChatMsg("assistant", "stopped", "partial"))
        assertFalse(canResumeTurn(partial, 0))
        val summary = partial + ChatMsg("assistant", "pending")
        assertTrue(canResumeTurn(summary, 0))
        assertFalse(canResumeTurn(summary + ChatMsg("user", "new"), 0))
    }
}
