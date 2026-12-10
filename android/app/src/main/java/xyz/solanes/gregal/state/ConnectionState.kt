package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

/**
 * Estat de ConnectionState (pla de refactor 2026-12-09, F2b). Viu fora del ViewModel;
 * el ViewModel hi delega i exposa els noms de sempre.
 */
internal class ConnectionState {
    val conn = MutableStateFlow<Conn>(Conn("", "", ""))
    val connected = MutableStateFlow<Boolean>(false)
    val v2Runs = MutableStateFlow<Boolean>(false)
    val state = MutableStateFlow<ServerState>(ServerState())
    val connections = MutableStateFlow<GregalApi.Connections?>(null)
    val connectionsMsg = MutableStateFlow<String>("")
    val serverPowers = MutableStateFlow<GregalApi.ServerPowers?>(null)
    val signInReason = MutableStateFlow<String>("")
    val serverReach = MutableStateFlow<Boolean?>(null)
    val switchingWhere = MutableStateFlow<Boolean>(false)
    val needsProvider = MutableStateFlow<Boolean>(false)
    val catalog = MutableStateFlow<List<CatalogEntry>>(emptyList())
    val providerSetupBusy = MutableStateFlow<Boolean>(false)
    val pendingInvite = MutableStateFlow<InviteLink?>(null)
    val signingIn = MutableStateFlow<Boolean>(false)
    val registering = MutableStateFlow<Boolean>(false)
    val me = MutableStateFlow<MeInfo>(MeInfo())
    val userName = MutableStateFlow<String>("")
    val userColor = MutableStateFlow<String>(USER_DEFAULT_COLOR)
    val userPhoto = MutableStateFlow<ImageBitmap?>(null)
    val isAdmin = MutableStateFlow<Boolean>(true)
    val models = MutableStateFlow<Map<String, List<String>>>(emptyMap())
    val modelMeta = MutableStateFlow<ModelMeta>(ModelMeta())
    val imagesSetting = MutableStateFlow<ImagesSetting?>(null)
    val tempestaModels = MutableStateFlow<Map<String, String>?>(null)
    val windsModel = MutableStateFlow<String>("")
    val providers = MutableStateFlow<List<ProviderInfo>>(listOf<ProviderInfo>())
    val provMsg = MutableStateFlow<String>("")
}

internal val GregalViewModel._conn get() = connection.conn
val GregalViewModel.conn: StateFlow<Conn> get() = connection.conn
internal val GregalViewModel._connected get() = connection.connected
val GregalViewModel.connected: StateFlow<Boolean> get() = connection.connected
internal val GregalViewModel._v2Runs get() = connection.v2Runs
val GregalViewModel.v2Runs: StateFlow<Boolean> get() = connection.v2Runs
internal val GregalViewModel._state get() = connection.state
val GregalViewModel.state: StateFlow<ServerState> get() = connection.state
internal val GregalViewModel._connections get() = connection.connections
val GregalViewModel.connections: StateFlow<GregalApi.Connections?> get() = connection.connections
internal val GregalViewModel._connectionsMsg get() = connection.connectionsMsg
val GregalViewModel.connectionsMsg: StateFlow<String> get() = connection.connectionsMsg
internal val GregalViewModel._serverPowers get() = connection.serverPowers
val GregalViewModel.serverPowers: StateFlow<GregalApi.ServerPowers?> get() = connection.serverPowers
internal val GregalViewModel._signInReason get() = connection.signInReason
val GregalViewModel.signInReason: StateFlow<String> get() = connection.signInReason
internal val GregalViewModel._serverReach get() = connection.serverReach
val GregalViewModel.serverReach: StateFlow<Boolean?> get() = connection.serverReach
internal val GregalViewModel._switchingWhere get() = connection.switchingWhere
val GregalViewModel.switchingWhere: StateFlow<Boolean> get() = connection.switchingWhere
internal val GregalViewModel._needsProvider get() = connection.needsProvider
val GregalViewModel.needsProvider: StateFlow<Boolean> get() = connection.needsProvider
internal val GregalViewModel._catalog get() = connection.catalog
val GregalViewModel.catalog: StateFlow<List<CatalogEntry>> get() = connection.catalog
internal val GregalViewModel._providerSetupBusy get() = connection.providerSetupBusy
val GregalViewModel.providerSetupBusy: StateFlow<Boolean> get() = connection.providerSetupBusy
internal val GregalViewModel._pendingInvite get() = connection.pendingInvite
val GregalViewModel.pendingInvite: StateFlow<InviteLink?> get() = connection.pendingInvite
internal val GregalViewModel._signingIn get() = connection.signingIn
val GregalViewModel.signingIn: StateFlow<Boolean> get() = connection.signingIn
internal val GregalViewModel._registering get() = connection.registering
val GregalViewModel.registering: StateFlow<Boolean> get() = connection.registering
internal val GregalViewModel._me get() = connection.me
val GregalViewModel.me: StateFlow<MeInfo> get() = connection.me
internal val GregalViewModel._userName get() = connection.userName
val GregalViewModel.userName: StateFlow<String> get() = connection.userName
internal val GregalViewModel._userColor get() = connection.userColor
val GregalViewModel.userColor: StateFlow<String> get() = connection.userColor
internal val GregalViewModel._userPhoto get() = connection.userPhoto
val GregalViewModel.userPhoto: StateFlow<ImageBitmap?> get() = connection.userPhoto
internal val GregalViewModel._isAdmin get() = connection.isAdmin
val GregalViewModel.isAdmin: StateFlow<Boolean> get() = connection.isAdmin
internal val GregalViewModel._models get() = connection.models
val GregalViewModel.models: StateFlow<Map<String, List<String>>> get() = connection.models
internal val GregalViewModel._modelMeta get() = connection.modelMeta
val GregalViewModel.modelMeta: StateFlow<ModelMeta> get() = connection.modelMeta
internal val GregalViewModel._imagesSetting get() = connection.imagesSetting
val GregalViewModel.imagesSetting: StateFlow<ImagesSetting?> get() = connection.imagesSetting
internal val GregalViewModel._tempestaModels get() = connection.tempestaModels
val GregalViewModel.tempestaModels: StateFlow<Map<String, String>?> get() = connection.tempestaModels
internal val GregalViewModel._windsModel get() = connection.windsModel
val GregalViewModel.windsModel: StateFlow<String> get() = connection.windsModel
internal val GregalViewModel._providers get() = connection.providers
val GregalViewModel.providers: StateFlow<List<ProviderInfo>> get() = connection.providers
internal val GregalViewModel._provMsg get() = connection.provMsg
val GregalViewModel.provMsg: StateFlow<String> get() = connection.provMsg
