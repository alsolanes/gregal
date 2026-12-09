package xyz.solanes.gregal

import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Link
import androidx.compose.material.icons.rounded.Search
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.text.TextStyle
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

/**
 * «Comptes connectats» (B5): el model únic de connexions del servidor
 * (/api/connexions). Compte, estat comprovat de debò, permisos efectius
 * (què pot fer l'eina ∩ què hi autoritza la persona), connectar un compte
 * nou d'un connector, tornar a iniciar sessió, desconnectar i treure.
 *
 * El consentiment s'obre al navegador del sistema; el servidor desa
 * l'autorització començada xifrada, així que tancar l'app durant el
 * consentiment no perd res: en tornar (o en obrir el full) l'estat es torna
 * a llegir del servidor. Cap secret arriba a l'app: només l'authRef opac.
 *
 * Textos propis (com ordinadorCopy de B3): AppStrings/Strings són de
 * l'integrador. La web té els mateixos textos a internal/web/app/connexions.js.
 */

internal fun connexioCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "title" -> if (en) "Connected accounts" else "Comptes connectats"
        "help" -> if (en) "The accounts your winds can use. The status is the last real check; having an account connected does not authorize every action: you choose what they may do."
            else "Els comptes que els teus vents poden fer servir. L'estat és el de l'última comprovació real; tenir un compte connectat no autoritza totes les accions: tu tries què hi poden fer."
        "open" -> if (en) "Connected accounts" else "Comptes connectats"
        "openHelp" -> if (en) "Connectors, calendars, mailboxes and sessions on the computer, with their real status." else "Connectors, calendaris, bústies i sessions a l'ordinador, amb el seu estat real."
        "empty" -> if (en) "No account is connected yet." else "Encara no hi ha cap compte connectat."
        "available" -> if (en) "Available" else "Disponible"
        "connecting" -> if (en) "Connecting…" else "Connectant…"
        "connected" -> if (en) "Connected" else "Connectat"
        "needs_session" -> if (en) "Sign in again" else "Cal tornar a iniciar sessió"
        "error" -> if (en) "Error" else "Error"
        "disconnected" -> if (en) "Disconnected" else "Desconnectat"
        "notChecked" -> if (en) "not checked yet" else "encara no comprovat"
        "checkedAt" -> if (en) "checked" else "comprovat"
        "svc.mcp" -> if (en) "Connector" else "Connector"
        "svc.google" -> if (en) "Google · calendar, email and Drive" else "Google · calendari, correu i Drive"
        "connectGoogle" -> if (en) "Connect a Google account" else "Connecta un compte de Google"
        "googleSub" -> if (en) "Calendar, email and Drive" else "Calendari, correu i Drive"
        "googleWhy" -> if (en) "Your winds read your agenda, your email and your files, and act only when you let them."
            else "Els teus vents llegeixen l'agenda, el correu i els fitxers, i només actuen quan tu els hi deixes."
        "connectWithGoogle" -> if (en) "Connect with Google" else "Connecta amb Google"
        "googleNone" -> if (en) "Calendar and email without Google" else "Calendari i correu sense Google"
        "others" -> if (en) "Other accounts" else "Altres comptes"
        "othersHelp" -> if (en) "Connectors, mailboxes and sessions on the computer" else "Connectors, bústies i sessions a l'ordinador"
        "googleSetup" -> if (en) "To connect Google, the server needs a Google client: google.client_id and google.client_secret in config.yaml (docs/google.md)."
            else "Per connectar Google, al servidor li falta el client de Google: google.client_id i google.client_secret al config.yaml (docs/google.md)."
        "googleServer" -> if (en) "Google connects to your server: connect the app to it and you will find it here, and on the computer too."
            else "Google es connecta al teu servidor: connecta-hi l'app i el trobaràs aquí, i també a l'ordinador."
        "connectServer" -> if (en) "Connect to a server" else "Connecta a un servidor"
        "svc.calendar-ics" -> if (en) "Calendar (iCal)" else "Calendari (iCal)"
        "svc.mail-imap" -> if (en) "Email (IMAP)" else "Correu (IMAP)"
        "svc.browser" -> if (en) "Session on the computer's browser" else "Sessió al navegador de l'ordinador"
        "canRead" -> if (en) "can read" else "pot llegir"
        "canPrepare" -> if (en) "can prepare" else "pot preparar"
        "canSend" -> if (en) "can act with your confirmation" else "pot actuar amb la teva confirmació"
        "paused" -> if (en) "paused: cannot do anything" else "en pausa: no pot fer res"
        "check" -> if (en) "Check" else "Comprova"
        "reconnect" -> if (en) "Reconnect" else "Torna a connectar"
        "disconnect" -> if (en) "Disconnect" else "Desconnecta"
        "remove" -> if (en) "Remove" else "Treu"
        "allowSend", "grantActions" -> if (en) "Allow actions" else "Deixa actuar"
        "readOnly" -> if (en) "Read only" else "Només llegir"
        "connectOf" -> if (en) "Connect an account of " else "Connecta un compte de "
        "browserHelp" -> if (en) "For sites without a connector: ask a wind and sign in yourself on the computer's browser; the session stays here and the next task reuses it."
            else "Per a llocs sense connector: demana-ho a un vent i inicia sessió tu mateix al navegador de l'ordinador; la sessió queda aquí i la propera feina la reutilitza."
        "noBrowser" -> if (en) "Sites without a connector need a computer with a viewer; this server has none yet." else "Per a llocs sense connector cal un ordinador amb visor; aquest servidor encara no en té."
        "needsClientId" -> if (en) "This provider needs the administrator to register Gregal with it (client_id). Meanwhile, sign in on the computer's browser."
            else "Aquest proveïdor necessita que l'administrador hi registri Gregal (client_id). Mentrestant, inicia sessió al navegador de l'ordinador."
        "opening" -> if (en) "Finish in the browser and come back: the task carries on by itself." else "Acaba-ho al navegador i torna: la feina continua sola."
        "done" -> if (en) "Done." else "Fet."
        "failed" -> if (en) "Could not do it: " else "No s'ha pogut fer: "
        "close" -> if (en) "Close" else "Tanca"
        "waitTitle" -> if (en) "An account needs connecting" else "Cal connectar un compte"
        "waitSub" -> if (en) "The task is waiting" else "La feina espera"
        "waitOpen" -> if (en) "Open connected accounts" else "Obre els comptes connectats"
        "cancel" -> if (en) "Cancel" else "Cancel·la"
        "catalog" -> if (en) "Add connections" else "Afegeix connexions"
        "catalogHelp" -> if (en) "Services your winds can use once you connect your account. One tap: you sign in on the service and come back."
            else "Serveis que els teus vents poden fer servir quan hi connectes el teu compte. Un toc: inicies sessió al servei i tornes."
        "search" -> if (en) "Search services" else "Cerca serveis"
        "featured" -> if (en) "Featured" else "Destacats"
        "cat.productivity" -> if (en) "Productivity" else "Productivitat"
        "cat.design" -> if (en) "Design and web" else "Disseny i web"
        "cat.dev" -> if (en) "Development" else "Desenvolupament"
        "cat.business" -> if (en) "Business and payments" else "Negoci i pagaments"
        "add" -> if (en) "Add" else "Afegeix"
        "added" -> if (en) "Added" else "Afegit"
        "askAdmin" -> if (en) "Ask the admin" else "Demana-ho"
        "needsAdmin" -> if (en) "Only the server administrator can add a new service. Ask them to add it, and you will be able to connect your account."
            else "Només l'administrador del servidor pot afegir un servei nou. Demana-li que l'afegeixi i hi podràs connectar el teu compte."
        "noResults" -> if (en) "No service matches." else "Cap servei coincideix."
        else -> key
    }
}

internal data class ConnexioItem(
    val id: String,
    val service: String,
    val provider: String = "",
    val accountLabel: String = "",
    val status: String = "",
    val capabilities: List<String> = emptyList(),
    val allowed: List<String> = emptyList(),
    val effective: List<String> = emptyList(),
    val lastCheckedAt: String = "",
    val error: String = "",
)

internal data class ConnexioCatalogue(val service: String, val provider: String = "", val how: String = "", val available: Boolean = false)

/** Un servei del catàleg (GET /api/connexions → directory): un MCP remot conegut que es connecta d'un toc. */
internal data class ConnexioService(
    val id: String, val name: String, val ca: String = "", val en: String = "", val category: String = "",
    val featured: Boolean = false, val color: String = "", val host: String = "",
    val configured: Boolean = false, val provider: String = "", val added: Boolean = false, val canAdd: Boolean = false,
) {
    fun description(lang: String) = if (lang == "en") en.ifBlank { ca } else ca.ifBlank { en }
}

internal data class ConnexionsState(
    val items: List<ConnexioItem> = emptyList(),
    val catalogue: List<ConnexioCatalogue> = emptyList(),
    val loaded: Boolean = false,
    val directory: List<ConnexioService> = emptyList(),
)

/** Les categories del catàleg, en l'ordre en què surten. */
internal val connexioCategories = listOf("productivity", "design", "dev", "business")

/**
 * Què ensenya el catàleg (pur: testejable): sense cerca, els destacats i
 * després cada categoria; amb cerca, una sola secció amb els que coincideixen
 * pel nom, la descripció o el domini, sense accents ni majúscules.
 */
internal fun connexioSections(directory: List<ConnexioService>, query: String): List<Pair<String, List<ConnexioService>>> {
    fun plain(t: String) = java.text.Normalizer.normalize(t, java.text.Normalizer.Form.NFD)
        .replace(Regex("\\p{M}+"), "").lowercase(java.util.Locale.ROOT)
    val q = plain(query.trim())
    if (q.isNotEmpty()) {
        val hits = directory.filter { plain(it.name + " " + it.ca + " " + it.en + " " + it.host).contains(q) }
        return listOf("search" to hits)
    }
    return buildList {
        directory.filter { it.featured }.takeIf { it.isNotEmpty() }?.let { add("featured" to it) }
        connexioCategories.forEach { c ->
            directory.filter { it.category == c && !it.featured }.takeIf { it.isNotEmpty() }?.let { add("cat.$c" to it) }
        }
    }
}

private fun JSONArray?.strings(): List<String> {
    if (this == null) return emptyList()
    return (0 until length()).map { optString(it) }.filter { it.isNotBlank() }
}

/** GET /api/connexions → estat (pur: testejable sense xarxa). */
internal fun parseConnexions(o: JSONObject): ConnexionsState {
    val items = mutableListOf<ConnexioItem>()
    o.optJSONArray("connexions")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            val id = x.optString("id")
            if (id.isBlank()) continue
            items += ConnexioItem(
                id = id, service = x.optString("service"), provider = x.optString("provider"),
                accountLabel = x.optString("accountLabel"), status = x.optString("status"),
                capabilities = x.optJSONArray("capabilities").strings(), allowed = x.optJSONArray("allowed").strings(),
                effective = x.optJSONArray("effective").strings(), lastCheckedAt = x.optString("lastCheckedAt"),
                error = x.optString("error"),
            )
        }
    }
    val cat = mutableListOf<ConnexioCatalogue>()
    o.optJSONArray("catalogue")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            cat += ConnexioCatalogue(x.optString("service"), x.optString("provider"), x.optString("how"), x.optBoolean("available"))
        }
    }
    val dir = mutableListOf<ConnexioService>()
    o.optJSONArray("directory")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            val id = x.optString("id")
            if (id.isBlank()) continue
            dir += ConnexioService(id, x.optString("name", id), x.optString("ca"), x.optString("en"), x.optString("category"),
                x.optBoolean("featured"), x.optString("color"), x.optString("host"), x.optBoolean("configured"),
                x.optString("provider"), x.optBoolean("added"), x.optBoolean("canAdd"))
        }
    }
    return ConnexionsState(items, cat, loaded = true, directory = dir)
}

internal fun connexioServiceText(lang: String, c: ConnexioItem): String {
    val base = connexioCopy(lang, "svc." + c.service).let { if (it == "svc." + c.service) c.service else it }
    return if (c.provider.isNotBlank() && (c.service == "mcp" || c.service == "browser")) "$base · ${c.provider}" else base
}

/** El permís que val de debò, en paraules (el mateix que permsText de la web). */
internal fun connexioPermsText(lang: String, c: ConnexioItem): String {
    val parts = buildList {
        if ("read" in c.effective) add(connexioCopy(lang, "canRead"))
        if ("prepare" in c.effective) add(connexioCopy(lang, "canPrepare"))
        if ("send" in c.effective) add(connexioCopy(lang, "canSend"))
    }
    if (parts.isEmpty()) return connexioCopy(lang, "paused")
    return parts.joinToString(", ").replaceFirstChar { it.uppercase() }
}

/** El que es pot fer amb una connexió (pur: les regles de la pantalla). */
internal fun connexioActions(c: ConnexioItem): List<String> = buildList {
    if ((c.service == "mcp" || c.service == "google") && c.status in setOf("needs_session", "disconnected", "error")) add("reconnect")
    if (c.status != "disconnected") {
        add("check")
        // Google connecta només per llegir: actuar és un segon consentiment del mateix compte.
        if (c.service == "google" && c.status == "connected" && "send" !in c.capabilities) add("grantActions")
        else if ("send" in c.capabilities) add(if ("send" in c.allowed) "readOnly" else "allowSend")
        add("disconnect")
    }
    add("remove")
}

/** Esquema propi de l'app per tornar del consentiment (fork-safe: l'ID de paquet). */
internal fun connexioReturnTo(ctx: Context): String = ctx.packageName + "://connexions"

/** Text de l'error d'un «Connecta». */
internal fun connexioConnectError(lang: String, message: String): String = when {
    message.contains("needs_client_id") -> connexioCopy(lang, "needsClientId")
    message.contains("needs_admin") -> connexioCopy(lang, "needsAdmin")
    else -> connexioCopy(lang, "failed") + message.take(160)
}

internal fun GregalApi.connexions(): ConnexionsState = parseConnexions(get("/api/connexions"))

/** POST /api/connexions/connect → l'URL del consentiment. */
internal fun GregalApi.connectConnexio(body: JSONObject): String = post("/api/connexions/connect", body).optString("authUrl")

private fun openInBrowser(ctx: Context, url: String) {
    try { ctx.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (_: Exception) {}
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ConnexionsSheet(conn: Conn, lang: String, onClose: () -> Unit) {
    val ctx = LocalContext.current
    val scope = rememberCoroutineScope()
    var state by remember { mutableStateOf(ConnexionsState()) }
    var msg by remember { mutableStateOf("") }
    suspend fun reload() {
        try { state = withContext(Dispatchers.IO) { conn.api().connexions() } }
        catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioCopy(lang, "failed") + e.message.orEmpty().take(160) }
    }
    // En tornar del navegador (ON_RESUME) i mentre algun compte connecta.
    LifecyclePoll(Unit) {
        reload()
        while (state.items.any { it.status == "connecting" }) { delay(3_000); reload() }
    }
    fun act(path: String, body: JSONObject) = scope.launch {
        msg = "…"
        try {
            val r = withContext(Dispatchers.IO) { conn.api().post(path, body) }
            msg = r.optString("note").ifBlank { connexioCopy(lang, "done") }
            reload()
        } catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioCopy(lang, "failed") + e.message.orEmpty().take(160) }
    }
    fun connect(body: JSONObject) = scope.launch {
        msg = "…"
        try {
            val url = withContext(Dispatchers.IO) { conn.api().connectConnexio(body.put("returnTo", connexioReturnTo(ctx))) }
            if (url.isNotBlank()) { openInBrowser(ctx, url); msg = connexioCopy(lang, "opening") }
            reload()
        } catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioConnectError(lang, e.message.orEmpty()) }
    }

    ModalBottomSheet(onDismissRequest = onClose, containerColor = SuperficieOpaca,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 16.dp).padding(bottom = 24.dp).testTag("connexions-sheet"),
            verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon(Icons.Rounded.Link, null, tint = Sea, modifier = Modifier.size(22.dp))
                Text(connexioCopy(lang, "title"), color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold)
            }
            Text(connexioCopy(lang, "help"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
            if (state.loaded && state.items.isEmpty()) Text(connexioCopy(lang, "empty"), color = Muted, fontSize = GregalSize.small)
            state.items.forEach { c ->
                ConnexioRow(lang, c) { action ->
                    val id = JSONObject().put("id", c.id)
                    when (action) {
                        "reconnect" -> connect(id)
                        "grantActions" -> connect(id.put("grant", "actions"))
                        "check" -> act("/api/connexions/check", id)
                        "disconnect" -> act("/api/connexions/disconnect", id)
                        "remove" -> act("/api/connexions/remove", id)
                        "allowSend" -> act("/api/connexions/update", id.put("allowed", JSONArray((c.allowed + "send").distinct())))
                        "readOnly" -> act("/api/connexions/update", id.put("allowed", JSONArray(c.allowed.filter { it != "send" })))
                    }
                }
            }
            val inDirectory = state.directory.filter { it.configured }.map { it.provider }.toSet()
            state.catalogue.filter { it.service == "mcp" && it.provider.isNotBlank() && it.provider !in inDirectory }.forEach { k ->
                ConnButton(connexioCopy(lang, "connectOf") + k.provider, primary = true, modifier = Modifier.fillMaxWidth().testTag("connexio-connect-" + k.provider)) {
                    connect(JSONObject().put("service", "mcp").put("provider", k.provider))
                }
            }
            // Google: OAuth propi del servidor (docs/google.md); sense client configurat, s'explica què falta.
            state.catalogue.firstOrNull { it.service == "google" }?.let { g ->
                if (g.available) ConnButton(connexioCopy(lang, "connectGoogle"), primary = true, modifier = Modifier.fillMaxWidth().testTag("connexio-connect-google")) {
                    connect(JSONObject().put("service", "google"))
                } else Text(connexioCopy(lang, "googleSetup"), color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp)
            }
            state.catalogue.firstOrNull { it.service == "browser" }?.let { b ->
                Text(connexioCopy(lang, if (b.available) "browserHelp" else "noBrowser"), color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp)
            }
            if (msg.isNotBlank()) Text(msg, color = Muted, fontSize = GregalSize.caption, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite }.testTag("connexions-msg"))
            if (state.directory.isNotEmpty()) {
                Spacer(Modifier.height(6.dp))
                ConnexioCatalog(lang, state.directory, onAdd = { svc ->
                    if (svc.canAdd) connect(JSONObject().put("catalog", svc.id)) else msg = connexioCopy(lang, "needsAdmin")
                })
            }
            ConnButton(connexioCopy(lang, "close"), primary = false, modifier = Modifier.fillMaxWidth(), onClick = onClose)
        }
    }
}

/**
 * El catàleg, com el de Grok o els dots: un cercador, els destacats i les
 * categories; cada servei amb la seva rajola, què hi poden fer els vents i
 * «Afegeix» (o «Afegit» quan ja hi tens el compte). Pur de dades.
 */
@Composable
internal fun ConnexioCatalog(lang: String, directory: List<ConnexioService>, onAdd: (ConnexioService) -> Unit) {
    var query by rememberSaveable { mutableStateOf("") }
    Column(Modifier.fillMaxWidth().testTag("connexio-catalog"), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(connexioCopy(lang, "catalog"), color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold)
        Text(connexioCopy(lang, "catalogHelp"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
        Row(
            Modifier.fillMaxWidth().heightIn(min = 44.dp).clip(CircleShape).background(SuperficieAlta).padding(horizontal = 14.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Icon(Icons.Rounded.Search, null, tint = Muted, modifier = Modifier.size(20.dp))
            Box(Modifier.weight(1f), contentAlignment = Alignment.CenterStart) {
                if (query.isEmpty()) Text(connexioCopy(lang, "search"), color = Muted, fontSize = GregalSize.body)
                BasicTextField(query, { query = it }, singleLine = true, textStyle = TextStyle(color = Ink, fontSize = GregalSize.body),
                    cursorBrush = SolidColor(Ink), modifier = Modifier.fillMaxWidth().testTag("connexio-search")
                        .semantics { contentDescription = connexioCopy(lang, "search") })
            }
        }
        val sections = connexioSections(directory, query)
        if (sections.all { it.second.isEmpty() }) Text(connexioCopy(lang, "noResults"), color = Muted, fontSize = GregalSize.small,
            modifier = Modifier.padding(vertical = 8.dp))
        sections.forEach { (title, list) ->
            if (title != "search" && list.isNotEmpty()) Text(connexioCopy(lang, title), color = Muted, fontSize = GregalSize.small,
                fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(top = 6.dp))
            list.forEach { svc -> ConnexioServiceRow(lang, svc) { onAdd(svc) } }
        }
    }
}

@Composable
private fun ConnexioServiceRow(lang: String, svc: ConnexioService, onAdd: () -> Unit) {
    val tile = runCatching { Color(android.graphics.Color.parseColor(svc.color)) }.getOrDefault(Sea)
    Row(Modifier.fillMaxWidth().heightIn(min = 56.dp).testTag("connexio-service-" + svc.id),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        // Sense logotips: la inicial sobre el color del servei.
        Box(Modifier.size(40.dp).clip(GregalShape.sm).background(tile), contentAlignment = Alignment.Center) {
            Text(svc.name.take(1).uppercase(), color = if (tile.luminance() > .6f) Color(0xFF1B1B1B) else Color.White,
                fontSize = GregalSize.large, fontWeight = FontWeight.Bold)
        }
        Column(Modifier.weight(1f)) {
            Text(svc.name, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(svc.description(lang), color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        when {
            svc.added -> StatusPill(connexioCopy(lang, "added"), Green, Modifier.testTag("connexio-added-" + svc.id))
            svc.canAdd -> Box(
                Modifier.heightIn(min = 40.dp).clip(CircleShape).background(SuperficieAlta).border(1.dp, Line, CircleShape)
                    .semantics { role = Role.Button; contentDescription = connexioCopy(lang, "add") + " " + svc.name }
                    .clickable(onClick = onAdd).padding(horizontal = 16.dp).testTag("connexio-add-" + svc.id),
                contentAlignment = Alignment.Center,
            ) { Text(connexioCopy(lang, "add"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold) }
            else -> Text(connexioCopy(lang, "askAdmin"), color = Muted, fontSize = GregalSize.caption,
                modifier = Modifier.clip(CircleShape).clickable(onClick = onAdd).padding(8.dp).testTag("connexio-ask-" + svc.id))
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ConnexioRow(lang: String, c: ConnexioItem, onAction: (String) -> Unit) {
    val bad = c.status == "needs_session" || c.status == "error"
    Column(
        Modifier.fillMaxWidth().clip(GregalShape.lg).background(SuperficieAlta).border(1.dp, if (bad) Sea.copy(alpha = .6f) else Line, GregalShape.lg)
            .padding(12.dp).testTag("connexio-" + c.id),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text(c.accountLabel.ifBlank { c.id }, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
        val checked = if (c.lastCheckedAt.isBlank()) connexioCopy(lang, "notChecked") else connexioCopy(lang, "checkedAt") + " " + c.lastCheckedAt.replace('T', ' ').removeSuffix("Z").take(16)
        Text(connexioServiceText(lang, c) + " · " + connexioCopy(lang, c.status) + " · " + checked, color = Muted, fontSize = GregalSize.caption,
            modifier = Modifier.testTag("connexio-status-" + c.id))
        if (c.status != "disconnected") Text(connexioPermsText(lang, c), color = Muted, fontSize = GregalSize.caption)
        if (c.error.isNotBlank()) Text(c.error, color = Ink, fontSize = GregalSize.caption)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            connexioActions(c).forEach { a ->
                ConnButton(connexioCopy(lang, a), primary = a == "reconnect", modifier = Modifier.testTag("connexio-$a-" + c.id)) { onAction(a) }
            }
        }
    }
}

@Composable
private fun ConnButton(label: String, primary: Boolean, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Box(
        modifier.heightIn(min = 48.dp).clip(GregalShape.sm).background(if (primary) Sea else Color.Transparent)
            .then(if (primary) Modifier else Modifier.border(1.dp, Line, GregalShape.sm))
            .semantics { role = Role.Button }.clickable(onClick = onClick).padding(horizontal = 14.dp),
        contentAlignment = Alignment.Center,
    ) { Text(label, color = if (primary) OnSea else Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold) }
}

/**
 * Google, a dalt de tot de Configuració: era a quatre tocs (Connexions →
 * Comptes connectats → el full → el botó) i al costat d'una pàgina vella de
 * Google Calendar (iCal i contrasenya d'aplicació) que semblava el lloc bo.
 * Sense compte, el botó; connectat, el compte, què hi poden fer i les
 * accions; i si el servidor no té Google configurat, què falta i el camí
 * sense Google ([onNoGoogle]). El compte es desa al servidor, no a l'app:
 * en mode «Aquest dispositiu» ([onConnectServer]) no es demana configurar
 * res al mòbil, sinó connectar l'app al servidor.
 */
@Composable
internal fun GoogleCard(conn: Conn, lang: String, onNoGoogle: () -> Unit, modifier: Modifier = Modifier, onConnectServer: (() -> Unit)? = null) {
    val ctx = LocalContext.current
    val scope = rememberCoroutineScope()
    var state by remember { mutableStateOf(ConnexionsState()) }
    var msg by remember { mutableStateOf("") }
    suspend fun reload() {
        try { state = withContext(Dispatchers.IO) { conn.api().connexions() } }
        catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioCopy(lang, "failed") + e.message.orEmpty().take(160) }
    }
    LifecyclePoll(Unit) {
        reload()
        while (state.items.any { it.service == "google" && it.status == "connecting" }) { delay(3_000); reload() }
    }
    fun act(path: String, body: JSONObject) = scope.launch {
        msg = "…"
        try {
            val r = withContext(Dispatchers.IO) { conn.api().post(path, body) }
            msg = r.optString("note")
            reload()
        } catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioCopy(lang, "failed") + e.message.orEmpty().take(160) }
    }
    fun connect(body: JSONObject) = scope.launch {
        msg = "…"
        try {
            val url = withContext(Dispatchers.IO) { conn.api().connectConnexio(body.put("returnTo", connexioReturnTo(ctx))) }
            if (url.isNotBlank()) { openInBrowser(ctx, url); msg = connexioCopy(lang, "opening") }
            reload()
        } catch (e: Exception) { if (e is CancellationException) throw e; msg = connexioConnectError(lang, e.message.orEmpty()) }
    }
    GoogleCardContent(lang, state, msg, modifier, onNoGoogle, onConnect = { connect(JSONObject().put("service", "google")) },
        onConnectServer = onConnectServer.takeIf { conn.local }) { account, a ->
        val id = JSONObject().put("id", account.id)
        when (a) {
            "reconnect" -> connect(id)
            "grantActions" -> connect(id.put("grant", "actions"))
            "disconnect" -> act("/api/connexions/disconnect", id)
            "allowSend" -> act("/api/connexions/update", id.put("allowed", JSONArray((account.allowed + "send").distinct())))
            "readOnly" -> act("/api/connexions/update", id.put("allowed", JSONArray(account.allowed.filter { it != "send" })))
        }
    }
}

/** El que es veu de la targeta de Google (pur de dades: les proves el pinten sense servidor). */
@Composable
internal fun GoogleCardContent(lang: String, state: ConnexionsState, msg: String, modifier: Modifier, onNoGoogle: () -> Unit,
    onConnect: () -> Unit, onConnectServer: (() -> Unit)? = null, onAction: (ConnexioItem, String) -> Unit) {
    val account = state.items.firstOrNull { it.service == "google" && it.status != "disconnected" }
    val offered = state.catalogue.firstOrNull { it.service == "google" }
    Column(
        modifier.fillMaxWidth().clip(GregalShape.lg).background(SuperficieAlta)
            .border(1.dp, if (account?.status == "needs_session" || account?.status == "error") Sea.copy(alpha = .6f) else Line, GregalShape.lg)
            .padding(16.dp).testTag("google-card"),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            GoogleMark()
            Column(Modifier.weight(1f)) {
                Text("Google", color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold)
                Text(if (account != null) account.accountLabel.ifBlank { connexioCopy(lang, "googleSub") } else connexioCopy(lang, "googleSub"),
                    color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            if (account != null) StatusPill(connexioCopy(lang, account.status), if (account.status == "connected") Green else Sand)
        }
        when {
            account != null -> {
                Text(connexioPermsText(lang, account), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                if (account.error.isNotBlank()) Text(account.error, color = Ink, fontSize = GregalSize.caption)
                val actions = connexioActions(account).filter { it != "remove" && it != "check" }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    actions.forEach { a ->
                        ConnButton(connexioCopy(lang, a), primary = a == "reconnect" || a == "grantActions", modifier = Modifier.testTag("google-$a")) {
                            onAction(account, a)
                        }
                    }
                }
            }
            offered?.available == true -> {
                Text(connexioCopy(lang, "googleWhy"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                ConnButton(connexioCopy(lang, "connectWithGoogle"), primary = true, modifier = Modifier.fillMaxWidth().testTag("google-connect"), onClick = onConnect)
            }
            onConnectServer != null -> {
                Text(connexioCopy(lang, "googleServer"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                ConnButton(connexioCopy(lang, "connectServer"), primary = true, modifier = Modifier.fillMaxWidth().testTag("google-server"), onClick = onConnectServer)
            }
            state.loaded -> {
                Text(connexioCopy(lang, "googleSetup"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                ConnButton(connexioCopy(lang, "googleNone"), primary = false, modifier = Modifier.fillMaxWidth().testTag("google-none"), onClick = onNoGoogle)
            }
        }
        if (msg.isNotBlank() && msg != "…") Text(msg, color = Muted, fontSize = GregalSize.caption,
            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite }.testTag("google-msg"))
    }
}

/** La «G» de Google, sense el logotip: una lletra en un cercle amb els quatre colors. */
@Composable
private fun GoogleMark() {
    Box(Modifier.size(40.dp).clip(CircleShape).background(Color.White).border(1.dp, Line, CircleShape), contentAlignment = Alignment.Center) {
        Text("G", color = Color(0xFF4285F4), fontSize = GregalSize.large, fontWeight = FontWeight.Bold)
    }
}

/** Fila de Configuració que obre el full de la resta de comptes connectats. */
@Composable
internal fun OtherAccountsRow(conn: Conn, lang: String) {
    var open by remember { mutableStateOf(false) }
    SettingsRow(Icons.Rounded.Link, connexioCopy(lang, "others"), connexioCopy(lang, "othersHelp"), onClick = { open = true })
    if (open) ConnexionsSheet(conn, lang) { open = false }
}

/** Fila de Preferències que obre el full de comptes connectats. */
@Composable
internal fun ConnexionsEntry(conn: Conn, lang: String) {
    var open by remember { mutableStateOf(false) }
    Column(Modifier.fillMaxWidth().clip(GregalShape.lg).clickable { open = true }.padding(vertical = 8.dp).testTag("connexions-entry"),
        verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Text(connexioCopy(lang, "open"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
        Text(connexioCopy(lang, "openHelp"), color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp)
    }
    if (open) ConnexionsSheet(conn, lang) { open = false }
}

/** Targeta al fil: la feina espera que la persona connecti un compte (waiting_connection). */
@Composable
internal fun ConnexioWaitCard(conn: Conn, lang: String, a: GregalApi.WindAsk, accent: Color, onCancel: () -> Unit) {
    var open by remember(a.key) { mutableStateOf(false) }
    Column(
        Modifier.fillMaxWidth().clip(GregalShape.lg).background(Superficie).border(1.dp, accent.copy(alpha = .45f), GregalShape.lg)
            .padding(16.dp).testTag("connexio-wait-card"),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Icon(Icons.Rounded.Link, null, tint = accent, modifier = Modifier.size(22.dp))
            Column {
                Text(connexioCopy(lang, "waitTitle"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                Text(connexioCopy(lang, "waitSub"), color = Muted, fontSize = GregalSize.label)
            }
        }
        if (a.what.isNotBlank()) Text(a.what, color = Ink, fontSize = GregalSize.body, lineHeight = 20.sp)
        if (a.reason.isNotBlank()) Text(a.reason, color = Muted, fontSize = GregalSize.caption)
        ConnButton(connexioCopy(lang, "waitOpen"), primary = true, modifier = Modifier.fillMaxWidth().testTag("connexio-wait-open")) { open = true }
        ConnButton(connexioCopy(lang, "cancel"), primary = false, modifier = Modifier.fillMaxWidth().testTag("connexio-wait-cancel"), onClick = onCancel)
    }
    if (open) ConnexionsSheet(conn, lang) { open = false }
}
