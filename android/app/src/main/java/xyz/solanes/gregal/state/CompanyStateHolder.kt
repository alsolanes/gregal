package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import androidx.compose.ui.graphics.ImageBitmap
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import xyz.solanes.gregal.GregalViewModel.CapUi
import xyz.solanes.gregal.GregalViewModel.CrewUi
import xyz.solanes.gregal.GregalViewModel.PetMsg

/**
 * Estat de CompanyStateHolder (pla de refactor 2026-12-09, F2b). Viu fora del ViewModel;
 * el ViewModel hi delega i exposa els noms de sempre.
 */
internal class CompanyStateHolder {
    val company = MutableStateFlow<CompanyState>(CompanyState())
    val checkin = MutableStateFlow<CompanyCheckin?>(null)
    val rutines = MutableStateFlow<List<GregalApi.WindRutina>?>(null)
    val rutinesError = MutableStateFlow<String?>(null)
    val rutinaBusy = MutableStateFlow<Boolean>(false)
    val plugins = MutableStateFlow<Map<String, Boolean>>(emptyMap())
    val windsMeta = MutableStateFlow<GregalApi.WindsMeta>(GregalApi.WindsMeta(emptyList(), emptyList()))
    val windExpert = MutableStateFlow<Map<String, GregalApi.WindExpert>>(emptyMap())
    val ventDetall = MutableStateFlow<Map<String, Pair<String, List<GregalApi.Coneixement>>>>(emptyMap())
    val windsResum = MutableStateFlow<Map<String, GregalApi.WindResum>>(emptyMap())
    val squads = MutableStateFlow<List<GregalApi.Squad>>(emptyList())
    val cap = MutableStateFlow<CapUi>(CapUi())
    val summaries = MutableStateFlow<Map<String, ConvoSummary>>(emptyMap())
    val crew = MutableStateFlow<CrewUi?>(null)
    val crewStep = MutableStateFlow<Map<String, String>>(emptyMap())
    val crewProgress = MutableStateFlow<Map<String, CrewProgress>>(emptyMap())
    val calaix = MutableStateFlow<Map<String, List<CalaixShelf>>>(emptyMap())
    val weather = MutableStateFlow<Map<String, WeatherForecast>>(emptyMap())
    val windCreator = MutableStateFlow<Pair<Boolean, Wind?>>(false to null)
    val tempesta = MutableStateFlow<Boolean>(false)
    val transferBusy = MutableStateFlow<Boolean>(false)
    val pets = MutableStateFlow<List<Pet>>(emptyList())
    val petCheckins = MutableStateFlow<Map<String, PetCheckin>>(emptyMap())
    val petChat = MutableStateFlow<Map<String, List<PetMsg>>>(emptyMap())
    val petChatBusy = MutableStateFlow<Set<String>>(emptySet())
}

internal val GregalViewModel._company get() = companyState.company
val GregalViewModel.company: StateFlow<CompanyState> get() = companyState.company
internal val GregalViewModel._checkin get() = companyState.checkin
val GregalViewModel.checkin: StateFlow<CompanyCheckin?> get() = companyState.checkin
internal val GregalViewModel._rutines get() = companyState.rutines
val GregalViewModel.rutines: StateFlow<List<GregalApi.WindRutina>?> get() = companyState.rutines
internal val GregalViewModel._rutinesError get() = companyState.rutinesError
val GregalViewModel.rutinesError: StateFlow<String?> get() = companyState.rutinesError
internal val GregalViewModel._rutinaBusy get() = companyState.rutinaBusy
val GregalViewModel.rutinaBusy: StateFlow<Boolean> get() = companyState.rutinaBusy
internal val GregalViewModel._plugins get() = companyState.plugins
val GregalViewModel.plugins: StateFlow<Map<String, Boolean>> get() = companyState.plugins
internal val GregalViewModel._windsMeta get() = companyState.windsMeta
val GregalViewModel.windsMeta: StateFlow<GregalApi.WindsMeta> get() = companyState.windsMeta
internal val GregalViewModel._windExpert get() = companyState.windExpert
val GregalViewModel.windExpert: StateFlow<Map<String, GregalApi.WindExpert>> get() = companyState.windExpert
internal val GregalViewModel._ventDetall get() = companyState.ventDetall
val GregalViewModel.ventDetall: StateFlow<Map<String, Pair<String, List<GregalApi.Coneixement>>>> get() = companyState.ventDetall
internal val GregalViewModel._windsResum get() = companyState.windsResum
val GregalViewModel.windsResum: StateFlow<Map<String, GregalApi.WindResum>> get() = companyState.windsResum
internal val GregalViewModel._squads get() = companyState.squads
val GregalViewModel.squads: StateFlow<List<GregalApi.Squad>> get() = companyState.squads
internal val GregalViewModel._cap get() = companyState.cap
val GregalViewModel.cap: StateFlow<CapUi> get() = companyState.cap
internal val GregalViewModel._summaries get() = companyState.summaries
val GregalViewModel.summaries: StateFlow<Map<String, ConvoSummary>> get() = companyState.summaries
internal val GregalViewModel._crew get() = companyState.crew
val GregalViewModel.crew: StateFlow<CrewUi?> get() = companyState.crew
internal val GregalViewModel._crewStep get() = companyState.crewStep
val GregalViewModel.crewStep: StateFlow<Map<String, String>> get() = companyState.crewStep
internal val GregalViewModel._crewProgress get() = companyState.crewProgress
val GregalViewModel.crewProgress: StateFlow<Map<String, CrewProgress>> get() = companyState.crewProgress
internal val GregalViewModel._calaix get() = companyState.calaix
val GregalViewModel.calaix: StateFlow<Map<String, List<CalaixShelf>>> get() = companyState.calaix
internal val GregalViewModel._weather get() = companyState.weather
val GregalViewModel.weather: StateFlow<Map<String, WeatherForecast>> get() = companyState.weather
internal val GregalViewModel._windCreator get() = companyState.windCreator
val GregalViewModel.windCreator: StateFlow<Pair<Boolean, Wind?>> get() = companyState.windCreator
internal val GregalViewModel._tempesta get() = companyState.tempesta
val GregalViewModel.tempesta: StateFlow<Boolean> get() = companyState.tempesta
internal val GregalViewModel._transferBusy get() = companyState.transferBusy
val GregalViewModel.transferBusy: StateFlow<Boolean> get() = companyState.transferBusy
internal val GregalViewModel._pets get() = companyState.pets
val GregalViewModel.pets: StateFlow<List<Pet>> get() = companyState.pets
internal val GregalViewModel._petCheckins get() = companyState.petCheckins
val GregalViewModel.petCheckins: StateFlow<Map<String, PetCheckin>> get() = companyState.petCheckins
internal val GregalViewModel._petChat get() = companyState.petChat
val GregalViewModel.petChat: StateFlow<Map<String, List<PetMsg>>> get() = companyState.petChat
internal val GregalViewModel._petChatBusy get() = companyState.petChatBusy
val GregalViewModel.petChatBusy: StateFlow<Set<String>> get() = companyState.petChatBusy
