package xyz.solanes.gregal

/**
 * Qui treballa segons el servidor (GET /api/winds/working), l'hagi engegat qui l'hagi engegat: un altre
 * dispositiu, un recordatori, un encàrrec o la colla d'un grup. Abans el mòbil només marcava «treballant» els
 * torns que havia començat ell, i un grup que treballava semblava aturat.
 */
data class RemoteWorking(val winds: Set<String> = emptySet(), val rotllanes: Set<String> = emptySet(),
    /** Converses de Codi (nom desat) amb un torn en marxa. */
    val code: Set<String> = emptySet()) {
    val any: Boolean get() = winds.isNotEmpty() || rotllanes.isNotEmpty() || code.isNotEmpty()

    /** Les claus de conversa («wind:<id>», «rot:<id>») que treballen. */
    val keys: Set<String> get() = winds.map { "wind:$it" }.toSet() + rotllanes.map { "rot:$it" }

    /** Treballa la conversa [key] («wind:<id>» o «rot:<id>»)? */
    fun has(key: String): Boolean = key in keys
}

object RemoteWorkingLogic {
    /** Cada 4 s mentre algú treballa (per veure quan acaba), cada 15 s si no. */
    fun delayMs(now: RemoteWorking?): Long = if (now?.any == true) 4_000L else 15_000L

    /** Les converses que treballaven i ja no: se n'ha de tornar a llegir el fil per veure la resposta. */
    fun finished(before: RemoteWorking, now: RemoteWorking): Set<String> = before.keys - now.keys
}
