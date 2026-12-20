package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import xyz.solanes.gregal.GregalApi.WindStreamEvent

/** Un encàrrec en segon pla: el rastre que es llegeix a trossos i què fa ara. */
class EncarrecTraceTest {
    private fun think(step: Int, text: String) = WindStreamEvent.Trace("thinking", step = step, text = text)
    private fun tool(step: Int, id: String, name: String, args: String) = WindStreamEvent.Trace("tool", step = step, id = id, tool = name, args = args)
    private fun result(step: Int, id: String, name: String, out: String, ok: Boolean = true) =
        WindStreamEvent.Trace("tool_result", step = step, id = id, tool = name, result = out, ok = ok)
    private fun page(seq: Int, vararg events: WindStreamEvent.Trace, truncated: Boolean = false) =
        EncarrecTracePage(state = "running", running = true, seq = seq, events = events.toList(), truncated = truncated)

    @Test fun `es llegeix del servidor amb el seq i en ordre`() {
        val dto = GregalJson.decodeFromString<EncarrecTraceDto>(
            """{"id":"enc-1","state":"running","running":true,"seq":4,"events":[
              {"seq":3,"at":"2026-12-09T10:00:02Z","kind":"tool","step":2,"id":"c1","tool":"bash","args":"{\"command\":\"npm test\"}"},
              {"seq":4,"at":"2026-12-09T10:00:03Z","kind":"tool_result","step":2,"id":"c1","tool":"bash","ok":true,"result":"ok"},
              {"seq":2,"at":"2026-12-09T10:00:01Z","kind":"thinking","step":2,"text":"Provo"}]}""",
        )
        val p = dto.toPage()
        assertEquals(4, p.seq)
        assertTrue(p.running)
        assertEquals(listOf("thinking", "tool", "tool_result"), p.events.map { it.kind })
        assertEquals(false, p.truncated)
    }

    @Test fun `el pensament d'un pas que creix substitueix el que hi havia`() {
        var t = EncarrecLogic.merge(null, "enc-1", page(1, think(1, "Miro ")))
        t = EncarrecLogic.merge(t, "enc-1", page(2, think(1, "Miro el projecte.")))
        assertEquals(1, t.trace.items.size)
        assertEquals("Miro el projecte.", t.trace.items.single().text)
        assertEquals(2, t.seq)
        // Un altre pas és un altre bloc, encara que no hi hagi cap eina entremig.
        t = EncarrecLogic.merge(t, "enc-1", page(3, think(2, "Ara compilo.")))
        assertEquals(listOf("Miro el projecte.", "Ara compilo."), t.trace.items.map { it.text })
        assertEquals(listOf(StepState.Ok, StepState.Running), t.trace.items.map { it.state })
    }

    @Test fun `cada eina s'aparella amb el seu resultat, encara que arribin en trossos diferents`() {
        var t = EncarrecLogic.merge(null, "enc-1", page(2, think(1, "Compilo."), tool(1, "c1", "bash", """{"command":"./gradlew assembleDebug"}""")))
        assertEquals(StepState.Running, t.trace.items.last().state)
        t = EncarrecLogic.merge(t, "enc-1", page(3, result(1, "c1", "bash", "ERROR: exit status 1\nBUILD FAILED", ok = false)))
        assertEquals(listOf(TraceKind.Thinking, TraceKind.Tool), t.trace.items.map { it.kind })
        assertEquals(StepState.Failed, t.trace.items.last().state)
        assertEquals("ERROR: exit status 1\nBUILD FAILED", t.trace.items.last().text)
        assertEquals(2, t.trace.steps)
    }

    @Test fun `un id de crida repetit en un altre tram és una crida nova`() {
        var t = EncarrecLogic.merge(null, "enc-1", page(2,
            tool(1, "call_0", "read", """{"path":"a.kt"}"""), result(1, "call_0", "read", "A")))
        t = EncarrecLogic.merge(t, "enc-1", page(4,
            tool(5, "call_0", "edit", """{"path":"b.kt"}"""), result(5, "call_0", "edit", "ok")))
        assertEquals(listOf("read", "edit"), t.trace.items.map { it.tool })
        assertEquals(listOf("A", "ok"), t.trace.items.map { it.text })
        assertEquals(listOf(StepState.Ok, StepState.Ok), t.trace.items.map { it.state })
    }

    @Test fun `res de nou no canvia el rastre`() {
        val t = EncarrecLogic.merge(null, "enc-1", page(2, think(1, "Hola")))
        assertSame(t, EncarrecLogic.merge(t, "enc-1", page(2)))
    }

    @Test fun `truncated o un seq que torna enrere fan començar de nou`() {
        val t = EncarrecLogic.merge(null, "enc-1", page(40, think(1, "Hola"), tool(1, "c1", "bash", "{}")))
        val cut = page(60, think(9, "Tros"), truncated = true)
        assertTrue(EncarrecLogic.restart(t, cut))
        val reset = EncarrecLogic.merge(t, "enc-1", cut)
        assertEquals(0, reset.seq)
        assertTrue(reset.trace.items.isEmpty())
        // El servidor s'ha reiniciat: el seu comptador és més petit que el nostre.
        assertTrue(EncarrecLogic.restart(t, page(3, think(1, "De nou"))))
        assertFalse(EncarrecLogic.restart(t, page(41)))
        assertFalse("sense res abans no cal tornar a començar", EncarrecLogic.restart(null, page(3)))
    }

    @Test fun `en acabar res no queda en marxa`() {
        val t = EncarrecLogic.merge(null, "enc-1", page(2, think(1, "Penso"), tool(1, "c1", "bash", """{"command":"make"}""")))
        val done = EncarrecLogic.end(t)
        assertTrue(done.ended)
        assertTrue(done.trace.items.none { it.state == StepState.Running })
        assertSame(done, EncarrecLogic.end(done))
    }

    @Test fun `el que fa ara, amb el verb de l'eina i l'objectiu`() {
        fun e(tool: String, now: String = "", state: String = "running") = WindEncarrec(state = state, nowTool = tool, now = now)
        assertEquals("Executant: ./gradlew assembleDebug", EncarrecLogic.nowLabel(e("bash", "./gradlew assembleDebug"), "ca"))
        assertEquals("Running: npm run build", EncarrecLogic.nowLabel(e("bash", "npm run build"), "en"))
        assertEquals("Editant: app/src/Main.kt", EncarrecLogic.nowLabel(e("edit", "app/src/Main.kt"), "ca"))
        assertEquals("Llegint: docs/README.md", EncarrecLogic.nowLabel(e("read", "docs/README.md"), "ca"))
        assertEquals("Preparant la resposta…", EncarrecLogic.nowLabel(e(""), "ca"))
        assertEquals("Preparing a response…", EncarrecLogic.nowLabel(e("", state = "live"), "en"))
        assertEquals("Executant una ordre", EncarrecLogic.nowLabel(e("bash"), "ca"))
        assertEquals("Fent servir calendar", EncarrecLogic.nowLabel(e("calendar"), "ca"))
        assertNull("espera la teva resposta: ja ho diu la línia", EncarrecLogic.nowLabel(e("bash", "make", state = "waiting"), "ca"))
        assertNull(EncarrecLogic.nowLabel(e("bash", "make", state = "done"), "ca"))
    }

    @Test fun `des de quan hi és`() {
        val at = "2026-12-09T10:00:00Z"
        val t0 = java.time.Instant.parse(at).toEpochMilli()
        val e = WindEncarrec(state = "running", nowTool = "bash", now = "npm test", nowAt = at)
        assertEquals("Executant: npm test · des de fa 40 s", EncarrecLogic.nowLine(e, "ca", t0 + 40_000))
        assertEquals("Running: npm test · for 2 min", EncarrecLogic.nowLine(e, "en", t0 + 125_000))
        assertEquals("Executant: npm test", EncarrecLogic.nowLine(e.copy(nowAt = ""), "ca", t0))
        assertNull(EncarrecLogic.since("no és una hora", t0, "ca"))
    }

    @Test fun `els camps nous es llegeixen del servidor`() {
        val dto = GregalJson.decodeFromString<EncarrecsDto>(
            """{"items":[{"id":"enc-1","state":"running","steps":12,"active_s":95,"now_tool":"bash","now":"go test ./...","now_at":"2026-12-09T10:00:00Z","trace":true}]}""",
        )
        val e = dto.items.single()
        assertEquals("bash", e.nowTool)
        assertEquals("go test ./...", e.now)
        assertEquals("2026-12-09T10:00:00Z", e.nowAt)
        assertTrue(e.trace)
        // Amb rastre, els passos els compta el rastre: la línia no en porta un segon.
        assertEquals("Treballant en segon pla · 2 min", EncarrecLogic.line(e, "ca"))
        assertEquals("Treballant en segon pla · 2 min", EncarrecLogic.line(e.copy(trace = false), "ca"))
    }

    // Quan un que treballava en segon pla acaba, el xat es torna a llegir; un
    // que ja era acabat o un que encara treballa no el fan llegir.
    @Test fun aTaskThatJustEndedReloadsTheChat() {
        val running = WindEncarrec(id = "e1", state = "running")
        assertTrue(EncarrecLogic.justEnded(listOf(running), listOf(running.copy(state = "done"))))
        assertTrue(EncarrecLogic.justEnded(listOf(running), listOf(running.copy(state = "blocked"))))
        assertFalse(EncarrecLogic.justEnded(listOf(running), listOf(running)))
        assertFalse(EncarrecLogic.justEnded(listOf(running.copy(state = "done")), listOf(running.copy(state = "done"))))
        assertFalse(EncarrecLogic.justEnded(emptyList(), listOf(running.copy(state = "done"))))
    }
}
