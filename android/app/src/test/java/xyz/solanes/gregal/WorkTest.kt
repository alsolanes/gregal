package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class WorkTest {
    @Test
    fun miniJson() {
        val o = MiniJson.obj("""{"a":"x\ny","n":3,"l":[1,"b",true,null],"o":{"k":"é"}}""")!!
        assertEquals("x\ny", o["a"])
        assertEquals(3.0, o["n"])
        assertEquals(listOf(1.0, "b", true, null), o["l"])
        assertEquals("é", (o["o"] as Map<*, *>)["k"])
        assertNull(MiniJson.obj("{\"path\": \"trunc"))
        assertNull(MiniJson.obj("[1,2]"))
    }

    private fun bash(command: String, lang: String = "en") =
        summarizeTool("bash", "{\"command\":${jsonStr(command)}}", lang)

    private fun jsonStr(s: String) = "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n") + "\""

    @Test
    fun consecutiveExploringStepsFoldIntoOneRow() {
        fun tool(id: String, name: String, args: String) =
            WorkStep(id, StepKind.Tool, name, tool = name, explore = exploreTool(name, args))
        val steps = listOf(
            tool("1", "read", """{"path":"a.go"}"""),
            tool("2", "bash", """{"command":"ls src"}"""),
            WorkStep("n", StepKind.Note, "Note"),
            tool("3", "grep", """{"pattern":"x"}"""),
            tool("4", "edit", """{"path":"a.go"}"""),
            tool("5", "bash", """{"command":"cat a.go"}"""),
            tool("6", "glob", """{"pattern":"*.go"}"""),
            tool("7", "bash", """{"command":"sed -n 1,5p a.go"}"""),
        )
        assertEquals(
            listOf(listOf("1", "2"), listOf("n"), listOf("3"), listOf("4"), listOf("5", "6", "7")),
            foldExplore(steps).map { row -> row.map { it.id } },
        )
    }

    private fun args(vararg kv: Pair<String, String>) =
        kv.joinToString(",", "{", "}") { "${jsonStr(it.first)}:${jsonStr(it.second)}" }

    @Test
    fun outcomeFailsOnErrorsButAReadOnlyCommandThatFindsNothingIsQuiet() {
        val grep = args("command" to "grep -rn foo src")
        assertEquals(ToolOutcome("quiet", "sense resultats"), toolOutcome("bash", grep, "ERROR: exit: exit status 1\n", "ca"))
        assertEquals(ToolOutcome("quiet", "nothing found"), toolOutcome("bash", args("command" to "ls nope"), "ERROR: exit: exit status 2\nls: cannot access", "en"))
        // Una ordre que fa coses (o uns tests) que surt amb error sí que ha fallat.
        assertEquals(ToolOutcome("failed", "codi 2"), toolOutcome("bash", args("command" to "npm run build"), "ERROR: exit: exit status 2\nTS2304", "ca"))
        assertEquals(ToolOutcome("failed", "exit 127"), toolOutcome("bash", grep, "ERROR: exit: exit status 127\n", "en"))
        assertEquals(ToolOutcome("failed", ""), toolOutcome("read", args("path" to "a"), "ERROR: no such file", "en"))
        assertEquals(ToolOutcome("failed", ""), toolOutcome("bash", args("command" to "curl x"), "TOOL BLOCKED: patró bloquejat: curl", "en"))
        assertEquals(ToolOutcome("done", ""), toolOutcome("calendar", "{}", "No events.", "en"))
        // Sense l'«exit: » del mig també es llegeix el codi.
        assertEquals(ToolOutcome("failed", "exit 3"), toolOutcome("bash", grep, "ERROR: exit status 3\n", "en"))
    }

    @Test
    fun aQuietCallIsNotAFailedStepAndAFailedOneOpensRed() {
        val w = WorkGroup(started = 1)
            .add(WorkStep("g", StepKind.Tool, "Search", state = StepState.Running, tool = "bash", args = args("command" to "grep -rn foo src")))
            .add(WorkStep("b", StepKind.Tool, "Run", state = StepState.Running, tool = "bash", args = args("command" to "npm run build")))
            .add(WorkStep("x", StepKind.Tool, "Run", state = StepState.Running, tool = "bash", args = args("command" to "curl x")))
            .finishTool("g", "bash", "ERROR: exit: exit status 1\n", true)
            .finishTool("b", "bash", "ERROR: exit: exit status 2\nTS2304", true)
            .finishTool("x", "bash", "TOOL BLOCKED: patró bloquejat: curl", false)
        assertEquals(listOf(StepState.Ok, StepState.Failed, StepState.Failed), w.steps.map { it.state })
        assertEquals(ToolOutcome("quiet", "sense resultats"), stepChip(listOf(w.steps[0]), "ca").second)
        assertEquals(ToolOutcome("failed", "codi 2"), stepChip(listOf(w.steps[1]), "ca").second)
        assertEquals(ToolOutcome("running", ""), stepChip(listOf(WorkStep("r", StepKind.Tool, "Run", state = StepState.Running, tool = "bash")), "ca").second)
    }

    @Test
    fun workGroupLifecycle() {
        var w = WorkGroup(started = 1000)
        w = w.add(WorkStep("c1", StepKind.Tool, "Read", "a.py", state = StepState.Running, tool = "read"))
        w = w.add(WorkStep("c2", StepKind.Tool, "Run", "go test", state = StepState.Running, tool = "bash"))
        w = w.finishTool("c1", "read", "1: hola", false)
        assertEquals(StepState.Ok, w.steps[0].state)
        assertEquals("1: hola", w.steps[0].detail)
        // Sense id: tanca l'últim en curs amb el mateix nom.
        w = w.finishTool("", "bash", "ERROR: exit 1", toolOutputFailed("ERROR: exit 1"))
        assertEquals(StepState.Failed, w.steps[1].state)
        assertEquals(2, w.toolCount)
        assertEquals(1, w.failedCount)
        assertTrue(w.running)
        w = w.upsert(WorkStep("dx", StepKind.Delegate, "Subagent", state = StepState.Running))
        w = w.upsert(WorkStep("dx", StepKind.Delegate, "Subagent", state = StepState.Ok))
        assertEquals(3, w.steps.size)
        w = w.add(WorkStep("c3", StepKind.Tool, "Read", state = StepState.Running)).close(5000, failed = false)
        assertFalse(w.running)
        assertEquals(StepState.Ok, w.steps.last().state)
    }

    @Test
    fun progressAndDurations() {
        assertEquals("think", progressLine(mapOf("phase" to "model", "state" to "receiving", "reasoning" to "40", "text" to "0", "tool" to "0"), "en").first)
        assertEquals("write", progressLine(mapOf("phase" to "model", "state" to "receiving", "reasoning" to "40", "text" to "12", "tool" to "0"), "en").first)
        assertEquals("model", progressLine(mapOf("phase" to "model", "state" to "waiting"), "en").first)
        assertEquals("Running · Run", progressLine(mapOf("phase" to "tools", "tools" to "bash"), "en").second)
        assertEquals("8s", shortDuration(8_400))
        assertEquals("1m 05s", shortDuration(65_000))
        assertEquals("1h 02m", shortDuration(3_720_000))
    }

    @Test
    fun progressFromOldServerWithoutNewFields() {
        fun line(vararg kv: Pair<String, String>) = progressLine(mapOf("phase" to "model") + kv, "ca")
        assertEquals("Esperant el model…", line("state" to "waiting").second)
        assertEquals("Escrivint…", line("state" to "receiving", "reasoning" to "40", "text" to "12", "tool" to "0").second)
        assertEquals("Escrivint…", line("state" to "receiving").second)
        assertEquals("", line("state" to "receiving", "reasoning" to "40", "text" to "0", "tool" to "0").third)
        assertEquals("Executant · Executa", progressLine(mapOf("phase" to "tools", "tools" to "bash"), "ca").second)
    }

    @Test
    fun friendlyErrors() {
        assertTrue(friendlyError("model step stopped after 4m0s of inactivity", "en").startsWith("The model went quiet"))
        assertTrue(friendlyError("HTTP 401 from https://opencode.ai/zen/v1", "ca").contains("clau d'API"))
        assertFalse(friendlyError("HTTP 401 from https://opencode.ai/zen/v1", "en").contains("https://"))
        assertEquals("something odd", friendlyError("something odd", "en"))
    }

    @Test
    fun stoppedTurnIsNotAnError() {
        val w = WorkGroup(started = 1L).close(10L, failed = true, stopped = true)
        org.junit.Assert.assertFalse(w.failed)
        org.junit.Assert.assertTrue(w.stopped)
        val f = WorkGroup(started = 1L).close(10L, failed = true)
        org.junit.Assert.assertTrue(f.failed)
        org.junit.Assert.assertFalse(f.stopped)
    }

    // La frase d'unes crides, com sentence() de tool-summary.js: compta les ordres i té la forma en curs.
    @Test
    fun toolSentenceCountsCommandsAndSaysWhatItIsDoing() {
        val run = "bash" to "{\"command\":\"python app.py\"}"
        val edit = "edit" to "{\"path\":\"calc.py\"}"
        assertEquals("Ran a command", toolSentence(listOf(run), "en"))
        assertEquals("Ran 3 commands", toolSentence(listOf(run, run, run), "en"))
        assertEquals("Ha editat fitxers i ha executat 2 ordres", toolSentence(listOf(edit, run, run), "ca"))
        assertEquals("Ha editat fitxers", toolSentence(listOf(edit, run), "ca"))
        assertEquals("Executant 2 ordres…", toolSentence(listOf(run, run), "ca", running = true))
        assertEquals("Editing files…", toolSentence(listOf(edit), "en", running = true))
        assertEquals("", toolSentence(emptyList(), "en"))
    }
}
