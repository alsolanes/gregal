package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** Les cares només mostren estats observats, amb la mateixa taula que el web. */
class VentMoodTest {
    @Test fun `fases del directe`() {
        assertEquals(VentMood.THINKING, windMoodOf(phase = "thinking"))
        assertEquals(VentMood.SEARCHING, windMoodOf(phase = "searching"))
        assertEquals(VentMood.WORKING, windMoodOf(phase = "scheduling"))
        assertEquals(VentMood.WRITING, windMoodOf(phase = "thinking", writing = true))
        assertEquals(VentMood.IDLE, windMoodOf())
    }

    @Test fun `la segona veu d'un torn discuteix`() {
        assertEquals(VentMood.DISCUSSING, VentLive(voices = 2).mood)
        assertEquals(VentMood.DISCUSSING, VentLive(writing = true, voices = 3).mood)
        assertEquals(VentMood.WRITING, VentLive(writing = true).mood)
        assertEquals(VentMood.THINKING, VentLive().mood)
        assertEquals(VentMood.READING, VentLive(phase = "tool", tool = "read_file").mood)
        assertEquals(VentMood.WRITING, VentLive(phase = "tool", tool = "read_file", writing = true).mood)
        assertEquals(VentMood.THINKING, VentLive(phase = "tool_done", tool = "read_file").mood)
    }

    @Test fun `passos en marxa segons l'activitat`() {
        assertEquals(VentMood.READING, windMoodOf(state = "working", activity = "read"))
        assertEquals(VentMood.SEARCHING, windMoodOf(state = "working", activity = "grep"))
        assertEquals(VentMood.WRITING, windMoodOf(state = "working", activity = "write"))
        assertEquals(VentMood.WORKING, windMoodOf(state = "working", activity = "bash"))
        assertEquals(VentMood.DISCUSSING, windMoodOf(state = "working", activity = "discussion"))
        assertEquals(VentMood.DONE, windMoodOf(state = "completed", activity = "write"))
        assertEquals(VentMood.FAILED, windMoodOf(state = "failed"))
        assertEquals(VentMood.IDLE, windMoodOf(state = "waiting"))
    }

    @Test fun `novetats sense obrir per vent`() {
        fun n(ts: Long, wind: String) = VentNovetat(ts, wind, wind, "remind", "hola")
        val list = listOf(n(100, "xaloc"), n(200, "marinada"), n(50, "gregal"), n(300, ""))
        assertEquals(setOf("xaloc", "marinada"), VentNewsLogic.unseen(list, emptyMap(), floor = 60))
        assertEquals(setOf("marinada"), VentNewsLogic.unseen(list, mapOf("xaloc" to 150L), floor = 60))
        assertEquals(emptySet<String>(), VentNewsLogic.unseen(list, mapOf("xaloc" to 150L, "marinada" to 200L), floor = 60))
    }

    /** La insígnia diu quants missatges esperen, no només que n'hi ha. */
    @Test fun `quants missatges pendents per vent`() {
        fun n(ts: Long, wind: String) = VentNovetat(ts, wind, wind, "remind", "hola")
        val list = listOf(
            n(100, "xaloc"), n(120, "xaloc"), n(140, "xaloc"),
            n(200, "marinada"),
            n(50, "gregal"),   // abans del terra: no compta
            n(300, ""),        // sense vent: no compta
        )
        assertEquals(mapOf("xaloc" to 3, "marinada" to 1), VentNewsLogic.unseenCounts(list, emptyMap(), floor = 60))
        // Amb xaloc vist fins al 100, en queden dos (120 i 140) — i marinada, un.
        assertEquals(mapOf("xaloc" to 2, "marinada" to 1), VentNewsLogic.unseenCounts(list, mapOf("xaloc" to 100L), floor = 60))
        assertEquals(emptyMap<String, Int>(), VentNewsLogic.unseenCounts(list, mapOf("xaloc" to 140L), floor = 200))
        // Les dues cares de la mateixa cosa: el conjunt i el compte no es poden separar.
        val seen = mapOf("marinada" to 200L)
        assertEquals(VentNewsLogic.unseen(list, seen, 60), VentNewsLogic.unseenCounts(list, seen, 60).keys)
    }
}
