package xyz.solanes.gregal

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** «Tasca persistent» surt al «…» del xat quan hi ha servidor, i crida el que toca. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class PersistentFromChatTest {
    @get:Rule val rule = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Test fun theChatMenuOffersAPersistentTask() {
        var opened = 0
        rule.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                androidx.compose.foundation.layout.Column {
                    ChatActionsItems("ca", {}, onProfile = {}, onPersistent = { opened++ })
                }
            }
        }
        rule.onNodeWithTag("chat-menu-persistent").assertIsDisplayed().performClick()
        assertEquals(1, opened)
    }

    @Test fun withoutAServerThereIsNoPersistentTask() {
        rule.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                androidx.compose.foundation.layout.Column { ChatActionsItems("ca", {}, onProfile = {}) }
            }
        }
        assertEquals(0, rule.onAllNodes(androidx.compose.ui.test.hasTestTag("chat-menu-persistent")).fetchSemanticsNodes().size)
    }
}
