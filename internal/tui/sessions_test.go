package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

func desaSessio(t *testing.T, dir, nom, rol string, convo []llm.Message) {
	t.Helper()
	if _, err := session.SaveSession(dir, session.Session{Name: nom, Role: rol, Convo: convo}); err != nil {
		t.Fatal(err)
	}
}

// Reprendre restaura conversa i rol (si encara existeix al config).
func TestResumeRestauraRol(t *testing.T) {
	dir := t.TempDir()
	desaSessio(t, dir, "feta", "code", []llm.Message{{Role: "user", Content: "hola"}})
	m := modelDeBarra(t, 100)
	if m.role != "chat" {
		// modelDeBarra no fixa rol: sigui quin sigui, el resume el canvia.
	}
	m.role = "chat"
	m.resumeSessionDir(dir, "feta")
	if m.role != "code" {
		t.Fatalf("rol=%q, volia code", m.role)
	}
	if len(m.convo) != 1 || m.convo[0].Content != "hola" {
		t.Fatalf("conversa mal restaurada: %+v", m.convo)
	}
}

// Doble Enter antic desava l'usuari dos cops: en reprendre es veu un.
func TestResumeTreuDuplicats(t *testing.T) {
	dir := t.TempDir()
	desaSessio(t, dir, "dup", "chat", []llm.Message{
		{Role: "user", Content: "fes-ho"},
		{Role: "user", Content: "fes-ho"},
		{Role: "assistant", Content: "fet"},
		{Role: "assistant", Content: "fet"},
	})
	m := modelDeBarra(t, 100)
	m.resumeSessionDir(dir, "dup")
	if len(m.convo) != 2 {
		t.Fatalf("els duplicats seguits sobren: %+v", m.convo)
	}
}

// Sessió d'un altre directori: el TUI restaura el workspace abans de seguir.
func TestResumeAltreDirAvisa(t *testing.T) {
	dir := t.TempDir()
	workspace := t.TempDir()
	_, err := session.SaveSession(dir, session.Session{
		Name: "aliena", Role: "chat", Workspace: workspace,
		Convo: []llm.Message{{Role: "user", Content: "hola"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m := modelDeBarra(t, 100)
	m.resumeSessionDir(dir, "aliena")
	if m.cwd != workspace {
		t.Fatalf("cal restaurar el workspace: got=%q want=%q", m.cwd, workspace)
	}
	if tot := strings.Join(m.lines, "\n"); !strings.Contains(tot, "workspace restaurat") {
		t.Fatalf("cal informar del workspace restaurat:\n%s", tot)
	}
}

func TestResumeWorkspaceAbsentConservaLaConversa(t *testing.T) {
	dir := t.TempDir()
	_, err := session.SaveSession(dir, session.Session{
		Name: "trencada", Role: "chat", Workspace: filepath.Join(t.TempDir(), "ja-no-hi-es"),
		Convo: []llm.Message{{Role: "user", Content: "antiga"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	m := modelDeBarra(t, 100)
	m.convo = []llm.Message{{Role: "user", Content: "actual"}}
	m.sessionFile = "actual"
	m.resumeSessionDir(dir, "trencada")
	if len(m.convo) != 1 || m.convo[0].Content != "actual" || m.sessionFile != "actual" {
		t.Fatalf("una represa amb workspace absent ha canviat l'estat: convo=%+v file=%q", m.convo, m.sessionFile)
	}
}

// /resume N continua la N (1 = recent); nom encara funciona; número
// dolent avisa sense fer res.
func TestResumeNumeroINom(t *testing.T) {
	dir := t.TempDir()
	desaSessio(t, dir, "vella", "chat", []llm.Message{{Role: "user", Content: "primer"}})
	desaSessio(t, dir, "nova", "chat", []llm.Message{{Role: "user", Content: "segon"}})
	m := modelDeBarra(t, 100)
	m.resumeTriada(dir, "1")
	if len(m.convo) != 1 || m.convo[0].Content != "segon" {
		t.Fatalf("/resume 1 ha de ser la recent: %+v", m.convo)
	}
	m.resumeTriada(dir, "2")
	if len(m.convo) != 1 || m.convo[0].Content != "primer" {
		t.Fatalf("/resume 2 ha de ser l'anterior: %+v", m.convo)
	}
	m.resumeTriada(dir, "vella")
	if len(m.convo) != 1 || m.convo[0].Content != "primer" {
		t.Fatalf("per nom encara funciona: %+v", m.convo)
	}
	m.resumeTriada(dir, "9")
	if tot := strings.Join(m.lines, "\n"); !strings.Contains(tot, "cap sessió amb número") {
		t.Fatalf("número dolent ha d'avisar:\n%s", tot)
	}
}

// /pin actualitza la mateixa conversa i no crea una còpia nova.
func TestPinTogglePersisteixLaConversaActual(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	m := modelDeBarra(t, 100)
	m.cwd = t.TempDir()
	m.convo = []llm.Message{{Role: "user", Content: "fixa'm"}}

	mod, _ := m.runCommand("/pin")
	m = mod.(Model)
	if !m.pinned || m.sessionFile == "" {
		t.Fatalf("/pin no ha activat l'estat: pinned=%v file=%q", m.pinned, m.sessionFile)
	}
	s, err := session.Load(session.DefaultDir(), m.sessionFile)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Pinned || len(s.Convo) != 1 {
		t.Fatalf("persistència de pin incorrecta: %+v", s)
	}

	mod, _ = m.runCommand("/pin")
	m = mod.(Model)
	s, err = session.Load(session.DefaultDir(), m.sessionFile)
	if err != nil {
		t.Fatal(err)
	}
	if m.pinned || s.Pinned {
		t.Fatalf("/pin no ha desfixat: model=%v sessió=%v", m.pinned, s.Pinned)
	}
}

// La conversa es desa en acabar el torn, no només amb /quit: tancar la
// finestra del terminal feia perdre hores de feina.
func TestLaSessioEsDesaEnAcabarElTorn(t *testing.T) {
	arrel := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", arrel)
	m := modelDeBarra(t, 100)
	m.convo = []llm.Message{{Role: "user", Content: "fes un joc de plataformes"}}
	m.torn = nil
	mod, _ := m.tancaTorn()
	m = mod.(Model)
	infos, err := session.List(filepath.Join(arrel, "sessions"))
	if err != nil || len(infos) != 1 {
		t.Fatalf("en acabar el torn la sessió ha de ser a disc: %v %+v", err, infos)
	}
	if infos[0].Msgs != 1 {
		t.Fatalf("amb el missatge dins: %+v", infos[0])
	}
	// I el torn següent escriu a la mateixa sessió, no en crea una de nova.
	m.convo = append(m.convo, llm.Message{Role: "assistant", Content: "fet"})
	mod, _ = m.tancaTorn()
	if infos, _ := session.List(filepath.Join(arrel, "sessions")); len(infos) != 1 || infos[0].Msgs != 2 {
		t.Fatalf("el segon torn actualitza la mateixa sessió: %+v", infos)
	}
}
