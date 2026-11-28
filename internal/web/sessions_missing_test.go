package web

import (
	"net/http"
	"net/http/httptest"

	"testing"
)

// TestForgetWorkspaceRefusesExistingFolder: oblidar només val per a carpetes
// que ja no hi són; una carpeta viva no es treu de la llista per error.
func TestForgetWorkspaceRefusesExistingFolder(t *testing.T) {
	s, _ := companionTestServer(t)
	rec := httptest.NewRecorder()
	s.handleWorkspaces(rec, httptest.NewRequest(http.MethodDelete, "/api/workspaces?path="+t.TempDir(), nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("volia 409, tinc %d", rec.Code)
	}
}
