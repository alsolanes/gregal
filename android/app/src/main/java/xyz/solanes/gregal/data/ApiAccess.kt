package xyz.solanes.gregal.data
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.*

/**
 * L'única porta per construir un [GregalApi] (pla de refactor 2026-12-09, F1).
 *
 * Hi ha tres camins i no s'han de confondre:
 *  - [Conn.api]: una connexió viva. Pot triar LAN o domini del túnel segons la
 *    xarxa on és el mòbil (vegeu [ServerPick]).
 *  - [apiDirecte]: l'adreça tal com l'ha escrita la persona. Per al login i el
 *    registre, quan encara no hi ha cap connexió desada ni xarxa coneguda.
 *  - [apiLocal]: el backend que corre dins d'aquest mateix dispositiu.
 */
internal fun Conn.api() = GregalApi(
    ServerPick.base(host, port, ServerNet.lanIp, ServerNet.exteriorHost, ServerPick.deviceIpsCached()),
    token,
)

/** L'adreça escrita, sense mirar la xarxa: només per a login i registre. */
internal fun apiDirecte(host: String, port: String, token: String): GregalApi =
    GregalApi(baseUrlOf(host, port), token)

/** El backend local (dins l'APK) només escolta al loopback. */
internal fun apiLocal(port: Int, token: String): GregalApi =
    GregalApi("http://127.0.0.1:$port", token)
