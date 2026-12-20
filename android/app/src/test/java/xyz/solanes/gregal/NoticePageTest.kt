package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class NoticePageTest {
    @get:Rule val folder = TemporaryFolder()
    private val raw = """{"session":"company-a-s2","start":42,"history":[{"id":"m","text":"ok"}]}"""

    @Test fun exactPageOnly() {
        val root = folder.root
        val session = "company-a-s2"
        NoticePage.save(root, "origin", session, "m", raw)
        assertEquals(42, NoticePage.read(root, "origin", session, "m")!!.single().pageStart)
        assertNull(NoticePage.read(root, "other", session, "m"))
        assertNull(NoticePage.read(root, "origin", session, "old"))
        NoticePage.save(root, "origin", "company-a", "m", raw)
        assertNull(NoticePage.read(root, "origin", "company-a", "m"))
        val file = root.resolve("notice-pages").listFiles()!!.single()
        assertTrue(file.setLastModified(System.currentTimeMillis() - 960_000))
        assertNull(NoticePage.read(root, "origin", session, "m"))
        file.writeText("{")
        assertNull(NoticePage.read(root, "origin", session, "m"))
    }

    @Test fun neverReplacesNewerOrUnrelatedMessages() {
        val old = GregalViewModel.PetMsg("pet", "older", id = "a")
        val anchor = old.copy(id = "b")
        val answer = old.copy(id = "m")
        val page = listOf(anchor, answer)
        assertEquals(listOf(old, anchor, answer), NoticePage.preview(listOf(old, anchor), page, "m"))
        assertNull(NoticePage.preview(listOf(old), page, "m"))
        assertNull(NoticePage.preview(listOf(anchor.copy(streaming = true)), page, "m"))
        assertNull(NoticePage.preview(listOf(anchor, answer, old), page, "m"))
    }

    @Test fun downloadsOnlyTheRequestedThreadAndPage() {
        GregalTestServer { _, _ -> raw }.use { server ->
            val api = GregalApi("http://127.0.0.1:${server.socket.localPort}", "test")
            assertEquals(raw, api.noticePage("a", "company-a-s2"))
            assertTrue(server.requests.single().first.startsWith("GET /api/winds/chat?wind=a&session=company-a-s2&limit=$ChatPageSize "))
        }
    }

    @Test fun busyPagesNeedACommittedReplyAndDropProvisionalTail() {
        val root = folder.root
        val session = "company-a-s2"
        NoticePage.save(root, "origin", session, "m", raw.replaceFirst("{", """{"busy":true,"""))
        assertNull(NoticePage.read(root, "origin", session, "m"))
        NoticePage.save(root, "origin", session, "old", raw)
        assertNull(NoticePage.read(root, "origin", session, "m"))
        val busy = """{"session":"company-a-s2","busy":true,"history":[{"from":"pet","id":"m","text":"ok"},{"from":"user","text":"next"}]}"""
        NoticePage.save(root, "origin", session, "m", busy)
        assertEquals("m", NoticePage.read(root, "origin", session, "m")!!.single().id)
    }
}
