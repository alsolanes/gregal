package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

// La mateixa agrupació que sidebarTree a la web (convs.tree.test.cjs): cada
// conversa en un sol lloc, subsessions sota la mare, orfes i cicles visibles.
class SessionTreeTest {
    private fun s(name: String, projectDir: String? = null, workspace: String = "", parent: String = "",
                  pinned: Boolean = false, title: String = name) =
        SessionInfo(name, 1, "", title = title, workspace = workspace, projectDir = projectDir, parent = parent, pinned = pinned)

    private val items = listOf(
        s("proves", "C:/botiga", "C:/botiga/.gregal/worktrees/nou", parent = "carret", title = "Proves del carret"),
        s("pagament", "C:/botiga", "C:/botiga/.gregal/worktrees/nou", parent = "proves", title = "Test del pagament"),
        s("carret", "C:/botiga", "C:/botiga", title = "Afegir carret"),
        s("serp", "C:/jocs", "C:/jocs", title = "Joc de la serp"),
        s("canelons", "", "C:/Users/ada", title = "Recepta de canelons"),
        s("notes", "", pinned = true, title = "Notes ràpides"),
        s("antiga", title = "Conversa antiga"),
    )

    /** La forma d'un arbre: el nom o {mare: [filles]}. */
    private fun shape(nodes: List<SessionNode>): List<Any> =
        nodes.map { if (it.children.isEmpty()) it.s.name else mapOf(it.s.name to shape(it.children)) }

    private fun all(t: SessionTree) =
        t.projects.flatMap { treeNames(it.nodes) } + treeNames(t.pinned) + treeNames(t.general)

    @Test fun eachConversationShowsUpInOnePlace() {
        val t = sessionTree(items)
        assertEquals(listOf("c:/botiga", "c:/jocs"), t.projects.map { it.key })
        assertEquals("C:/botiga", t.projects[0].path)
        assertEquals(listOf(mapOf("carret" to listOf(mapOf("proves" to listOf("pagament"))))), shape(t.projects[0].nodes))
        assertEquals(listOf("serp"), shape(t.projects[1].nodes))
        assertEquals(listOf("notes"), shape(t.pinned))
        // Sense project_dir (servidor antic) i sense carpeta: a la llista general.
        assertEquals(listOf("canelons", "antiga"), shape(t.general))
        assertEquals(items.size, all(t).size)
        assertEquals(items.size, all(t).toSet().size)
    }

    @Test fun anOrphanStaysInItsOwnPlace() {
        val t = sessionTree(listOf(
            s("orfe", "C:/jocs", "C:/jocs", parent = "esborrada"),
            s("general-orfe", "", parent = "tampoc"),
        ))
        assertEquals(listOf("orfe"), shape(t.projects.single().nodes))
        assertEquals(listOf("general-orfe"), shape(t.general))
    }

    @Test fun aChildGoesUnderItsMotherEvenFromAnotherProject() {
        val t = sessionTree(listOf(s("mare", ""), s("filla", "C:/jocs", "C:/jocs", parent = "mare")))
        assertTrue(t.projects.isEmpty())
        assertEquals(listOf(mapOf("mare" to listOf("filla"))), shape(t.general))
    }

    @Test fun aCycleOfMothersHidesNothing() {
        val t = sessionTree(listOf(
            s("a", "", parent = "b"), s("b", "", parent = "a"),
            s("c", "", parent = "a"), s("jo", "", parent = "jo"),
        ))
        val names = all(t)
        assertEquals(listOf("a", "b", "c", "jo"), names.sorted())
        assertEquals(4, names.toSet().size)
    }

    @Test fun searchFiltersEachConversationAndAFoundChildStandsAlone() {
        val t = sessionTree(items, "pagament")
        assertEquals(listOf("pagament"), shape(t.projects.single().nodes))
        assertTrue(t.general.isEmpty() && t.pinned.isEmpty())
        // La ruta del projecte també es pot cercar.
        assertEquals(listOf("c:/jocs"), sessionTree(items, "c:/jocs").projects.map { it.key })
    }

    @Test fun projectsFollowTheServerOrderOfTheirNewestConversation() {
        val t = sessionTree(listOf(s("x", "C:/b"), s("y", "C:/a"), s("z", "C:/b/")))
        assertEquals(listOf("c:/b", "c:/a"), t.projects.map { it.key })
        assertEquals(listOf("x", "z"), shape(t.projects[0].nodes))
    }

    @Test fun projectOfTrustsTheServerAndFallsBackToTheFolderOrWorktreeRepo() {
        assertEquals("", projectOf(s("a", "", "C:/Users/ada")))
        assertEquals("C:/y", projectOf(s("a", "C:/y", "C:/x")))
        assertEquals("C:\\botiga", projectOf(s("a", workspace = "C:\\botiga\\.gregal\\worktrees\\nou")))
        assertEquals("/home/ada/app/", projectOf(s("a", workspace = "/home/ada/app/")))
        assertEquals("", projectOf(s("a")))
        assertEquals("a-b.c", worktreeOf("/r/.gregal/worktrees/a-b.c/sub")?.second)
        assertNull(worktreeOf("/r/.gregal/worktrees"))
    }

    @Test fun ancestorsGoTopDownAndStopAtACycle() {
        assertEquals(listOf("carret", "proves"), ancestorsOf(items, "pagament"))
        assertEquals(emptyList<String>(), ancestorsOf(items, "carret"))
        assertEquals(listOf("b"), ancestorsOf(listOf(s("a", parent = "b"), s("b", parent = "a")), "a"))
    }

    private fun rowsOf(rows: List<SessionRow>) = rows.map {
        when (it) {
            is SessionRow.Header -> "#" + it.section
            is SessionRow.Project -> "[" + it.name + (if (it.open) "]" else "+${it.count}]")
            is SessionRow.Conv -> "  ".repeat(it.depth) + it.s.name + (if (it.kids > 0 && !it.open) "+${it.kids}" else "")
            is SessionRow.More -> "…" + it.hidden
        }
    }

    @Test fun rowsNestSubsessionsAndFoldWhatIsClosed() {
        val t = sessionTree(items)
        val open = sessionRows(t, "C:/botiga", { it == "c:/botiga" }, { true }, dateGroup = { "today" })
        assertEquals(listOf("#projects", "[botiga]", "  carret", "    proves", "      pagament", "[jocs+1]",
            "#pinned", "notes", "#today", "canelons", "antiga"), rowsOf(open))
        val folded = sessionRows(t, "C:/botiga", { it == "c:/botiga" }, { it != "carret" }, dateGroup = { "today" })
        assertEquals(listOf("#projects", "[botiga]", "  carret+2", "[jocs+1]"), rowsOf(folded).take(4))
        // Amb cerca tot surt desplegat.
        val found = sessionRows(sessionTree(items, "serp"), "", { false }, { false }, searching = true)
        assertEquals(listOf("#projects", "[jocs]", "  serp"), rowsOf(found))
    }

    @Test fun eachConversationIsDrawnOnce() {
        val rows = sessionRows(sessionTree(items), "", { true }, { true }, dateGroup = { "today" })
        val convs = rows.filterIsInstance<SessionRow.Conv>().map { it.s.name }
        assertEquals(items.map { it.name }.sorted(), convs.sorted())
        assertEquals(rows.size, rows.map { it.key }.toSet().size)
    }

    @Test fun currentProjectGoesFirstAndOnlyFiveProjectsShowUntilAsked() {
        val many = (1..7).map { s("c$it", "C:/p$it") }
        val rows = sessionRows(sessionTree(many), "C:/p6", { false }, { true })
        val projects = rows.filterIsInstance<SessionRow.Project>()
        assertEquals(listOf("p6", "p1", "p2", "p3", "p4"), projects.map { it.name })
        assertTrue(projects.first().current)
        assertEquals(SessionRow.More(MORE_PROJECTS, 2, false), rows.filterIsInstance<SessionRow.More>().single())
        val all = sessionRows(sessionTree(many), "C:/p6", { false }, { true }, showAll = setOf(MORE_PROJECTS))
        assertEquals(7, all.filterIsInstance<SessionRow.Project>().size)
        assertEquals(SessionRow.More(MORE_PROJECTS, 2, true), all.filterIsInstance<SessionRow.More>().single())
    }

    @Test fun aLongProjectShowsSixConversationsAndTheRestOnATap() {
        val many = (1..9).map { s("c$it", "C:/p") }
        val rows = sessionRows(sessionTree(many), "", { true }, { true })
        assertEquals(6, rows.count { it is SessionRow.Conv })
        assertEquals(SessionRow.More("c:/p", 3, false), rows.last())
        // Una de més no amaga res: el botó ocuparia el mateix lloc.
        assertFalse(sessionRows(sessionTree(many.take(7)), "", { true }, { true }).any { it is SessionRow.More })
    }

    @Test fun theCurrentConversationIsNeverHiddenBehindShowMore() {
        // La d'ara és la vuitena del projecte: surt igualment, després de les sis primeres.
        val many = (1..9).map { s("c$it", "C:/p").copy(current = it == 8) }
        val rows = sessionRows(sessionTree(many), "C:/p", { true }, { true })
        assertEquals(listOf("c1", "c2", "c3", "c4", "c5", "c6", "c8"), rows.filterIsInstance<SessionRow.Conv>().map { it.s.name })
        assertEquals(SessionRow.More("c:/p", 2, false), rows.last())
        // També si la d'ara és una subsessió d'una mare que quedava amagada.
        val nested = (1..9).map { s("c$it", "C:/p") } + s("filla", "C:/p", parent = "c9").copy(current = true)
        val deep = sessionRows(sessionTree(nested), "C:/p", { true }, { true })
        assertEquals(listOf("c1", "c2", "c3", "c4", "c5", "c6", "c9", "filla"), deep.filterIsInstance<SessionRow.Conv>().map { it.s.name })
        assertEquals(SessionRow.More("c:/p", 2, false), deep.last())
        // Dins del tall no canvia res, ni el compte de les amagades.
        val early = (1..9).map { s("c$it", "C:/p").copy(current = it == 2) }
        assertEquals(SessionRow.More("c:/p", 3, false), sessionRows(sessionTree(early), "C:/p", { true }, { true }).last())
    }

    @Test fun withNoCurrentConversationTheFirstProjectOpens() {
        val t = sessionTree(items)
        // Cap conversa oberta: el projecte de la més recent, no tots plegats.
        assertEquals("C:/botiga", defaultOpenProject(t, null))
        val folds = SessionFolds(null)
        val open = defaultOpenProject(t, null)
        assertTrue(folds.projectOpen("c:/botiga", open))
        assertFalse(folds.projectOpen("c:/jocs", open))
        // Amb una conversa oberta mana el seu projecte (cap, si és de la llista general).
        assertEquals("C:/jocs", defaultOpenProject(t, items[3]))
        assertEquals("", defaultOpenProject(t, items[4]))
        assertEquals("", defaultOpenProject(sessionTree(listOf(s("sola", ""))), null))
    }

    @Test fun anEmptyConversationSaysSoAndShowsNoDate() {
        // «Company —» sense nom: el títol queda buit.
        assertEquals(tr("en", "app.sess.untitled"), sessionTitle(SessionInfo("x", 0, "", title = "Company —").look(), "en"))
        assertEquals("Afegir carret", sessionTitle(items[2].look(), "en"))
        // «01-01 00:00» és la data buida del servidor: ni la data ni el punt volat.
        val empty = SessionInfo("x", 0, "01-01 00:00")
        val meta = sessionMeta(empty, ConvKind.AGENT, isSub = false, lang = "en")
        assertEquals(tr("en", "app.sess.kindAgent") + " · " + tr("en", "app.sess.messages", 0), meta)
        assertEquals(tr("en", "app.sess.messages", 0) + " · " + tr("en", "app.sess.current"),
            sessionMeta(empty.copy(current = true), ConvKind.AGENT, isSub = true, lang = "en"))
        // Amb data, com sempre.
        val dated = sessionMeta(SessionInfo("y", 1, "03-12 10:15"), ConvKind.AGENT, isSub = true, lang = "en")
        assertTrue(dated.startsWith(tr("en", "app.sess.oneMessage") + " · ") && dated.length > tr("en", "app.sess.oneMessage").length + 3)
    }

    @Test fun twoFoldersWithTheSameNameShowTheFolderAbove() {
        val rows = sessionRows(sessionTree(listOf(s("a", "C:/feina/ws"), s("b", "D:/casa/ws"), s("c", "C:/app"))), "", { false }, { true })
        assertEquals(listOf("feina", "casa", ""), rows.filterIsInstance<SessionRow.Project>().map { it.hint })
    }

    @Test fun placeMarkTellsTheWorktreeOrTheOtherProject() {
        assertEquals(PlaceMark(true, "nou"), placeMark(items[0], "c:/botiga"))
        assertNull(placeMark(items[2], "c:/botiga"))
        assertEquals(PlaceMark(false, "jocs"), placeMark(s("filla", "C:/jocs", "C:/jocs"), ""))
    }
}
