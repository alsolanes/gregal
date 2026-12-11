package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** El diff que torna una edició, llegit per pintar-lo amb números. */
class CodiDiffTest {
    private val patch = "patch aplicat a C:\\demo\\calc.py (2 edicions)\n```diff\n 10|    return a * b\n 11|\n+13|def divideix(a, b):\n" +
        "+14|    return a / b\n…\n-21|    print(1)\n+22|    print(divideix(10, 4))\n…(3 more diff lines)\n```"

    @Test fun theEditDiffKeepsKindsAndLineNumbers() {
        val d = parseToolDiff(patch)!!
        assertEquals(DiffLine(' ', 10, "    return a * b"), d[0])
        assertEquals(DiffLine(' ', 11, ""), d[1])
        assertEquals(DiffLine('+', 13, "def divideix(a, b):"), d[2])
        assertEquals('…', d[4].kind)
        assertEquals(DiffLine('-', 21, "    print(1)"), d[5])
        assertEquals(DiffLine('…', null, "3 more diff lines"), d.last())
    }

    @Test fun windowsLineEndingsAreTheSame() {
        assertEquals(parseToolDiff(patch), parseToolDiff(patch.replace("\n", "\r\n")))
    }

    @Test fun outputWithoutADiffIsShownAsItIs() {
        assertNull(parseToolDiff("ERROR: old_string not found in calc.py"))
        // Un bloc de diff sense cap canvi no és cap diff.
        assertNull(parseToolDiff("```diff\n 1|a\n```"))
    }
}
