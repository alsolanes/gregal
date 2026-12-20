package xyz.solanes.gregal

import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.*
import org.junit.Test

class NoticeHistoryTest {
    private val target = "wind:gregal"
    private val answer = GregalViewModel.PetMsg("pet", "done", id = "m7")
    @After fun reset() { MessageFocus.request.value = null }

    @Test fun recentNoticeOnlyLoadsOnePage() = runBlocking {
        MessageFocus.open(target, "m7")
        val calls = mutableListOf<Boolean>()
        val page = noticeHistory(target, false, { true }) {
            calls.add(it)
            "session" to listOf(answer)
        }
        assertEquals(listOf(false), calls)
        assertEquals("m7", page.second.single().id)
    }

    @Test fun staleFirstReadIsRetriedUntilTheMessageArrives() = runBlocking {
        MessageFocus.open(target, "m7")
        var count = 0
        val page = noticeHistory(target, false, { true }) {
            assertFalse(it)
            "session" to if (++count == 1) emptyList() else listOf(answer)
        }
        assertEquals(2, count)
        assertEquals(answer, page.second.single())
    }

    @Test fun scrollingToThePreviewDoesNotCancelTheRefresh() = runBlocking {
        MessageFocus.open(target, "m7")
        var count = 0
        val page = noticeHistory(target, false, { true }) {
            if (++count == 1) MessageFocus.done(MessageFocus.request.value!!)
            "session" to if (count == 1) emptyList() else listOf(answer)
        }
        assertEquals(2, count)
        assertEquals(answer, page.second.single())
        assertNull(MessageFocus.request.value)
    }

    @Test fun newerTapCancelsRetries() = runBlocking {
        MessageFocus.open(target, "m7")
        var count = 0
        noticeHistory(target, false, { true }) {
            count++
            MessageFocus.open(target, "m8")
            "session" to emptyList()
        }
        assertEquals(1, count)
        assertEquals("m8", MessageFocus.request.value?.messageId)
    }
}
