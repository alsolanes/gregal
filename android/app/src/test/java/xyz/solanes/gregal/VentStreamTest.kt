package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

/** El parser SSE del directe: pur, sense xarxa. */
@RunWith(RobolectricTestRunner::class)
class VentStreamTest {
    private val api = GregalApi("http://127.0.0.1:9", "")

    @Test fun rapidTokensUpdateTheBubbleInBatchesAndKeepTheFullText() {
        var clock = 0L
        val text = VentStreamText { clock }
        val visible = buildList {
            repeat(500) {
                text.append("a")?.let { add(it) }
                clock += 1_000_000L
            }
        }
        // La primera pintada és immediata; la resta, una cada CADENCE_NS.
        assertEquals(1 + (499 * 1_000_000L / VentStreamText.CADENCE_NS).toInt(), visible.size)
        assertEquals("a", visible.first())
        assertEquals("a".repeat(500), text.take())
        assertEquals("New voice", text.append("New voice"))
    }

    @Test
    fun parsePhaseTokenDoneWind() {
        val ph = api.parseWindStreamEvent("phase", """{"phase":"searching"}""")
        assertTrue(ph is GregalApi.VentStreamEvent.Phase)
        assertEquals("searching", (ph as GregalApi.VentStreamEvent.Phase).phase)
        val tok = api.parseWindStreamEvent("token", """{"token":"Hola"}""")
        assertEquals("Hola", (tok as GregalApi.VentStreamEvent.Token).token)
        val done = api.parseWindStreamEvent("done",
            """{"reply":"Hola!","wind":"xaloc","actions":[{"kind":"remind","at":"2026-10-21T20:00:00+02:00"}]}""")
        assertTrue(done is GregalApi.VentStreamEvent.DoneWind)
        val reply = (done as GregalApi.VentStreamEvent.DoneWind).reply
        assertEquals("Hola!", reply.text)
        assertEquals(listOf("2026-10-21T20:00:00+02:00"), reply.reminds)
    }

    @Test
    fun parseDoneRotllanaPortaVeus() {
        val hist = JSONArray().put(JSONObject().put("from", "pet").put("text", "Xaloc: Hola!")
            .put("speaker_id", "xaloc").put("speaker_name", "Xaloc"))
        val done = api.parseWindStreamEvent("done", JSONObject()
            .put("reply", JSONObject().put("wind", "xaloc").put("text", "Hola!"))
            .put("history", hist).put("actions", JSONArray()).toString())
        assertTrue(done is GregalApi.VentStreamEvent.DoneRotllana)
        val d = done as GregalApi.VentStreamEvent.DoneRotllana
        assertEquals("xaloc", d.wind)
        assertEquals(1, d.history.size)
        assertEquals("xaloc", d.history[0].speakerId)
    }

    @Test fun activityAndProgressAreObservedNotInvented() {
        val event = api.parseWindStreamEvent("activity", """{"phase":"tool","tool":"read","step":3,"arguments":"private"}""")
        assertEquals(GregalApi.VentStreamEvent.Activity("tool", "read", 3), event)
        val live = VentLive(phase = "tool", tool = "read", step = 3, startedAt = 1000, lastEventAt = 11000)
        assertEquals("Llegint el projecte", windProgressLabel("ca", live))
        assertEquals("1:00 · Pas 3 · Sense novetats des de fa 50s", windProgressTiming("ca", live, 61000))
        // Amb el batec cada 10 s, 20 s de silenci encara són dos batecs: no és un encallament.
        assertNull(windStallNote("ca", live, 31000))
        assertEquals("Sense novetats des de fa 35s", windStallNote("ca", live, 46000))
        assertEquals("Receiving the reply", windProgressLabel("en", live.copy(writing = true)))
        assertFalse(windProgressLabel("en", VentLive()).contains("queue position"))
    }

    @Test
    fun parseErrorIBuits() {
        val err = api.parseWindStreamEvent("error", """{"error":"boom"}""")
        assertEquals("boom", (err as GregalApi.VentStreamEvent.Error).message)
        assertNull(api.parseWindStreamEvent("token", ""))
        assertNull(api.parseWindStreamEvent("token", "no-json"))
        assertNull(api.parseWindStreamEvent("desconegut", """{"a":1}"""))
    }

    /**
     * El batec del transport (ping, cada 15 s) ha d'arribar com a Ping: si es
     * descartava, una eina llarga feia sortir «sense novetats des de fa N s»
     * com si el torn s'hagués encallat.
     */
    @Test fun pingIsATransportBeatNotProgress() {
        assertEquals(GregalApi.VentStreamEvent.Ping, api.parseWindStreamEvent("ping", "{}"))
        // El batec no és progrés: no inventa cap fase ni cap eina.
        val live = VentLive(phase = "tool", tool = "read", step = 2, startedAt = 1000, lastEventAt = 1000)
        assertEquals("Llegint el projecte", windVisibleWork("ca", live))
        assertNull(windVisibleWork("ca", live.copy(phase = "working")))
    }

    /** Diverses feines alhora: el que arriba tard torna perquè s'enviï després. */
    @Test fun steerUnreadCarriesTheLateMessages() {
        val e = api.parseWindStreamEvent("steer_unread", """{"texts":["i mira el temps", " ", "i el correu"]}""")
        assertEquals(listOf("i mira el temps", "i el correu"), (e as GregalApi.VentStreamEvent.SteerUnread).texts)
        assertNull(api.parseWindStreamEvent("steer_unread", """{"texts":[]}"""))
    }
}
