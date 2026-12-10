package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import java.net.URI
import java.net.URLDecoder

/**
 * Una invitació a un servidor: on és i el codi d'un sol ús (30 minuts) per
 * crear-hi el compte. Arriba com l'enllaç que es comparteix
 * («https://gregal.example.org/invite#<codi>», també el del QR) o com el que
 * obre l'app des d'aquella pàgina («gregal://invite?server=…&code=…»).
 */
data class InviteLink(val server: ServerAddress, val code: String)

object InviteLinks {
    private val code = Regex("^[0-9a-f]{32}$")

    fun parse(raw: String): InviteLink? {
        val t = raw.trim()
        if (t.isEmpty() || t.length > 600 || t.any { it.isWhitespace() }) return null
        val u = try { URI(t) } catch (_: Exception) { return null }
        return when (u.scheme?.lowercase()) {
            "gregal" -> {
                if (u.host?.lowercase() != "invite") return null
                val q = query(u.rawQuery)
                val server = AccountId.server(q["server"].orEmpty()) ?: return null
                InviteLink(server, q["code"]?.lowercase()?.takeIf { code.matches(it) } ?: return null)
            }
            "http", "https" -> {
                if ((u.rawPath ?: "").trimEnd('/') != "/invite") return null
                val c = (u.rawFragment ?: "").removePrefix("code=").lowercase().takeIf { code.matches(it) } ?: return null
                val origin = u.scheme.lowercase() + "://" + (u.rawAuthority ?: return null)
                val server = AccountId.server(origin) ?: return null
                InviteLink(server, c)
            }
            else -> null
        }
    }

    private fun query(raw: String?): Map<String, String> =
        raw.orEmpty().split('&').mapNotNull { part ->
            val k = part.substringBefore('=', "")
            if (k.isEmpty()) null else k to runCatching { URLDecoder.decode(part.substringAfter('='), "UTF-8") }.getOrDefault("")
        }.toMap()
}
