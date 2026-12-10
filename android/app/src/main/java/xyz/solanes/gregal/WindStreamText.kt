package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

/**
 * El text en directe, pintat com a molt cada [CADENCE_NS]: el servidor envia
 * fragments molt més petits que un fotograma i repintar-los tots fa suar la
 * llista sense que es noti cap diferència.
 *
 * A 33 ms (~30 fps) el text creix tan fi com el d'un xat amb IA; a 80 ms es
 * notava a esglaons. El que queda entre pintades no es perd: [take] ho arrossega.
 */
internal class WindStreamText(private val now: () -> Long = System::nanoTime) {
    companion object { internal const val CADENCE_NS = 33_000_000L }

    private val text = StringBuilder()
    private var lastShown: Long? = null

    fun append(token: String): String? {
        if (token.isEmpty()) return null
        text.append(token)
        val time = now()
        if (lastShown?.let { time - it < CADENCE_NS } == true) return null
        lastShown = time
        return text.toString()
    }

    // A tool or speaker boundary must retain even tokens between paints.
    fun take(): String = text.toString().also {
        text.clear()
        lastShown = null
    }
}
