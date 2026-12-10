package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** L'inici «pregunta primer»: la salutació i les targetes d'«Avui». */
class VentsAskHomeTest {
    private val marinada = Vent("w-1", "Marinada", "#EFC69A", "calma")
    private val ponent = Vent("w-2", "Ponent", "#E8D58A", "calma")

    @Test fun todayPutsNewsFirstThenWorkThenConversations() {
        val rows = listOf(
            VentsInboxRow("wind:w-1", "Marinada", "I found it cheaper", listOf(marinada), 2_000L),
            VentsInboxRow("wind:w-2", "Ponent", "A book for you", listOf(ponent), 1_000L),
            VentsInboxRow("wind:w-3", "Idle", "", emptyList(), 0L),
        )
        val task = WindTask("t1", "Compare flights", "", "", 0, 0, "running", listOf("Marinada"), emptyList(), "", "")
        val rem = ProgramatReminder("r1", "Gregal", "2026-11-04T09:00:00", "Call the doctor")
        val conn = GregalApi.Connections(emptyList(), "", false, true, "07:30", "Gregal")
        val cards = todayCards("en", rows, setOf("w-1"), listOf(task), listOf(rem), conn, {}, {}, {}, {})
        assertEquals(listOf("wind:w-1", "task:t1", "wind:w-2", "rem:r1", "briefing"), cards.map { it.key })
        assertEquals("New message", cards[0].kicker)
        assertEquals("Every day at 07:30", cards.last().title)
        // Sense missatges no és una conversa per reprendre.
        assertTrue(cards.none { it.key == "wind:w-3" })
    }
}

/** La veu: el que es llegeix en veu alta i el que es dicta. */
class VentsVoiceTest {
    @Test fun speakableTextDropsMarkupCodeTablesAndLinks() {
        val md = "**Hola** Aleix!\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```js\nx()\n```\nMira [la web](https://x.com) o https://y.com ![foto](gregal-image:1)"
        val t = speakableText(md)
        assertEquals("Hola Aleix!\nMira la web o", t)
    }

    @Test fun dictationAppendsToWhatIsTyped() {
        assertEquals("Recorda'm demà", appendDictated("", "Recorda'm demà"))
        assertEquals("Compra pa i llet", appendDictated("Compra pa ", " i llet"))
    }
}
