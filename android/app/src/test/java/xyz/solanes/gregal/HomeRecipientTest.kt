package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h720dp")
@org.robolectric.annotation.GraphicsMode(org.robolectric.annotation.GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class HomeRecipientTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val gregal = Wind("gregal", "Gregal", "#8193FF", "Assistent")
    private val ada = Wind("ada", "Ada", "#884411", "Gestió", created = "old")
    private val winds = listOf(gregal) + (1..5).map { Wind("w$it", "Vent $it", "#889988", "Música") } + ada

    @Test fun creationStampProtectsTheHomeDraftEvenIfTheIdWasReused() {
        val reloaded = Wind.parse("""{"winds":[{"id":"ada","name":"Ada","created":"old"}]}""")
        val target = HomeRecipient(ada)
        assertSame(reloaded.single(), target.resolve(reloaded))
        assertNull(target.resolve(listOf(gregal)))
        assertNull(target.resolve(listOf(gregal, ada.copy(created = "new"))))
        assertTrue(ada !in startWinds(winds, emptyList()))
        val row = homeRow(winds, emptyList(), ada.id)
        assertEquals(5, row.size)
        assertEquals(1, row.count { it == ada })
        assertEquals(gregal, row.first())
    }

    @Test fun aFailedSendCannotOverwriteANewerDraftOrChangeItsRecipient() {
        val drafts = ThreadDrafts()
        drafts.homeRecipient.value = HomeRecipient(gregal)
        drafts.home.value = "nou"
        drafts.restoreHome(HomeRecipient(ada), ada.name, "primer")
        assertNull(drafts.availableRecovery())
        assertEquals("nou", drafts.home.value)
        assertEquals(HomeRecipient(gregal), drafts.homeRecipient.value)
        drafts.home.value = ""
        val item = requireNotNull(drafts.availableRecovery())
        drafts.home.value = "encara escric"
        drafts.recoverHome(item)
        assertEquals("encara escric", drafts.home.value)
        drafts.home.value = ""
        drafts.recoverHome(item)
        assertEquals(HomeRecipient(ada), drafts.homeRecipient.value)
        assertEquals("primer", drafts.home.value)
        assertNull(drafts.availableRecovery())
        drafts.home.value = ""
        drafts.restoreHome(HomeRecipient(ada), ada.name, "nou intent")
        assertEquals("nou intent", drafts.home.value)
    }

    @Test fun pickByRoleKeepTheAddresseeOnReentryAndBlockARecycledIdUntilAnExplicitChoice() {
        val drafts = ThreadDrafts()
        drafts.home.value = "Només per a Ada"
        var team by mutableStateOf(winds)
        var visible by mutableStateOf(true)
        var sent = ""
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    if (visible) {
                        val target = (drafts.homeRecipient.value ?: HomeRecipient(gregal)).resolve(team)
                        VentsStartPage("ca", "", team, emptyList(), drafts.home.value, { drafts.home.value = it },
                            busy = false, onSend = { sent = target?.id + it }, onWind = { _, _ -> }, onThread = {},
                            selectedId = target?.id.orEmpty(), onSelect = { drafts.homeRecipient.value = HomeRecipient(it) })
                    }
                }
            }
        }
        ui.onNodeWithTag("home-recipient").performClick()
        ui.mainClock.advanceTimeBy(300)
        ui.onNodeWithTag("pick-wind-gregal").assertIsDisplayed()
        ui.onNode(hasSetTextAction() and hasAnyAncestor(isDialog())).performTextInput("gestio")
        ui.onNodeWithTag("pick-wind-ada").performClick()
        ui.onNodeWithTag("start-wind-ada").assertIsSelected()
        assertTrue(sent.isEmpty())
        ui.runOnIdle { visible = false }
        ui.onNodeWithTag("home-recipient").assertDoesNotExist()
        ui.runOnIdle { visible = true }
        ui.onNodeWithTag("start-wind-ada").assertIsSelected()
        ui.onNodeWithText("Per a Ada").assertExists()
        ui.runOnIdle { team = winds.dropLast(1) + ada.copy(created = "new") }
        ui.onNodeWithTag("home-recipient-warning").assertExists()
        ui.onNodeWithTag("start-wind-gregal").assertIsNotSelected()
        ui.onNodeWithTag("ask-send").assertIsNotEnabled()
        assertEquals("Només per a Ada", drafts.home.value)
        ui.onNodeWithTag("start-wind-gregal").performClick()
        ui.onNodeWithTag("home-recipient-warning").assertDoesNotExist()
        ui.onNodeWithTag("ask-send").assertIsEnabled().performClick()
        assertEquals("gregalNomés per a Ada", sent)
    }
}
