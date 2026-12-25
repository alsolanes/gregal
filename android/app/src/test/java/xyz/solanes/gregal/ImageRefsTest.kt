package xyz.solanes.gregal

import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** La foto adjunta no es veu com a text al camp, però s'envia igual. */
class ImageRefsTest {
    private val ref = "![foto.jpg](gregal-image:ab12) @uploads/foto.jpg "

    @Test fun theFieldShowsOnlyWhatYouType() {
        val t = ref + "què hi veus?"
        val shown = ImageRefs.hide.filter(AnnotatedString(t))
        assertEquals("què hi veus?", shown.text.text)
        assertEquals(0, shown.offsetMapping.originalToTransformed(3))
        assertEquals(t.length, shown.offsetMapping.transformedToOriginal("què hi veus?".length))
        assertEquals(listOf("ab12"), ImageRefs.leading(t).second.map { it.first })
    }

    @Test fun theChatNeverShowsThePath() {
        assertEquals("què hi veus?", stripMarkdownImages(ref + "què hi veus?"))
        assertEquals("", stripMarkdownImages(ref.trim()))
        assertEquals("mira això", inboxPreview("mira " + ref + "això"))
        assertEquals("📷", inboxPreview(ref))
        // Una menció que escrius tu es queda.
        assertEquals("obre @uploads/a.txt", stripMarkdownImages("obre @uploads/a.txt"))
    }

    @Test fun editsCannotBreakTheHiddenReference() {
        val old = TextFieldValue(ref + "hola", TextRange(ref.length))
        // Un retrocés al principi del text visible esborraria l'espai amagat.
        val back = TextFieldValue(ref.dropLast(1) + "hola", TextRange(ref.length - 1))
        assertEquals(old, ImageRefs.guard(old, back))
        val typed = ImageRefs.guard(old, TextFieldValue(ref + "hola!", TextRange(0)))
        assertEquals(ref.length, typed.selection.start)
    }

    @Test fun onlyAPhotoGetsATrailingSpaceAndCanBeRemoved() {
        val bare = ref.trimEnd()
        assertTrue(ImageRefs.normalize(TextFieldValue(bare)).text.endsWith(" "))
        assertTrue(ImageRefs.visibleEmpty(bare))
        val (_, refs) = ImageRefs.leading(ref + "hola")
        val (_, s, e) = refs.single()
        assertEquals("hola", ImageRefs.remove(ref + "hola", s, e))
    }
}
