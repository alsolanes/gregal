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

    internal fun GregalViewModel.versionCodeInstalada(): Int = try {
        @Suppress("DEPRECATION")
        appContext.packageManager.getPackageInfo(appContext.packageName, 0).versionCode
    } catch (_: Exception) { 0 }

    internal fun GregalViewModel.versionNameInstalada(): String = try {
        appContext.packageManager.getPackageInfo(appContext.packageName, 0).versionName ?: "?"
    } catch (_: Exception) { "?" }

    internal fun GregalViewModel.descartaAvis() { _avisObert.value = false }

    /** No tornar a avisar d'aquesta versió (es recorda entre arrencades). */
    internal fun GregalViewModel.ignoraAquestaVersio() {
        val r = _update.value ?: return
        prefsStore?.updateSkipped = r.latestVersionCode
        _avisObert.value = false
        cancelAvisActualitzacio(appContext)
        _updateMsg.value = appText("app.update.skipped", r.latestVersion)
    }

    internal fun GregalViewModel.aplicaResultat(r: UpdateCheckResult, silent: Boolean) {
        _update.value = r
        if (!r.isAvailable) {
            _updateMsg.value = if (r.latestVersion.isBlank()) appText("app.update.unavailable")
            else appText("app.update.current", r.latestVersion)
            return
        }
        _updateMsg.value = appText("app.update.availableStatus", r.latestVersion, r.currentVersion)
        val skipped = prefsStore?.updateSkipped ?: 0
        if (silent && avisAmagat(r.latestVersionCode, skipped)) return
        avisaActualitzacio(appContext, r.latestVersion, r.changelog)
        _avisObert.value = true
    }

    /** Comprovació silenciosa en passar a primer pla (també a l'arrencada), com a molt un cop per hora. */
    internal fun GregalViewModel.checkUpdateIfStale() {
        val ara = System.currentTimeMillis()
        if (!tocaComprovarDeNou(lastUpdateCheckMs, ara)) return
        lastUpdateCheckMs = ara
        checkUpdate(silent = true)
    }

    internal fun GregalViewModel.checkUpdate(silent: Boolean = false) {
        if (otaUrl.isBlank()) return
        viewModelScope.launch {
            if (!silent) _updateMsg.value = appText("app.update.checking")
            val actual = versionCodeInstalada()
            val res = withContext(Dispatchers.IO) {
                // Primer la caché (6 h): no truquem el servidor a cada
                // arrencada, i si la xarxa falla encara serveix.
                val cau = llegeixCache(appContext.cacheDir, System.currentTimeMillis(), abisDelMobil())
                if (cau != null && cau.hiHaNova(actual) && isTrustedDownloadUrl(otaUrl, cau.downloadUrl)) {
                    return@withContext UpdateCheckResult(
                        isAvailable = true, latestVersion = cau.versionName,
                        currentVersion = versionNameInstalada(), changelog = cau.changelog,
                        downloadUrl = cau.downloadUrl, latestVersionCode = cau.versionCode,
                        sha256 = cau.sha256, sizeBytes = cau.midaDeclarada(),
                    )
                }
                var text: String? = null
                var últimError = ""
                for (intent in 0 until 3) {
                    try {
                        text = fetchTextAbsolut(otaUrl)
                        break
                    } catch (e: Exception) {
                        últimError = e.message ?: "xarxa"
                        if (intent < 2) delay(2000L * (1L shl intent))
                    }
                }
                val cos = text
                if (cos == null) {
                    // Sense xarxa: si la caché (encara que sigui vella) diu
                    // que n'hi ha, val més avisar que callar.
                    if (cau != null && cau.hiHaNova(actual)) {
                        return@withContext UpdateCheckResult(
                            isAvailable = true, latestVersion = cau.versionName,
                            currentVersion = versionNameInstalada(), changelog = cau.changelog,
                            downloadUrl = cau.downloadUrl, latestVersionCode = cau.versionCode,
                            sha256 = cau.sha256, sizeBytes = cau.midaDeclarada(),
                        )
                    }
                    _updateMsg.value = appText("app.update.checkFailed", últimError)
                    return@withContext UpdateCheckResult(currentVersion = versionNameInstalada())
                }
                val info = parseUpdateText(cos, abisDelMobil())
                if (!manifestPlausible(info) || !isTrustedDownloadUrl(otaUrl, info.downloadUrl)) {
                    return@withContext UpdateCheckResult(currentVersion = versionNameInstalada())
                }
                desaCache(appContext.cacheDir, cos, System.currentTimeMillis())
                UpdateCheckResult(
                    isAvailable = info.hiHaNova(actual), latestVersion = info.versionName,
                    currentVersion = versionNameInstalada(), changelog = info.changelog,
                    downloadUrl = info.downloadUrl, latestVersionCode = info.versionCode,
                    sha256 = info.sha256, sizeBytes = info.midaDeclarada(),
                )
            }
            aplicaResultat(res, silent)
        }
    }

    /** Baixa l'APK verificat i obre l'instal·lador del sistema. */
    internal fun GregalViewModel.baixaIInstalla() {
        val r = _update.value ?: return
        if (!r.isAvailable || r.downloadUrl.isBlank()) return
        if (_updateProg.value in 0..99) return   // ja baixant
        viewModelScope.launch {
            _updateMsg.value = appText("app.update.downloading", r.latestVersion)
            _updateProg.value = 0
            val apk = withContext(Dispatchers.IO) {
                baixaApk(
                    appContext, r.downloadUrl, otaUrl,
                    r.sha256, r.sizeBytes,
                ) { p -> _updateProg.value = p }
            }
            _updateProg.value = -1
            if (apk == null) {
                _updateMsg.value = appText("app.update.downloadFailed")
                return@launch
            }
            netejaCache(appContext.cacheDir)
            _updateMsg.value = appText("app.update.verified")
            avisaBaixada(appContext, apk, r.latestVersion)
            if (!installaApk(appContext, apk)) {
                _updateMsg.value = appText("app.update.allowUnknown")
            }
        }
    }

