package xyz.solanes.gregal

import android.util.Log
import org.junit.Assert.assertEquals
import org.junit.Test

class MessagePerfTest {
    @Test fun longReply() {
        val source = buildString {
            repeat(100) {
                append("## Resposta $it\n\nUna línia normal amb text i accents.\n")
                append("Una segona línia amb **èmfasi** i `codi`.\n\n```go\nfmt.Println($it)\n```\n")
            }
        }
        val expected = splitMd(source)
        assertEquals(100, expected.count { it is Seg.Block })
        repeat(5) { assertEquals(expected, splitMd(source)) }
        val timings = LongArray(11) {
            val start = System.nanoTime()
            val result = splitMd(source)
            val elapsed = System.nanoTime() - start
            assertEquals(expected, result)
            elapsed
        }
        Log.i("GregalPerf", "md_ns=${timings.sorted()[5]} hash=${expected.hashCode()} samples=${timings.joinToString()}")
    }
}
