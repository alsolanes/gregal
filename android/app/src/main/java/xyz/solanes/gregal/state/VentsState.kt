package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.GregalViewModel.PetMsg
import xyz.solanes.gregal.GregalViewModel.VentLibraryState
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

/**
 * L'estat dels vents (pla de refactor 2026-12-09, F2b): llista, xats, sessions,
 * rotllanes, mode fora de línia, biblioteca, perfil, activitat i tasques.
 *
 * Viu fora del ViewModel; el ViewModel hi delega i exposa els noms de sempre.
 */
internal class VentsState {
    val winds = MutableStateFlow<List<Vent>>(emptyList())
    val windPhotos = MutableStateFlow<Map<String, ImageBitmap>>(emptyMap())
    val avatarTheme = MutableStateFlow("folk")
    val windChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val windChatLoading = MutableStateFlow<Set<String>>(emptySet())
    val windSessions = MutableStateFlow<Map<String, List<VentSessionInfo>>>(emptyMap())
    val windSessionsLoading = MutableStateFlow<Set<String>>(emptySet())
    val windBusy = MutableStateFlow<Set<String>>(emptySet())
    val windThreads = MutableStateFlow<List<VentThread>>(emptyList())
    val windLive = MutableStateFlow<Map<String, VentLive>>(emptyMap())
    val windTrace = MutableStateFlow<Map<String, TurnTrace>>(emptyMap())
    val windTraceDone = MutableStateFlow<Map<String, TurnTrace>>(emptyMap())
    val lastWindReply = MutableStateFlow<Pair<String, Long>?>(null)
    val windNews = MutableStateFlow<Set<String>>(emptySet())
    val windNewsCount = MutableStateFlow<Map<String, Int>>(emptyMap())
    val windArrival = MutableStateFlow<VentArrival?>(null)
    val activeWind = MutableStateFlow<Vent?>(null)
    val offline = MutableStateFlow(false)
    val offlineCopyAt = MutableStateFlow(0L)
    val outbox = MutableStateFlow<List<OutboxItem>>(emptyList())
    val windLibrary = MutableStateFlow(VentLibraryState())
    val windProfile = MutableStateFlow<VentProfile?>(null)
    val windProfileBusy = MutableStateFlow(false)
    val windProfileError = MutableStateFlow<String?>(null)
    val rotllanes = MutableStateFlow<List<Rotllana>>(emptyList())
    val rotllanaChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val rotllanaChatLoading = MutableStateFlow<Set<String>>(emptySet())
    val rotllanaBusy = MutableStateFlow<Set<String>>(emptySet())
    val saved = MutableStateFlow<Map<String, List<VentSaved>>>(emptyMap())
    val windActivity = MutableStateFlow(VentActivityFeed())
    val windTasks = MutableStateFlow<List<VentTask>?>(null)
    val windTasksError = MutableStateFlow("")
}

internal val GregalViewModel._winds get() = vents.winds
val GregalViewModel.winds: StateFlow<List<Vent>> get() = vents.winds
internal val GregalViewModel._windPhotos get() = vents.windPhotos
val GregalViewModel.windPhotos: StateFlow<Map<String, ImageBitmap>> get() = vents.windPhotos
internal val GregalViewModel._avatarTheme get() = vents.avatarTheme
val GregalViewModel.avatarTheme: StateFlow<String> get() = vents.avatarTheme
internal val GregalViewModel._windChat get() = vents.windChat
val GregalViewModel.windChat: StateFlow<Map<String, List<PetMsg>>> get() = vents.windChat
internal val GregalViewModel._windChatLoading get() = vents.windChatLoading
val GregalViewModel.windChatLoading: StateFlow<Set<String>> get() = vents.windChatLoading
internal val GregalViewModel._windSessions get() = vents.windSessions
val GregalViewModel.windSessions: StateFlow<Map<String, List<VentSessionInfo>>> get() = vents.windSessions
internal val GregalViewModel._windSessionsLoading get() = vents.windSessionsLoading
val GregalViewModel.windSessionsLoading: StateFlow<Set<String>> get() = vents.windSessionsLoading
internal val GregalViewModel._windBusy get() = vents.windBusy
val GregalViewModel.windBusy: StateFlow<Set<String>> get() = vents.windBusy
internal val GregalViewModel._windThreads get() = vents.windThreads
val GregalViewModel.windThreads: StateFlow<List<VentThread>> get() = vents.windThreads
internal val GregalViewModel._windLive get() = vents.windLive
val GregalViewModel.windLive: StateFlow<Map<String, VentLive>> get() = vents.windLive
internal val GregalViewModel._windTrace get() = vents.windTrace
val GregalViewModel.windTrace: StateFlow<Map<String, TurnTrace>> get() = vents.windTrace
internal val GregalViewModel._windTraceDone get() = vents.windTraceDone
val GregalViewModel.windTraceDone: StateFlow<Map<String, TurnTrace>> get() = vents.windTraceDone
internal val GregalViewModel._lastWindReply get() = vents.lastWindReply
internal val GregalViewModel._windNews get() = vents.windNews
val GregalViewModel.windNews: StateFlow<Set<String>> get() = vents.windNews
internal val GregalViewModel._windNewsCount get() = vents.windNewsCount
val GregalViewModel.windNewsCount: StateFlow<Map<String, Int>> get() = vents.windNewsCount
internal val GregalViewModel._windArrival get() = vents.windArrival
val GregalViewModel.windArrival: StateFlow<VentArrival?> get() = vents.windArrival
internal val GregalViewModel._activeWind get() = vents.activeWind
val GregalViewModel.activeWind: StateFlow<Vent?> get() = vents.activeWind
internal val GregalViewModel._offline get() = vents.offline
val GregalViewModel.offline: StateFlow<Boolean> get() = vents.offline
internal val GregalViewModel._offlineCopyAt get() = vents.offlineCopyAt
val GregalViewModel.offlineCopyAt: StateFlow<Long> get() = vents.offlineCopyAt
internal val GregalViewModel._outbox get() = vents.outbox
val GregalViewModel.outbox: StateFlow<List<OutboxItem>> get() = vents.outbox
internal val GregalViewModel._windLibrary get() = vents.windLibrary
val GregalViewModel.windLibrary: StateFlow<VentLibraryState> get() = vents.windLibrary
internal val GregalViewModel._windProfile get() = vents.windProfile
val GregalViewModel.windProfile: StateFlow<VentProfile?> get() = vents.windProfile
internal val GregalViewModel._windProfileBusy get() = vents.windProfileBusy
val GregalViewModel.windProfileBusy: StateFlow<Boolean> get() = vents.windProfileBusy
internal val GregalViewModel._windProfileError get() = vents.windProfileError
val GregalViewModel.windProfileError: StateFlow<String?> get() = vents.windProfileError
internal val GregalViewModel._rotllanes get() = vents.rotllanes
val GregalViewModel.rotllanes: StateFlow<List<Rotllana>> get() = vents.rotllanes
internal val GregalViewModel._rotllanaChat get() = vents.rotllanaChat
val GregalViewModel.rotllanaChat: StateFlow<Map<String, List<PetMsg>>> get() = vents.rotllanaChat
internal val GregalViewModel._rotllanaChatLoading get() = vents.rotllanaChatLoading
val GregalViewModel.rotllanaChatLoading: StateFlow<Set<String>> get() = vents.rotllanaChatLoading
internal val GregalViewModel._rotllanaBusy get() = vents.rotllanaBusy
val GregalViewModel.rotllanaBusy: StateFlow<Set<String>> get() = vents.rotllanaBusy
internal val GregalViewModel._saved get() = vents.saved
val GregalViewModel.saved: StateFlow<Map<String, List<VentSaved>>> get() = vents.saved
internal val GregalViewModel._windActivity get() = vents.windActivity
val GregalViewModel.windActivity: StateFlow<VentActivityFeed> get() = vents.windActivity
internal val GregalViewModel._windTasks get() = vents.windTasks
val GregalViewModel.windTasks: StateFlow<List<VentTask>?> get() = vents.windTasks
internal val GregalViewModel._windTasksError get() = vents.windTasksError
val GregalViewModel.windTasksError: StateFlow<String> get() = vents.windTasksError
