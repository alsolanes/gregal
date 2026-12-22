package xyz.solanes.gregal

import java.net.ServerSocket
import java.util.Collections
import kotlin.concurrent.thread

/** Servidor de proves: apunta cada petició («POST /api/… » + cos) i respon el que digui `reply`. */
internal class GregalTestServer(val status: (String, String) -> Int = { _, _ -> 200 }, val reply: (String, String) -> String) : java.io.Closeable {
    val requests: MutableList<Pair<String, String>> = Collections.synchronizedList(mutableListOf())
    @Volatile var replyLanguage = ""
    @Volatile var retryImmediately = false
    // Simulate a proxy advertising keep-alive and dropping an idle route.
    @Volatile var expireKeepAlive = false
    @Volatile var dropAfterBody = false
    val socket = ServerSocket(0, 20, java.net.InetAddress.getByName("127.0.0.1"))
    val worker = thread(isDaemon = true) {
        try {
            while (!socket.isClosed) socket.accept().use { s ->
                val input = s.getInputStream().buffered()
                fun line(): String {
                    val b = java.io.ByteArrayOutputStream()
                    while (true) { val c = input.read(); if (c < 0 || c == 10) break; if (c != 13) b.write(c) }
                    return b.toString("UTF-8")
                }
                val request = line()
                var length = 0
                while (true) {
                    val h = line()
                    if (h.isEmpty()) break
                    if (h.startsWith("X-Gregal-Language:", true)) replyLanguage = h.substringAfter(':').trim()
                    if (h.startsWith("Content-Length:", true)) length = h.substringAfter(':').trim().toInt()
                }
                val body = String(input.readNBytes(length), Charsets.UTF_8)
                requests += request to body
                if (dropAfterBody) return@use
                val code = status(request, body)
                val bytes = reply(request, body).toByteArray(Charsets.UTF_8)
                s.getOutputStream().apply {
                    val retry = if (retryImmediately) "Retry-After: 0\r\n" else ""
                    val connection = if (expireKeepAlive) "keep-alive" else "close"
                    write("HTTP/1.1 $code X\r\n${retry}Content-Type: application/json\r\nContent-Length: ${bytes.size}\r\nConnection: $connection\r\n\r\n".toByteArray())
                    write(bytes); flush()
                }
            }
        } catch (_: java.net.SocketException) { }
    }
    fun conn() = Conn("127.0.0.1", socket.localPort.toString(), "fixture", "avui-glance-test")
    override fun close() { socket.close(); worker.join(1000) }
}
