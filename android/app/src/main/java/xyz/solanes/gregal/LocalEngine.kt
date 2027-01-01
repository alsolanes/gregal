package xyz.solanes.gregal

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.os.Build
import android.widget.Toast
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.*
import kotlinx.serialization.json.*
import java.io.File
import java.util.zip.ZipFile

private const val RELEASES = "https://github.com/alsolanes/gregal/releases/download/"

private fun UpdateInfo.asset(obj: JsonObject): UpdateInfo {
    val result = copy(downloadUrl = obj.getValue("downloadUrl").jsonPrimitive.content,
        size = null, sizeBytes = obj.getValue("sizeBytes").jsonPrimitive.long,
        sha256 = obj.getValue("sha256").jsonPrimitive.content)
    require(manifestPlausible(result) && result.downloadUrl.startsWith(RELEASES))
    return result
}

internal fun parseGregalUpdate(text: String, abis: List<String>, client: Boolean): UpdateInfo {
    if (!client) return parseUpdateText(text, abis)
    val root = Json.parseToJsonElement(text).jsonObject
    val base = parseUpdateText(text)
    // The last pre-module manifest can still be latest during rollout.
    if (base.versionCode < 424) return base
    return base.asset(root.getValue("client").jsonObject)
}

internal fun engineAsset(text: String, version: String, code: Int, abi: String): UpdateInfo {
    val base = parseUpdateText(text)
    require(code > 0 && base.versionCode == code && base.versionName == version)
    require(abi == "x86_64" || abi == "arm64-v8a")
    val engines = Json.parseToJsonElement(text).jsonObject.getValue("engines").jsonObject
    return base.asset(engines.getValue(abi).jsonObject).also {
        require(it.downloadUrl == RELEASES + "v${version.removeSuffix("-vents")}/Gregal-engine-$abi.apk")
    }
}

@Composable
internal fun EngineOption(vm: GregalViewModel, lang: String) {
    if (androidOtaUrl(vm.appContext.packageName).isEmpty()) return
    val en = lang == "en"
    if (vm.localAvailable()) {
        Text(if (en) "Local engine installed" else "Motor local instal·lat", color = Muted, fontSize = GregalSize.small)
        return
    }
    val status by vm.engineStatus.collectAsState()
    val busy by vm.engineBusy.collectAsState()
    if (remember { abisDelMobil().none { it == "arm64-v8a" || it == "x86_64" } }) return
    OutlinedButton(enabled = !busy, onClick = { vm.downloadEngine(en) }) {
        Text(if (en) "Download local engine" else "Descarrega el motor local")
    }
    Text(status.ifEmpty {
        if (en) "Only needed to run Gregal on this phone. Models are separate."
        else "Només cal per executar Gregal al mòbil. Els models van a part."
    }, color = Muted, fontSize = GregalSize.small)
}

private fun GregalViewModel.downloadEngine(en: Boolean) {
    if (!potInstalar(appContext)) {
        engineStatus.value = if (en) "Allow installation, then tap again." else "Permet la instal·lació i torna a tocar el botó."
        obreAjustosInstalacio(appContext)
        return
    }
    if (!engineBusy.compareAndSet(false, true)) return
    viewModelScope.launch {
        try {
            engineStatus.value = if (en) "Checking version…" else "Comprovant la versió…"
            withContext(Dispatchers.IO) {
                val version = versionNameInstalada()
                val url = RELEASES + "v${version.removeSuffix("-vents")}/gregal-vents-version.json"
                val abi = abisDelMobil().first { it == "arm64-v8a" || it == "x86_64" }
                val info = engineAsset(fetchTextAbsolut(url), version, versionCodeInstalada(), abi)
                val file = checkNotNull(baixaApk(appContext, info.downloadUrl, url, info.sha256, info.sizeBytes, engine = true) {
                    engineStatus.value = "$it %"
                })
                engineStatus.value = if (en) "Confirm installation in Android." else "Confirma la instal·lació a Android."
                installEngine(appContext, file, abi, en)
            }
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            engineStatus.value = if (en) "Engine unavailable. Check your connection and app updates."
                else "Motor no disponible. Comprova la connexió i les actualitzacions de Gregal."
        } finally {
            engineBusy.value = false
        }
    }
}

// Inherit the installed base. Android verifies the split's package, version and signer.
private fun installEngine(ctx: Context, apk: File, abi: String, en: Boolean) {
    ZipFile(apk).use { zip ->
        check(zip.getEntry("lib/$abi/libgregal.so") != null && zip.getEntry("classes.dex") == null)
    }
    val installer = ctx.packageManager.packageInstaller
    val params = PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_INHERIT_EXISTING).apply {
        setAppPackageName(ctx.packageName)
        setSize(apk.length())
        if (Build.VERSION.SDK_INT >= 31) setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_REQUIRED)
    }
    val id = installer.createSession(params)
    try {
        installer.openSession(id).use { session ->
            session.openWrite("engine.apk", 0, apk.length()).use { out ->
                apk.inputStream().use { it.copyTo(out) }
                session.fsync(out)
            }
            val flags = PendingIntent.FLAG_UPDATE_CURRENT or
                (if (Build.VERSION.SDK_INT >= 31) PendingIntent.FLAG_MUTABLE else 0)
            val callback = Intent(ctx, EngineResult::class.java).putExtra("en", en)
            session.commit(PendingIntent.getBroadcast(ctx, id, callback, flags).intentSender)
        }
    } catch (e: Exception) {
        installer.abandonSession(id)
        throw e
    }
}

class EngineResult : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (intent.getIntExtra(PackageInstaller.EXTRA_STATUS, -999)) {
            PackageInstaller.STATUS_PENDING_USER_ACTION -> {
                val confirm = androidx.core.content.IntentCompat.getParcelableExtra(intent, Intent.EXTRA_INTENT, Intent::class.java)
                if (confirm != null && runCatching {
                    context.startActivity(confirm.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                }.isSuccess) return
            }
            PackageInstaller.STATUS_SUCCESS -> {
                File(context.cacheDir, "gregal-engine.apk").delete()
                return
            }
        }
        Toast.makeText(context, if (intent.getBooleanExtra("en", false)) "Engine installation cancelled or failed."
            else "Instal·lació del motor cancel·lada o fallida.", Toast.LENGTH_LONG).show()
    }
}
