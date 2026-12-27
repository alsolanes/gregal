package xyz.solanes.gregal

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Upload
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

/**
 * La Maleta: fitxers que l'usuari s'envia a si mateix pel servidor Gregal
 * (un APK, un document…) sense cap servei extern. Es poden obrir o instal·lar
 * des d'aquí i esborrar del servidor.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun MaletaSheet(vm: GregalViewModel, lang: String, onClose: () -> Unit) {
    val en = lang == "en"
    val files by vm.maleta.collectAsState()
    val busy by vm.maletaBusy.collectAsState()
    val error by vm.maletaError.collectAsState()
    val ctx = LocalContext.current
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) vm.uploadMaleta(ctx, uri)
    }
    ModalBottomSheet(onDismissRequest = onClose, containerColor = Superficie) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp).padding(bottom = 28.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Rounded.Upload, null, tint = Sea)
                Text(
                    if (en) "Send me a file" else "Enviar-me un fitxer",
                    color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.padding(start = 10.dp),
                )
                Spacer(Modifier.weight(1f))
                IconButton(onClick = onClose) { Icon(Icons.Rounded.Close, if (en) "Close" else "Tanca", tint = Muted) }
            }
            Text(
                if (en) "It stays on your Gregal server. No external services."
                else "Es queda al teu servidor Gregal. Cap servei extern.",
                color = Muted, fontSize = GregalSize.small,
                modifier = Modifier.padding(top = 2.dp),
            )
            OutlinedButton(
                onClick = { picker.launch(arrayOf("*/*")) },
                modifier = Modifier.padding(top = 14.dp),
            ) {
                Icon(Icons.Rounded.Upload, null, tint = Sea, modifier = Modifier.width(18.dp))
                Text(if (en) "Choose a file…" else "Tria un fitxer…", modifier = Modifier.padding(start = 8.dp))
            }
            if (busy) {
                LinearProgressIndicator(Modifier.fillMaxWidth().padding(top = 12.dp), color = Sea)
            }
            if (error != null) {
                Text(error!!, color = Muted, fontSize = GregalSize.small, modifier = Modifier.padding(top = 10.dp))
            }
            if (files.isEmpty() && !busy) {
                Text(
                    if (en) "Nothing here yet. Send yourself an APK or a document."
                    else "Encara no hi ha res. Envia't un APK o un document.",
                    color = Muted, fontSize = GregalSize.body,
                    modifier = Modifier.padding(top = 18.dp),
                )
            } else {
                LazyColumn(Modifier.fillMaxWidth().heightIn(max = 420.dp).padding(top = 10.dp)) {
                    items(files, key = { it.id }) { f ->
                        var deleting by remember { mutableStateOf(false) }
                        if (deleting) ConfirmDelete(if (en) "en" else "ca", f.name, { deleting = false }) { vm.deleteMaleta(f) }
                        Row(
                            Modifier.fillMaxWidth().clip(GregalShape.md).clickable { vm.openMaletaFile(f) }
                                .padding(vertical = 10.dp, horizontal = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Icon(Icons.Rounded.Description, null, tint = Sea)
                            Column(Modifier.weight(1f).padding(start = 10.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                                Text(f.name, color = Ink, fontSize = GregalSize.body, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(
                                    midaLlegible(f.size) + " · " + hora(f.at),
                                    color = Muted, fontSize = GregalSize.caption,
                                )
                            }
                            IconButton(onClick = { deleting = true }) {
                                Icon(Icons.Rounded.Delete, if (en) "Delete" else "Esborra", tint = Muted)
                            }
                        }
                    }
                }
            }
        }
    }
}

/** Data curta per a la llista. */
private fun hora(at: Long): String =
    SimpleDateFormat("dd/MM HH:mm", Locale.getDefault()).format(Date(at))
