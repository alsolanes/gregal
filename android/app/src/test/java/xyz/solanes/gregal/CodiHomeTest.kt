package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CodiHomeTest {
    private fun chat(id: String, dir: String, title: String = id) = SessionInfo(id, 1, "", title, "", workspace = dir)

    @Test fun projectsGroupTheirChatsWithTheOpenOneFirst() {
        val list = codiProjects(
            listOf(chat("web1", "/p/web"), chat("b1", "/p/botiga"), chat("b2", "/p/botiga/"), chat("b3", "/p/botiga"), chat("b4", "/p/botiga"),
                chat("w", "/p/web", "Company — Garbí")),
            listOf(WorkspaceInfo("/p/buit", "buit"), WorkspaceInfo("/p/perdut", "perdut", missing = true)), "/p/botiga")
        assertEquals(listOf("botiga", "web", "buit"), list.map { it.name })
        assertTrue(list[0].open)
        assertFalse(list[1].open)
        assertEquals(listOf("b1", "b2", "b3"), list[0].chats.map { it.name })
        // Un xat d'un vent no és de Codi.
        assertEquals(listOf("web1"), list[1].chats.map { it.name })
    }

    @Test fun aWorktreeBelongsToItsRepository() {
        val list = codiProjects(listOf(chat("a", "/p/api/.gregal/worktrees/prova")), emptyList(), "/p/api")
        assertEquals(1, list.size)
        assertEquals("a", list[0].chats.single().name)
    }

    @Test fun foldersCompareLikeTheServerDoes() {
        assertTrue(sameProject("/home/anna/botiga/", "/home/anna/botiga"))
        assertTrue(sameProject("", "/home/anna/botiga"))
        assertFalse(sameProject("/home/anna/web", "/home/anna/botiga"))
        assertTrue(sameProject("C:\\Users\\anna\\Botiga", "c:\\users\\anna\\botiga\\"))
        assertFalse(sameProject("/home/anna/Botiga", "/home/anna/botiga"))
    }
}
