package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import androidx.lifecycle.viewModelScope
import java.io.File
import java.io.IOException
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** La Maleta: fitxers que l'usuari s'envia a si mateix pel seu servidor Gregal. */

internal fun GregalViewModel.openMaleta() {
    _maletaOpen.value = true
    loadMaleta()
}

internal fun GregalViewModel.closeMaleta() {
    _maletaOpen.value = false
}

internal fun GregalViewModel.loadMaleta() {
    val c = _conn.value
    viewModelScope.launch {
        _maletaBusy.value = true
        try {
            val files = withContext(Dispatchers.IO) { c.api().listMaleta() }
            if (_conn.value == c) {
                _maleta.value = files
                _maletaError.value = null
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            _maletaError.value = requestMessage(e)
        } finally {
            _maletaBusy.value = false
        }
    }
}

/** Puja el fitxer triat al servidor, per a aquest usuari. */
internal fun GregalViewModel.uploadMaleta(ctx: Context, uri: Uri) {
    val c = _conn.value
    viewModelScope.launch {
        _maletaBusy.value = true
        _maletaError.value = null
        var tmp: File? = null
        try {
            val (name, type, file) = withContext(Dispatchers.IO) { copiaPerPujar(ctx, uri) }
            tmp = file
            val created = withContext(Dispatchers.IO) { c.api().uploadMaleta(name, file, type) }
            if (_conn.value == c) {
                _maleta.value = listOf(created) + _maleta.value.filterNot { it.id == created.id }
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            _maletaError.value = requestMessage(e)
        } finally {
            tmp?.delete()
            _maletaBusy.value = false
        }
    }
}

/** Baixa i obre (o instal·la, si és un APK) un fitxer de la maleta. */
internal fun GregalViewModel.openMaletaFile(f: MaletaFile) {
    val c = _conn.value
    _transfer.value = Transfer(f.name)
    viewModelScope.launch {
        try {
            val d = withContext(Dispatchers.IO) {
                FileDelivery.download(
                    appContext,
                    c.api().base.trimEnd('/') + f.url,
                    c.token,
                    sessioApp,
                    f.name,
                ) { pct, got ->
                    val cur = _transfer.value
                    if (cur != null && cur.name == f.name) _transfer.value = cur.copy(pct = pct, bytes = got)
                }
            }
            _transfer.value = Transfer(f.name, pct = 100, bytes = d.file.length(), total = d.file.length(), done = true)
            FileDelivery.open(appContext, d)
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            _transfer.value = Transfer(f.name, done = true, error = requestMessage(e))
            _maletaError.value = requestMessage(e)
        }
    }
}

internal fun GregalViewModel.deleteMaleta(f: MaletaFile) {
    val c = _conn.value
    viewModelScope.launch {
        try {
            withContext(Dispatchers.IO) { c.api().deleteMaleta(f.id) }
            if (_conn.value == c) _maleta.value = _maleta.value.filterNot { it.id == f.id }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            _maletaError.value = requestMessage(e)
        }
    }
}

/** Copia el contingut triat a un fitxer temporal, amb el nom i el tipus que declara el proveïdor. */
private fun copiaPerPujar(ctx: Context, uri: Uri): Triple<String, String, File> {
    var name = "fitxer"
    ctx.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
        if (c.moveToFirst()) {
            val i = c.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (i >= 0) c.getString(i)?.takeIf { it.isNotBlank() }?.let { name = it }
        }
    }
    val type = ctx.contentResolver.getType(uri) ?: "application/octet-stream"
    val tmp = File.createTempFile("maleta-", ".bin", ctx.cacheDir)
    val max = 250L * 1024 * 1024
    try {
        ctx.contentResolver.openInputStream(uri)?.use { input ->
            tmp.outputStream().use { out ->
                val buf = ByteArray(64 * 1024)
                var total = 0L
                while (true) {
                    val n = input.read(buf)
                    if (n < 0) break
                    total += n
                    if (total > max) throw IOException("el fitxer és massa gran")
                    out.write(buf, 0, n)
                }
            }
        } ?: throw IOException("no s'ha pogut llegir el fitxer")
    } catch (e: Exception) {
        tmp.delete()
        throw e
    }
    return Triple(name, type, tmp)
}
