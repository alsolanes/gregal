package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import xyz.solanes.gregal.data.GregalApi.VentStreamEvent

/** Del flux d'un torn al rastre del punt: què hi entra, en quin ordre i com es diu. */
class TurnTraceTest {
    private fun run(vararg events: VentStreamEvent): TurnTrace =
        events.fold(TurnTraceLogic.start(1L)) { t, e -> TurnTraceLogic.reduce(t, e) }

    private fun think(text: String) = VentStreamEvent.Trace("thinking", step = 1, text = text)
    private fun tool(id: String, name: String, args: String) = VentStreamEvent.Trace("tool", step = 1, id = id, tool = name, args = args)
    private fun result(id: String, name: String, out: String, ok: Boolean = true) =
        VentStreamEvent.Trace("tool_result", step = 1, id = id, tool = name, result = out, ok = ok)

    @Test fun `el pensament, les eines i el text queden en ordre`() {
        val t = run(
            VentStreamEvent.Activity("model", step = 1),
            think("Primer miro "), think("l'índex."),
            tool("t1", "read", """{"path":"web/index.html"}"""),
            VentStreamEvent.Activity("tool", "read", 1),
            result("t1", "read", "<html>…</html>"),
            VentStreamEvent.Activity("tool_done", "read", 1),
            tool("t2", "bash", """{"command":"npm test"}"""),
            result("t2", "bash", "ERROR: exit status 1\n1 failing", ok = false),
            VentStreamEvent.Token("Ho he "), VentStreamEvent.Token("mirat."),
        )
        assertEquals(listOf(TraceKind.Thinking, TraceKind.Tool, TraceKind.Tool, TraceKind.Text), t.items.map { it.kind })
        assertEquals("Primer miro l'índex.", t.items[0].text)
        assertEquals(StepState.Ok, t.items[0].state)
        assertEquals("web/index.html", t.items[1].args.substringAfter("\"path\":\"").substringBefore('"'))
        assertEquals(StepState.Ok, t.items[1].state)
        assertEquals("<html>…</html>", t.items[1].text)
        assertEquals(StepState.Failed, t.items[2].state)
        assertEquals("Ho he mirat.", t.items[3].text)
        assertEquals(StepState.Running, t.items[3].state)
        assertEquals("el text no compta com a pas", 3, t.steps)
        assertTrue(t.rich)
    }

    @Test fun `una ordre que surt malament es marca encara que el servidor no ho digui`() {
        val t = run(tool("t1", "bash", """{"command":"make"}"""), result("t1", "bash", "ERROR: exit status 2\nno rule"))
        assertEquals(StepState.Failed, t.items.single().state)
    }

    @Test fun `amb un servidor antic les eines surten de l'activity, sense arguments`() {
        val t = run(
            VentStreamEvent.Activity("model", step = 1),
            VentStreamEvent.Activity("tool", "web_search", 1),
            VentStreamEvent.Activity("tool_done", "web_search", 1),
            VentStreamEvent.Activity("tool", "web_fetch", 2),
        )
        assertEquals(listOf("web_search", "web_fetch"), t.items.map { it.tool })
        assertEquals(listOf(StepState.Ok, StepState.Running), t.items.map { it.state })
        assertFalse(t.rich)
        assertEquals("en acabar res no queda en marxa", StepState.Ok, TurnTraceLogic.finish(t).items.last().state)
    }

    @Test fun `una fase tanca el text especulatiu i el que no canvia no publica`() {
        val t = run(VentStreamEvent.Token("{\"pa"), VentStreamEvent.Phase("working"))
        assertEquals(StepState.Ok, t.items.single().state)
        val long = run(VentStreamEvent.Token("x".repeat(TurnTraceLogic.TEXT_PREVIEW)))
        assertSame("passat el començament, cap token més no fa una llista nova", long, TurnTraceLogic.reduce(long, VentStreamEvent.Token("més")))
        assertSame(long, TurnTraceLogic.reduce(long, VentStreamEvent.Activity("responding", step = 2)))
    }

    @Test fun `la línia del punt diu què fa ara en paraules`() {
        val reading = run(tool("t1", "read", """{"path":"web/index.html"}"""))
        assertEquals("Llegint web/index.html", TurnTraceLogic.nowLabel("ca", reading, VentLive(phase = "tool", tool = "read")))
        assertEquals("Reading web/index.html", TurnTraceLogic.nowLabel("en", reading, VentLive(phase = "tool", tool = "read")))
        val testing = run(tool("t2", "bash", """{"command":"npm test"}"""))
        assertEquals("Executant npm test", TurnTraceLogic.nowLabel("ca", testing, VentLive(phase = "tool", tool = "bash")))
        assertEquals("Pensant…", TurnTraceLogic.nowLabel("ca", run(think("hmm")), VentLive(phase = "thinking")))
        assertEquals("Escrivint…", TurnTraceLogic.nowLabel("ca", reading, VentLive(writing = true)))
        assertEquals("Esperant…", TurnTraceLogic.nowLabel("ca", run(), VentLive(phase = "waiting")))
        // Servidor antic: només el nom de l'eina.
        assertEquals("Cercant al web", TurnTraceLogic.nowLabel("ca", run(), VentLive(phase = "tool", tool = "web_search")))
    }

    @Test fun `n passos`() {
        assertEquals("1 pas", TurnTraceLogic.stepsLabel("ca", 1))
        assertEquals("4 passos", TurnTraceLogic.stepsLabel("ca", 4))
        assertEquals("4 steps", TurnTraceLogic.stepsLabel("en", 4))
        assertEquals("la clau no depèn dels espais del final", TurnTraceLogic.key("x", "Fet. "), TurnTraceLogic.key("x", "Fet."))
    }

    @Test fun `l'event trace es llegeix del flux i el que no coneix s'ignora`() {
        val api = GregalApi("http://127.0.0.1:9", "")
        val e = api.parseWindStreamEvent("trace", """{"kind":"tool_result","step":2,"id":"t9","tool":"bash","ok":false,"result":"ERROR: x","extra":1}""")
        assertEquals(VentStreamEvent.Trace("tool_result", 2, "t9", "bash", result = "ERROR: x", ok = false), e)
        assertEquals(null, api.parseWindStreamEvent("trace", """{"step":1}"""))
        assertEquals(null, api.parseWindStreamEvent("una_cosa_nova", """{"a":1}"""))
    }
}
