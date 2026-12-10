package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/** 139: el vent del xat canvia d'estat suau, sense reiniciar-se a cada eina. */
class WindSmoothTest {
    @Test fun aWorkMoodHoldsWhileToolsSwitchQuickly() {
        val hold = WindMoodHold(WindMood.IDLE, 0L)
        assertEquals(WindMood.SEARCHING, hold.at(0L, WindMood.SEARCHING))
        // Una altra eina abans de 1,2 s: continua l'animació que anava.
        assertEquals(WindMood.SEARCHING, hold.at(300L, WindMood.READING))
        assertEquals(900L, hold.waitFor(300L))
        // Torna a la de abans dins el marge: res pendent.
        assertEquals(WindMood.SEARCHING, hold.at(600L, WindMood.SEARCHING))
        assertEquals(0L, hold.waitFor(600L))
        assertEquals(WindMood.SEARCHING, hold.at(900L, WindMood.WRITING))
        assertEquals(WindMood.SEARCHING, hold.at(1199L, WindMood.WRITING))
        assertEquals(WindMood.WRITING, hold.at(1200L, WindMood.WRITING))
        // L'estat nou també es manté.
        assertEquals(WindMood.WRITING, hold.at(1500L, WindMood.DONE))
        assertEquals(WindMood.DONE, hold.at(2400L, WindMood.DONE))
        // Fora de la feina canvia de seguida.
        assertEquals(WindMood.WAITING, hold.at(2450L, WindMood.WAITING))
    }
}
