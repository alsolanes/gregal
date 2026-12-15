package xyz.solanes.gregal

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class SiteShareTest {
    @Test fun sharingTextCannotDiscloseTheFileBrowser() {
        val secret = "1".repeat(42)
        val card = "```gregal-web\n{\"url\":\"/p/$secret/projectes/foo/index.html\",\"title\":\"Site\"}\n```"
        for (t in listOf(card,"x https://gregal.test/p/$secret/a",card.dropLast(4),"[x](/p/$secret/bar)")) {
            assertFalse(ShareText.plain(t,"ca").contains(secret))
            assertFalse(ShareText.withoutPreviews(t).contains(secret))
        }
        assertEquals("Fet.",windVisibleText("Fet.\n```cho",true))
        assertEquals("Fet.",windVisibleText("Fet.\n$card",true))
        assertEquals("Fet.\n$card",windVisibleText("Fet.\n$card",false))
    }

    @Test fun onlyValidPathsAndSiteReceiptsAreAllowed() {
        assertTrue(parseWebSpec("""{"url":"/share/foo/","access":"lan"}""")!!.published)
        for (p in listOf("/share/foo/../api","/p/0123456789ab/a/%2e%2e/b","/w/foo/%2f..","//evil.test/share/me/")) {
            assertNull(parseWebSpec("""{"url":"$p"}"""))
        }
        assertTrue(siteIsLoopback("http://127.0.0.1:8123/share/foo/"))
        assertTrue(siteIsLoopback("http://[::1]:8123/share/foo/"))
        assertFalse(siteIsLoopback("https://127.example.test/share/foo/"))
        val id = "a".repeat(40)
        val json = JSONObject().put("id",id).put("path","/share/$id/")
        assertEquals("http://host/share/$id/",SiteCopy.receipt(json,"http://host/").link)
        json.put("public",true).put("url","https://host/p/secret")
        assertTrue(runCatching { SiteCopy.receipt(json,"http://host") }.isFailure)
        val spec = WebSpec("web","x","/p/01234567890/dir/index.html")
        assertTrue(runCatching { SiteCopy.request(spec) }.isFailure)
    }
}
