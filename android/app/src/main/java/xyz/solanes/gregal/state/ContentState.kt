package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import xyz.solanes.gregal.GregalViewModel.TodayBrief

/**
 * Estat de ContentState (pla de refactor 2026-12-09, F2b). Viu fora del ViewModel;
 * el ViewModel hi delega i exposa els noms de sempre.
 */
internal class ContentState {
    val windAsks = MutableStateFlow<List<GregalApi.VentAsk>>(emptyList())
    val encarrecs = MutableStateFlow<Map<String, List<VentEncarrec>>>(emptyMap())
    val windResuming = MutableStateFlow<Set<String>>(emptySet())
    val todayBrief = MutableStateFlow<TodayBrief?>(null)
    val avui = MutableStateFlow<AvuiView?>(null)
    val avuiError = MutableStateFlow<Boolean>(false)
    val avuiGlanceMsg = MutableStateFlow<String?>(null)
    val local = MutableStateFlow<LocalInfo?>(null)
    val localMsg = MutableStateFlow<String?>(null)
    val localFound = MutableStateFlow<LocalPlace?>(null)
    val localTry = MutableStateFlow<LocalTryResult?>(null)
    val notes = MutableStateFlow<NotesPage?>(null)
    val openNote = MutableStateFlow<NoteDetail?>(null)
    val savedNotes = MutableStateFlow<NotesPage?>(null)
    val savedReplies = MutableStateFlow<Map<String, Note>>(emptyMap())
    val noteCapture = MutableStateFlow<String?>(null)
    val wikiPages = MutableStateFlow<List<GregalApi.WikiPage>?>(null)
    val wikiBusy = MutableStateFlow<Boolean>(false)
    val wikiError = MutableStateFlow<String?>(null)
    val workspaces = MutableStateFlow<WorkspacesInfo?>(null)
    val carpeta = MutableStateFlow<DirsInfo?>(null)
    val carpetaBusy = MutableStateFlow<Boolean>(false)
    val carpetaError = MutableStateFlow<String?>(null)
    val office = MutableStateFlow<OfficeDoc>(OfficeDoc())
    val webInfo = MutableStateFlow<PreviewInfo>(PreviewInfo())
    val webUrl = MutableStateFlow<String>("")
    val webTitle = MutableStateFlow<String>("")
    val webError = MutableStateFlow<String>("")
    val backlog = MutableStateFlow<BacklogState?>(null)
    val docs = MutableStateFlow<List<DocRef>>(listOf<DocRef>())
    val myDocs = MutableStateFlow<List<DocRef>>(listOf<DocRef>())
    val docOpen = MutableStateFlow<DocRef?>(null)
    val doc = MutableStateFlow<LiveDoc?>(null)
    val webs = MutableStateFlow<WebsState>(WebsState())
    val maletaOpen = MutableStateFlow(false)
    val maleta = MutableStateFlow<List<MaletaFile>>(emptyList())
    val maletaBusy = MutableStateFlow(false)
    val maletaError = MutableStateFlow<String?>(null)
}

internal val GregalViewModel._windAsks get() = content.windAsks
val GregalViewModel.windAsks: StateFlow<List<GregalApi.VentAsk>> get() = content.windAsks
internal val GregalViewModel._encarrecs get() = content.encarrecs
val GregalViewModel.encarrecs: StateFlow<Map<String, List<VentEncarrec>>> get() = content.encarrecs
internal val GregalViewModel._windResuming get() = content.windResuming
val GregalViewModel.windResuming: StateFlow<Set<String>> get() = content.windResuming
internal val GregalViewModel._todayBrief get() = content.todayBrief
val GregalViewModel.todayBrief: StateFlow<TodayBrief?> get() = content.todayBrief
internal val GregalViewModel._avui get() = content.avui
val GregalViewModel.avui: StateFlow<AvuiView?> get() = content.avui
internal val GregalViewModel._avuiError get() = content.avuiError
val GregalViewModel.avuiError: StateFlow<Boolean> get() = content.avuiError
internal val GregalViewModel._avuiGlanceMsg get() = content.avuiGlanceMsg
val GregalViewModel.avuiGlanceMsg: StateFlow<String?> get() = content.avuiGlanceMsg
internal val GregalViewModel._local get() = content.local
val GregalViewModel.local: StateFlow<LocalInfo?> get() = content.local
internal val GregalViewModel._localMsg get() = content.localMsg
val GregalViewModel.localMsg: StateFlow<String?> get() = content.localMsg
internal val GregalViewModel._localFound get() = content.localFound
val GregalViewModel.localFound: StateFlow<LocalPlace?> get() = content.localFound
internal val GregalViewModel._localTry get() = content.localTry
val GregalViewModel.localTry: StateFlow<LocalTryResult?> get() = content.localTry
internal val GregalViewModel._notes get() = content.notes
val GregalViewModel.notes: StateFlow<NotesPage?> get() = content.notes
internal val GregalViewModel._openNote get() = content.openNote
val GregalViewModel.openNote: StateFlow<NoteDetail?> get() = content.openNote
internal val GregalViewModel._savedNotes get() = content.savedNotes
val GregalViewModel.savedNotes: StateFlow<NotesPage?> get() = content.savedNotes
internal val GregalViewModel._savedReplies get() = content.savedReplies
val GregalViewModel.savedReplies: StateFlow<Map<String, Note>> get() = content.savedReplies
internal val GregalViewModel._noteCapture get() = content.noteCapture
val GregalViewModel.noteCapture: StateFlow<String?> get() = content.noteCapture
internal val GregalViewModel._wikiPages get() = content.wikiPages
val GregalViewModel.wikiPages: StateFlow<List<GregalApi.WikiPage>?> get() = content.wikiPages
internal val GregalViewModel._wikiBusy get() = content.wikiBusy
val GregalViewModel.wikiBusy: StateFlow<Boolean> get() = content.wikiBusy
internal val GregalViewModel._wikiError get() = content.wikiError
val GregalViewModel.wikiError: StateFlow<String?> get() = content.wikiError
internal val GregalViewModel._workspaces get() = content.workspaces
val GregalViewModel.workspaces: StateFlow<WorkspacesInfo?> get() = content.workspaces
internal val GregalViewModel._carpeta get() = content.carpeta
val GregalViewModel.carpeta: StateFlow<DirsInfo?> get() = content.carpeta
internal val GregalViewModel._carpetaBusy get() = content.carpetaBusy
val GregalViewModel.carpetaBusy: StateFlow<Boolean> get() = content.carpetaBusy
internal val GregalViewModel._carpetaError get() = content.carpetaError
val GregalViewModel.carpetaError: StateFlow<String?> get() = content.carpetaError
internal val GregalViewModel._office get() = content.office
val GregalViewModel.office: StateFlow<OfficeDoc> get() = content.office
internal val GregalViewModel._webInfo get() = content.webInfo
val GregalViewModel.webInfo: StateFlow<PreviewInfo> get() = content.webInfo
internal val GregalViewModel._webUrl get() = content.webUrl
val GregalViewModel.webUrl: StateFlow<String> get() = content.webUrl
internal val GregalViewModel._webTitle get() = content.webTitle
val GregalViewModel.webTitle: StateFlow<String> get() = content.webTitle
internal val GregalViewModel._webError get() = content.webError
val GregalViewModel.webError: StateFlow<String> get() = content.webError
internal val GregalViewModel._backlog get() = content.backlog
val GregalViewModel.backlog: StateFlow<BacklogState?> get() = content.backlog
internal val GregalViewModel._docs get() = content.docs
val GregalViewModel.docs: StateFlow<List<DocRef>> get() = content.docs
internal val GregalViewModel._myDocs get() = content.myDocs
val GregalViewModel.myDocs: StateFlow<List<DocRef>> get() = content.myDocs
internal val GregalViewModel._docOpen get() = content.docOpen
val GregalViewModel.docOpen: StateFlow<DocRef?> get() = content.docOpen
internal val GregalViewModel._doc get() = content.doc
val GregalViewModel.doc: StateFlow<LiveDoc?> get() = content.doc
internal val GregalViewModel._webs get() = content.webs
internal val GregalViewModel.webs: StateFlow<WebsState> get() = content.webs
internal val GregalViewModel._maletaOpen get() = content.maletaOpen
val GregalViewModel.maletaOpen: StateFlow<Boolean> get() = content.maletaOpen
internal val GregalViewModel._maleta get() = content.maleta
val GregalViewModel.maleta: StateFlow<List<MaletaFile>> get() = content.maleta
internal val GregalViewModel._maletaBusy get() = content.maletaBusy
val GregalViewModel.maletaBusy: StateFlow<Boolean> get() = content.maletaBusy
internal val GregalViewModel._maletaError get() = content.maletaError
val GregalViewModel.maletaError: StateFlow<String?> get() = content.maletaError
