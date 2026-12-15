package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Test

class ModeNavigationTest {
    @Test fun alternatingKeepsBothLocalNavigationPathsUntilServerChange() {
        val history = AreaHistory()
        val work = Screen.Feina to listOf(Screen.Company)
        val code = Screen.Sessions to listOf(Screen.Company, Screen.Feina, Screen.Chat)
        var route = history.switch(code.first, code.second, AppArea.Vents)
        repeat(30) {
            assertEquals(work, route)
            route = history.switch(route.first, route.second, AppArea.Code)
            assertEquals(code, route)
            route = history.switch(route.first, route.second, AppArea.Vents)
        }
        history.clear()
        assertEquals(Screen.Chat to listOf(Screen.Company, Screen.Feina),
            history.switch(route.first, route.second, AppArea.Code))
        assertEquals(Screen.Chat to listOf(Screen.Company),
            areaRoute(Screen.Company, emptyList(), AppArea.Code, listOf(Screen.Prefs, Screen.Carpeta)))
    }

    @Test fun changingAreaDoesNotCreateBackLoopsOrLoseThePreviousWorkScreen() {
        var route = Screen.Feina to listOf(Screen.Company)
        repeat(30) {
            route = areaRoute(route.first, route.second, AppArea.Code)
            assertEquals(Screen.Chat to listOf(Screen.Company, Screen.Feina), route)
            assertEquals(route, areaRoute(route.first, route.second, AppArea.Code))
            route = areaRoute(route.first, route.second, AppArea.Vents)
            assertEquals(Screen.Feina to listOf(Screen.Company), route)
        }
        assertEquals(Screen.Work to emptyList<Screen>(), areaRoute(Screen.Company, listOf(Screen.Work), AppArea.Code))
        assertEquals(AppArea.Code, currentArea(Screen.Settings, listOf(Screen.Company, Screen.Chat, Screen.Prefs)))
        assertEquals(AppArea.Vents, currentArea(Screen.Webs, listOf(Screen.Chat)))
        assertEquals(1, areaShift(Screen.Company, Screen.Chat))
        assertEquals(-1, areaShift(Screen.Chat, Screen.Feina))
        assertEquals(0, areaShift(Screen.Chat, Screen.Sessions))
        assertEquals(0, areaShift(Screen.Settings, Screen.Company))
    }

    @Test fun switchesBackToLastScreenInEachArea() {
        assertEquals(Screen.Ventet, modeDestination(AppArea.Vents, Screen.Ventet, Screen.Carpeta))
        assertEquals(Screen.Carpeta, modeDestination(AppArea.Code, Screen.Ventet, Screen.Carpeta))
    }

    @Test fun invalidRememberedScreenFallsBackToAreaHome() {
        assertEquals(Screen.Company, modeDestination(AppArea.Vents, Screen.Chat, Screen.Carpeta))
        assertEquals(Screen.Work, modeDestination(AppArea.Code, Screen.Company, Screen.Work))
        assertEquals(Screen.Company, parseRememberedScreen("Prefs", AppArea.Vents, Screen.Company))
        assertEquals(Screen.Chat, parseRememberedScreen("Unknown", AppArea.Code, Screen.Chat))
    }

    @Test fun auxiliaryScreensDoNotReplaceTheRememberedArea() {
        assertEquals(null, Screen.Prefs.appArea())
        assertEquals(AppArea.Vents, activeAppArea(Screen.Prefs, true))
        assertEquals(AppArea.Code, activeAppArea(Screen.Prefs, false))
        assertEquals(AppArea.Code, activeAppArea(Screen.Work, true))
        assertEquals(AppArea.Vents, activeAppArea(Screen.Company, false))
    }
}
