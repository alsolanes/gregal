package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class WindContinuityTest {
    @Test fun maintenanceNamesTheTargetAndChecksTheRunningService() {
        assertEquals("", maintenanceRequest(MaintenanceKind.Package, "  ", false))
        val model = maintenanceRequest(MaintenanceKind.Model, "example:7b · Ollama", false)
        assertTrue(model.contains("example:7b · Ollama"))
        assertTrue(model.contains("inferència pel punt"))
        assertTrue(model.contains("desfer"))
        val pkg = maintenanceRequest(MaintenanceKind.Package, "example", true)
        assertTrue(pkg.contains("version before and after"))
        assertTrue(pkg.contains("Stop on denial"))
    }

    @Test fun stalePollAndRepeatedTapCannotResurrectAnApproval() {
        val gate = WindDecisionGate()
        val old = gate.poll()
        assertTrue(gate.begin("one"))
        assertFalse(gate.begin("one"))
        assertFalse(gate.current(old))
        val during = gate.poll()
        gate.finish("one", true)
        assertFalse(gate.current(during))
        assertFalse(gate.visible("one"))
        assertTrue(gate.begin("two"))
    }

    @Test fun failureAllowsRetryUnlessTheServerAlreadyConfirmed() {
        val gate = WindDecisionGate()
        assertTrue(gate.begin("one"))
        gate.finish("one", false)
        assertTrue(gate.begin("one"))
        gate.finish("one", true)
        gate.finish("one", false)
        assertFalse(gate.begin("one"))
        assertTrue(WindDecisionGate().begin("one"))
    }

    @Test fun twoThreadsOfOneWindNeverFallBackToTheSelectedThread() {
        val a = "company-xaloc-s123"
        val b = "company-xaloc-s456"
        assertEquals(b, noticeSession("xaloc", b, listOf(a)))
        assertNull(noticeSession("xaloc", "", listOf(a, b)))
        assertNull(noticeSession("xaloc", "company-ponent-s1", listOf(a)))
        assertNull(noticeSession("xaloc", "company-xaloc-s1/other", listOf(a)))
        assertEquals("company-xaloc", noticeSession("xaloc", "company-xaloc", listOf(b)))
    }
}
