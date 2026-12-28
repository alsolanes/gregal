package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp")
class PersistentScreenTest {
    @get:Rule val ui = createComposeRule()
    private val id = "a".repeat(32)
    private val model = """{"name":"Local model","target":"it","allowed":true,"local":true}"""
    private val index = """{"models":{"draft":$model},"maxMinutes":90,"maxSteps":45,"maxRounds":12,"tasks":[]}"""
    private val result = """{"id":"$id","spec":{"scope":"draft","task":"Prova","minutes":30,"rounds":4},"worker":$model,"reviewer":$model,"result":{"answer":"Una invitació","steps":1,"rounds":1,"status":"done"}}"""
    private fun waitFor(tag: String) {
        ui.waitUntil(8000) { ui.onAllNodesWithTag(tag).fetchSemanticsNodes().isNotEmpty() }
    }

    @Test fun aWindChatOpensTheSavedTaskAndShowsWhichSkillsWereConsultedWithoutResubmitting() {
        val draft = result.replace("\"result\":{", "\"wind\":\"ada\",\"windName\":\"Ada\",\"result\":{\"skills\":[\"revisio\"],")
        GregalTestServer { req, _ ->
            if (req.contains("?id=")) draft else index
        }.use { server ->
            ui.setContent { MaterialTheme { PersistentScreen(server.conn(), "ca", taskId = id) {} } }
            waitFor("persistent-copy")
            ui.onNodeWithText("Ada").assertExists()
            ui.onNodeWithText("Ha consultat revisio").assertExists()
            assertTrue(server.requests.any { it.first.contains("?id=$id") })
            assertFalse(server.requests.any { it.first.startsWith("POST") })
        }
    }

    @Test fun leavingForCodeKeepsTheDraftAndTheVerifiedResultWithoutReplay() {
        GregalTestServer { req, _ ->
            if (req.startsWith("POST") || req.contains("?id=")) result else index
        }.use { server ->
            var visible by mutableStateOf(true)
            ui.setContent { MaterialTheme {
                val tabs = rememberSaveableStateHolder()
                if (visible) tabs.SaveableStateProvider("persistent") {
                    PersistentScreen(server.conn(), "ca") { visible = false }
                }
            } }
            waitFor("persistent-new")
            ui.onNodeWithTag("persistent-new").performClick()
            ui.onNodeWithTag("persistent-task").performTextInput("Prova")
            ui.runOnIdle { visible = false }
            ui.onNodeWithTag("persistent-task").assertDoesNotExist()
            ui.runOnIdle { visible = true }
            waitFor("persistent-task")
            ui.onNodeWithTag("persistent-task").assertTextContains("Prova")
            ui.onNodeWithTag("persistent-start").performScrollTo().performClick()
            waitFor("persistent-copy")
            ui.onNodeWithText("A punt").assertExists()
            ui.onNodeWithText("1 pas", substring = true).assertExists()
            ui.runOnIdle { visible = false }
            ui.onNodeWithTag("persistent-copy").assertDoesNotExist()
            ui.runOnIdle { visible = true }
            waitFor("persistent-copy")
            ui.onNodeWithText("A punt").assertExists()
            assertEquals(1, server.requests.count { it.first.startsWith("POST") })
            ui.runOnIdle { visible = false }
            ui.waitForIdle()
        }
    }

    @Test fun reviewShowsTheExecutorSourceBesideTheMatchingQuote() {
        val m = PersistentModel("local model", "worker")
        val spec = PersistentSpec("Comprova la pista", "inspect", 30, 4, listOf("Revisa el títol"))
        val review = PersistentReview("CONTINUE", listOf(
            PersistentReview.Criterion(1, "OPEN", "Falta la durada."),
            PersistentReview.Criterion(2, "MET", "Títol comprovat.", "<title>Prova</title>"),
        ))
        val round = PersistentRound(1, 2, review = review, sources = listOf("", "joc/index.html:7"))
        val state = PersistentDetail(id, spec, PersistentResult("paused", history = listOf(round)), m, m)
        ui.setContent { MaterialTheme { PersistentProgress("ca", state, false, {}) {} } }
        ui.onNodeWithText("Ronda 1 · Pendent").performScrollTo().performClick()
        ui.onNodeWithTag("persistent-source-1-1", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("persistent-source-1-2", useUnmergedTree = true)
            .performScrollTo().assertIsDisplayed().assertTextEquals("joc/index.html:7")
        ui.onNodeWithText("«<title>Prova</title>»", useUnmergedTree = true).assertExists()
    }

    @Test fun roundKeepsProblemsAndLiteralEvidenceVisibleButFoldsLengthyPositiveNotes() {
        val m = PersistentModel("local model", "worker")
        val spec = PersistentSpec("Comprova el filtre", "inspect", 30, 4, listOf("Revisa el títol"))
        val explanation = "S’ha comprovat la funció `filtra`. " + "El filtre és correcte. ".repeat(9)
        val problem = "Falta **el títol**. " + "S’ha de revisar. ".repeat(10)
        val review = PersistentReview("CONTINUE", listOf(
            PersistentReview.Criterion(1, "MET", explanation, "const text = `**literal**`;"),
            PersistentReview.Criterion(2, "OPEN", problem),
        ))
        val round = PersistentRound(2, 1, review = review, sources = listOf("aplicacio.js:25", ""))
        val state = PersistentDetail(id, spec, PersistentResult("paused", history = listOf(round)), m, m)
        ui.setContent { MaterialTheme { PersistentProgress("ca", state, false, {}) {} } }
        val header = ui.onNodeWithText("Ronda 2 · Pendent")
        header.performScrollTo().performClick()
        ui.onNodeWithText("«const text = `**literal**`;»").assertExists()
        ui.onNodeWithText("Falta el títol.", substring = true).assertExists()
        ui.onNodeWithTag("persistent-explain-2-2").assertDoesNotExist()
        val notes = ui.onNodeWithText("S’ha comprovat la funció filtra.", substring = true)
        val toggle = ui.onNodeWithTag("persistent-explain-2-1")
        notes.assertDoesNotExist()
        toggle.performScrollTo().performClick()
        notes.performScrollTo().assertIsDisplayed()
        toggle.performScrollTo().performClick()
        notes.assertDoesNotExist()
        ui.onNodeWithText("Falta el títol.", substring = true).assertExists()
        header.performScrollTo().performClick()
        toggle.assertDoesNotExist()
    }

    @Test fun editShowsBothSidesAndStillRequiresReviewOfTheExactRequest() {
        val m = PersistentModel("local model", "worker")
        val spec = PersistentSpec("Actualitza l’avís", "code", 30, 4)
        val args = """{"path":"cartell.html","old_string":"<b>dijous</b>","new_string":"<b>divendres</b>","replace_all":true}"""
        val request = PersistentApproval("first", "edit", args)
        var state by mutableStateOf(PersistentDetail(id, spec, PersistentResult("running"), m, m,
            workspace = "projectes", phase = "approval", approval = request))
        var answer: org.json.JSONObject? = null
        ui.setContent { MaterialTheme { PersistentProgress("ca", state, false, {}) { answer = it } } }
        val review = ui.onNodeWithText("Revisa l’acció sencera")
        val allow = ui.onNodeWithText("Permet un cop")
        ui.onNodeWithText("Substitueix totes les coincidències").assertExists()
        ui.onNodeWithText("<b>dijous</b>").assertExists()
        ui.onNodeWithText("<b>divendres</b>").assertExists()
        allow.assertDoesNotExist()
        review.performScrollTo().performClick()
        ui.onNodeWithText(args).performScrollTo().assertIsDisplayed()
        allow.assertExists()
        val updated = args.replace("divendres", "dissabte")
        ui.runOnIdle { state = state.copy(approval = request.copy(args = updated)) }
        allow.assertDoesNotExist()
        ui.onNodeWithText("<b>dissabte</b>").assertExists()
        review.performScrollTo().performClick()
        ui.onNodeWithText(updated).assertExists()
        ui.runOnIdle { state = state.copy(approval = request.copy(token = "second", args = updated)) }
        allow.assertDoesNotExist()
        assertNull(answer)
        review.performScrollTo().performClick()
        allow.performScrollTo().performClick()
        assertEquals("second", answer?.getString("token"))
        assertEquals(true, answer?.getBoolean("approve"))
    }

    @Test fun editPreviewNeverAbbreviatesOrGuessesTheChange() {
        val arg = """{"path":"cartell.html","old_string":"dijous","new_string":""}"""
        fun preview(payload: String, tool: String = "edit") = PersistentApproval("proof", tool, payload).editPreview()
        assertEquals("", preview(arg)?.after)
        assertNull(preview(arg, "write"))
        assertNull(preview("invalid"))
        assertNull(preview(arg.replace("dijous", "x".repeat(601))))
        assertNull(preview(arg.replace("dijous", "a\\n".repeat(15))))
        assertNull(preview(arg.replace("}", ""","replace_all":"true"}""")))
        assertNull(preview(arg.replace("}", ""","more":true}""")))
        assertEquals("a\\u202eb", preview(arg.replace("dijous", "a\u202eb"))?.before)
    }

    @Test fun firstFileAndReviewDoNotDisplacePauseButton() {
        val m = PersistentModel("local model", "worker")
        val spec = PersistentSpec("Comprova el botó", "inspect", 30, 4)
        var state by mutableStateOf(PersistentDetail(id, spec,
            PersistentResult("running"), m, m, round = 1, phase = "work"))
        var action = ""
        ui.setContent { MaterialTheme {
            PersistentProgress("ca", state, false, {}) { action = it.optString("action") }
        } }
        fun pause() = ui.onNodeWithTag("persistent-pause").assertIsDisplayed()
        val position = pause().fetchSemanticsNode().boundsInRoot
        ui.onNodeWithTag("persistent-activity").assertTextEquals("Inspecció de només lectura")
        val read = PersistentAction("read", 1, "carpeta/" + "llarg".repeat(30) + ".js", "ok")
        ui.runOnIdle { state = state.copy(step = 1, activity = listOf(read)) }
        ui.onNodeWithTag("persistent-activity").assertTextContains("Ha llegit", substring = true)
        assertEquals(position, pause().fetchSemanticsNode().boundsInRoot)
        ui.runOnIdle { state = state.copy(phase = "review") }
        ui.onNodeWithTag("persistent-status").assertTextEquals("En revisió")
        assertEquals(position, pause().fetchSemanticsNode().boundsInRoot)
        pause().performClick()
        ui.runOnIdle { assertEquals("pause", action) }
    }

    @Test fun uncertainDeliveryDoesNotDisappearUntilExplicitListCheck() {
        GregalTestServer(status = { req, _ -> if (req.startsWith("POST")) 503 else 200 }) { _, _ -> index }.use { server ->
            ui.setContent { MaterialTheme { PersistentScreen(server.conn(), "ca") {} } }
            waitFor("persistent-new")
            ui.onNodeWithTag("persistent-new").performClick()
            ui.onNodeWithTag("persistent-task").performTextInput("Escriu un avís")
            ui.onNodeWithTag("persistent-start").performScrollTo().performClick()
            waitFor("persistent-reconcile")
            ui.onNodeWithTag("persistent-start").assertIsNotEnabled()
            ui.onNodeWithTag("persistent-reconcile").performClick()
            waitFor("persistent-new")
            ui.onNodeWithTag("persistent-reconcile").assertDoesNotExist()
            assertEquals(1, server.requests.count { it.first.startsWith("POST") })
        }
    }
}
