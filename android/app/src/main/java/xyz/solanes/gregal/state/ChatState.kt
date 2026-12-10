package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

/**
 * L'estat del xat de l'agent (pla de refactor 2026-12-09, F2b): missatges,
 * torn en curs, aprovacions, preguntes, previews, converses i #retro.
 *
 * Viu fora del ViewModel; el ViewModel hi delega i exposa els noms de sempre.
 */
internal class ChatState {
    val msgs = MutableStateFlow<List<ChatMsg>>(emptyList())
    val sending = MutableStateFlow(false)
    val approve = MutableStateFlow<ApproveReq?>(null)
    val question = MutableStateFlow<QuestionReq?>(null)
    val preview = MutableStateFlow<PreviewReq?>(null)
    val previewOpen = MutableStateFlow(false)
    val published = MutableStateFlow(PublishState())
    val sessions = MutableStateFlow<List<SessionInfo>>(emptyList())
    val active = MutableStateFlow<ActiveAgent?>(null)
    val turnStart = MutableStateFlow(0L)
    val statusLine = MutableStateFlow("")
    val live = MutableStateFlow("")
    val liveId = MutableStateFlow(nextMsgId())
    val activity = MutableStateFlow<Activity?>(null)
    val queue = MutableStateFlow<List<String>>(emptyList())
    val pendingImgs = MutableStateFlow<List<String>>(emptyList())
    val codeChat = MutableStateFlow("code")
    val autonomyHint = MutableStateFlow<String?>(null)
    val github = MutableStateFlow(GithubResult())
    val ghObert = MutableStateFlow(false)
    val checkpoints = MutableStateFlow<List<CheckpointInfo>>(emptyList())
    val showRewind = MutableStateFlow(false)
    val retro = MutableStateFlow<RetroChannel?>(null)
    val retroState = MutableStateFlow("")
    val retroEmojis = MutableStateFlow(RETRO_DEFAULT_EMOJIS)
}

internal val GregalViewModel._msgs get() = chat.msgs
val GregalViewModel.msgs: StateFlow<List<ChatMsg>> get() = chat.msgs
internal val GregalViewModel._sending get() = chat.sending
val GregalViewModel.sending: StateFlow<Boolean> get() = chat.sending
internal val GregalViewModel._approve get() = chat.approve
val GregalViewModel.approve: StateFlow<ApproveReq?> get() = chat.approve
internal val GregalViewModel._question get() = chat.question
val GregalViewModel.question: StateFlow<QuestionReq?> get() = chat.question
internal val GregalViewModel._preview get() = chat.preview
val GregalViewModel.preview: StateFlow<PreviewReq?> get() = chat.preview
internal val GregalViewModel._previewOpen get() = chat.previewOpen
val GregalViewModel.previewOpen: StateFlow<Boolean> get() = chat.previewOpen
internal val GregalViewModel._published get() = chat.published
val GregalViewModel.published: StateFlow<PublishState> get() = chat.published
internal val GregalViewModel._sessions get() = chat.sessions
val GregalViewModel.sessions: StateFlow<List<SessionInfo>> get() = chat.sessions
internal val GregalViewModel._active get() = chat.active
val GregalViewModel.active: StateFlow<ActiveAgent?> get() = chat.active
internal val GregalViewModel._turnStart get() = chat.turnStart
val GregalViewModel.turnStart: StateFlow<Long> get() = chat.turnStart
internal val GregalViewModel._statusLine get() = chat.statusLine
val GregalViewModel.statusLine: StateFlow<String> get() = chat.statusLine
internal val GregalViewModel._live get() = chat.live
val GregalViewModel.live: StateFlow<String> get() = chat.live
internal val GregalViewModel._liveId get() = chat.liveId
val GregalViewModel.liveId: StateFlow<Long> get() = chat.liveId
internal val GregalViewModel._activity get() = chat.activity
val GregalViewModel.activity: StateFlow<Activity?> get() = chat.activity
internal val GregalViewModel._queue get() = chat.queue
val GregalViewModel.queue: StateFlow<List<String>> get() = chat.queue
internal val GregalViewModel._pendingImgs get() = chat.pendingImgs
val GregalViewModel.pendingImgs: StateFlow<List<String>> get() = chat.pendingImgs
internal val GregalViewModel._codeChat get() = chat.codeChat
val GregalViewModel.codeChat: StateFlow<String> get() = chat.codeChat
internal val GregalViewModel._autonomyHint get() = chat.autonomyHint
val GregalViewModel.autonomyHint: StateFlow<String?> get() = chat.autonomyHint
internal val GregalViewModel._github get() = chat.github
val GregalViewModel.github: StateFlow<GithubResult> get() = chat.github
internal val GregalViewModel._ghObert get() = chat.ghObert
val GregalViewModel.ghObert: StateFlow<Boolean> get() = chat.ghObert
internal val GregalViewModel._checkpoints get() = chat.checkpoints
val GregalViewModel.checkpoints: StateFlow<List<CheckpointInfo>> get() = chat.checkpoints
internal val GregalViewModel._showRewind get() = chat.showRewind
val GregalViewModel.showRewind: StateFlow<Boolean> get() = chat.showRewind
internal val GregalViewModel._retro get() = chat.retro
val GregalViewModel.retro: StateFlow<RetroChannel?> get() = chat.retro
internal val GregalViewModel._retroState get() = chat.retroState
val GregalViewModel.retroState: StateFlow<String> get() = chat.retroState
internal val GregalViewModel._retroEmojis get() = chat.retroEmojis
val GregalViewModel.retroEmojis: StateFlow<List<String>> get() = chat.retroEmojis
