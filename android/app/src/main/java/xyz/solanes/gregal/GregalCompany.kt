package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.job
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

    internal fun GregalViewModel.loadCompany() {
        viewModelScope.launch {
            try {
                _company.value = loadingOf("company") { withContext(Dispatchers.IO) { _conn.value.api().getCompany() } }
            } catch (e: Exception) { companyError(e) }
        }
    }

    internal fun GregalViewModel.acceptFact(fact: String) {
        viewModelScope.launch {
            try {
                _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyAccept(fact) }
            } catch (e: Exception) { companyError(e) }
        }
    }

    internal fun GregalViewModel.dismissFacts() {
        viewModelScope.launch {
            try {
                _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyDismiss() }
            } catch (e: Exception) { companyError(e) }
        }
    }

    internal fun GregalViewModel.forgetCompany(term: String) {
        viewModelScope.launch {
            try {
                _company.value = withContext(Dispatchers.IO) { _conn.value.api().companyForget(term) }
                notify(appText("app.company.forgotten"))
            } catch (e: Exception) { companyError(e) }
        }
    }

    /**
     * Job diari de revisió del projecte actiu (per defecte 08:00, editable a Feines).
     * Idempotent: preserva l'horari, l'estat i les notificacions configurades per l'usuari.
     */
    internal fun GregalViewModel.ensureCheckinJob() {
        viewModelScope.launch {
            try {
                val api = _conn.value.api()
                val jobs = withContext(Dispatchers.IO) { api.getJobs() }
                val existing = jobs.firstOrNull { it.id == CompanyJobId }
                if (existing == null) {
                    withContext(Dispatchers.IO) {
                        api.saveJob(JobItem(
                            id = CompanyJobId,
                            name = appText("app.company.jobName"),
                            prompt = COMPANY_CHECKIN_PROMPT,
                            kind = "daily", time = "08:00",
                            enabled = true, notify = true,
                        ))
                    }
                } else if (existing.prompt != COMPANY_CHECKIN_PROMPT || existing.name != appText("app.company.jobName")) {
                    // Actualitza el contingut sense trepitjar l'horari o les opcions de notificació.
                    withContext(Dispatchers.IO) {
                        api.saveJob(existing.copy(name = appText("app.company.jobName"), prompt = COMPANY_CHECKIN_PROMPT))
                    }
                }
                if (_conn.value.local) {
                    val current = withContext(Dispatchers.IO) { api.getJobs() }
                    JobAlarms.sync(appContext, current)
                }
            } catch (e: Exception) { /* el job és optatiu: mai no tomba la pantalla */ }
        }
    }

    internal fun GregalViewModel.triggerCheckin() {
        viewModelScope.launch {
            try {
                _checkin.value = withContext(Dispatchers.IO) { _conn.value.api().companyCheckin() }
            } catch (e: Exception) { companyError(e) }
        }
    }

    /** Inicia una tasca real al workspace amb el motor d'agent i les aprovacions habituals. */
    internal fun GregalViewModel.startCompanyWork(request: String, makeChanges: Boolean) {
        val mode = if (makeChanges) "code" else "inspect"
        val task = CompanyWorkPrompt.build(request, makeChanges)
        if (task.isBlank() || _sending.value) return
        viewModelScope.launch {
            try {
                withContext(Dispatchers.IO) {
                    val api = _conn.value.api()
                    if (makeChanges) {
                        api.post("/api/permissive", JSONObject().put("on", false).put("review", false))
                    }
                    api.post("/api/mode", JSONObject().put("mode", mode))
                }
                _state.value = if (makeChanges) {
                    _state.value.copy(mode = mode, permissive = false, autoReview = false)
                } else {
                    _state.value.copy(mode = mode)
                }
                go(Screen.Chat)
                send(task, forceAgent = true)
            } catch (e: Exception) { companyError(e) }
        }
    }

