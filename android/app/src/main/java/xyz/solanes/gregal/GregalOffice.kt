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

    internal fun GregalViewModel.officeUpload(name: String, dataB64: String) {
        _office.value = OfficeDoc(name = name, result = appText("app.off.uploading"))
        viewModelScope.launch {
            val up = withContext(Dispatchers.IO) { _conn.value.api().officeUpload(name, dataB64) }
            if (up.error.isNotBlank() || up.id.isBlank()) { _office.value = up; return@launch }
            val read = withContext(Dispatchers.IO) { _conn.value.api().officeRead(up.id) }
            _office.value = read.copy(path = up.path, kind = read.kind.ifBlank { up.kind })
        }
    }

    /** Adjunta un document (PDF o Office) al xat: el puja i torna la ruta
     *  perquè el compositor hi posi «@ruta». El servidor n'afegeix el text en
     *  enviar i l'agent el pot llegir sencer (pdf_read) o editar (pdf_edit). */
    internal fun GregalViewModel.attachDocument(uri: Uri, onReady: (String) -> Unit) {
        var name = "document"
        try {
            appContext.contentResolver.query(uri, null, null, null, null)?.use { c ->
                val i = c.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                if (c.moveToFirst() && i >= 0) name = c.getString(i) ?: name
            }
        } catch (_: Exception) {}
        if (!isOfficeName(name)) { notify(appText("app.off.fileTypeError", name)); return }
        viewModelScope.launch {
            when (val r = readUriBase64(appContext, uri, 25L * 1024 * 1024)) {
                is UriRead.Ok -> {
                    notify(appText("app.composer.docUploading", name))
                    val up = withContext(Dispatchers.IO) { _conn.value.api().officeUpload(name, r.base64) }
                    if (up.error.isNotBlank() || up.path.isBlank()) {
                        notify(appText("app.composer.docError", up.error.ifBlank { name }))
                        return@launch
                    }
                    _office.value = up.copy(result = "")
                    notify(appText("app.composer.docAdded", up.name.ifBlank { name }))
                    onReady(up.path)
                }
                is UriRead.TooLarge -> notify(appText("app.off.fileTooLarge", 25,
                    if (r.size > 0) r.size / 1024 / 1024 else 25))
                UriRead.Unreadable -> notify(appText("app.off.fileReadError"))
                is UriRead.Failed -> notify(appText("app.off.fileOpenError", r.message))
            }
        }
    }

    /**
     * Una foto del mòbil: puja-la pel camí dels documents i deixa al camp la
     * imatge (perquè la vegis al xat) seguida de la ruta (perquè el vent pugui
     * obrir el fitxer amb les eines).
     */
    internal fun GregalViewModel.attachImage(uri: Uri, onReady: (String) -> Unit) {
        var name = "imatge.jpg"
        try {
            appContext.contentResolver.query(uri, null, null, null, null)?.use { c ->
                val i = c.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                if (c.moveToFirst() && i >= 0) name = c.getString(i) ?: name
            }
        } catch (_: Exception) {}
        if (!isImageName(name)) name = "imatge-" + System.currentTimeMillis() + ".jpg"
        viewModelScope.launch {
            when (val r = readUriBase64(appContext, uri, 20L * 1024 * 1024)) {
                is UriRead.Ok -> {
                    notify(appText("app.composer.imageUploading", name))
                    // HEIC → JPEG al mòbil mateix (també val en mode local, sense servidor).
                    val jpeg = withContext(Dispatchers.Default) { heicToJpegBase64(r.base64) }
                    val data = jpeg ?: r.base64
                    if (jpeg != null) name = name.substringBeforeLast('.') + ".jpg"
                    val up = withContext(Dispatchers.IO) { _conn.value.api().officeUpload(name, data) }
                    if (up.error.isNotBlank() || up.path.isBlank() || up.id.isBlank()) {
                        notify(appText("app.composer.docError", up.error.ifBlank { name }))
                        return@launch
                    }
                    notify(appText("app.composer.imageAdded", up.name.ifBlank { name }))
                    val label = up.name.ifBlank { name }
                    onReady("![" + label + "](gregal-image:" + up.id + ") " + appendDocMention("", up.path).trim())
                }
                is UriRead.TooLarge -> notify(appText("app.off.fileTooLarge", 20,
                    if (r.size > 0) r.size / 1024 / 1024 else 20))
                UriRead.Unreadable -> notify(appText("app.off.fileReadError"))
                is UriRead.Failed -> notify(appText("app.off.fileOpenError", r.message))
            }
        }
    }

    internal fun GregalViewModel.officeEdit(op: String, sheet: String = "", cell: String = "",
                   value: String = "", find: String = "", replace: String = "") {
        val id = _office.value.id
        if (id.isBlank()) return
        _office.value = _office.value.copy(result = appText("app.off.applying"), error = "")
        viewModelScope.launch {
            val r = withContext(Dispatchers.IO) {
                _conn.value.api().officeEdit(id, op, sheet, cell, value, find, replace)
            }
            _office.value = _office.value.copy(
                text = r.text.ifBlank { _office.value.text },
                result = r.result, error = r.error)
        }
    }

    /** Baixa el fitxer editat (per desar-lo al mòbil des de Screens). */
    internal suspend fun GregalViewModel.officeDownloadBytes(): ByteArray? {
        val id = _office.value.id
        if (id.isBlank()) return null
        return try {
            withContext(Dispatchers.IO) { _conn.value.api().officeDownload(id) }
        } catch (_: Exception) { null }
    }

    internal fun GregalViewModel.officeClear() { _office.value = OfficeDoc() }

    /** Un enllaç de document d'una resposta (el PDF que ha fet un vent): es baixa i s'obre. */
    internal fun GregalViewModel.downloadServerDoc(url: String, label: String = "") = downloadFile(url, label)

    /** L'enllaç és un fitxer per baixar aquí (send_file, un fitxer publicat, un document), no una web. */
    internal fun GregalViewModel.isDeliveredFile(url: String): Boolean = serverFileLink(url) != null

    /**
     * Un fitxer que l'agent t'ha enviat: es baixa en streaming a la memòria cau,
     * sempre del servidor connectat i amb la seva clau, i, si és un APK, s'obre
     * l'instal·lador; si no, es desa a Descàrregues i s'obre amb el visor.
     */
    internal fun GregalViewModel.downloadFile(url: String, label: String = "") {
        val api = _conn.value.api()
        val base = api.base
        // L'enllaç pot dur una altra adreça del mateix servidor (la de casa,
        // tocat des de fora): sempre es demana a la base connectada. El d'una
        // altra web no es baixa aquí.
        val path = serverFileLink(url)
        if (path == null) { notify(appText("app.files.downloadFailed", url)); return }
        val abs = base.trimEnd('/') + path
        val token = if (FileLinks.sameServer(abs, base)) api.token else ""
        val fallback = label.ifBlank { if (isServerDocLink(path)) serverDocName(path, "document") else "fitxer" }
        val shown = FileLinks.fileName(abs, null, fallback)
        val ctx = appContext
        // Un segon toc mentre es baixa no en comença una altra.
        if (!FileDelivery.begin(abs)) return
        // La barra integrada de sota la barra de dalt: el nom de seguida i el
        // percentatge a mesura que arriba (abans eren toasts cada 10%).
        _transfer.value = Transfer(shown)
        viewModelScope.launch {
            val msg = try {
                val d = withContext(Dispatchers.IO) {
                    FileDelivery.download(ctx, abs, token, if (token.isNotBlank()) sessioApp else "", fallback) { pct, got ->
                        val cur = _transfer.value
                        if (cur != null && cur.name == shown) _transfer.value = cur.copy(pct = pct, bytes = got)
                    }
                }
                val saved = !FileLinks.isApk(d.name, d.mime) && withContext(Dispatchers.IO) { FileDelivery.copyToDownloads(ctx, d) }
                // La barra s'omple i es queda un moment (la tanca TransferBar).
                _transfer.value = Transfer(shown, pct = 100, bytes = d.file.length(), total = d.file.length(), done = true)
                if (AppVisibility.foreground) openDelivered(ctx, d, saved) else {
                    // En segon pla Android no deixa obrir l'instal·lador ni el
                    // visor: s'obre en tornar a l'app (resumePendingInstall).
                    pendingOpen = PendingOpen(d, asked = false, saved = saved)
                    appText("app.files.onReturn", d.name)
                }
            } catch (e: CancellationException) {
                _transfer.value = null
                throw e
            } catch (e: Exception) {
                // L'error es veu a la mateixa targeta (i al toast de sempre).
                _transfer.value = Transfer(shown, done = true, error = e.message.orEmpty().ifBlank { "error" })
                appText("app.files.downloadFailed", e.message.orEmpty())
            } finally {
                FileDelivery.end(abs)
            }
            notify(msg)
        }
    }

    /** Obre el fitxer baixat (un APK, amb l'instal·lador) i torna l'avís que toca. */
    internal fun GregalViewModel.openDelivered(ctx: android.content.Context, d: Delivered, saved: Boolean): String = when {
        !FileLinks.isApk(d.name, d.mime) -> {
            FileDelivery.open(ctx, d)
            if (saved) appText("app.off.downloadSaved", d.name) else appText("app.files.opened", d.name)
        }
        FileDelivery.open(ctx, d) -> appText("app.files.installing", d.name)
        else -> { pendingOpen = PendingOpen(d, asked = true); appText("app.files.allowInstall", d.name) }
    }

    /** Un fitxer del servidor connectat (send_file, un fitxer publicat, un
     *  document): el camí relatiu, o null si és d'una altra web o no és un fitxer. */
    internal fun GregalViewModel.serverFileLink(url: String): String? {
        val c = _conn.value
        val hosts = buildSet {
            if (c.host.isNotBlank()) { add(c.host.trim().lowercase()); add(ServerPick.lanIpOf(c.host).lowercase()) }
            if (ServerNet.lanIp.isNotBlank()) add(ServerNet.lanIp.lowercase())
            if (ServerNet.exteriorHost.isNotBlank()) add(ServerNet.exteriorHost.lowercase())
            runCatching { java.net.URI(c.api().base).host }.getOrNull()?.let { add(it.lowercase()) }
        }
        return FileLinks.deliveredPath(url, hosts)
    }

    /** Tornes a l'app: el fitxer que s'ha acabat de baixar en segon pla s'obre
     *  ara, i l'APK que esperava el permís d'instal·lar s'instal·la. */
    internal fun GregalViewModel.resumePendingInstall(ctx: android.content.Context) {
        val p = pendingOpen ?: return
        if (!FileDelivery.opensOnReturn(p, potInstalar(ctx))) return
        pendingOpen = null
        if (p.file.file.exists()) notify(openDelivered(ctx, p.file, p.saved))
    }

