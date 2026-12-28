package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import xyz.solanes.gregal.GregalApi.WindStreamEvent

/** Del flux d'un torn al rastre del punt: què hi entra, en quin ordre i com es diu. */
class TurnTraceTest {
    @Test fun procedureSummaryUsesConfirmedReadsOnly() {
        val args = """{"name":"manual-lots"}"""
        val step = tool("s", "skill", args)
        val finished = run(step, result("s", "skill", ""))
        assertEquals("Ha consultat manual-lots", TurnTraceLogic.readLabel("ca", finished))
        assertEquals(null, TurnTraceLogic.readLabel("en", run(step)))
        assertEquals(null, TurnTraceLogic.readLabel("en", TurnTraceLogic.finish(run(step))))
        assertEquals(null, TurnTraceLogic.readLabel("en", run(step, result("s", "skill", "", false))))
        val saved = MsgWork(1300L, 9, listOf(
            MsgWorkStep("skill", args), MsgWorkStep("skill", args),
            MsgWorkStep("skill", """{"nom":"altres"}"""),
            MsgWorkStep("skill", """{"name":"ignored","file":"a"}"""),
            MsgWorkStep("skill", """{"name":"hidden","action":" SEARCH "}"""),
            MsgWorkStep("skill", """{"name":"failed"}""", failed = true),
            MsgWorkStep("skill", """{"name":"out","action":"save"}"""),
            MsgWorkStep("bash", args), MsgWorkStep("skill", "{...")
        ))
        assertEquals("Read manual-lots +1", TurnTraceLogic.readLabel("en", TurnTraceLogic.fromWork("r", saved)))
    }

    @Test fun skillActionsHaveDifferentLabelsAndNoBodyOrSearchTerm() {
        val save = """{"action":"save","name":"manual-lots","body":"PRIVATE"}"""
        val search = """{"action":"search","name":"PRIVATE"}"""
        assertEquals("Ha desat la skill · manual-lots", TurnTraceLogic.toolLine("ca", "skill", save, false))
        assertEquals("Searching skills", TurnTraceLogic.toolLine("en", "skill", search, true))
        assertEquals("Could not save the skill", TurnTraceLogic.skillLine("en", save, StepState.Failed))
    }

    @Test fun browserWaitExplainsTimedPausesAndConcealsConditions() {
        val timed = """{"action":"wait","seconds":21}"""
        assertEquals("Esperant la pàgina · 21 s", TurnTraceLogic.toolLine("ca", "browser", timed, true))
        assertEquals("Page wait · 21 s", TurnTraceLogic.toolLine("en", "browser", timed, false))
        val batch = """{"action":"batch","steps":[{"action":"click"},$timed]}"""
        assertEquals("Proves al navegador · espera de 21 s", TurnTraceLogic.toolLine("ca", "browser", batch, true))
        val until = """{"action":"wait","selector":"#private","seconds":21}"""
        assertEquals("Esperant la pàgina", TurnTraceLogic.toolLine("ca", "browser", until, true))
        val outside = """{"action":"wait","seconds":150}"""
        assertEquals("Waiting for the page", TurnTraceLogic.toolLine("en", "browser", outside, true))
    }

    @Test fun windowsFoldersKeepTheirLastSegmentWithoutLeakingTheWorkingDirectory() {
        val list = """{"command":"ls -la \"C:\\dev\\gregal\\projects\\Tresors del mar\""}"""
        assertEquals("Ha consultat la carpeta Tresors del mar", TurnTraceLogic.toolLine("ca", "bash", list, false))
        assertEquals("Inspecting the folder Tresors del mar", TurnTraceLogic.toolLine("en", "bash", list, true))
        val read = """{"command":"cat C:\\dev\\gregal\\projects\\joc\\script.js"}"""
        assertEquals("Ha llegit script.js", TurnTraceLogic.toolLine("ca", "bash", read, false))
        val mixed = """{"command":"ls \"C:\\dev\\gregal\" && npm run build"}"""
        assertFalse(TurnTraceLogic.toolLine("ca", "bash", mixed, false).contains("carpeta"))
        assertEquals("Ha llistat els fitxers del projecte", TurnTraceLogic.toolLine("ca", "bash", """{"command":"ls"}""", false))
    }

    @Test fun retryDoesNotEchoTheUnansweredRequestOrDropASeparateTurn() {
        val ask = GregalViewModel.PetMsg("user", "Comprova la web", ts = 20_921L)
        val answer = GregalViewModel.PetMsg("pet", "Fet")
        val previous = listOf(ask, answer)
        val stopped = previous + ask.copy(ts = 21_056L)
        assertEquals(previous, windBeforeSend(stopped, " Comprova la web "))
        assertEquals(previous, windBeforeSend(stopped + answer.copy(kind = "error"), ask.text))
        assertSame(previous, windBeforeSend(previous, ask.text))
        assertSame(stopped, windBeforeSend(stopped, "Comprova el joc"))
        for (msg in listOf(ask.copy(kind = "steer"), ask.copy(speakerId = "someone"), answer.copy(text = ask.text))) {
            val another = previous + msg
            assertSame(another, windBeforeSend(another, ask.text))
        }
    }

    @Test fun recoveredDraftStaysInItsThreadAfterHistorySync() {
        val m = GregalViewModel.PetMsg("user", "Revisa-ho", ts = 20_921L)
        val stopped = GregalViewModel.StoppedWind("gregal", "fil2", m)
        val history = listOf(m.copy(ts = 20_000L, id = "server-msg", pageStart = 8))
        assertTrue(stopped.matches("gregal", "fil2", history))
        assertFalse(stopped.matches("gregal", "fil1", history))
        assertFalse(stopped.matches("mestral", "fil2", history))
        assertFalse(stopped.matches("gregal", "fil2", history + m.copy(text = "Una altra cosa")))
        assertFalse(stopped.copy(message = m.copy(id = "prior-msg")).matches("gregal", "fil2", history))
    }

    @Test fun changingFileFeedbackIsReadableWithOldOrNewServers() {
        val short = """{"path":"projectes/far/index.html","summarized":true,"lines":127}"""
        assertEquals("Ha escrit far/index.html +127", TurnTraceLogic.toolLine("ca", "write", short, false))
        val broken = """{"path":"index.html","content":"<meta charset=…"""
        assertEquals("Canvi al fitxer", TurnTraceLogic.toolLine("ca", "write", broken, false))
        assertEquals("Ha llistat els fitxers del projecte", TurnTraceLogic.toolLine("ca", "glob", """{"pattern":"**/*"}""", false))
        assertEquals("12s · 2 passos · 1095 caràcters", TurnTraceLogic.workingExtra("ca", 12_500, 2, 1095))
        assertEquals("12s · 2 passos", TurnTraceLogic.workingExtra("ca", 12_500, 2, 22))
    }

    private fun run(vararg events: WindStreamEvent): TurnTrace =
        events.fold(TurnTraceLogic.start(1L)) { t, e -> TurnTraceLogic.reduce(t, e) }

    private fun think(text: String) = WindStreamEvent.Trace("thinking", step = 1, text = text)
    private fun tool(id: String, name: String, args: String) = WindStreamEvent.Trace("tool", step = 1, id = id, tool = name, args = args)
    private fun result(id: String, name: String, out: String, ok: Boolean = true) =
        WindStreamEvent.Trace("tool_result", step = 1, id = id, tool = name, result = out, ok = ok)

    @Test fun notificationMatchesProgressAndKeepsPrivateArgumentsOffTheScreen() {
        val open = tool("one", "read", """{"path":"private-name.txt"}""")
        val read = run(open, result("one", "read", "Private data"))
        for (stage in listOf(
            WindLive(phase = "model"), WindLive(phase = "preparing_tool", tool = "write"),
            WindLive(phase = "refocusing"), WindLive(writing = true),
        )) {
            assertEquals(TurnTraceLogic.nowLabel("ca", read, stage), TurnTraceLogic.notificationLabel("ca", read, stage))
        }
        val label = TurnTraceLogic.notificationLabel("ca", run(open), WindLive(phase = "tool", tool = "read"))
        assertEquals("Llegint el projecte", label)
        assertFalse(label.contains("private-name"))
    }

    @Test fun groupOnlyIdenticalCompletedActionsAndPreserveResults() {
        val ok = TraceItem("a", TraceKind.Tool, tool = "browser", args = """{"action":"batch"}""", state = StepState.Ok, text = "first")
        val second = ok.copy(key = "b", text = "second")
        val bad = ok.copy(key = "c", state = StepState.Failed)
        val current = ok.copy(key = "d", state = StepState.Running)
        val groups = groupTraceActions("ca", listOf(ok, second, bad, ok, current))
        assertEquals(listOf(listOf(ok, second), listOf(bad), listOf(ok), listOf(current)), groups)
        assertEquals("Pla actualitzat", TurnTraceLogic.toolLine("ca", "todowrite", "{}", false))
    }

    @Test fun browserCardUsesTheCurrentTurnOnly() {
        val open = tool("one", "browser", """{"action":"open"}""")
        val ok = result("one", "browser", "ok")
        assertFalse(run(think("x")).showTurnBrowser())
        assertFalse(run(open).showTurnBrowser())
        assertFalse(run(open, result("one", "browser", "ERROR", false)).showTurnBrowser())
        assertTrue(run(open, ok).showTurnBrowser())
        assertTrue(run(open, ok, tool("two", "browser", """{"action":"batch"}""")).showTurnBrowser())
        assertFalse(run(open, ok, tool("two", "browser", """{"action":"open"}""")).showTurnBrowser())
        assertFalse(run(open, ok, tool("two", "browser", """{"action":"close"}""")).showTurnBrowser())
        assertFalse(run(open, ok, tool("two", "publish", "{}")).showTurnBrowser())
        assertFalse(run(open, ok, tool("two", "question", "{}")).showTurnBrowser())
        assertFalse(run(open, ok, tool("two", "browser", """{"action":"close"}"""), result("two","browser","ok")).showTurnBrowser())
        assertEquals("Preparant el pas següent…", TurnTraceLogic.nowLabel("ca", run(think("x")), WindLive(phase = "preparing_tool")))
        assertEquals("Raonament", TurnTraceLogic.stepsLabel("ca", 0))
    }

    @Test fun pageReadsAreDescribedWithoutPrintingTheCommandOrAddress() {
        val simple = """{"command":"curl -fsSL https://example.test/data?key=private"}"""
        val combined = """{"command":"curl -s https://example.test; echo done"}"""
        val write = """{"command":"curl -s -o file https://example.test"}"""
        assertEquals("Llegint la pàgina web", TurnTraceLogic.toolLine("ca", "bash", simple, true))
        assertEquals("Read the web page", TurnTraceLogic.toolLine("en", "bash", simple, false))
        for (command in listOf(write, combined))
            assertFalse(TurnTraceLogic.toolLine("ca", "bash", command, false) == "Lectura de la pàgina web")
    }

    @Test fun `el pensament, les eines i el text queden en ordre`() {
        val t = run(
            WindStreamEvent.Activity("model", step = 1),
            think("Primer miro "), think("l'índex."),
            tool("t1", "read", """{"path":"web/index.html"}"""),
            WindStreamEvent.Activity("tool", "read", 1),
            result("t1", "read", "<html>…</html>"),
            WindStreamEvent.Activity("tool_done", "read", 1),
            tool("t2", "bash", """{"command":"npm test"}"""),
            result("t2", "bash", "ERROR: exit status 1\n1 failing", ok = false),
            WindStreamEvent.Token("Ho he "), WindStreamEvent.Token("mirat."),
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
            WindStreamEvent.Activity("model", step = 1),
            WindStreamEvent.Activity("tool", "web_search", 1),
            WindStreamEvent.Activity("tool_done", "web_search", 1),
            WindStreamEvent.Activity("tool", "web_fetch", 2),
        )
        assertEquals(listOf("web_search", "web_fetch"), t.items.map { it.tool })
        assertEquals(listOf(StepState.Ok, StepState.Running), t.items.map { it.state })
        assertFalse(t.rich)
        assertEquals("en acabar res no queda en marxa", StepState.Ok, TurnTraceLogic.finish(t).items.last().state)
    }

    @Test fun `una fase tanca el text especulatiu i el que no canvia no publica`() {
        val t = run(WindStreamEvent.Token("{\"pa"), WindStreamEvent.Phase("working"))
        assertEquals(StepState.Ok, t.items.single().state)
        val long = run(WindStreamEvent.Token("x".repeat(TurnTraceLogic.TEXT_PREVIEW)))
        assertSame("passat el començament, cap token més no fa una llista nova", long, TurnTraceLogic.reduce(long, WindStreamEvent.Token("més")))
        assertSame(long, TurnTraceLogic.reduce(long, WindStreamEvent.Activity("responding", step = 2)))
    }

    @Test fun `la línia del punt diu què fa ara en paraules`() {
        val reading = run(tool("t1", "read", """{"path":"web/index.html"}"""))
        assertEquals("Llegint web/index.html", TurnTraceLogic.nowLabel("ca", reading, WindLive(phase = "tool", tool = "read")))
        assertEquals("Reading web/index.html", TurnTraceLogic.nowLabel("en", reading, WindLive(phase = "tool", tool = "read")))
        val testing = run(tool("t2", "bash", """{"command":"npm test"}"""))
        assertEquals("Executant npm test", TurnTraceLogic.nowLabel("ca", testing, WindLive(phase = "tool", tool = "bash")))
        assertEquals("Preparant la resposta…", TurnTraceLogic.nowLabel("ca", run(think("hmm")), WindLive(phase = "thinking")))
        assertEquals("Escrivint…", TurnTraceLogic.nowLabel("ca", reading, WindLive(writing = true)))
        assertEquals("Esperant…", TurnTraceLogic.nowLabel("ca", run(), WindLive(phase = "waiting")))
        // Servidor antic: només el nom de l'eina.
        assertEquals("Cercant al web", TurnTraceLogic.nowLabel("ca", run(), WindLive(phase = "tool", tool = "web_search")))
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
        assertEquals(WindStreamEvent.Trace("tool_result", 2, "t9", "bash", result = "ERROR: x", ok = false), e)
        assertEquals(null, api.parseWindStreamEvent("trace", """{"step":1}"""))
        assertEquals(null, api.parseWindStreamEvent("una_cosa_nova", """{"a":1}"""))
    }
}
