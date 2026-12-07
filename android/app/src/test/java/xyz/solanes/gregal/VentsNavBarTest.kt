package xyz.solanes.gregal

import org.junit.Test
import org.junit.Assert.assertEquals

class VentsNavBarTest {
    @Test fun directoryIsWinds() = assertEquals(NavTab.Winds, navTabFor(manage = true, exploreOpen = false, tab = "home"))
    @Test fun exploreAndSideTabsAreMore() {
        assertEquals(NavTab.More, navTabFor(false, true, "home"))
        assertEquals(NavTab.More, navTabFor(false, false, "today"))
    }
    @Test fun plainHomeIsHome() = assertEquals(NavTab.Home, navTabFor(false, false, "home"))
}
