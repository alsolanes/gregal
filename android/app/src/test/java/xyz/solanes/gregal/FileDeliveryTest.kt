package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.test.core.app.ApplicationProvider
import java.net.ServerSocket
import kotlin.concurrent.thread
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** Els fitxers que l'agent envia (send_file, una web publicada) es baixen aquí, no al navegador. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class FileDeliveryTest {
    private val base = "http://10.0.2.2:18097"

    @Test fun `send_file i fitxers publicats es baixen, les webs no`() {
        assertTrue(FileLinks.isFileDownload("$base/f/0123456789abcdef01234567/app-debug.apk"))
        assertTrue(FileLinks.isFileDownload("/f/0123456789abcdef01234567/informe.pdf"))
        assertTrue(FileLinks.isFileDownload("https://gregal.example.com/share/s1/build/app.apk"))
        assertFalse(FileLinks.isFileDownload("https://gregal.example.com/share/s1/"))
        assertFalse(FileLinks.isFileDownload("https://gregal.example.com/share/s1/index.html"))
        assertFalse(FileLinks.isFileDownload("https://example.com/f/notakey/x.apk"))
        assertFalse(FileLinks.isFileDownload("https://example.com/page"))
        assertFalse(FileLinks.isFileDownload("mailto:a@b.c"))
    }

    @Test fun `un document de Gregal absolut del servidor connectat es reconeix`() {
        assertEquals("/api/winds/doc?name=a.pdf", FileLinks.serverDocPath("$base/api/winds/doc?name=a.pdf", base))
        assertEquals("/api/winds/doc?name=a.pdf", FileLinks.serverDocPath("/api/winds/doc?name=a.pdf", base))
        assertNull(FileLinks.serverDocPath("https://other.example/api/winds/doc?name=a.pdf", base))
    }

    @Test fun `la clau nomes va al mateix servidor`() {
        assertTrue(FileLinks.sameServer("$base/f/x/y", base))
        assertTrue(FileLinks.sameServer("/f/x/y", base))
        assertFalse(FileLinks.sameServer("http://10.0.2.2:9999/f/x/y", base))
        assertFalse(FileLinks.sameServer("https://evil.example/f/x/y", base))
        assertTrue(FileLinks.sameServer("https://g.example/f/x", "https://g.example:443"))
    }

    @Test fun `nom del fitxer segur`() {
        assertEquals("app-debug.apk", FileLinks.fileName("$base/f/0123456789abcdef01234567/app-debug.apk", null))
        assertEquals("Informe final.pdf", FileLinks.fileName("$base/f/0123456789abcdef01234567/x", "attachment; filename=\"Informe final.pdf\""))
        assertEquals("a.pdf", FileLinks.fileName("/api/winds/doc?name=a.pdf&w=x", null))
        assertEquals("passwd", FileLinks.sanitize("../../etc/passwd"))
        assertEquals("fitxer", FileLinks.sanitize(".."))
        assertTrue(FileLinks.isApk("x.APK", null))
        assertTrue(FileLinks.isApk("x", "application/vnd.android.package-archive"))
    }

    @Test fun `nomes es baixen a l'app els fitxers del servidor connectat`() {
        val key = "0123456789abcdef01234567"
        val hosts = setOf("192.168.1.84", "gregal.example.com")
        // Relatius, o amb una de les adreces del servidor (la de casa i la de fora).
        assertEquals("/f/$key/app.apk", FileLinks.deliveredPath("/f/$key/app.apk", hosts))
        assertEquals("/f/$key/app.apk", FileLinks.deliveredPath("http://192.168.1.84:8097/f/$key/app.apk", hosts))
        assertEquals("/share/s1/build/app.apk", FileLinks.deliveredPath("https://GREGAL.example.com/share/s1/build/app.apk#x", hosts))
        assertEquals("/api/winds/doc?name=a.pdf", FileLinks.deliveredPath("https://gregal.example.com/api/winds/doc?name=a.pdf", hosts))
        assertEquals("/api/docs/d1/export?format=docx", FileLinks.deliveredPath("/api/docs/d1/export?format=docx", hosts))
        // Una altra web amb la mateixa forma d'enllaç va al navegador: el seu APK no arriba a l'instal·lador.
        assertNull(FileLinks.deliveredPath("https://evil.example/f/$key/app.apk", hosts))
        assertNull(FileLinks.deliveredPath("https://evil.example/share/x/app.apk", hosts))
        assertNull(FileLinks.deliveredPath("https://evil.example/api/winds/doc?name=a.pdf", hosts))
        assertNull(FileLinks.deliveredPath("//evil.example/f/$key/app.apk", hosts))
        assertNull(FileLinks.deliveredPath("https://gregal.example.com.evil.example/f/$key/app.apk", hosts))
        assertNull(FileLinks.deliveredPath("https://gregal.example.com@evil.example/f/$key/app.apk", hosts))
        // Del servidor, però una pàgina: no és un fitxer.
        assertNull(FileLinks.deliveredPath("https://gregal.example.com/share/s1/index.html", hosts))
        assertNull(FileLinks.deliveredPath("/p/abc/x.html", hosts))
        assertNull(FileLinks.deliveredPath("mailto:a@b.c", hosts))
    }

    @Test fun `el model de vista no baixa enllacos d'altres webs`() {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val vm = GregalViewModel(app).apply { attachPrefs(Prefs(app)) }
        assertTrue(vm.isDeliveredFile("/f/0123456789abcdef01234567/app.apk"))
        assertFalse(vm.isDeliveredFile("https://evil.example/f/0123456789abcdef01234567/app.apk"))
        assertFalse(vm.isDeliveredFile("https://evil.example/share/x/app.apk"))
        assertFalse(vm.isDeliveredFile("https://example.com/page"))
    }

    @Test fun `un segon toc mentre es baixa no comenca una altra baixada`() {
        val url = "$base/f/0123456789abcdef01234567/app.apk"
        assertTrue(FileDelivery.begin(url))
        assertFalse(FileDelivery.begin(url))
        assertTrue(FileDelivery.begin("$base/f/0123456789abcdef01234567/altre.pdf"))
        FileDelivery.end(url)
        assertTrue(FileDelivery.begin(url))
        FileDelivery.end(url)
        FileDelivery.end("$base/f/0123456789abcdef01234567/altre.pdf")
    }

    @Test fun `el fitxer baixat en segon pla s'obre en tornar, l'APK sense permis espera`() {
        val d = Delivered(java.io.File("app.apk"), "app.apk", "application/vnd.android.package-archive")
        // Baixat en segon pla: en tornar s'obre (i, si falta el permís, es demana llavors).
        assertTrue(FileDelivery.opensOnReturn(PendingOpen(d, asked = false), canInstall = false))
        assertTrue(FileDelivery.opensOnReturn(PendingOpen(d, asked = false), canInstall = true))
        // Ja s'han obert els ajustos: fins que no hi ha el permís no es torna a provar.
        assertFalse(FileDelivery.opensOnReturn(PendingOpen(d, asked = true), canInstall = false))
        assertTrue(FileDelivery.opensOnReturn(PendingOpen(d, asked = true), canInstall = true))
    }

    /** Un servidor d'una sola resposta: desa la capçalera Authorization que rep. */
    private fun serve(status: Int, body: ByteArray, headers: Map<String, String>, seenAuth: MutableList<String?>): ServerSocket {
        val socket = ServerSocket(0)
        thread(isDaemon = true) {
            runCatching {
                socket.accept().use { c ->
                    val r = c.getInputStream().bufferedReader()
                    r.readLine()
                    var auth: String? = null
                    while (true) {
                        val h = r.readLine() ?: break
                        if (h.isEmpty()) break
                        if (h.startsWith("Authorization:", true)) auth = h.substringAfter(':').trim()
                    }
                    seenAuth += auth
                    val head = StringBuilder("HTTP/1.1 $status X\r\nContent-Length: ${body.size}\r\nConnection: close\r\n")
                    headers.forEach { (k, v) -> head.append("$k: $v\r\n") }
                    c.getOutputStream().apply { write(head.append("\r\n").toString().toByteArray()); write(body); flush() }
                }
            }
        }
        return socket
    }

    @Test fun `baixada en streaming a la memoria cau, amb la clau`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        val body = ByteArray(300_000) { (it % 251).toByte() }
        val auth = mutableListOf<String?>()
        val srv = serve(200, body, mapOf("Content-Type" to "application/vnd.android.package-archive",
            "Content-Disposition" to "attachment; filename=\"app-debug.apk\""), auth)
        try {
            val url = "http://127.0.0.1:${srv.localPort}/f/0123456789abcdef01234567/app-debug.apk"
            val seen = mutableListOf<Int>()
            val bytes = mutableListOf<Long>()
            val d = FileDelivery.download(ctx, url, "tok", "mobil", "fitxer") { pct, got -> seen += pct; bytes += got }
            assertEquals("Bearer tok", auth.single())
            assertEquals("app-debug.apk", d.name)
            assertEquals("application/vnd.android.package-archive", d.mime)
            assertTrue(d.file.readBytes().contentEquals(body))
            assertEquals(100, seen.last())
            // La barra també diu quants bytes han arribat (la línia «12,4 de 62,7 MB»).
            assertEquals(body.size.toLong(), bytes.last())
            assertFalse(java.io.File(d.file.parentFile, "app-debug.apk.part").exists())
        } finally { srv.close() }
    }

    @Test fun `un error del servidor no deixa fitxers a mitges`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        val srv = serve(404, ByteArray(0), emptyMap(), mutableListOf())
        try {
            val r = runCatching { FileDelivery.download(ctx, "http://127.0.0.1:${srv.localPort}/f/0123456789abcdef01234567/x.apk", "", "", "x") }
            assertTrue(r.exceptionOrNull()?.message.orEmpty().contains("404"))
            assertFalse(java.io.File(FileDelivery.dir(ctx), "x.apk.part").exists())
        } finally { srv.close() }
    }
}
