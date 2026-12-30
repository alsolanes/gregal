package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatWebsiteTest {
    private val base = "https://gregal.test"
    private val ticket = "?gregal_ticket=" + "a".repeat(40)

    @Test fun sameOriginRootGetsAnEphemeralTicket() {
        for (link in listOf("/wp/jardi-2", "$base/wp/jardi-2/", "https://GREGAL.test:443/wp/jardi-2/")) {
            val site = requireNotNull(ChatWebsite.from(link, base))
            assertTrue(site.preview)
            assertEquals("jardi-2", site.name)
            assertEquals("$base/wp/jardi-2/$ticket", site.target("/wp/jardi-2/$ticket", base))
            assertEquals("$base/wp/jardi-2/$ticket", site.target("$base/wp/jardi-2/$ticket", base))
            assertNull(site.target("/wp/jardi-2/", base))
            assertNull(site.target("/wp/other/$ticket", base))
            assertNull(site.target("/share/jardi-2/$ticket", base))
            assertNull(site.target("https://external.test/wp/jardi-2/$ticket", base))
            assertNull(site.target("/wp/jardi-2/$ticket&x=2", base))
        }
    }

    @Test fun oldDocumentsDeepLinksAndOtherServersStayUntouched() {
        for (link in listOf("//gregal.test/wp/x/", "///wp/x/", "https://user@gregal.test/wp/x/",
            "https://gregal.test.other/wp/x/", "http://gregal.test/wp/x/", "https://gregal.test:8443/wp/x/",
            "/wp/x/?k=1", "/wp/x/#p", "/wp/a/../x/", "/wp/%2Fx/", "/wp/x//", "/wp/x/$ticket",
            "/share/" + "f".repeat(40) + "/", "/share/jardi/file.apk", "/f/123/x", "/wp/-name/", "file:///wp/a/")) {
            assertNull(link, ChatWebsite.from(link, base))
        }
    }

    @Test fun publicLinksAndLocalPreview() {
        for (path in listOf("/share/demo/", "/w/demo/")) {
            val site = requireNotNull(ChatWebsite.from(path, base))
            assertEquals("$base$path", site.target(path, base))
        }
        assertEquals("$base/wp/demo/", WebPreviewLogic.serverLink("http://127.0.0.1:8080/wp/demo/", base))
    }
}
