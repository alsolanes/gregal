package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.unit.dp
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import xyz.solanes.gregal.GregalViewModel.PetMsg

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h720dp")
class ChatReadingTest {
    @get:Rule val ui = createComposeRule()
    private val history = List(25) { PetMsg(if (it % 2 == 0) "pet" else "user", "m$it", id = "m$it") }
    private var rows by mutableStateOf(history)
    private var topic by mutableStateOf("A")
    private var visible by mutableStateOf(true)
    private var height by mutableIntStateOf(1800)
    private lateinit var list: LazyListState
    private lateinit var follow: ChatFollowState
    private val expanded = mutableStateListOf<Int>()

    @After fun reset() { MessageFocus.request.value = null }

    private fun show(group: Boolean = false) {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext())
        ui.setContent {
            if (visible) {
                val pair = rememberWindReading(vm, "ca", group, "test", topic, rows, expanded, rows.isNotEmpty(), false)
                list = pair.first
                follow = pair.second
                LazyColumn(Modifier.fillMaxSize().keepChatEnd(follow), state = list,
                    contentPadding = PaddingValues(top = ChatHeaderInset, bottom = 85.dp)) {
                    items(rows.size, key = { it }) {
                        Box(Modifier.fillMaxWidth().height(if (it == rows.lastIndex) height.dp else 120.dp))
                    }
                }
            }
        }
        ui.waitForIdle()
    }

    private fun at(index: Int, pixels: Int = 0) = ui.runOnIdle {
        assertEquals(index, list.firstVisibleItemIndex)
        assertEquals(pixels, list.firstVisibleItemScrollOffset)
    }

    @Test fun tallReplyStartsUnderHeaderAndLatestStillWorks() {
        show()
        at(24)
        assertTrue(list.canScrollForward)
        runBlocking { follow.toEnd(false) }
        ui.runOnIdle { assertFalse(list.canScrollForward); visible = false }
        ui.runOnIdle { visible = true }
        at(24)
    }

    @Test fun returnsToSamePlaceEvenIfOlderMessagesWereInserted() {
        show()
        runBlocking { list.scrollToItem(13, 61) }
        ui.runOnIdle { visible = false }
        ui.runOnIdle { rows = listOf(PetMsg("pet", "before", id = "before")) + history; visible = true }
        at(14, 61)
        ui.runOnIdle { topic = "B" }
        at(25)
        ui.runOnIdle { topic = "A" }
        at(14, 61)
    }

    @Test fun notificationOverridesBookmarkAndRevealsFoldedReplies() {
        rows = history.mapIndexed { i, m -> if (i in 8..10) m.copy(kind = "debate") else m }
        show(group = true)
        runBlocking { list.scrollToItem(14, 52) }
        ui.runOnIdle { visible = false }
        ui.runOnIdle { MessageFocus.open("rot:test", "m9"); visible = true }
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(600)
        at(9)
        assertTrue(8 in expanded)
        assertNull(MessageFocus.request.value)
    }

    @Test fun shortCachedReplyGrowsAfterTheListIsMeasured() {
        rows = emptyList()
        height = 60
        show()
        ui.runOnIdle { rows = history.take(5) }
        ui.runOnIdle { rows = history }
        ui.runOnIdle { height = 1800 }
        at(24)
    }

    @Test fun pendingNoticeWinsWhenHistoryArrivesLate() {
        rows = history.take(5)
        MessageFocus.open("wind:test", "m11")
        show()
        ui.runOnIdle { rows = history }
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(600)
        at(11)
        assertNull(MessageFocus.request.value)
    }
}
