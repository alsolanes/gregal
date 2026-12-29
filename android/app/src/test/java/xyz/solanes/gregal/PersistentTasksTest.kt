package xyz.solanes.gregal

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class PersistentTasksTest {
    private val worker = PersistentModel("local writer", "w", true, true, true)
    private val reviewer = PersistentModel("reviewer", "r", true, false, true)
    private val local = PersistentModel("local choice", "t", true, true, true, true)
    private val index = PersistentIndex(models = mapOf("draft" to worker, "code" to worker, "inspect" to worker, "reviewer" to reviewer),
        workspace = "folder", maxMinutes = 90, maxRounds = 20, checks = listOf("go test ./..."))
    private val spec = PersistentSpec("Summarise the brief", "draft", 30, 3, listOf("Two lines"))
    private val id = "a".repeat(32)

    @Test fun detectedAgentCanPreviewPersonalityWithoutSkills() {
        val batch = agentBatch(emptyList(), "Ada", emptySet(), false, personaOnly = true)
        assertEquals("Ada", batch.getString("Create"))
        assertEquals(0, batch.getJSONArray("Items").length())
        assertFalse(batch.has("Confirm"))
        assertTrue(runCatching { agentBatch(emptyList(), "Ada", emptySet(), false) }.isFailure)
    }

    @Test fun importingAnAgentSendsOnlyTheSelectedInstructionsAndDoesNotConfirm() {
        val cards = listOf(ImportCard("research", "notes", "Ada"))
        val body = agentBatch(cards, " Ada ", emptySet(), false)
        assertEquals("Ada", body.getString("Create"))
        assertFalse(body.has("Confirm"))
        assertEquals("notes", body.getJSONArray("Items").getJSONObject(0).getString("Body"))
        assertFalse(agentBatch(cards, "", setOf("gregal"), false).has("Create"))
        assertTrue(agentBatch(cards, "", emptySet(), true).getBoolean("Shared"))
    }

    @Test fun aPersistentCommandOrTaskDoesNotRedirectALiveTurn() {
        assertNull(persistentAction("Rectifica", enabled = false))
        assertNull(persistentAction("   ", enabled = true))
        assertEquals(PersistentChatAction.TOGGLE, persistentAction("  /Persistent  ", enabled = false))
        assertEquals(PersistentChatAction.TOGGLE, persistentAction("/persistent", enabled = true))
        assertEquals(PersistentChatAction.TOGGLE, persistentAction("![foto](gregal-image:img) @foto.png /persistent", false))
        assertEquals(PersistentChatAction.TASK, persistentAction("Tancar la caixa", enabled = true))
        assertNull(persistentAction("/persistent i un text", enabled = false))
    }

    @Test fun chatModeUsesServerLimitsAndTheNormalStartProtocol() {
        val spec = persistentChatSpec(index, "  Revisió ", "draft")
        assertEquals(90, spec.minutes)
        assertEquals(20, spec.rounds)
        val start = persistentRun(index, spec, worker)!!
        assertEquals("Revisió", start.getJSONObject("spec").getString("task"))
        assertEquals("", start.getString("workspace"))
        assertEquals("start", start.getString("action"))
        assertNull(persistentRun(index.copy(gated = true), spec, worker))
    }

    @Test fun onlyDraftsOnCapableServersCanCarryAnExplicitWind() {
        val supported = index.copy(windDrafts = true)
        val start = persistentRun(supported, spec, worker, wind = "ada")!!
        assertEquals("ada", start.getString("wind"))
        assertFalse(start.getJSONObject("spec").has("wind"))
        assertNull(persistentRun(index, spec, worker, wind = "ada"))
        assertNull(persistentRun(supported, spec.copy(scope = "code"), worker, wind = "ada"))
        val previous = PersistentDetail(id, spec, PersistentResult("paused"), worker, worker, wind = "ada")
        assertNull(persistentRun(supported, spec, worker, resume = previous, wind = "ona"))
        assertFalse(persistentRun(supported, spec, worker, resume = previous)!!.has("wind"))
        assertFalse(persistentRun(index, spec, worker)!!.has("wind"))
        assertTrue(persistentFailure(ApiException("HTTP 409: wind_changed"), false, true).contains("vent original"))
    }

    @Test fun reviewUsesTheChosenWorkerUnlessExplicitlyChanged() {
        val body = persistentRun(index, spec, local, reviewer)!!
        assertEquals("start", body.getString("action"))
        assertTrue(body.getBoolean("localWorker"))
        assertFalse(body.getBoolean("localReviewer"))
        assertEquals("t", body.getString("target"))
        assertEquals("t", body.getString("reviewTarget"))
        assertEquals("", body.getString("workspace"))
        assertEquals("Two lines", body.getJSONObject("spec").getJSONArray("criteria").getString(0))
        val other = persistentRun(index, spec.copy(reviewer = true), worker, local)!!
        assertTrue(other.getBoolean("localReviewer"))
        assertEquals("t", other.getString("reviewTarget"))
    }

    @Test fun invalidSettingsAndUnexpectedTargetsAreNeverSubmitted() {
        for (invalid in listOf(spec.copy(minutes = 0), spec.copy(rounds = 21), spec.copy(task = " "),
            spec.copy(check = "go test ./..."), spec.copy(scope = "code", check = "unknown"),
            spec.copy(criteria = List(7) { "check" }), spec.copy(criteria = listOf("x".repeat(501)))))
            assertNull(persistentRun(index, invalid, worker))
        assertNull(persistentRun(index.copy(gated = true), spec, worker))
        assertNull(persistentRun(index, spec, worker.copy(target = "different")))
        assertNull(persistentRun(index, spec, local.copy(local = false)))
        assertNull(persistentRun(index, spec.copy(reviewer = true), worker, reviewer.copy(allowed = false)))
    }

    @Test fun resumeKeepsWorkspaceAndHistoryAndRequiresAnOpenTask() {
        val code = spec.copy(scope = "code", check = "go test ./...")
        val d = PersistentDetail(id, code, PersistentResult("paused"), worker, worker, workspace = index.workspace)
        val a = persistentRun(index, code.copy(rounds = 4), worker, resume = d)!!
        assertEquals("resume", a.getString("action"))
        assertEquals(id, a.getString("id"))
        assertEquals(4, a.getJSONObject("renew").getInt("rounds"))
        assertFalse(a.has("spec"))
        assertNull(persistentRun(index, code.copy(check = "none"), worker, resume = d))
        assertNull(persistentRun(index.copy(workspace = "other"), code, worker, resume = d))
        for (state in listOf("done", "stopped", "running", "queued", "stopping")) {
            assertNull(persistentRun(index, code, worker, resume = d.copy(result = PersistentResult(state))))
        }
    }

    @Test fun liveRoundNeverReusesOldTotalsAndModelAliasesStayUnambiguous() {
        assertNull(persistentProgress(true, 0, 9, false))
        assertEquals("Pas 1", persistentProgress(true, 1, 9, false))
        assertEquals("Step 3", persistentProgress(true, 3, 9, true))
        assertEquals("12 passos", persistentProgress(false, 3, 12, false))
        assertEquals("Local · Halogen · Qwen3.8 Flash Next",
            persistentModelLabel(local.copy(name = "halogen / halogen-qwen3.8-flash-next")))
        assertEquals("DeepSeek V4.1 Flash",
            persistentModelLabel(reviewer.copy(name = "deepseek / deepseek-v4.1-flash")))
        assertEquals("local writer", persistentModelLabel(worker))
    }

    @Test fun activityHasOneLabelEvenBeforeTheFirstFileIsRead() {
        assertEquals("Inspecció de només lectura", persistentActivityLabel("ca", "work", "inspect", null))
        val read = PersistentAction("read", 1, "folder/project/pagina.html", "ok")
        val done = persistentActivityLabel("ca", "work", "inspect", read)
        assertTrue(done.contains("pagina.html") && !done.contains("folder"))
        assertEquals("Ha cercat fitxers", persistentActivityLabel("ca", "work", "inspect", PersistentAction("glob", state = "ok")))
        assertEquals("Searching the project", persistentActivityLabel("en", "work", "inspect", PersistentAction("grep", state = "running")))
        assertEquals("Resumint la resposta", persistentStatus("running", "summarize", false))
        assertTrue(persistentActivityLabel("en", "work", "inspect", read.copy(state = "failed")).startsWith("Failed"))
        assertEquals("Contrasta el resultat amb els criteris", persistentActivityLabel("ca", "review", "inspect", read))
    }

    @Test fun statusComesFromTheResultAndNotAnOldStage() {
        assertEquals("1 pas", persistentSteps(1, false))
        assertEquals("2 steps", persistentSteps(2, true))
        assertTrue(persistentReason("invalid_review", false).orEmpty().contains("veredicte"))
        assertTrue(persistentReason("restart", true).orEmpty().contains("checkpoint"))
        assertNull(persistentReason("internal_data", false))
        assertTrue(persistentUnconfirmed(java.io.IOException()))
        assertTrue(persistentUnconfirmed(ApiException("HTTP 500: lost")))
        assertFalse(persistentUnconfirmed(ApiException("HTTP 409: changed")))
        assertEquals("En revisió", persistentStatus("running", "review", false))
        assertEquals("A punt", persistentStatus("done", "work", false))
        assertEquals("Cal intervenir", persistentStatus("blocked", "work", false))
        assertEquals("bad\\u202etxt", visiblePersistentText("bad\u202etxt"))
    }

    @Test fun failedOrAmbiguousPostIsNeverReplayed() {
        GregalTestServer(status = { _, _ -> 500 }) { _, _ -> "{}" }.use { server ->
            assertTrue(runCatching { server.conn().api().persistentSubmit(JSONObject().put("action", "start")) }.isFailure)
            assertEquals(1, server.requests.size)
            assertTrue(server.requests.first().first.startsWith("POST /api/persistent "))
        }
    }

    @Test fun expiredPollConnectionDoesNotLoseOrRepeatAResume() {
        val payload = """{"id":"$id","worker":{},"reviewer":{},"result":{"status":"running"},"spec":{"scope":"inspect","task":"Test","minutes":3,"rounds":1}}"""
        GregalTestServer { request, _ -> if (request.startsWith("GET")) "{}" else payload }.use { server ->
            server.expireKeepAlive = true
            val api = server.conn().api()
            api.persistentIndex()
            val result = api.persistentSubmit(JSONObject().put("action", "resume").put("id", id))
            assertEquals("running", result.result.status)
            assertEquals(2, server.requests.size)
            assertEquals(1, server.requests.count { it.first.startsWith("POST") })
        }
    }

    @Test fun doNotReplayWhenAProxyAsksForImmediateRetry() {
        GregalTestServer(status = { _, _ -> 503 }) { _, _ -> "{}" }.use { server ->
            server.retryImmediately = true
            val api = server.conn().api()
            assertTrue(runCatching { api.persistentSubmit(JSONObject().put("action", "start")) }.isFailure)
            assertEquals(1, server.requests.size)
            assertTrue(runCatching { api.windSessionNew("gregal") }.isFailure)
            assertEquals(2, server.requests.size)
        }
    }

    @Test fun oldResponsesAndEmptyTaskListsAreSafe() {
        val payload = """{"id":"$id","worker":{},"reviewer":{},"result":{"status":"queued","history":null},"spec":{"scope":"draft","task":"Test","minutes":3,"rounds":1,"criteria":null}}"""
        GregalTestServer { request, _ -> when {
            request.contains("?local=1") -> """{"models":[],"offline":1}"""
            request.contains("?id=") -> payload
            else -> """{"tasks":null,"models":{},"maxRounds":12}"""
        } }.use { s ->
            val api = s.conn().api()
            assertTrue(api.persistentIndex().tasks.isEmpty())
            assertEquals(1, api.persistentCatalog().offline)
            assertTrue(api.persistentTask(id, "")!!.first.result.history.isEmpty())
            assertTrue(runCatching { api.persistentTask("f".repeat(32), "") }.isFailure)
            assertTrue(runCatching { api.persistentTask("../", "") }.isFailure)
            assertEquals(4, s.requests.size)
        }
    }
    @Test fun modeCommandsStaySeparate() {
        val inline = ChatPersistence().selectMode("/persistent")
        assertTrue(inline.inline && !inline.enabled)
        val goal = inline.selectMode("/objectiu")
        assertTrue(goal.enabled && !goal.inline)
        val normal = goal.selectMode("/normal")
        assertTrue(!normal.inline && !normal.enabled)
    }
}
