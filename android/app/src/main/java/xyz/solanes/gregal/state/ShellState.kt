package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

/**
 * Estat de ShellState (pla de refactor 2026-12-09, F2b). Viu fora del ViewModel;
 * el ViewModel hi delega i exposa els noms de sempre.
 */
internal class ShellState {
    val screen = MutableStateFlow<Screen>(Screen.Pairing)
    val backStack = MutableStateFlow<List<Screen>>(emptyList())
    val prefsPage = MutableStateFlow<PrefsPage>(PrefsPage.Index)
    val notice = MutableStateFlow<String>("")
    val loading = MutableStateFlow<Set<String>>(emptySet())
    val draft = MutableStateFlow<String>("")
    val update = MutableStateFlow<UpdateCheckResult?>(null)
    val updateMsg = MutableStateFlow<String>("")
    val updateProg = MutableStateFlow<Int>(-1)   // -1 aturat, 0..100 baixant
    /** La baixada d'un fitxer en curs (la barra de sota la barra de dalt): null si no n'hi ha. */
    val transfer = MutableStateFlow<Transfer?>(null)
    val avisObert = MutableStateFlow<Boolean>(false)
    val capHome = MutableStateFlow<Boolean>(false)
    val ventsOpen = MutableStateFlow<String?>(null)
    val ventsPanel = MutableStateFlow<String?>(null)
    val usuari = MutableStateFlow<String>("")
    val queued = MutableStateFlow<Boolean>(false)
    val openScreen = MutableStateFlow<String?>(null)
    val openCode = MutableStateFlow<String?>(null)
}

internal val GregalViewModel._screen get() = shell.screen
val GregalViewModel.screen: StateFlow<Screen> get() = shell.screen
internal val GregalViewModel._backStack get() = shell.backStack
val GregalViewModel.backStack: StateFlow<List<Screen>> get() = shell.backStack
internal val GregalViewModel._prefsPage get() = shell.prefsPage
val GregalViewModel.prefsPage: StateFlow<PrefsPage> get() = shell.prefsPage
internal val GregalViewModel._notice get() = shell.notice
val GregalViewModel.notice: StateFlow<String> get() = shell.notice
internal val GregalViewModel._loading get() = shell.loading
val GregalViewModel.loading: StateFlow<Set<String>> get() = shell.loading
internal val GregalViewModel._draft get() = shell.draft
val GregalViewModel.draft: StateFlow<String> get() = shell.draft
internal val GregalViewModel._update get() = shell.update
val GregalViewModel.update: StateFlow<UpdateCheckResult?> get() = shell.update
internal val GregalViewModel._updateMsg get() = shell.updateMsg
val GregalViewModel.updateMsg: StateFlow<String> get() = shell.updateMsg
internal val GregalViewModel._updateProg get() = shell.updateProg
val GregalViewModel.updateProg: StateFlow<Int> get() = shell.updateProg
internal val GregalViewModel._transfer get() = shell.transfer
val GregalViewModel.transfer: StateFlow<Transfer?> get() = shell.transfer
internal val GregalViewModel._avisObert get() = shell.avisObert
val GregalViewModel.avisObert: StateFlow<Boolean> get() = shell.avisObert
internal val GregalViewModel._capHome get() = shell.capHome
val GregalViewModel.capHome: StateFlow<Boolean> get() = shell.capHome
internal val GregalViewModel._ventsOpen get() = shell.ventsOpen
val GregalViewModel.ventsOpen: StateFlow<String?> get() = shell.ventsOpen
internal val GregalViewModel._ventsPanel get() = shell.ventsPanel
val GregalViewModel.ventsPanel: StateFlow<String?> get() = shell.ventsPanel
internal val GregalViewModel._usuari get() = shell.usuari
val GregalViewModel.usuari: StateFlow<String> get() = shell.usuari
internal val GregalViewModel._queued get() = shell.queued
val GregalViewModel.queued: StateFlow<Boolean> get() = shell.queued
internal val GregalViewModel._openScreen get() = shell.openScreen
internal val GregalViewModel._openCode get() = shell.openCode
