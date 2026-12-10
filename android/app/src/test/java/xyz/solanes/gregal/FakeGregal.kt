package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import java.net.ServerSocket
import java.net.SocketException
import java.util.concurrent.CopyOnWriteArrayList
import kotlin.concurrent.thread

/** A local server that answers every request with [reply] and keeps "METHOD path body". */
internal class FakeGregal(private val status: Int = 200, private val reply: (String) -> String) : AutoCloseable {
    private val socket = ServerSocket(0)
    val port get() = socket.localPort.toString()
    val requests = CopyOnWriteArrayList<String>()
    /** The raw request bodies, in the order of [requests], for binary uploads. */
    val bodies = CopyOnWriteArrayList<ByteArray>()
    /** A binary answer for a path (a photo); null = the text of [reply]. */
    var bytes: (String) -> ByteArray? = { null }

    init {
        thread(isDaemon = true) {
            while (true) {
                // close() at the end of the test ends the loop.
                val client = try { socket.accept() } catch (_: SocketException) { break }
                client.use { c ->
                    // Bytes, not a reader: a photo body is not text and its length is in bytes.
                    val input = c.getInputStream().buffered()
                    fun line() = generateSequence { input.read().takeIf { it >= 0 } }.takeWhile { it != '\n'.code }
                        .map { it.toByte() }.toList().toByteArray().toString(Charsets.UTF_8).trimEnd('\r')
                    val (method, path) = line().split(" ")
                    var length = 0
                    while (true) {
                        val header = line()
                        if (header.isEmpty()) break
                        if (header.startsWith("Content-Length:", ignoreCase = true)) length = header.substringAfter(':').trim().toInt()
                    }
                    val body = input.readNBytes(length)
                    bodies += body
                    requests += "$method $path ${String(body, Charsets.UTF_8)}".trim()
                    val out = bytes(path) ?: reply(path).toByteArray()
                    c.getOutputStream().apply {
                        write("HTTP/1.1 $status X\r\nContent-Type: application/json\r\nContent-Length: ${out.size}\r\nConnection: close\r\n\r\n".toByteArray())
                        write(out); flush()
                    }
                }
            }
        }
    }

    override fun close() = socket.close()
}
