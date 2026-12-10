package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.content.SharedPreferences
import androidx.compose.runtime.mutableStateMapOf

// La llista de converses amb la mateixa forma que la barra lateral web
// (sidebarTree a internal/web/app/convs.js): projectes a dalt, subsessions
// niuades sota la mare i, a sota de tot, les converses sense projecte
// (fixades i per dates). Cada conversa surt en un sol lloc.

/** Una conversa i les seves subsessions (a qualsevol nivell). */
data class SessionNode(val s: SessionInfo, val children: List<SessionNode> = emptyList())

/** Un projecte amb les converses de primer nivell, en l'ordre del servidor. */
data class SessionProject(val key: String, val path: String, val nodes: List<SessionNode>)

data class SessionTree(
    val projects: List<SessionProject>,
    val pinned: List<SessionNode>,
    val general: List<SessionNode>,
)

private val worktreeRe = Regex("""^(.*)[\\/]\.gregal[\\/]worktrees[\\/]([A-Za-z0-9._-]+)(?:[\\/].*)?$""")

internal fun normPath(p: String): String = p.trimEnd('/', '\\').lowercase()

internal fun baseName(p: String): String = p.trimEnd('/', '\\').split('/', '\\').last().ifEmpty { p }

/** El repo i el nom d'un worktree de Gregal (`<repo>/.gregal/worktrees/<nom>`), o null. */
internal fun worktreeOf(path: String): Pair<String, String>? {
    val m = worktreeRe.find(path.trimEnd('/', '\\')) ?: return null
    val repo = m.groupValues[1]
    return if (repo.isEmpty()) null else repo to m.groupValues[2]
}

/**
 * El projecte d'una conversa. Mana el servidor (`project_dir`, buit si no és
 * de cap); amb un servidor antic que no el dona, la carpeta (o el repo, si és
 * un worktree).
 */
internal fun projectOf(s: SessionInfo): String =
    s.projectDir ?: (worktreeOf(s.workspace)?.first ?: s.workspace)

/** Cerca per títol, nom, projecte o carpeta (la ruta distingeix carpetes amb el mateix nom). */
internal fun matchesSession(s: SessionInfo, query: String): Boolean {
    val q = query.trim().lowercase()
    if (q.isEmpty()) return true
    return listOf(s.title, s.name, s.projectDir.orEmpty(), s.workspace).any { it.lowercase().contains(q) }
}

/** Els noms d'un arbre: mares i subsessions de tots els nivells. */
internal fun treeNames(nodes: List<SessionNode>): List<String> =
    nodes.flatMap { listOf(it.s.name) + treeNames(it.children) }

/**
 * Reparteix les converses perquè cada una surti en un sol lloc: les d'un
 * projecte sota el projecte, les altres a la llista general (les fixades a
 * part) i les filles sota la mare, a qualsevol nivell, encara que la mare
 * sigui d'un altre lloc. Una filla la mare de la qual no hi és (esborrada, o
 * que la cerca no troba) es queda al seu lloc com una més, i un cicle de mares
 * no amaga cap conversa: les del cicle van a dalt. L'ordre d'entrada (el del
 * servidor, recents primer) es manté a cada nivell, i els projectes surten en
 * l'ordre de la seva conversa més recent.
 */
fun sessionTree(items: List<SessionInfo>, filter: String = ""): SessionTree {
    val shown = items.filter { it.name.isNotEmpty() && matchesSession(it, filter) }
    val byName = LinkedHashMap<String, SessionInfo>()
    shown.forEach { byName.putIfAbsent(it.name, it) }
    fun parentOf(s: SessionInfo): String =
        if (s.parent.isNotEmpty() && s.parent != s.name && s.parent in byName) s.parent else ""
    fun inCycle(s: SessionInfo): Boolean {
        val seen = HashSet<String>()
        var p = parentOf(s)
        while (p.isNotEmpty() && seen.add(p)) {
            if (p == s.name) return true
            p = parentOf(byName.getValue(p))
        }
        return false
    }
    val children = HashMap<String, MutableList<String>>()
    val roots = ArrayList<String>()
    for (s in byName.values) {
        val p = parentOf(s)
        if (p.isNotEmpty() && !inCycle(s)) children.getOrPut(p) { ArrayList() }.add(s.name) else roots.add(s.name)
    }
    fun node(name: String): SessionNode =
        SessionNode(byName.getValue(name), children[name].orEmpty().map(::node))
    val projects = LinkedHashMap<String, Pair<String, MutableList<SessionNode>>>()
    val pinned = ArrayList<SessionNode>()
    val general = ArrayList<SessionNode>()
    for (name in roots) {
        val n = node(name)
        val dir = projectOf(n.s)
        when {
            dir.isNotEmpty() -> projects.getOrPut(normPath(dir)) { dir to ArrayList() }.second.add(n)
            n.s.pinned -> pinned.add(n)
            else -> general.add(n)
        }
    }
    return SessionTree(projects.map { (k, v) -> SessionProject(k, v.first, v.second) }, pinned, general)
}

/** La cadena de mares d'una conversa, de dalt a baix (s'atura en un cicle). */
internal fun ancestorsOf(items: List<SessionInfo>, name: String): List<String> {
    val byName = items.associateBy { it.name }
    val out = ArrayList<String>()
    val seen = hashSetOf(name)
    var p = byName[name]?.parent.orEmpty()
    while (p.isNotEmpty() && p in byName && seen.add(p)) {
        out.add(0, p)
        p = byName.getValue(p).parent
    }
    return out
}

/** Una fila de la llista ja desplegada, en l'ordre en què es pinta. */
sealed interface SessionRow {
    val key: String

    data class Project(
        val project: SessionProject, val name: String, val hint: String,
        val open: Boolean, val count: Int, val current: Boolean,
    ) : SessionRow { override val key get() = "p:" + project.key }

    data class Conv(
        val s: SessionInfo, val depth: Int, val kids: Int, val open: Boolean,
        /** On es pinta: el projecte (clau) o buit a la llista general. */
        val place: String,
    ) : SessionRow { override val key get() = "c:" + s.name }

    /** «Mostra'n N més» / «Mostra'n menys», d'un projecte o de la llista de projectes. */
    data class More(val target: String, val hidden: Int, val all: Boolean) : SessionRow {
        override val key get() = "m:$target"
    }

    /** Capçalera d'una secció: «projects», «pinned» o un tram de dates de [convGroup]. */
    data class Header(val section: String) : SessionRow { override val key get() = "h:$section" }
}

/**
 * El projecte que surt obert sense que ningú l'hagi tocat: el de la conversa
 * d'ara. Si no n'hi ha cap d'oberta, el primer de la llista (el de la conversa
 * més recent): abans sortien tots plegats i no es veia cap conversa.
 */
internal fun defaultOpenProject(tree: SessionTree, current: SessionInfo?): String =
    if (current != null) projectOf(current) else tree.projects.firstOrNull()?.path.orEmpty()

/** La conversa d'ara és aquesta o una de les seves subsessions. */
private fun holdsCurrent(n: SessionNode): Boolean = n.s.current || n.children.any(::holdsCurrent)

internal const val MORE_PROJECTS = ":projects"
private const val PROJECT_LIMIT = 5
private const val ROW_LIMIT = 6

/**
 * Converteix l'arbre en files. Amb cerca tot surt desplegat perquè es vegi el
 * que troba. Es mostren fins a 5 projectes (el d'ara primer) i fins a 6
 * converses de primer nivell per projecte; la resta, a un toc ([showAll]).
 * La conversa d'ara surt sempre, encara que caigui més avall del tall.
 */
fun sessionRows(
    tree: SessionTree,
    currentProject: String,
    projectOpen: (String) -> Boolean,
    groupOpen: (String) -> Boolean,
    searching: Boolean = false,
    showAll: Set<String> = emptySet(),
    dateGroup: (SessionInfo) -> String = { convGroup(it.at.ifBlank { it.moment }) },
): List<SessionRow> {
    val out = ArrayList<SessionRow>()
    fun add(n: SessionNode, place: String, depth: Int) {
        val kids = treeNames(n.children).size
        val open = kids > 0 && (searching || groupOpen(n.s.name))
        out.add(SessionRow.Conv(n.s, depth, kids, open, place))
        if (open) n.children.forEach { add(it, place, depth + 1) }
    }
    val cur = normPath(currentProject)
    var projects = tree.projects.sortedByDescending { it.key == cur && cur.isNotEmpty() }
    val total = projects.size
    val hiddenProjects = if (searching || MORE_PROJECTS in showAll) 0 else maxOf(0, total - PROJECT_LIMIT)
    if (hiddenProjects > 0) projects = projects.take(PROJECT_LIMIT)
    val sameName = tree.projects.groupingBy { baseName(it.path).lowercase() }.eachCount()
    if (projects.isNotEmpty()) out.add(SessionRow.Header("projects"))
    for (p in projects) {
        val name = baseName(p.path)
        // Dues carpetes amb el mateix nom: la de sobre les distingeix.
        val hint = if ((sameName[name.lowercase()] ?: 0) > 1)
            p.path.trimEnd('/', '\\').split('/', '\\').dropLast(1).lastOrNull().orEmpty() else ""
        val open = searching || projectOpen(p.key)
        out.add(SessionRow.Project(p, name, hint, open, treeNames(p.nodes).size, p.key == cur && cur.isNotEmpty()))
        if (!open) continue
        val all = p.key in showAll || p.nodes.size <= ROW_LIMIT + 1
        // La conversa d'ara (o la mare que la porta) no s'amaga darrere «Mostra'n N més».
        val shown = if (all) p.nodes else p.nodes.filterIndexed { i, n -> i < ROW_LIMIT || holdsCurrent(n) }
        shown.forEach { add(it, p.key, 1) }
        if (p.nodes.size > ROW_LIMIT + 1)
            out.add(SessionRow.More(p.key, if (all) p.nodes.size - ROW_LIMIT else p.nodes.size - shown.size, all))
    }
    if (total > PROJECT_LIMIT && !searching) out.add(SessionRow.More(MORE_PROJECTS, total - PROJECT_LIMIT, hiddenProjects == 0))
    if (tree.pinned.isNotEmpty()) {
        out.add(SessionRow.Header("pinned"))
        tree.pinned.forEach { add(it, "", 0) }
    }
    val order = listOf("today", "yesterday", "week", "month", "older")
    tree.general.groupBy { dateGroup(it.s) }
        .toSortedMap(compareBy<String> { g -> order.indexOf(g).let { if (it < 0) 9 else it } })
        .forEach { (g, nodes) ->
            out.add(SessionRow.Header(g))
            nodes.forEach { add(it, "", 0) }
        }
    return out
}

/**
 * Els desplegats de la llista (projectes i mares), recordats entre obertures.
 * Un projecte que no s'ha tocat mai surt obert si és el d'ara, i es queda així
 * (com a la web): canviar a una conversa d'un altre projecte no plega el
 * d'abans. Les subsessions surten desplegades fins que algú plega la mare: només
 * es desa el que s'ha plegat.
 */
class SessionFolds(private val prefs: SharedPreferences?) {
    private val projects = mutableStateMapOf<String, Boolean>()
    private val closed = mutableStateMapOf<String, Boolean>()
    private var revealed: String = ""

    init {
        prefs?.getStringSet(PROJECTS, null)?.forEach { e ->
            if (e.length > 2 && e[1] == ':') projects[e.substring(2)] = e[0] == '1'
        }
        prefs?.getStringSet(CLOSED, null)?.forEach { closed[it] = true }
        revealed = prefs?.getString(REVEALED, null).orEmpty()
    }

    fun projectOpen(key: String, currentProject: String = ""): Boolean =
        projects[key] ?: (key.isNotEmpty() && key == normPath(currentProject))

    fun groupOpen(name: String): Boolean = name !in closed

    fun toggleProject(key: String, currentProject: String = "") {
        projects[key] = !projectOpen(key, currentProject)
        save()
    }

    fun toggleGroup(name: String) {
        if (groupOpen(name)) closed[name] = true else closed.remove(name)
        save()
    }

    /** El projecte d'ara s'obre sol la primera vegada i es recorda obert. */
    fun keepCurrentOpen(currentProject: String) {
        val key = normPath(currentProject)
        if (key.isNotEmpty() && key !in projects) { projects[key] = true; save() }
    }

    /**
     * Quan la conversa oberta canvia (des del xat, una notificació...), es
     * despleguen el projecte i les mares perquè es vegi on és. Només un cop per
     * conversa: si després la plegues, tornar a la llista no la reobre.
     */
    fun reveal(items: List<SessionInfo>, name: String) {
        if (name.isEmpty() || name == revealed) return
        val s = items.firstOrNull { it.name == name } ?: return
        revealed = name
        val chain = ancestorsOf(items, name)
        chain.forEach { closed.remove(it) }
        val top = chain.firstOrNull()?.let { t -> items.first { it.name == t } } ?: s
        val dir = projectOf(top)
        if (dir.isNotEmpty()) projects[normPath(dir)] = true
        save()
    }

    private fun save() {
        prefs?.edit()
            ?.putStringSet(PROJECTS, projects.map { (k, v) -> (if (v) "1:" else "0:") + k }.toSet())
            ?.putStringSet(CLOSED, closed.keys.toSet())
            ?.putString(REVEALED, revealed)
            ?.apply()
    }

    companion object {
        const val PREFS = "gregal_sessions_open"
        private const val PROJECTS = "projects"
        private const val CLOSED = "closed"
        private const val REVEALED = "revealed"
    }
}
