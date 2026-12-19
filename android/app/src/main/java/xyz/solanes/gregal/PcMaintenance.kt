package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal enum class MaintenanceKind { Package, Model, Other }

internal fun maintenanceRequest(kind: MaintenanceKind, task: String, en: Boolean): String {
    val target = task.trim()
    if (target.isBlank()) return ""
    val job = when (kind) {
        MaintenanceKind.Package -> if (en)
            "Update this package with its existing manager. Check the installed version before and after and test the affected application."
        else "Actualitza aquest paquet amb el gestor que ja el manté. Comprova la versió abans i després i prova l’aplicació afectada."
        MaintenanceKind.Model -> if (en)
            "Install this LLM on the existing inference service. Check the source, license, disk, RAM and GPU first. Preserve existing models and defaults. Verify the served model list and run an inference through the existing endpoint."
        else "Instal·la aquest model al servei d’inferència actual. Comprova abans origen, llicència, disc, RAM i GPU. Conserva els models i valors per defecte. Verifica la llista de models servits i fes una inferència pel punt d’accés habitual."
        MaintenanceKind.Other -> if (en) "Perform this PC maintenance task and verify the outcome."
            else "Fes aquest manteniment del PC i comprova el resultat."
    }
    val limits = if (en)
        "Inspect first. Make only necessary changes, preserve a rollback path and verify service health. Use system approval prompts for sensitive operations. Stop on denial or ambiguous target. Report actual checks, changes, failures and rollback steps."
    else "Inspecciona primer. Fes només els canvis necessaris, conserva una via per desfer-los i comprova els serveis. Fes servir les aprovacions del sistema per a operacions sensibles. Atura’t si es denega l’acció o el destí és ambigu. Detalla comprovacions reals, canvis, errors i com desfer-los."
    return "$job\n\n$target\n\n$limits"
}

@Composable
internal fun MaintenanceDialog(conn: Conn, lang: String, name: String, busy: Boolean,
    onDismiss: () -> Unit, onRun: (String) -> Unit) {
    val en = lang == "en"
    var kind by remember { mutableStateOf(MaintenanceKind.Package) }
    var task by remember(kind) { mutableStateOf("") }
    var powers by remember(conn) { mutableStateOf<Boolean?>(null) }
    var error by remember(conn) { mutableStateOf(false) }
    LaunchedEffect(conn) {
        try {
            powers = withContext(Dispatchers.IO) { conn.api().getServerPowers().enabled }
        } catch (e: CancellationException) { throw e }
        catch (_: Exception) { error = true }
    }
    val request = maintenanceRequest(kind, task, en)
    AlertDialog(onDismissRequest = onDismiss, title = { Text(if (en) "PC maintenance" else "Manteniment del PC") },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text("$name · ${conn.host}:${conn.port}")
                when {
                    error -> Text(if (en) "Cannot verify admin access." else "No puc verificar l’accés d’administrador.")
                    powers == null -> LinearProgressIndicator(Modifier.fillMaxWidth())
                    powers == false -> Text(if (en) "Enable Server powers in Preferences first."
                        else "Activa primer «Poders de servidor» a Preferències.")
                    busy -> Text(if (en) "Wait until the current task ends." else "Espera que acabi la feina actual.")
                    else -> {
                        val labels = if (en) listOf("Package", "LLM", "Other") else listOf("Paquet", "Model", "Altres")
                        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            MaintenanceKind.values().forEach { k ->
                                FilterChip(selected = k == kind, onClick = { kind = k }, label = { Text(labels[k.ordinal]) })
                            }
                        }
                        OutlinedTextField(task, { task = it }, modifier = Modifier.fillMaxWidth().testTag("maintenance-task"),
                            label = { Text(when (kind) {
                                MaintenanceKind.Package -> if (en) "Package to update" else "Paquet que vols actualitzar"
                                MaintenanceKind.Model -> if (en) "Model and service" else "Model i servei"
                                MaintenanceKind.Other -> if (en) "Task" else "Encàrrec"
                            }) }, maxLines = 4)
                        Text(if (en) "Authorize routine changes for this turn only. Sensitive actions and administrator access may need separate confirmation."
                            else "Autoritzes els canvis habituals només per a aquest torn. Les accions sensibles i els privilegis d’administrador poden requerir confirmació.")
                        if (request.isNotBlank()) Text(request, style = MaterialTheme.typography.bodySmall)
                    }
                }
            }
        },
        confirmButton = {
            Button(enabled = powers == true && !busy && request.isNotBlank(), onClick = { onRun(request) }) {
                Text(if (en) "Authorize task" else "Autoritza l’encàrrec")
            }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text(if (en) "Cancel" else "Cancel·la") } })
}
