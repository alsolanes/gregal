package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import kotlinx.coroutines.flow.MutableStateFlow

/**
 * La màquina de navegació de l'app (pla de refactor 2026-12-09, F5): pantalla
 * actual, pila d'Enrere i pàgina de Preferències.
 *
 * Viu fora del ViewModel perquè la navegació es pugui provar i canviar sense
 * tocar l'estat de dades. L'estat continua al ViewModel; aquí només hi ha la
 * lògica de quan s'apila, quan es desapila i quan Enrere tanca un panell.
 */
internal class Navigator(
    val screen: MutableStateFlow<Screen>,
    val backStack: MutableStateFlow<List<Screen>>,
    val prefsPage: MutableStateFlow<PrefsPage>,
    private val home: () -> Screen,
    private val closePanel: () -> Boolean,
) {

    fun go(s: Screen) {
        val cur = screen.value
        if (s == cur) return
        if (s == Screen.Prefs) prefsPage.value = PrefsPage.Index
        backStack.value =
            if (cur == Screen.Pairing || s == Screen.Pairing) emptyList()
            else backStack.value + cur
        screen.value = s
    }

    /**
     * Enrere: primer la pàgina de Preferències, després un panell obert, després
     * la pila, i finalment la portada. Retorna false només quan ja no hi ha res
     * a fer (l'app pot sortir).
     */
    fun back(): Boolean {
        if (screen.value == Screen.Prefs && prefsPage.value.parent != PrefsPage.Index) {
            prefsPage.value = prefsPage.value.parent
            return true
        }
        if (screen.value == Screen.Company && closePanel()) return true
        val stack = backStack.value
        if (stack.isNotEmpty()) {
            screen.value = stack.last()
            backStack.value = stack.dropLast(1)
            return true
        }
        if (screen.value != home()) {
            screen.value = home()
            return true
        }
        return false
    }

    fun reset() {
        backStack.value = emptyList()
    }
}
