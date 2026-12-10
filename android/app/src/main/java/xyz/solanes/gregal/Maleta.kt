package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*

/** Un fitxer de la Maleta: l'usuari se l'ha enviat a si mateix des de l'app. */
data class MaletaFile(
    val id: String,
    val name: String,
    val size: Long,
    val at: Long,
    val url: String,
)

/** Mida llegible per a la llista («1,2 MB»). Pura: testejable. */
internal fun midaLlegible(bytes: Long): String {
    fun unDecimal(v: Double): String {
        val n = Math.round(v * 10) / 10.0
        val sencer = n.toLong()
        val decimal = Math.round((n - sencer) * 10)
        return if (decimal == 0L) "$sencer" else "$sencer,$decimal"
    }
    return when {
        bytes >= 1_000_000_000L -> unDecimal(bytes / 1_000_000_000.0) + " GB"
        bytes >= 1_000_000L -> unDecimal(bytes / 1_000_000.0) + " MB"
        bytes >= 1_000L -> unDecimal(bytes / 1_000.0) + " kB"
        else -> "$bytes B"
    }
}
