package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import java.net.URI

/**
 * On és un servidor, com el desa l'app: [host] amb l'esquema si és https
 * («https://gregal.example.org») o l'adreça de casa sola («192.168.1.20»), i
 * el [port] (buit = el de l'esquema). baseUrlOf(host, port) en fa l'adreça.
 */
data class ServerAddress(val host: String, val port: String)

/** Un compte, «carla@gregal.example.org»: l'usuari i el seu servidor. */
data class AccountAddress(val user: String, val server: ServerAddress) {
    /** El servidor tal com es mostra: «gregal.example.org», «192.168.1.20:8097». */
    val serverLabel: String get() = baseUrlOf(server.host, server.port).substringAfter("://")
}

/**
 * Llegeix el que escriu una persona a «Servidor o compte», amb la mateixa
 * regla que l'escriptori (desktop/connection.js, normalizeServer i
 * privateHost): sense esquema, https per a un nom públic i http amb el port
 * 8097 per a una adreça de casa (loopback, xarxes privades, Tailscale i els
 * noms .local / .lan / .home / .internal). Fora de casa no es pot anar en http.
 */
object AccountId {
    private val user = Regex("^[a-zA-Z][a-zA-Z0-9_.-]{0,63}$")
    private val scheme = Regex("^[a-z][a-z0-9+.-]*://", RegexOption.IGNORE_CASE)
    private val ipv4 = Regex("^(\\d{1,3})\\.(\\d{1,3})\\.(\\d{1,3})\\.(\\d{1,3})$")
    private val homeName = Regex("\\.(local|lan|home|internal)$")

    fun privateHost(host: String): Boolean {
        val h = host.lowercase().removePrefix("[").removeSuffix("]")
        if (h == "localhost" || h == "::1" || homeName.containsMatchIn(h)) return true
        val m = ipv4.matchEntire(h) ?: return false
        val a = m.groupValues[1].toInt()
        val b = m.groupValues[2].toInt()
        return a == 127 || a == 10 || (a == 192 && b == 168) || (a == 172 && b in 16..31) ||
            (a == 100 && b in 64..127) || (a == 169 && b == 254)
    }

    /** Una adreça de servidor; null si no és bona (o és http fora de casa). */
    fun server(input: String): ServerAddress? {
        val typed = input.trim()
        if (typed.isEmpty() || typed.length > 300 || typed.any { it.isWhitespace() }) return null
        val explicit = scheme.containsMatchIn(typed)
        val raw = if (explicit) typed else {
            val host = typed.substringBefore('/').substringBefore(':')
            (if (privateHost(host)) "http://" else "https://") + typed
        }
        val u = try { URI(raw) } catch (_: Exception) { return null }
        val proto = u.scheme?.lowercase() ?: return null
        val host = u.host ?: return null
        if (proto != "http" && proto != "https") return null
        if (u.rawUserInfo != null || u.rawQuery != null || u.rawFragment != null) return null
        if ((u.rawPath ?: "").trimEnd('/').isNotEmpty()) return null
        if (proto == "http" && !privateHost(host)) return null
        val port = if (u.port > 0) u.port.toString() else ""
        return if (proto == "https") ServerAddress("https://$host", port)
        // http escrit a mà sense port: el 80, com el navegador; sense esquema, el 8097 de Gregal.
        else ServerAddress(host, port.ifEmpty { if (explicit) "80" else "8097" })
    }

    /** «usuari@servidor» → el compte; null si no ho és. Una URL amb usuari no és un compte. */
    fun parse(input: String): AccountAddress? {
        val raw = input.trim()
        if (raw.isEmpty() || raw.any { it.isWhitespace() } || scheme.containsMatchIn(raw)) return null
        val at = raw.lastIndexOf('@')
        if (at <= 0 || at == raw.length - 1) return null
        val name = raw.substring(0, at)
        if (!user.matches(name)) return null
        val server = server(raw.substring(at + 1)) ?: return null
        return AccountAddress(name, server)
    }
}
