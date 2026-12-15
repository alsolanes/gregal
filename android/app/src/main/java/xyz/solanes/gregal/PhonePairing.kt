package xyz.solanes.gregal

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.security.SecureRandom
import java.util.concurrent.TimeUnit

// Never accept a hostname, arbitrary endpoint or saved server key from a link.
// The phone generates the number independently of the QR.
internal class PhonePairLink private constructor(val host: String, val port: String, private val ticket: String) {
    companion object {
        private val link = Regex("""gregal://pair/([0-9.]{7,15})/([1-9][0-9]{0,4})#([0-9a-f]{48})""")
        fun parse(raw: String): PhonePairLink? {
            val (host, port, ticket) = link.matchEntire(raw)?.destructured ?: return null
            val parts = host.split('.').map { part ->
                val n = part.toIntOrNull() ?: return null
                if (n !in 0..255 || n.toString() != part) return null
                n
            }
            if (parts.size != 4 || port.toInt() > 65535) return null
            val privateNetwork = when (parts[0]) {
                10 -> true
                172 -> parts[1] in 16..31
                192 -> parts[1] == 168
                else -> false
            }
            return if (privateNetwork) PhonePairLink(host, port, ticket) else null
        }
    }

    suspend fun exchange(number: String): String = withContext(Dispatchers.IO) {
        val body = JSONObject().put("ticket", ticket).put("number", number)
        val request = Request.Builder().url("http://$host:$port/phone-pair")
            .post(body.toString().toRequestBody("application/json".toMediaType())).build()
        // The normal server client may retry on a different network. A pairing
        // request must go only to the exact address shown to the user.
        val client = OkHttpClient.Builder().proxy(java.net.Proxy.NO_PROXY)
            .followRedirects(false).retryOnConnectionFailure(false)
            .connectTimeout(6, TimeUnit.SECONDS).callTimeout(65, TimeUnit.SECONDS)
            .readTimeout(62, TimeUnit.SECONDS).build()
        client.newCall(request).execute().use { response ->
            check(response.isSuccessful)
            JSONObject(response.body.string()).getString("token").also { check(it.isNotBlank()) }
        }
    }
}

@Composable
internal fun PhonePairingScreen(vm: GregalViewModel, lang: String, link: PhonePairLink) {
    val ca = lang == "ca"
    var number by remember(link) { mutableStateOf("") }
    var failed by remember(link) { mutableStateOf(false) }
    val cancel = { vm.offerPhonePairing(null) }
    BackHandler(onBack = cancel)
    LaunchedEffect(link, number) {
        if (number.isEmpty()) return@LaunchedEffect
        try {
            vm.finishPhonePairing(link, link.exchange(number))
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            failed = true
        }
    }
    SetupPage {
        GregalMark(80.dp, alive = windMotionEnabled())
        Text(if (ca) "Connecta el PC" else "Connect your PC", style = GregalType.heading, color = Ink)
        Text("${link.host}:${link.port}", color = Sea)
        if (failed) {
            Text(if (ca) "No s’ha pogut connectar. Comprova la Wi-Fi i genera un altre QR al PC."
                else "Could not connect. Check your Wi-Fi and generate a new QR on your PC.",
                textAlign = TextAlign.Center, color = Ink)
        } else if (number.isEmpty()) {
            Text(if (ca) "Continua només si el QR és del teu PC i ets en una Wi-Fi de confiança. La connexió HTTP no està xifrada."
                else "Continue only if this QR came from your PC on a trusted network. HTTP is not encrypted.",
                color = Muted, textAlign = TextAlign.Center)
            Button(onClick = { number = (100000 + SecureRandom().nextInt(900000)).toString() },
                modifier = Modifier.fillMaxWidth()) { Text(if (ca) "Continua" else "Continue") }
        } else {
            Text(number, fontSize = 38.sp, letterSpacing = 5.sp, color = Ink)
            Text(if (ca) "Confirma al PC que els dos números coincideixen."
                else "Confirm on your PC that both numbers match.", color = Muted, textAlign = TextAlign.Center)
        }
        TextButton(onClick = cancel) { Text(if (ca) "Tanca" else "Close") }
    }
}
