package xyz.solanes.gregal.state
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

/**
 * L'estat de la feina de fons (pla de refactor 2026-12-09, F2b): jobs,
 * execucions, grafs, automatitzacions i el pla d'un torn.
 *
 * Viu fora del ViewModel; el ViewModel hi delega i exposa els noms de sempre.
 */
internal class WorkState {
    val jobs = MutableStateFlow<List<JobItem>>(emptyList())
    val programats = MutableStateFlow<WindsProgramats?>(null)
    val programatsError = MutableStateFlow<String?>(null)
    val bgHealth = MutableStateFlow<BackgroundHealth?>(null)
    val runs = MutableStateFlow<List<RunItem>>(emptyList())
    val flows = MutableStateFlow<List<FlowSummary>>(emptyList())
    val flow = MutableStateFlow<FlowDetail?>(null)
    val flowLog = MutableStateFlow<List<FlowStep>>(emptyList())
    val flowRunning = MutableStateFlow(false)
    val flowAnswer = MutableStateFlow("")
    val plan = MutableStateFlow<String?>(null)
    val planning = MutableStateFlow(false)
    val automations = MutableStateFlow<Map<String, VentAutomations>>(emptyMap())
    val turnActions = MutableStateFlow<Map<String, List<VentTurnAction>>>(emptyMap())
    val openRun = MutableStateFlow<String?>(null)
}

internal val GregalViewModel._jobs get() = work.jobs
val GregalViewModel.jobs: StateFlow<List<JobItem>> get() = work.jobs
internal val GregalViewModel._programats get() = work.programats
val GregalViewModel.programats: StateFlow<WindsProgramats?> get() = work.programats
internal val GregalViewModel._programatsError get() = work.programatsError
val GregalViewModel.programatsError: StateFlow<String?> get() = work.programatsError
internal val GregalViewModel._bgHealth get() = work.bgHealth
val GregalViewModel.bgHealth: StateFlow<BackgroundHealth?> get() = work.bgHealth
internal val GregalViewModel._runs get() = work.runs
val GregalViewModel.runs: StateFlow<List<RunItem>> get() = work.runs
internal val GregalViewModel._flows get() = work.flows
val GregalViewModel.flows: StateFlow<List<FlowSummary>> get() = work.flows
internal val GregalViewModel._flow get() = work.flow
val GregalViewModel.flow: StateFlow<FlowDetail?> get() = work.flow
internal val GregalViewModel._flowLog get() = work.flowLog
val GregalViewModel.flowLog: StateFlow<List<FlowStep>> get() = work.flowLog
internal val GregalViewModel._flowRunning get() = work.flowRunning
val GregalViewModel.flowRunning: StateFlow<Boolean> get() = work.flowRunning
internal val GregalViewModel._flowAnswer get() = work.flowAnswer
val GregalViewModel.flowAnswer: StateFlow<String> get() = work.flowAnswer
internal val GregalViewModel._plan get() = work.plan
val GregalViewModel.plan: StateFlow<String?> get() = work.plan
internal val GregalViewModel._planning get() = work.planning
val GregalViewModel.planning: StateFlow<Boolean> get() = work.planning
internal val GregalViewModel._automations get() = work.automations
val GregalViewModel.automations: StateFlow<Map<String, VentAutomations>> get() = work.automations
internal val GregalViewModel._turnActions get() = work.turnActions
val GregalViewModel.turnActions: StateFlow<Map<String, List<VentTurnAction>>> get() = work.turnActions
internal val GregalViewModel._openRun get() = work.openRun
val GregalViewModel.openRun: StateFlow<String?> get() = work.openRun
