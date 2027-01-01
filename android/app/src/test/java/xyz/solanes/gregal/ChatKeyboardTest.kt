package xyz.solanes.gregal

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ChatKeyboardTest {
    @get:Rule val ui = createComposeRule()

    private var focused by mutableStateOf(false)
    private var list: LazyListState? = null
    private val focusRequester = FocusRequester()

    private fun host() {
        ui.setContent {
            val state = rememberLazyListState()
            list = state
            rememberChatFollow(state, "keyboard", null)
            Column(Modifier.fillMaxSize()) {
                BasicTextField(
                    value = "hola",
                    onValueChange = {},
                    modifier = Modifier.fillMaxWidth().focusRequester(focusRequester).testTag("field")
                        .onFocusChanged { focused = it.isFocused },
                )
                LazyColumn(Modifier.weight(1f).fillMaxWidth().testTag("list"), state = state) {
                    items(60) { Box(Modifier.fillMaxWidth().height(80.dp)) }
                }
            }
        }
        ui.waitForIdle()
    }

    @Test fun `arrossegar el fil amaga el teclat i deixa el cursor`() {
        host()
        ui.runOnIdle { focusRequester.requestFocus() }
        ui.waitForIdle()
        ui.runOnIdle { assertTrue(focused) }

        ui.onNodeWithTag("list").performTouchInput {
            down(center)
            repeat(10) { moveBy(Offset(0f, 20f)) }
            up()
        }
        ui.waitForIdle()
        ui.runOnIdle { assertFalse(focused) }
    }

    @Test fun `el desplacament automatic no pren el focus`() {
        host()
        ui.runOnIdle { focusRequester.requestFocus() }
        ui.waitForIdle()
        ui.runOnIdle {
            assertTrue(focused)
            runBlocking { list!!.scrollToItem(8) }
        }
        ui.waitForIdle()
        ui.runOnIdle { assertTrue(focused) }
    }
}
