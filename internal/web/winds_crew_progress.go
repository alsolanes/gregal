package web

import (
	"path"
	"regexp"
	"strings"
	"time"
)

// Progrés d'una colla en marxa: el que /api/winds/crew/status ensenya a qui fa
// polling (l'event SSE «tempesta» només el veia qui tenia el flux obert).

// crewStatusFilesMax limita la llista de fitxers de l'estat: n'hi ha prou per
// pintar el que s'ha fet i la resposta no creix amb una feina llarga.
const crewStatusFilesMax = 30

// iniciaRun marca l'inici de la tirada. Una colla represa després d'una
// resposta de l'usuari hi torna: el rellotge compta des de la represa, no
// des del primer cop, perquè l'espera a l'usuari no és feina.
func (j *crewJob) iniciaRun() {
	if j == nil {
		return
	}
	now := time.Now()
	j.mu.Lock()
	j.inici = now
	j.mu.Unlock()
	j.senyal.Store(now.UnixNano())
}

// setRound diu la volta de feina en curs (0 abans de la primera).
func (j *crewJob) setRound(n int) {
	if j == nil {
		return
	}
	j.mu.Lock()
	j.round = n
	j.mu.Unlock()
}

// touch anota que ha passat alguna cosa. El crida el goroutine del stream del
// model molts cops per segon: un sol store atòmic, sense lock ni versió.
func (j *crewJob) touch() {
	if j == nil {
		return
	}
	j.senyal.Store(time.Now().UnixNano())
}

// agentTool compta una crida d'eina del seient i en diu què fa. Els passos
// pugen sense tocar la versió: només un canvi del text visible la mou, així
// el bucle SSE (100 ms) no emet un event per cada crida; qui fa polling ja
// veu el comptador al vol.
func (j *crewJob) agentTool(node, tool, args string) {
	if j == nil {
		return
	}
	ca, en := crewNowText(tool, "", args)
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := range j.agents {
		a := &j.agents[i]
		if a.Angle != node || a.State == "done" || a.State == "failed" {
			continue
		}
		a.Steps++
		if a.NowCa != ca || a.NowEn != en {
			a.NowCa, a.NowEn = ca, en
			j.agentsVer++
		}
	}
}

var crewPathArg = regexp.MustCompile(`"path"\s*:\s*"((?:[^"\\]|\\.)*)`)

// crewNowText tradueix una crida d'eina en una frase per a la persona. Només
// surten noms de fitxer i frases fixes: mai una ordre ni el contingut d'un
// argument. El path pot no venir (l'event «tool» només porta el resum dels
// arguments, que pot arribar tallat): llavors es busca allà.
func crewNowText(tool, file, args string) (ca, en string) {
	if file == "" {
		if m := crewPathArg.FindStringSubmatch(args); m != nil {
			file = m[1]
		}
	}
	base := crewBaseName(file)
	switch tool {
	case "write", "edit", "patch", "multiedit":
		if base == "" {
			return "escriu un fitxer", "writing a file"
		}
		return "escriu " + base, "writing " + base
	case "read":
		if base == "" {
			return "llegeix un fitxer", "reading a file"
		}
		return "llegeix " + base, "reading " + base
	case "grep", "glob", "symbols":
		return "busca al projecte", "searching the project"
	case "bash", "bash_background":
		return "executa una ordre", "running a command"
	case "web_search", "web_fetch":
		return "consulta la web", "checking the web"
	}
	name := oneLine(tool, 60)
	return name, name
}

// crewBaseName és el nom del fitxer d'un path (amb / o \), acotat.
func crewBaseName(p string) string {
	p = strings.ReplaceAll(strings.ReplaceAll(p, `\\`, "/"), `\`, "/")
	p = path.Base(strings.TrimSpace(p))
	if p == "." || p == "/" {
		return ""
	}
	return oneLine(p, 48)
}

// addProgress afegeix a l'estat el progrés de la feina (només es crida amb la
// feina en marxa). Una sola presa del lock i còpies: el handler no toca res
// intern. files és el que la colla ha escrit en aquesta tirada.
func (j *crewJob) addProgress(out map[string]any, files []string, now time.Time) {
	j.mu.Lock()
	agents := make([]tempestaAgent, 0, len(j.agents))
	for _, a := range j.agents {
		if a.State != "waiting" {
			agents = append(agents, a)
		}
	}
	round, inici := j.round, j.inici
	j.mu.Unlock()
	last := j.senyal.Load()
	idle := time.Duration(0)
	switch {
	case last > 0:
		idle = now.Sub(time.Unix(0, last))
	case !inici.IsZero():
		idle = now.Sub(inici)
	}
	elapsed := time.Duration(0)
	if !inici.IsZero() {
		elapsed = now.Sub(inici)
	}
	out["round"], out["max_rounds"] = round, crewMaxRounds
	out["elapsed_s"], out["idle_s"] = secsNonNeg(elapsed), secsNonNeg(idle)
	out["agents"] = agents
	if len(files) > crewStatusFilesMax {
		files = files[len(files)-crewStatusFilesMax:]
	}
	if len(files) > 0 {
		out["files"] = append([]string(nil), files...)
	}
}

func secsNonNeg(d time.Duration) int {
	if d < 0 {
		return 0
	}
	return int(d / time.Second)
}
