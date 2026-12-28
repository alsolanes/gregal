package xyz.solanes.gregal

import android.app.Application
import androidx.compose.foundation.layout.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.dp
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** Preguntes i aprovacions dels vents: el torn espera i la targeta el desbloqueja. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindAsksTest {
    @get:Rule val ui = createComposeRule()
    private fun vm() = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
    private val api = GregalApi("http://x", "t")

    @Test fun choicesBlockBecomesQuickRepliesAndLeavesTheText() {
        val md = "Ho tinc a punt.\n\n```choices\n- Publica-la\n2. Canvia el títol\nDeixa-ho\n```"
        assertEquals(listOf("Publica-la", "Canvia el títol", "Deixa-ho"), extractChoices(md))
        assertEquals("Ho tinc a punt.", withoutChoices(md))
        // En directe, el bloc encara no està tancat: tampoc es veu.
        assertEquals("Ho tinc a punt.", withoutChoices("Ho tinc a punt.\n```choices\n- Pub"))
        // Sense bloc, el text és el mateix; mai més de 4 opcions.
        assertEquals("Hola", withoutChoices("Hola"))
        assertTrue(extractChoices("Hola").isEmpty())
        assertEquals(4, extractChoices("```choices\na\nb\nc\nd\ne\nf\n```").size)
    }

    @Test fun streamEventsCarryApprovalsAndQuestions() {
        val ap = api.parseWindStreamEvent("approve_request",
            """{"key":"wa1","type":"approve","name":"bash","kind":"install","what":"sdkmanager --licenses","reason":"x"}""")
        val a = (ap as GregalApi.WindStreamEvent.Ask).ask
        assertEquals("wa1", a.key); assertEquals("install", a.kind); assertEquals("sdkmanager --licenses", a.what)
        val q = api.parseWindStreamEvent("question_request",
            """{"key":"wa2","type":"question","query":"Quin color?","options":[{"label":"Blau"},{"label":"Verd","description":"més fosc"}]}""")
        val qa = (q as GregalApi.WindStreamEvent.Ask).ask
        assertEquals("question", qa.type); assertEquals(listOf("Blau" to "", "Verd" to "més fosc"), qa.options)
        assertEquals("wa1", (api.parseWindStreamEvent("ask_resolved", """{"key":"wa1","answered":true}""") as GregalApi.WindStreamEvent.AskResolved).key)
        assertNull(api.parseWindStreamEvent("approve_request", """{"type":"approve"}""")?.takeIf { (it as? GregalApi.WindStreamEvent.Ask)?.ask?.key.isNullOrBlank().not() })
    }

    @Test fun anApprovalCardAsksAndAnsweringClearsIt() {
        val vm = vm()
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(GregalApi.WindAsk("wa1", "approve", name = "bash", kind = "install", what = "sdkmanager --licenses")))
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) { WindAskCards(vm, "en", androidx.compose.ui.graphics.Color(0xFF8899AA), busy = false) }
        } }
        ui.onNodeWithTag("approve-card").assertExists()
        ui.onNodeWithText("Shall I install software?").assertExists()
        // Diu que espera el teu permís, i l'ordre que s'aprova és a la vista sense haver d'obrir res.
        ui.onNodeWithText("Needs your permission").assertExists()
        ui.onNodeWithText("sdkmanager --licenses").assertExists()
        ui.onNodeWithTag("ask-command").assertExists()
        ui.onNodeWithTag("ask-allow").performClick()
        ui.waitForIdle()
        ui.onNodeWithTag("approve-card").assertDoesNotExist()
    }

    @Test fun aQuestionCardOffersTheOptionsAndFreeText() {
        val vm = vm()
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(GregalApi.WindAsk("wa2", "question", query = "Quin color?",
            options = listOf("Blau" to "", "Verd" to "més fosc"))))
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) { WindAskCards(vm, "ca", androidx.compose.ui.graphics.Color(0xFF8899AA), busy = false) }
        } }
        ui.onNodeWithText("Quin color?").assertExists()
        ui.onAllNodesWithTag("ask-option").assertCountEquals(2)
        ui.onNodeWithText("més fosc").assertExists()
        ui.onAllNodesWithTag("ask-option")[1].performClick()
        ui.waitForIdle()
        ui.onNodeWithTag("question-card").assertDoesNotExist()
    }

    // Targetes per aprovar (103): la cara del vent hi seu a sobre, amb el pas i una vista prèvia.
    private val zefir = Wind("zefir", "Zèfir", "#29BCA3", "web")
    private fun offlineVm() = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        .also { it.setConn(Conn("127.0.0.1", "9", "", local = true)) }
    private fun showAsk(vm: GregalViewModel, ask: GregalApi.WindAsk, lang: String = "en") {
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(ask))
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) { WindAskCards(vm, lang, androidx.compose.ui.graphics.Color(0xFF29BCA3), busy = false, wind = zefir) }
        } }
    }

    @Test fun typingAtLargeScaleLeavesTheWholeSkillAndBothDecisionsReachableBelowTheHeader() {
        val vm = offlineVm()
        val ask = GregalApi.WindAsk("wa-long", "approve", name = "skill", kind = "skill_save",
            what = "Desa la skill «resum» · Zèfir", detail = (1..30).joinToString("\n") { "$it. Revisa el pas $it." })
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(ask))
        var sent = 0
        var redirects = 0
        var height = 0
        ui.setContent {
            val density = Density(LocalDensity.current.density, 1.4f)
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false, LocalDensity provides density) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    Box(Modifier.width(320.dp).height(430.dp)) {
                        WindChatDock(76.dp, { height = it }) {
                            WindAskCards(vm, "ca", androidx.compose.ui.graphics.Color(0xFF29BCA3), busy = false, wind = zefir)
                            VentsComposer("ca", TextFieldValue("No desis res. Ajuda’m a tancar la caixa."), {}, "",
                                canSend = true, busy = true, modelLabel = "prova", onModel = {}, onAttachImage = {},
                                onRedirect = { redirects++ }) { sent++ }
                        }
                    }
                }
            }
        }
        ui.onNodeWithTag("wind-redirect").assertIsDisplayed()
        val max = with(ui.density) { (430.dp - 76.dp).roundToPx() }
        assertTrue("header clearance: $height of $max", height in 1..max+1)
        ui.onNodeWithTag("ask-preview-skill").performScrollTo().assertIsDisplayed()
        ui.onNodeWithTag("ask-allow").performScrollTo().assertIsDisplayed()
        ui.onNodeWithTag("ask-decline").performScrollTo().assertIsDisplayed()
        ui.onNodeWithTag("wind-redirect").performScrollTo().performClick()
        assertEquals(1, redirects)
        assertEquals(0, sent)
        ui.onNodeWithTag("vents-send").performScrollTo().performClick()
        assertEquals(1, sent)
        assertEquals(1, redirects)
    }

    @Test fun aDocumentApprovalShowsTheFileAndWhereItIs() {
        showAsk(offlineVm(), GregalApi.WindAsk("wa5", "approve", name = "write", what = "write C:/u/gregal/projectes/zefir/index.html",
            detail = "C:/u/gregal/projectes/zefir/index.html"), lang = "ca")
        ui.onNodeWithTag("ask-preview-doc").assertExists()
        ui.onNodeWithText("index.html").assertExists()
        ui.onNodeWithText("Projectes › zefir").assertExists()
        ui.onNodeWithText("Permet").assertExists()
        ui.onNodeWithText("Cancel·la").assertExists()
    }

    @Test fun aThreadSeesOnlyItsOwnDecisionsAndTheListKnowsWhoWaits() {
        val here = GregalApi.WindAsk("a1", "approve", wind = "xaloc", thread = "company-xaloc-1")
        val other = GregalApi.WindAsk("a2", "approve", wind = "xaloc", thread = "company-xaloc-2")
        val old = GregalApi.WindAsk("a3", "approve", wind = "zefir")
        val all = listOf(here, other, old)
        assertEquals(listOf(here, old), asksForThread(all, "company-xaloc-1"))
        assertEquals(all, asksForThread(all, ""))
        assertEquals(setOf("xaloc", "zefir"), waitingWinds(all))
        // Sense fil triat, el xat ensenya el fil actual del servidor (o l'històric), no totes les decisions del vent.
        assertEquals("company-xaloc", shownThread("xaloc", "", emptyList()))
        assertEquals("company-xaloc-s2", shownThread("xaloc", "", listOf(WindSessionInfo("company-xaloc", "", 1, "", false),
            WindSessionInfo("company-xaloc-s2", "", 1, "", true))))
        assertEquals("company-xaloc-s3", shownThread("xaloc", "company-xaloc-s3", emptyList()))
        assertEquals(listOf(old), asksForThread(all, shownThread("xaloc", "", emptyList())))
        assertEquals("company-x-9",
            api.parseWindStreamEvent("approve_request", """{"key":"k","type":"approve","thread":"company-x-9"}""").let { (it as GregalApi.WindStreamEvent.Ask).ask.thread })
    }

    @Test fun resolvedRequestsDisappearWithoutAnswering() {
        val vm = vm()
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(GregalApi.WindAsk("wa3", "approve")))
        assertEquals(1, vm.windAsks.value.size)
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.AskResolved("wa3"))
        assertTrue(vm.windAsks.value.isEmpty())
    }
}
