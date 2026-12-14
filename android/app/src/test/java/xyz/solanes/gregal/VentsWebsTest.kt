package xyz.solanes.gregal

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** «Webs i apps»: el que els vents publiquen, el que corre al servidor i els túnels. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class VentsWebsTest {
    @Test fun coverIdentityAndTechnology() {
        val c = Conn("home","443","token","anna")
        assertTrue(coverKey(c,"site:abc") != coverKey(c.copy(user="bert"),"site:abc"))
        assertTrue(coverKey(c,"site:abc") != coverKey(c,"app:abc"))
        assertEquals("Node.js",projectTech("npm start"))
        assertEquals("Python",projectTech("python main.py"))
        assertEquals("",coverDate("invalid"))
        assertEquals("Go",parseWorkspaces("""{"stack":"Go"}""").stack)
    }

    @Test fun visualEditsIncludeViewportAndNotesWithoutActivating() {
        val project = ProjectRef("named:refugi", "refugi", "/srv/refugi")
        val point = visualLocation(3, true, 400f, 250f, 2560, 40, 600, 2f, false)
        val prompt = projectPrompt(project,"Canvia el títol",true,false,point,"Usa Astro")
        assertTrue(prompt.contains("v3 · Escriptori · 1280px"))
        assertTrue(prompt.contains("x=220, y=425") && prompt.contains("Usa Astro"))
        assertTrue(prompt.contains("preview=true"))
        assertTrue(!projectPrompt(project,"Revisa",false,false).contains("Usa Astro"))
    }

    @Test fun favoritesPrecedeRecentSitesAndUnknownDates() {
        val dates = mapOf("a" to "2026-01-03T00:00:00Z", "b" to "2026-01-04T00:00:00Z")
        val ordered = listOf("old", "a", "pin", "b").sortedWith(
            projectOrder(setOf("pin"), { it }, { dates[it].orEmpty() }))
        assertEquals(listOf("pin","b","a","old"),ordered)
    }

    @Test fun onlyConfirmedIncidentsOfferSpecificRepairs() {
        val data = JSONObject("""{"monitors":{"app:a":{"checked":20,"failures":2,"issue":"service"}},
          "diagnoses":{"app:a":{"cause":"crash","action":"restart","generation":2}}}""")
        val item = parseHealth(data).getValue("app:a")
        assertEquals("Reinicia el servei",item.repairLabel(false))
        assertTrue(item.copy(failures=1).repairLabel(false)==null)
        assertTrue(item.copy(diagnosis=JSONObject()).repairLabel(false)==null)
        assertTrue(item.reason(false).isNotBlank())
    }

    @Test fun projectsUsePersistentIdsAndExactPaths() {
        val p = ProjectRef("named:refugi", "refugi", "/srv/refugi", "https://example.org/share/refugi/")
        assertTrue(p.matches(WindThread("gregal", "s1", "Un altre títol", project = "named:refugi")))
        assertTrue(!p.matches(WindThread("gregal", "s2", "refugi", project = "site:refugi")))
        assertTrue(!p.matches(WindThread("gregal", "s3", "refugi")))
        val chats = projectChats(p, listOf(
            SessionInfo("s1", 2, "", "Portada", workspace = "/srv/refugi/"),
            SessionInfo("s2", 3, "", "Refugi", workspace = "/altres/refugi"),
            SessionInfo("s3", 3, "", "Fil esborrat", workspace = "/srv/refugi", missing = true)))
        assertEquals(listOf("s1"), chats.map { it.name })
        val prompt = projectPrompt(p, "Canvia la foto", true, false)
        assertTrue(prompt.contains("/srv/refugi") && prompt.contains("preview=true"))
    }

    @Test fun stageAndLiveAreSeparate() {
        val payload = draftBody(" Refugi ", " /srv/refugi ")
        assertTrue(payload.getBoolean("preview"))
        assertEquals("private", payload.getString("visibility"))
        assertEquals("refugi", payload.getString("name"))
        val site = parseNamedWebs(base, JSONObject("""{"sites":[{"name":"refugi","version":2,"latest":3,
          "versions":[{"n":2,"source":"/srv/old"},{"n":3,"source":"/srv/refugi"}]}]}""")).sites.single()
        assertEquals(2, site.version)
        assertEquals(3, site.latest)
        assertEquals(listOf(3,2), site.history.map { it.number })
        assertEquals(2, restoreBody(2).getInt("version"))
        assertTrue(!restoreBody(2).has("visibility"))
        assertTrue(projectPrompt(site.projectRef(),"Canvi",true,false).contains("active=v2"))
        assertEquals("/srv/refugi", site.source)
    }

    @Test fun activeFolderUsesServerNameOrPathOnEitherPlatform() {
        assertEquals("", activeProjectName(null))
        assertEquals("", activeProjectName(WorkspacesInfo(project = "Old")))
        assertEquals("Refugi", activeProjectName(WorkspacesInfo(current = "/home/a/webs/refugi", project = "Refugi")))
        assertEquals("refugi", activeProjectName(WorkspacesInfo(current = "/home/a/webs/refugi/")))
        assertEquals("Botiga", activeProjectName(WorkspacesInfo(current = "C:\\webs\\Botiga\\")))
    }

    @Test fun multiWordSearchMatchesNameAndAddress() {
        assertTrue(matchesProjectQuery("  FORN   share ", "El forn", "https://example.org/share/pastisseria/"))
        assertTrue(!matchesProjectQuery("forn estiu", "El forn", "https://example.org/share/pastisseria/"))
    }

    private val base = "http://192.168.1.62:8097"

    @Test fun foldsSitesAppsAndTunnelsIntoOneList() {
        val shares = JSONObject("""{"shares":[
            {"id":"aaa","title":"Blog","kind":"site","url":"http://192.168.1.62:8097/share/aaa/","files":4},
            {"id":"bbb","title":"Una conversa","url":"/share/bbb/"}]}""")
        val apps = JSONObject("""{"apps":[{"id":"x1","name":"joc","status":"running","command":"node server.js","path":"/apps/x1/"}]}""")
        val powers = JSONObject("""{"tunnels":[{"name":"blog","url":"https://blog.trycloudflare.com","target":"http://localhost:8097","status":"open"}]}""")
        val items = parseWebs(base, shares, apps, powers)
        // Una conversa compartida (sense kind «site») no és una web publicada.
        assertEquals(listOf("site", "app", "tunnel"), items.map { it.kind })
        assertEquals("Blog", items[0].name)
        assertEquals("published", items[0].status)
        // Un camí relatiu es completa amb l'adreça del servidor.
        assertEquals("$base/apps/x1/", items[1].url)
        assertEquals("running", items[1].status)
        assertEquals("https://blog.trycloudflare.com", items[2].url)
    }

    @Test fun anyPartMayBeMissing() {
        // Un compte que no és administrador no té túnels (403): la resta es veu igual.
        assertTrue(parseWebs(base, null, null, null).isEmpty())
        val only = parseWebs(base, null, JSONObject("""{"apps":[{"id":"a","name":"","status":""}]}"""), null)
        assertEquals("a", only.single().name)
        assertEquals("stopped", only.single().status)
    }

    // B11: webs amb nom, servides per l'amfitrió (també amb l'ordinador aturat).
    @Test fun parsesNamedSites() {
        val o = JSONObject("""{"domain":"example.org","canPublish":true,"sites":[
            {"name":"aliments","host":"aliments.example.org","url":"https://aliments.example.org/","visibility":"public","version":4,"state":"live","canUndo":true},
            {"name":"casa","host":"/w/casa/","url":"","path":"/w/casa/","visibility":"lan","version":2,"state":"check_failed",
             "check":{"ok":false,"problems":["broken link falta.png (HTTP 404)"]}},
            {"name":"","visibility":"public"},
            {"name":"rara","visibility":"altre","state":"?"}]}""")
        val n = parseNamedWebs(base, o)
        assertTrue(n.canPublish)
        assertEquals("example.org", n.domain)
        assertEquals(listOf("aliments", "casa", "rara"), n.sites.map { it.name })
        assertEquals("https://aliments.example.org/", n.sites[0].url)
        assertEquals(4, n.sites[0].version)
        assertTrue(n.sites[0].canUndo)
        // Sense domini: el camí /w/<nom>/ es completa amb l'adreça del servidor.
        assertEquals("$base/w/casa/", n.sites[1].url)
        assertEquals(listOf("broken link falta.png (HTTP 404)"), n.sites[1].problems)
        // Valors desconeguts: el més prudent.
        assertEquals("private", n.sites[2].visibility)
        assertEquals("draft", n.sites[2].state)
        assertTrue(parseNamedWebs(base, null).sites.isEmpty())
    }

    // A la targeta l'enllaç és una línia curta: el sencer és a «Obre» i «Copia l'enllaç».
    @Test fun aLongShareLinkBecomesOneShortLine() {
        assertEquals("127.0.0.1:8197/share/…2b86c61/",
            shortLink("http://127.0.0.1:8197/share/27d5b9b8558cacf274eb2479be7581e052b86c61/"))
    }
}
