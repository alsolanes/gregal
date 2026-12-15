package xyz.solanes.gregal

/** The two top-level areas; auxiliary screens keep the currently selected area. */
internal enum class AppArea { Vents, Code }

internal fun Screen.appArea(): AppArea? = when (this) {
    Screen.Company, Screen.Ventet, Screen.Feina, Screen.Webs, Screen.Activitat -> AppArea.Vents
    Screen.Chat, Screen.Sessions, Screen.Carpeta, Screen.Work -> AppArea.Code
    else -> null
}

internal fun activeAppArea(screen: Screen, simpleVents: Boolean): AppArea =
    screen.appArea() ?: if (simpleVents) AppArea.Vents else AppArea.Code

internal fun currentArea(screen: Screen, stack: List<Screen>): AppArea =
    screen.appArea() ?: stack.asReversed().firstNotNullOfOrNull { it.appArea() } ?: AppArea.Vents

/** Switching areas is a return when the other workspace is already on
 * the stack. Alternating the selector should never build a loop of Back presses. */
internal fun areaRoute(
    screen: Screen,
    stack: List<Screen>,
    target: AppArea,
    resume: List<Screen> = emptyList(),
): Pair<Screen, List<Screen>> {
    if (screen.appArea() == target) return screen to stack
    val prior = stack.indexOfLast { it.appArea() == target }
    if (prior >= 0) return stack[prior] to stack.take(prior)
    if (resume.isNotEmpty() && resume.all { it.appArea() == target }) {
        return resume.last() to (stack + screen + resume.dropLast(1))
    }
    return modeDestination(target, Screen.Company, Screen.Chat) to (stack + screen)
}

/** When returning to an earlier area pops the current one, retain just
 * the screens in that area. Keep its local Back path (Chat → Sessions),
 * never dialogs, credentials or navigation history from another server. */
internal class AreaHistory {
    private val saved = mutableMapOf<AppArea, List<Screen>>()

    fun switch(screen: Screen, stack: List<Screen>, target: AppArea): Pair<Screen, List<Screen>> {
        val source = screen.appArea()
        if (source == target) return screen to stack
        if (source != null) {
            saved[source] = stack.takeLastWhile { it.appArea() == source } + screen
        }
        return areaRoute(screen, stack, target, saved.remove(target).orEmpty())
    }

    fun clear() = saved.clear()
}

internal fun areaShift(from: Screen, to: Screen): Int {
    val first = from.appArea() ?: return 0
    val last = to.appArea() ?: return 0
    return if (first == last) 0 else if (last == AppArea.Code) 1 else -1
}

internal fun parseRememberedScreen(name: String, area: AppArea, fallback: Screen): Screen {
    val parsed = runCatching { Screen.valueOf(name) }.getOrNull()
    return parsed?.takeIf { it.appArea() == area } ?: fallback
}

/** Restore only a route that belongs to the requested area; stale prefs fall back safely. */
internal fun modeDestination(area: AppArea, lastVents: Screen, lastCode: Screen): Screen {
    val remembered = if (area == AppArea.Vents) lastVents else lastCode
    if (remembered.appArea() == area) return remembered
    return if (area == AppArea.Vents) Screen.Company else Screen.Chat
}
