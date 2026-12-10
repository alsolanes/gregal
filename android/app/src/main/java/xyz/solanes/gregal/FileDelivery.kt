package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.content.Context
import android.content.Intent
import android.webkit.MimeTypeMap
import java.io.File
import java.io.FileOutputStream
import java.net.HttpURLConnection
import java.net.URI
import java.net.URL
import java.net.URLDecoder

/**
 * Fitxers que l'agent envia al mòbil: un enllaç de `send_file` (/f/<clau>/<nom>),
 * un fitxer d'una web publicada (/share/<id>/…, per exemple l'APK que ha fet)
 * o un document de Gregal (/api/winds/doc?…).
 *
 * Abans, tocar-los obria el navegador (els /f/ i /share/) o es baixaven sencers
 * a la memòria (els documents): un APK de 60 MB no arribava mai a instal·lar-se.
 * Ara es baixen en streaming a la memòria cau de l'app i, si és un APK, s'obre
 * l'instal·lador; si no, el visor que el telèfon tingui per a aquell tipus.
 */
object FileLinks {
    private val SEND_FILE = Regex("^/f/[0-9a-fA-F]{24}/[^/?#]+$")
    private val SHARE = Regex("^/share/[^/?#]+/(.+)$")
    private val PAGE_EXT = setOf("", "html", "htm", "php", "asp", "aspx", "jsp")

    /** La ruta d'un enllaç (relatiu o absolut) o null si no és http(s). Pura. */
    fun pathOf(url: String): String? {
        if (url.startsWith("/") && !url.startsWith("//")) return url.substringBefore('#')
        val u = try { URI(url) } catch (_: Exception) { return null }
        if (u.scheme?.lowercase() !in setOf("http", "https")) return null
        return (u.rawPath ?: "") + (u.rawQuery?.let { "?$it" } ?: "")
    }

    /** L'enllaç és un fitxer per baixar (send_file o un fitxer d'una web publicada). Pura. */
    fun isFileDownload(url: String): Boolean {
        val path = pathOf(url)?.substringBefore('?') ?: return false
        if (SEND_FILE.matches(path)) return true
        val rest = SHARE.find(path)?.groupValues?.get(1) ?: return false
        val name = rest.substringAfterLast('/')
        val ext = name.substringAfterLast('.', "").lowercase()
        return name.isNotEmpty() && ext !in PAGE_EXT
    }

    /**
     * El camí (amb la consulta) d'un fitxer que es baixa a l'app: un enllaç
     * relatiu o amb un dels [hosts] del servidor connectat. Null si és d'una
     * altra web (va al navegador: un APK d'una pàgina qualsevol no ha d'arribar
     * a l'instal·lador) o si no és un fitxer. Pura.
     */
    fun deliveredPath(url: String, hosts: Set<String>): String? {
        val path = if (url.startsWith("/") && !url.startsWith("//")) url.substringBefore('#') else {
            val u = try { URI(url) } catch (_: Exception) { return null }
            if (u.scheme?.lowercase() !in setOf("http", "https")) return null
            if (u.host?.lowercase() !in hosts) return null
            (u.rawPath ?: "") + (u.rawQuery?.let { "?$it" } ?: "")
        }
        return path.takeIf { isServerDocLink(it) || isFileDownload(it) }
    }

    /** Un document de Gregal (relatiu o amb l'adreça del servidor connectat). Pura. */
    fun serverDocPath(url: String, base: String): String? {
        val b = base.trimEnd('/')
        val path = when {
            url.startsWith("/") && !url.startsWith("//") -> url
            b.isNotEmpty() && url.startsWith("$b/") -> url.removePrefix(b)
            else -> return null
        }
        return path.takeIf { isServerDocLink(it) }
    }

    /** Cal enviar la clau? Només al mateix servidor al qual l'app està connectada. Pura. */
    fun sameServer(url: String, base: String): Boolean {
        if (url.startsWith("/") && !url.startsWith("//")) return true
        return try {
            val a = URI(url); val b = URI(base)
            a.scheme.equals(b.scheme, true) && a.host.equals(b.host, true) && portOf(a) == portOf(b)
        } catch (_: Exception) { false }
    }

    private fun portOf(u: URI): Int = if (u.port != -1) u.port else if (u.scheme.equals("https", true)) 443 else 80

    /** El nom del fitxer: Content-Disposition, el «name» d'un document o l'últim tros de la ruta. Pura. */
    fun fileName(url: String, contentDisposition: String?, fallback: String = "fitxer"): String {
        val fromHeader = contentDisposition?.let { cd ->
            Regex("filename\\*=UTF-8''([^;]+)", RegexOption.IGNORE_CASE).find(cd)?.groupValues?.get(1)
                ?.let { runCatching { URLDecoder.decode(it, "UTF-8") }.getOrNull() }
                ?: Regex("filename=\"?([^\";]+)\"?", RegexOption.IGNORE_CASE).find(cd)?.groupValues?.get(1)
        }
        val path = pathOf(url).orEmpty()
        val fromPath = if (isServerDocLink(path)) serverDocName(path, "") else
            path.substringBefore('?').substringAfterLast('/').let { runCatching { URLDecoder.decode(it, "UTF-8") }.getOrDefault(it) }
        return sanitize(fromHeader?.trim()?.ifBlank { null } ?: fromPath.ifBlank { fallback })
    }

    /** Sense camins ni caràcters que el sistema de fitxers no vol. Pura. */
    fun sanitize(name: String): String {
        val base = name.substringAfterLast('/').substringAfterLast('\\')
            .replace(Regex("[\\u0000-\\u001f:*?\"<>|]"), "_").trim().trimStart('.')
        return base.take(120).ifBlank { "fitxer" }
    }

    fun isApk(name: String, mime: String?): Boolean =
        name.endsWith(".apk", true) || mime?.startsWith("application/vnd.android.package-archive") == true

    fun mimeOf(name: String, header: String?): String {
        val h = header?.substringBefore(';')?.trim()?.lowercase()
        if (isApk(name, h)) return "application/vnd.android.package-archive"
        val ext = name.substringAfterLast('.', "").lowercase()
        val guess = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext)
        return guess ?: h?.takeIf { it.isNotBlank() && it != "application/octet-stream" } ?: "application/octet-stream"
    }

    /** Límit d'una baixada (el servidor en limita l'enviament a 250 MB). */
    const val MAX_BYTES = 300L * 1024 * 1024
}

/** Un fitxer baixat a la memòria cau, a punt d'obrir o instal·lar. */
data class Delivered(val file: File, val name: String, val mime: String)

/**
 * Una baixada en curs, per a la barra integrada de sota la barra de dalt.
 * [pct] és -1 mentre el servidor no ha dit la mida; [bytes] i [total] són per
 * a la línia de sota («12,4 de 62,7 MB»). [done] i [error] són l'últim tram:
 * la barra s'omple, diu què ha passat i s'amaga sola.
 */
data class Transfer(
    val name: String,
    val pct: Int = -1,
    val bytes: Long = 0L,
    val total: Long = -1L,
    val done: Boolean = false,
    val error: String = "",
) {
    /** La part que s'ha de pintar (0..1). Sense mida, una ona que no menteix. */
    val fraction: Float get() = if (pct < 0) 0f else (pct / 100f).coerceIn(0f, 1f)
    val indeterminate: Boolean get() = pct < 0 && !done && error.isEmpty()
}

/**
 * Un fitxer baixat que encara no s'ha obert: la baixada ha acabat amb l'app en
 * segon pla (Android no deixa obrir res des d'allà) o és un APK que espera el
 * permís d'instal·lar ([asked]: ja se n'han obert els ajustos). [saved]: ja
 * n'hi ha una còpia a Descàrregues.
 */
data class PendingOpen(val file: Delivered, val asked: Boolean, val saved: Boolean = false)

object FileDelivery {
    private val inFlight = HashSet<String>()

    /** Comença la baixada de [url]; false si ja n'hi ha una en curs (un doble
     *  toc escriuria dues vegades el mateix fitxer i esborraria el que ja té
     *  l'instal·lador). Qui rep true ha de cridar [end]. */
    fun begin(url: String): Boolean = synchronized(inFlight) { inFlight.add(url) }

    fun end(url: String) { synchronized(inFlight) { inFlight.remove(url) } }

    /**
     * En tornar a l'app, s'obre ara el fitxer que esperava? El que s'ha baixat
     * en segon pla, sempre; l'APK al qual ja s'ha demanat el permís, només
     * quan el permís hi és (si no, els ajustos s'obririen a cada retorn). Pura.
     */
    fun opensOnReturn(p: PendingOpen, canInstall: Boolean): Boolean = !p.asked || canInstall
    /** Carpeta de la memòria cau (la comparteix el FileProvider: cache-path "."). */
    fun dir(ctx: Context): File = File(ctx.cacheDir, "rebuts").apply { mkdirs() }

    /**
     * Baixa [url] en streaming a la memòria cau. [token]: la clau de l'app,
     * només si l'enllaç és del servidor connectat. [onProgress] rep 0-100 (o -1
     * si el servidor no diu la mida) i els bytes que ja hi ha. Llença una
     * excepció amb el codi HTTP.
     */
    fun download(ctx: Context, url: String, token: String, session: String, fallbackName: String,
                 onProgress: (Int, Long) -> Unit = { _, _ -> }): Delivered {
        val c = URL(url).openConnection() as HttpURLConnection
        c.connectTimeout = 15_000
        c.readTimeout = 60_000
        c.instanceFollowRedirects = true
        c.setRequestProperty("User-Agent", "Gregal-Android")
        if (token.isNotBlank()) c.setRequestProperty("Authorization", "Bearer $token")
        if (session.isNotBlank()) c.setRequestProperty("X-Gregal-Session", session)
        try {
            val code = c.responseCode
            if (code !in 200..299) throw java.io.IOException("HTTP $code")
            val total = c.contentLengthLong
            if (total > FileLinks.MAX_BYTES) throw java.io.IOException("massa gran (${total / 1_048_576} MB)")
            val name = FileLinks.fileName(url, c.getHeaderField("Content-Disposition"), fallbackName)
            val mime = FileLinks.mimeOf(name, c.contentType)
            val dest = File(dir(ctx), name)
            val part = File(dir(ctx), "$name.part")
            var got = 0L
            var last = -2
            try { c.inputStream.use { input ->
                FileOutputStream(part).use { out ->
                    val buf = ByteArray(64 * 1024)
                    while (true) {
                        val n = input.read(buf)
                        if (n < 0) break
                        got += n
                        if (got > FileLinks.MAX_BYTES) throw java.io.IOException("massa gran")
                        out.write(buf, 0, n)
                        val pct = if (total > 0) ((got * 100) / total).toInt() else -1
                        if (pct != last) { last = pct; onProgress(pct, got) }
                    }
                    out.flush()
                    out.fd.sync()
                }
            } } catch (e: Exception) { part.delete(); throw e }
            if (got <= 0) { part.delete(); throw java.io.IOException("fitxer buit") }
            dest.delete()
            if (!part.renameTo(dest)) { part.delete(); throw java.io.IOException("no s'ha pogut desar") }
            onProgress(100, got)
            return Delivered(dest, name, mime)
        } finally {
            c.disconnect()
        }
    }

    /**
     * Obre el fitxer: un APK amb l'instal·lador (si falta el permís d'instal·lar
     * apps d'aquesta font, obre els ajustos i torna false: en tornar a l'app es
     * reprèn sol); la resta, amb el visor del telèfon.
     */
    fun open(ctx: Context, d: Delivered): Boolean {
        if (FileLinks.isApk(d.name, d.mime)) return installaApk(ctx, d.file)
        return try {
            val uri = androidx.core.content.FileProvider.getUriForFile(ctx, "${ctx.packageName}.fileprovider", d.file)
            val view = Intent(Intent.ACTION_VIEW).setDataAndType(uri, d.mime)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
            ctx.startActivity(Intent.createChooser(view, d.name).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
            true
        } catch (_: Exception) { false }
    }

    /** Desa una còpia a Descàrregues (MediaStore, sense permisos), en streaming. */
    fun copyToDownloads(ctx: Context, d: Delivered): Boolean = if (android.os.Build.VERSION.SDK_INT < 29) false else try {
        val values = android.content.ContentValues().apply {
            put(android.provider.MediaStore.Downloads.DISPLAY_NAME, d.name)
            put(android.provider.MediaStore.Downloads.MIME_TYPE, d.mime)
            put(android.provider.MediaStore.Downloads.RELATIVE_PATH, android.os.Environment.DIRECTORY_DOWNLOADS)
        }
        val uri = ctx.contentResolver.insert(android.provider.MediaStore.Downloads.EXTERNAL_CONTENT_URI, values)
        if (uri == null) false else {
            ctx.contentResolver.openOutputStream(uri)?.use { out -> d.file.inputStream().use { it.copyTo(out, 64 * 1024) } }
            true
        }
    } catch (_: Exception) { false }
}
