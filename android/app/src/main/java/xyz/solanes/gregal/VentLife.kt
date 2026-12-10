package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.geometry.Offset
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.sin
import kotlin.random.Random

/**
 * Vida: el que fa que un vent sembli viu entre humor i humor (2026-12).
 * Parpelleja a estones desiguals, i de vegades dos cops seguits. Mira cap a
 * qualsevol banda amb un cop d'ulls ràpid. Mentre escrius, mira el camp, i
 * quan et llegeix una resposta mou la boca amb les paraules. Tot surt d'una
 * llavor: el mateix vent sempre viu igual, i els vents d'una llista no
 * parpellegen alhora. Són funcions pures, perquè les proves les puguin llegir.
 */
internal const val VentLifeLoopMs = 60_000

/** Quant dura un parpelleig: 70 ms per tancar i 100 per obrir. */
internal const val VentBlinkMs = 170

/** Entre l'un i el segon d'un parpelleig doble. */
internal const val VentDoubleBlinkMs = 260

private fun smoothstep(x: Float): Float { val c = x.coerceIn(0f, 1f); return c * c * (3f - 2f * c) }

/** Quan comença cada parpelleig (ms dins del bucle de 60 s): cada 2,2–6,5 s, i un de cada cinc o sis, doble. */
internal fun windLifeBlinks(seed: Int): List<Int> {
    val rnd = Random(seed)
    val out = mutableListOf<Int>()
    var t = 600 + rnd.nextInt(1800)
    while (t < VentLifeLoopMs - 600) {
        out += t
        if (rnd.nextFloat() < .18f) out += t + VentDoubleBlinkMs
        t = out.last() + 2200 + rnd.nextInt(4300)
    }
    return out
}

/** Que obert és l'ull (1 obert, 0,05 tancat) a [ms] del bucle. */
internal fun windLidAt(ms: Int, blinks: List<Int>): Float {
    val b = blinks.lastOrNull { it <= ms } ?: return 1f
    val d = ms - b
    return when {
        d >= VentBlinkMs -> 1f
        d < 70 -> 1f - .95f * smoothstep(d / 70f)
        else -> .05f + .95f * smoothstep((d - 70) / 100f)
    }
}

/** Una mirada: quan comença, quant s'hi queda i cap on (x a la dreta, y avall, llargada fins a 1). */
internal data class VentGlance(val at: Int, val hold: Int, val dir: Offset)

/** Les direccions d'una mirada: als costats, amunt en diagonal, avall en diagonal i amunt. */
private val windGlanceDirs = listOf(Offset(-1f, 0f), Offset(1f, 0f), Offset(-.75f, -.65f), Offset(.75f, -.65f),
    Offset(-.6f, .6f), Offset(.6f, .6f), Offset(0f, -1f))

/** Quant triga el cop d'ulls d'anar i de tornar: ràpid, com uns ulls de debò. */
internal const val VentSaccadeMs = 90

/** Les mirades del bucle de 60 s: cada 4–10 s, de 0,7 a 1,6 s cadascuna. */
internal fun windLifeGlances(seed: Int): List<VentGlance> {
    val rnd = Random(seed xor 0x6a1ce)
    val out = mutableListOf<VentGlance>()
    var t = 2500 + rnd.nextInt(3000)
    while (t < VentLifeLoopMs - 2500) {
        val hold = 700 + rnd.nextInt(900)
        out += VentGlance(t, hold, windGlanceDirs[rnd.nextInt(windGlanceDirs.size)])
        t += hold + 2 * VentSaccadeMs + 3500 + rnd.nextInt(6000)
    }
    return out
}

/** Cap on miren els ulls a [ms] del bucle: zero davant, la direcció de la mirada mentre dura. */
internal fun windLifeGazeAt(ms: Int, glances: List<VentGlance>): Offset {
    val g = glances.lastOrNull { it.at <= ms } ?: return Offset.Zero
    val d = ms - g.at
    val k = when {
        d < VentSaccadeMs -> smoothstep(d / VentSaccadeMs.toFloat())
        d < VentSaccadeMs + g.hold -> 1f
        d < 2 * VentSaccadeMs + g.hold -> 1f - smoothstep((d - VentSaccadeMs - g.hold) / VentSaccadeMs.toFloat())
        else -> return Offset.Zero
    }
    return g.dir * k
}

/** Cap on mirar per veure un punt a ([dx], [dy]) de la cara: davant si és a menys de [near], si no la direcció, de llargada 1. */
internal fun windGazeToward(dx: Float, dy: Float, near: Float): Offset {
    val d = hypot(dx, dy)
    return if (d < near || d == 0f) Offset.Zero else Offset(dx / d, dy / d)
}

/** El fotograma del full «look» (3 files amunt, al nivell i avall; 3 columnes esquerra, davant i dreta) cap a [dir]; null si és davant. */
internal fun windLookFrameOf(dir: Offset): Int? {
    if (hypot(dir.x, dir.y) < .5f) return null
    fun step(v: Float) = when { v < -.35f -> 0; v > .35f -> 2; else -> 1 }
    return 3 * step(dir.y) + step(dir.x)
}

/**
 * On ha de mirar el vent mentre escrius: el mig del camp, a l'arrel. El
 * compositor el posa a cada tecla i el treu en deixar d'escriure.
 */
internal val windAttention = mutableStateOf<Offset?>(null)

/** Quant (ms) continua mirant el camp després de l'última tecla. */
internal const val VentAttentionMs = 2500L

/*
 * L'argila en repòs (idle, 24 fotogrames a 12 fps, tools/characters/build.py):
 * els fotogrames 5–13 miren de reüll i el 18–20 parpellegen, a cada volta de
 * 2 s i igual a tots els vents. Era un metrònom. Ara cada volta decideix
 * si parpelleja i si mira: el que no toca es canvia per un fotograma de la
 * mateixa respiració (el seu bucle és un sinus, simètric al voltant del 6 i
 * del 18), i la respiració segueix sense salt.
 */
private val idleNoGlance = mapOf(5 to 4, 6 to 4, 7 to 4, 8 to 4, 9 to 3, 10 to 2, 11 to 1, 12 to 0, 13 to 23)
private val idleNoBlink = mapOf(18 to 17, 19 to 17, 20 to 16)

/** Els fotogrames del full de repòs que tanquen els ulls. */
internal val windIdleBlinkFrames = 18..20

/** Els fotogrames del full de repòs que miren de reüll. */
internal val windIdleGlanceFrames = 5..13

private fun idleRoll(seed: Int, cycle: Int): Pair<Boolean, Boolean> {
    val r = Random(seed * 7919 + cycle)
    return (r.nextFloat() < .45f) to (r.nextInt(8) == 0)
}

/** Si la volta [cycle] parpelleja i si mira de reüll (mai dues voltes seguides). */
internal fun windIdleCycle(seed: Int, cycle: Int): Pair<Boolean, Boolean> {
    val (blink, glance) = idleRoll(seed, cycle)
    return blink to (glance && !idleRoll(seed, cycle - 1).second)
}

/** El fotograma del full de repòs que es veu al fotograma [n] des que ha començat (sense mòdul). */
internal fun windIdleFrame(n: Int, seed: Int, frames: Int = 24): Int {
    val i = n % frames
    if (frames != 24) return i
    val (blink, glance) = windIdleCycle(seed, n / frames)
    if (!glance) idleNoGlance[i]?.let { return it }
    if (!blink) idleNoBlink[i]?.let { return it }
    return i
}

/**
 * Que oberta és la boca (0..1) quan llegeix en veu alta: cada paraula que
 * el motor anuncia ([sinceWord] ms enrere) l'obre dues vegades i s'apaga,
 * i entre paraules queda tancada. Si el motor encara no n'ha anunciat cap
 * (n'hi ha que no ho fan), un parlar regular de 5 síl·labes per segon a
 * partir de [t] ms.
 */
internal fun windMouthOpen(speaking: Boolean, sinceWord: Long?, t: Long): Float {
    if (!speaking) return 0f
    if (sinceWord != null) {
        if (sinceWord >= 360) return 0f
        return abs(sin(PI.toFloat() * sinceWord / 180f)) * (1f - sinceWord / 480f)
    }
    return .15f + .55f * abs(sin(PI.toFloat() * (t % 1000) / 200f))
}
