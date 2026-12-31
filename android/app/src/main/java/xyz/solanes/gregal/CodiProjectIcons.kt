package xyz.solanes.gregal

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Demana una icona de projecte una sola vegada; si no n'hi ha, queda la carpeta. */
internal fun GregalViewModel.loadProjectIcon(path: String) {
    val key = path.trim()
    if (key.isEmpty() || !projectIconsTried.add(key)) return
    val source = conn.value
    val epoch = companionEpoch
    viewModelScope.launch {
        val bytes = withContext(Dispatchers.IO) { source.api().projectIcon(key) } ?: return@launch
        if (!isCompanionOrigin(source, epoch)) return@launch
        val bmp = withContext(Dispatchers.Default) {
            BitmapFactory.decodeByteArray(bytes, 0, bytes.size)?.asImageBitmap()
        } ?: return@launch
        _projectIcons.value = _projectIcons.value + (key to bmp)
    }
}

/** La icona real del projecte si ja s'ha baixat; si no, la carpeta de sempre. */
@Composable
internal fun ProjectIconBadge(path: String, open: Boolean, icons: Map<String, ImageBitmap>,
                              tint: Color, size: Dp = 22.dp) {
    val icon = icons[path.trim()]
    if (icon != null) {
        Image(icon, contentDescription = null, contentScale = ContentScale.Crop,
            modifier = Modifier.size(size).clip(RoundedCornerShape(size / 5)).testTag("project-icon"))
    } else {
        Icon(if (open) Icons.Rounded.FolderOpen else Icons.Rounded.Folder, null, tint = tint,
            modifier = Modifier.size(size))
    }
}
