package web

import (
	"io"
	"net/http"
	"net/http/httptest"
)

// reqLocal és httptest.NewRequest amb el Host d'aquesta màquina, que és el
// que envia un client de debò a un Gregal sense clau. httptest hi posa
// «example.com», i la guarda d'origen només respon als noms propis quan no hi
// ha ni token ni usuaris (vegeu origin_guard.go).
func reqLocal(method, target string, body io.Reader) *http.Request {
	r := httptest.NewRequest(method, target, body)
	r.Host = "127.0.0.1:8097"
	return r
}
