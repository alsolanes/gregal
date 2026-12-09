package web

import (
	"bytes"

	"encoding/json"
	"fmt"

	"image"

	"image/jpeg"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// El perfil és de la persona: cada compte té el seu, sense límit de comptes, i
// ningú (ni un administrador) en pot llegir o escriure el d'un altre.

type profileBody struct {
	Prefs map[string]struct {
		V *string `json:"v"`
		T int64   `json:"t"`
	} `json:"prefs"`
	Keys []string `json:"keys"`
}

func profileCall(t *testing.T, s *Server, token, method, body string) (int, profileBody) {
	t.Helper()
	req := httptest.NewRequest(method, "/api/profile", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	var out profileBody
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestProfileIsPerPersonForManyAccounts(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_ACCOUNTS_DIR", t.TempDir()+"/accounts")
	h := testHubWithUsers(t)
	s := h.def
	s.SetToken("admin-secret")

	// Cinc persones: el perfil de cadascuna és seu.
	tokens := map[string]string{}
	for i := 0; i < 5; i++ {
		name := fmt.Sprintf("persona%d", i)
		if w := accountsPost(t, s, `{"name":"`+name+`","password":"12345678"}`); w.Code != 200 {
			t.Fatalf("create %s: %d", name, w.Code)
		}
		tok, _, err := s.users.Login(name, "12345678")
		if err != nil {
			t.Fatal(err)
		}
		tokens[name] = tok
	}
	for name, tok := range tokens {
		body := fmt.Sprintf(`{"prefs":{"gregal_tema":{"v":"tema-%s","t":1000},"gregal_idioma":{"v":"ca","t":1000}}}`, name)
		if code, _ := profileCall(t, s, tok, http.MethodPost, body); code != 200 {
			t.Fatalf("%s desa: %d", name, code)
		}
	}
	for name, tok := range tokens {
		code, p := profileCall(t, s, tok, http.MethodGet, "")
		if code != 200 {
			t.Fatalf("%s llegeix: %d", name, code)
		}
		got := p.Prefs["gregal_tema"].V
		if got == nil || *got != "tema-"+name {
			t.Fatalf("%s ha vist el perfil d'un altre: %v", name, got)
		}
		if len(p.Keys) == 0 {
			t.Fatal("la pàgina necessita la llista de claus")
		}
	}
	// L'administrador (clau de servidor) no veu el perfil de cap compte: té el seu.
	if _, p := profileCall(t, s, "admin-secret", http.MethodGet, ""); len(p.Prefs) != 0 {
		t.Fatalf("l'administrador no ha de veure perfils d'altres: %v", p.Prefs)
	}
}

func TestProfileNeverCarriesSecretsOrDeviceState(t *testing.T) {
	for _, k := range []string{"gregal_token", "gregal_session", "gregal_draft_sessions", "gregal_resumed_conversations",
		"gregal_agent_browser_width", "gregal_preview_width", "gregal_side"} {
		if profileKeys[k] {
			t.Fatalf("%s no ha de viatjar amb el perfil", k)
		}
	}
}

func photoCall(t *testing.T, s *Server, token, method string, body []byte, want int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/api/profile/photo", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s /api/profile/photo: %d %s, vol %d", method, w.Code, w.Body.String(), want)
	}
	return w
}

func mePhoto(t *testing.T, s *Server, token string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	var me struct {
		Photo string `json:"photo"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
		t.Fatalf("/api/me: %d %s", w.Code, w.Body.String())
	}
	return me.Photo
}

func TestProfilePhotoIsPerAccountSquareAndRemovable(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_ACCOUNTS_DIR", t.TempDir()+"/accounts")
	h := testHubWithUsers(t)
	s := h.def
	s.SetToken("admin-secret")
	tokens := map[string]string{}
	for _, name := range []string{"anna", "biel"} {
		if w := accountsPost(t, s, `{"name":"`+name+`","password":"12345678"}`); w.Code != 200 {
			t.Fatalf("create %s: %d", name, w.Code)
		}
		tok, _, err := s.users.Login(name, "12345678")
		if err != nil {
			t.Fatal(err)
		}
		tokens[name] = tok
	}

	// Una foto apaïsada de 600×300: el servidor en fa un quadrat de 256.
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, image.NewRGBA(image.Rect(0, 0, 600, 300)), nil); err != nil {
		t.Fatal(err)
	}
	w := photoCall(t, s, tokens["anna"], http.MethodPost, raw.Bytes(), 200)
	var up struct {
		Photo string `json:"photo"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &up); err != nil || !strings.HasPrefix(up.Photo, "/api/profile/photo?v=") {
		t.Fatalf("resposta: %s", w.Body.String())
	}
	// Un altre navegador de l'Anna la veu: /api/me en dona l'adreça.
	if got := mePhoto(t, s, tokens["anna"]); got != up.Photo {
		t.Fatalf("/api/me photo = %q, vol %q", got, up.Photo)
	}

	w = photoCall(t, s, tokens["anna"], http.MethodGet, nil, 200)
	img, _, err := image.Decode(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 256 || b.Dy() != 256 {
		t.Fatalf("mida %v, vol 256×256", b)
	}

	// La foto de l'Anna no és d'en Biel.
	photoCall(t, s, tokens["biel"], http.MethodGet, nil, 404)
	if got := mePhoto(t, s, tokens["biel"]); got != "" {
		t.Fatalf("en Biel no té foto: %q", got)
	}

	// Ni un fitxer que no és una imatge ni un de més de 5 MB; la foto que hi
	// havia es queda.
	photoCall(t, s, tokens["anna"], http.MethodPost, []byte("no soc una foto"), 400)
	big := append(append([]byte{}, raw.Bytes()...), make([]byte, profilePhotoMaxBytes)...)
	photoCall(t, s, tokens["anna"], http.MethodPost, big, 400)
	photoCall(t, s, tokens["anna"], http.MethodGet, nil, 200)

	photoCall(t, s, tokens["anna"], http.MethodDelete, nil, 200)
	photoCall(t, s, tokens["anna"], http.MethodGet, nil, 404)
	if got := mePhoto(t, s, tokens["anna"]); got != "" {
		t.Fatalf("/api/me encara en dona: %q", got)
	}
}

// Les preferències de l'app viatgen amb el compte: un mòbil nou les recupera,
// i en una mateixa clau guanya l'últim canvi (updatedAt diu quin és).
func TestProfileCarriesAppPreferencesLastWriteWins(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_ACCOUNTS_DIR", t.TempDir()+"/accounts")
	h := testHubWithUsers(t)
	s := h.def
	s.SetToken("admin-secret")
	if w := accountsPost(t, s, `{"name":"carla","password":"12345678"}`); w.Code != 200 {
		t.Fatalf("create: %d", w.Code)
	}
	tok, _, err := s.users.Login("carla", "12345678")
	if err != nil {
		t.Fatal(err)
	}
	perWind := `{` + strings.Repeat(`"vent-amb-un-nom-llarg":"marea",`, 30) + `"x":"alba"}`
	body, _ := json.Marshal(map[string]any{"prefs": map[string]any{
		"app_tema":           map[string]any{"v": "fosc", "t": 2000},
		"app_paleta":         map[string]any{"v": "posta", "t": 2000},
		"gregal_idioma":      map[string]any{"v": "en", "t": 2000},
		"app_xat_fons":       map[string]any{"v": "marea", "t": 2000},
		"app_xat_fons_vents": map[string]any{"v": perWind, "t": 2000},
		"host":               map[string]any{"v": "gregal.example.org", "t": 2000},
	}})
	if code, _ := profileCall(t, s, tok, http.MethodPost, string(body)); code != 200 {
		t.Fatalf("desa: %d", code)
	}
	// Un altre dispositiu amb un canvi més vell no trepitja; un de més nou sí.
	profileCall(t, s, tok, http.MethodPost, `{"prefs":{"app_tema":{"v":"clar","t":1000},"app_paleta":{"v":"nit","t":3000}}}`)
	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	var out struct {
		Prefs map[string]struct {
			V *string `json:"v"`
			T int64   `json:"t"`
		} `json:"prefs"`
		UpdatedAt int64 `json:"updatedAt"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	val := func(k string) string {
		if e, ok := out.Prefs[k]; ok && e.V != nil {
			return *e.V
		}
		return ""
	}
	if val("app_tema") != "fosc" || val("app_paleta") != "nit" || val("gregal_idioma") != "en" || val("app_xat_fons") != "marea" {
		t.Fatalf("última escriptura: %+v", out.Prefs)
	}
	if val("app_xat_fons_vents") != perWind {
		t.Fatalf("el fons de cada vent (%d caràcters) s'ha de desar", len(perWind))
	}
	if _, ok := out.Prefs["host"]; ok {
		t.Fatal("el servidor triat no és una preferència del compte")
	}
	if out.UpdatedAt != 3000 {
		t.Fatalf("updatedAt = %d, vol 3000", out.UpdatedAt)
	}
}
