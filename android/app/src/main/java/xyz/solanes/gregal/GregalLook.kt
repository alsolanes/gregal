package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.job
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import android.net.Uri
import androidx.compose.ui.graphics.ImageBitmap
import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

    internal fun GregalViewModel.setChatLook(v: ChatLook) {
        settings.setChatLook(v)
        lookChanged()
    }

    /** El fons d'un sol vent; buit torna al de tots els xats. */
    internal fun GregalViewModel.setWindWallpaper(windId: String, id: String) = setChatLook(ChatLooks.withWindWallpaper(_chatLook.value, windId, id))

    /**
     * Desa a l'app una foto de la galeria com a fons (la de tots amb [windId]
     * null, o la d'un vent) i la tria. La foto no surt del mòbil.
     */
    internal fun GregalViewModel.setWallpaperPhoto(uri: Uri, windId: String?) {
        viewModelScope.launch {
            val ok = withContext(Dispatchers.IO) {
                val bmp = decodePickedPhoto(appContext, uri) ?: return@withContext false
                val file = ChatLooks.photoFile(appContext.filesDir, windId)
                runCatching {
                    file.parentFile?.mkdirs()
                    val tmp = java.io.File(file.path + ".tmp")
                    tmp.outputStream().use { bmp.compress(android.graphics.Bitmap.CompressFormat.JPEG, 88, it) }
                    if (!tmp.renameTo(file)) { file.delete(); tmp.renameTo(file) }
                    file.exists()
                }.getOrDefault(false)
            }
            if (!ok) { notify(appText("app.prefs.userPhotoBad")); return@launch }
            _wallpaperStamp.value = System.currentTimeMillis()
            if (windId == null) setChatLook(_chatLook.value.copy(wallpaper = "photo"))
            else setWindWallpaper(windId, "photo")
        }
    }

    internal fun GregalViewModel.setWindAutonomous(windId: String, on: Boolean) =
        settings.setWindAutonomous(windId, on)

    /**
     * The person's choice, never replaced by the server's default language; it
     * travels with the account (gregal_idioma), where the newest choice wins.
     */
    internal fun GregalViewModel.setIdioma(v: String) {
        settings.setIdioma(v)
        lookChanged()
    }

    internal fun GregalViewModel.refreshSystemLanguage() = settings.refreshSystemLanguage()

    internal fun GregalViewModel.syncAgentLanguage() = settings.syncAgentLanguage()

