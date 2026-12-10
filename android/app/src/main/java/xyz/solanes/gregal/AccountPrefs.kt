package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.content.SharedPreferences
import java.util.Locale

/**
 * Les preferències d'aparença viatgen amb el compte (GET/POST /api/profile):
 * entrant amb el teu usuari en un mòbil nou, l'app es posa el tema, la paleta,
 * l'idioma, el fons i el text dels xats i els efectes que tenies. Es poden
 * continuar canviant: cada canvi es desa al mòbil i al servidor.
 *
 * Cada clau porta l'hora del seu últim canvi i guanya l'última escriptura, com
 * a la web (profile-sync.js). El servidor triat i el que és del dispositiu
 * (permisos d'avisos, l'esborrany, la foto de fons) no hi van mai.
 */
data class ProfileEntry(val v: String?, val t: Long)

/** El que l'app sincronitza amb el compte, tal com és en aquest mòbil. */
data class AccountLook(
    val tema: String = "sistema",
    val paleta: String = TemaPerDefecte,
    val accent: String = "tema",
    /** «ca», «en» o «system» (seguir el mòbil). */
    val idioma: String = "system",
    val glass: Boolean = false,
    val motion: Boolean = true,
    val capHome: Boolean = false,
    val chat: ChatLook = ChatLook(),
)

object AccountPrefs {
    const val TEMA = "app_tema"
    const val PALETA = "app_paleta"
    /** El mateix accent que la web (mateixos ids). */
    const val ACCENT = "gregal_accent"
    /** L'idioma és el de tots els clients: la web fa servir la mateixa clau. */
    const val IDIOMA = "gregal_idioma"
    const val VIDRE = "app_vidre"
    const val MOVIMENT = "app_moviment"
    const val VENTET = "app_ventet_inici"
    const val XAT_FONS = "app_xat_fons"
    const val XAT_VEL = "app_xat_vel"
    const val XAT_BOMBOLLES = "app_xat_bombolles"
    const val XAT_TEXT = "app_xat_text"
    const val XAT_DENS = "app_xat_dens"
    const val XAT_FONS_VENTS = "app_xat_fons_vents"

    val keys = listOf(TEMA, PALETA, ACCENT, IDIOMA, VIDRE, MOVIMENT, VENTET, XAT_FONS, XAT_VEL, XAT_BOMBOLLES, XAT_TEXT, XAT_DENS, XAT_FONS_VENTS)

    private val temes = setOf("sistema", "clar", "fosc")
    private fun flag(on: Boolean, default: Boolean): String? = if (on == default) null else if (on) "1" else "0"

    /**
     * El mòbil com a claus del perfil. null = el valor per defecte (la clau
     * esborrada). Una clau que no hi és no es puja: el fons «photo» és una foto
     * que només té aquest mòbil.
     */
    fun encode(l: AccountLook): Map<String, String?> = buildMap {
        put(TEMA, l.tema.takeIf { it != "sistema" })
        put(PALETA, l.paleta.takeIf { it != TemaPerDefecte })
        put(ACCENT, l.accent.takeIf { it != "tema" })
        put(IDIOMA, l.idioma.takeIf { it == "ca" || it == "en" })
        put(VIDRE, flag(l.glass, false))
        put(MOVIMENT, flag(l.motion, true))
        put(VENTET, flag(l.capHome, false))
        val c = ChatLooks.sanitize(l.chat)
        if (c.wallpaper != "photo") put(XAT_FONS, c.wallpaper.takeIf { it != "none" })
        put(XAT_VEL, if (c.veil == ChatLooks.DEFAULT_VEIL) null else String.format(Locale.ROOT, "%.2f", c.veil))
        put(XAT_BOMBOLLES, c.bubbles.takeIf { it != "suau" })
        put(XAT_TEXT, c.text.takeIf { it != "normal" })
        put(XAT_DENS, flag(c.dense, false))
        val perWind = c.perWind.filterValues { it != "photo" }
        put(XAT_FONS_VENTS, if (perWind.isEmpty()) null else ChatLooks.encodePerWind(perWind))
    }

    /**
     * Aplica al mòbil els valors que arriben del compte (null = el de sempre).
     * Un valor que aquesta versió no coneix es deixa com era.
     */
    fun apply(cur: AccountLook, changes: Map<String, String?>): AccountLook {
        var l = cur
        var c = cur.chat
        for ((k, v) in changes) when (k) {
            TEMA -> (v ?: "sistema").takeIf { it in temes }?.let { l = l.copy(tema = it) }
            PALETA -> (v ?: TemaPerDefecte).takeIf { id -> GregalTemes.any { it.id == id } }?.let { l = l.copy(paleta = it) }
            ACCENT -> (v ?: "tema").takeIf { id -> id == "tema" || accentPerId(id) != null }?.let { l = l.copy(accent = it) }
            IDIOMA -> l = l.copy(idioma = if (v == "ca" || v == "en") v else "system")
            VIDRE -> l = l.copy(glass = v == "1")
            MOVIMENT -> l = l.copy(motion = v != "0")
            VENTET -> l = l.copy(capHome = v == "1")
            XAT_FONS -> (v ?: "none").takeIf { it in ChatLooks.wallpapers && it != "photo" }?.let { c = c.copy(wallpaper = it) }
            XAT_VEL -> c = c.copy(veil = v?.toFloatOrNull()?.let(ChatLooks::clampVeil) ?: ChatLooks.DEFAULT_VEIL)
            XAT_BOMBOLLES -> (v ?: "suau").takeIf { it in ChatLooks.bubbleStyles }?.let { c = c.copy(bubbles = it) }
            XAT_TEXT -> (v ?: "normal").takeIf { it in ChatLooks.textSizes }?.let { c = c.copy(text = it) }
            XAT_DENS -> c = c.copy(dense = v == "1")
            // Les fotos pròpies d'un vent es queden: són d'aquest mòbil.
            XAT_FONS_VENTS -> c = c.copy(perWind = c.perWind.filterValues { it == "photo" } +
                ChatLooks.decodePerWind(v).filterValues { it != "photo" })
        }
        return l.copy(chat = ChatLooks.sanitize(c))
    }

    /** Què fer en sincronitzar: el que s'aplica al mòbil, el que es puja i les hores noves. */
    data class Plan(val apply: Map<String, String?>, val push: Map<String, ProfileEntry>, val times: Map<String, Long>)

    /**
     * L'última escriptura guanya, clau per clau. [times] són les hores dels
     * canvis fets en aquest mòbil (0 = mai no l'has tocat aquí): si el servidor
     * en té una de més nova, s'aplica; si el mòbil en té una de més nova, o el
     * servidor no en sap res i aquí hi ha un valor, es puja.
     */
    fun plan(local: Map<String, String?>, times: Map<String, Long>, remote: Map<String, ProfileEntry>, now: Long): Plan {
        val apply = mutableMapOf<String, String?>()
        val push = mutableMapOf<String, ProfileEntry>()
        val out = times.toMutableMap()
        for (k in keys) {
            val r = remote[k]
            val lt = times[k] ?: 0L
            if (r != null && r.t > lt) {
                if (!local.containsKey(k) || local[k] != r.v) apply[k] = r.v
                out[k] = r.t
            } else if (local.containsKey(k)) {
                val v = local[k]
                when {
                    r == null && (v != null || lt > 0) -> {
                        val t = if (lt > 0) lt else now
                        push[k] = ProfileEntry(v, t)
                        out[k] = t
                    }
                    r != null && r.t < lt -> push[k] = ProfileEntry(v, lt)
                }
            }
        }
        return Plan(apply, push, out)
    }

    /** Les claus que han canviat entre dues fotos del mòbil. */
    fun changed(before: Map<String, String?>, after: Map<String, String?>): Set<String> =
        keys.filter { after.containsKey(it) && (!before.containsKey(it) || before[it] != after[it]) }.toSet()
}

/**
 * Les hores dels canvis fets en aquest mòbil, per compte: entrant amb un
 * altre usuari (o a un altre servidor) es comença de zero i mana el seu perfil.
 */
class AccountPrefsTimes(private val p: SharedPreferences) {
    fun forOwner(owner: String): Map<String, Long> {
        if (p.getString(OWNER, "") != owner) {
            p.edit().clear().putString(OWNER, owner).apply()
            return emptyMap()
        }
        return AccountPrefs.keys.mapNotNull { k -> p.getLong(k, 0L).takeIf { it > 0 }?.let { k to it } }.toMap()
    }

    fun save(owner: String, times: Map<String, Long>) {
        val e = p.edit().putString(OWNER, owner)
        times.forEach { (k, t) -> if (k in AccountPrefs.keys) e.putLong(k, t) }
        e.apply()
    }

    private companion object { const val OWNER = "owner" }
}
