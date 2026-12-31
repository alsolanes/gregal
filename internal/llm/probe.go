package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"sort"
	"strings"
	"time"
)

// CheckModelAccess probes a draft key without persisting it, using the
// catalogue cache, following redirects or sending a paid completion.
func CheckModelAccess(ctx context.Context, base, key string) string {
	return CheckModelAccessFor(ctx, base, key, ProviderTypeFor(base))
}

// CheckModelAccessFor also works before the provider has been registered.
func CheckModelAccessFor(ctx context.Context, base, key, protocol string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL(base), nil)
	if err != nil {
		return "unavailable"
	}
	setModelsAuthFor(req, base, key, protocol)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(req)
	if err != nil {
		return "unavailable"
	}
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusUnauthorized:
		return "rejected"
	case http.StatusOK:
		var list struct {
			Data []json.RawMessage `json:"data"`
		}
		if json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&list) == nil && len(list.Data) > 0 {
			return "available"
		}
	}
	return "unavailable"
}

// ProbeModels fa GET <base>/models amb la clau (Bearer) i torna els IDs
// ordenats. Serveix per provar/comprovar un provider sense xat.
// (Abans hi havia 3 còpies: web, telegram, tui — ara una de sola.)
func ProbeModels(base, key string) ([]string, error) {
	infos, err := ProbeModelInfo(base, key)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(infos))
	for _, m := range infos {
		ids = append(ids, m.ID)
	}
	return ids, nil
}

// probeModelsRaw és el GET <base>/models compartit: torna cada entrada de
// data tal com ve, perquè cada lector en tregui el que necessita.
func probeModelsRaw(base, key string) ([]map[string]any, error) {
	url := modelsURL(base)
	// 4s, no 10: llistar models és un GET a un endpoint que ha de ser
	// instantani. Amb 10s, un provider apagat que no rebutja sinó que
	// s'empassa la connexió feia esperar deu segons tota la llista.
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	setModelsAuth(req, base, key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, netAmable(url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d (revisa URL/clau)", resp.StatusCode)
	}
	var v struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return nil, err
	}
	return v.Data, nil
}

// Classes de model (ModelInfo.Kind).
const (
	ModelKindChat      = "chat"
	ModelKindImage     = "image"
	ModelKindEmbedding = "embedding"
	ModelKindAudio     = "audio"
	ModelKindRerank    = "rerank"
)

// ModelInfo és el que se sap d'un model del /models d'un provider: la
// classe (chat per defecte; image, embedding, audio o rerank) i, si el
// servidor ho diu o el nom ho delata, si accepta imatges, si raona i la
// finestra de context (0 = no ho diu).
type ModelInfo struct {
	ID, Kind  string
	Name      string
	Vision    bool
	Reasoning bool
	Context   int
}

// ProbeModelInfo fa el mateix GET que ProbeModels i classifica cada model
// (ClassifyModel), ordenats per ID. Una sola petició per provider: qui
// necessita els IDs i la classe no ha de llistar dues vegades.
func ProbeModelInfo(base, key string) ([]ModelInfo, error) {
	data, err := probeModelsRaw(base, key)
	if err != nil {
		return nil, err
	}
	out := []ModelInfo{}
	for _, d := range data {
		if m := ClassifyModel(d); m.ID != "" {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ClassifyModel llegeix una entrada de /models. Cada servidor ho diu a la
// seva manera: alguns servidors propis amb task/type, LM Studio amb type
// (llm, vlm, embeddings), OpenRouter amb architecture.*_modalities i
// supported_parameters, i Ollama no diu res més que l'id. Per ordre: el
// camp task/type, les modalitats de sortida i, al final, el nom.
func ClassifyModel(d map[string]any) ModelInfo {
	m := ModelInfo{ID: strings.TrimSpace(strAny(d["id"])), Name: strings.TrimSpace(strAny(d["name"]))}
	name := strings.ToLower(m.ID)
	for _, k := range []string{"task", "type"} {
		if m.Kind != "" {
			break
		}
		switch strings.ToLower(strings.TrimSpace(strAny(d[k]))) {
		case "image", "images", "text-to-image", "image-generation", "txt2img", "diffusion":
			m.Kind = ModelKindImage
		case "embedding", "embeddings", "text-embedding", "feature-extraction":
			m.Kind = ModelKindEmbedding
		case "audio", "speech", "tts", "text-to-speech", "transcription", "transcribe", "asr", "stt", "speech-to-text", "automatic-speech-recognition":
			m.Kind = ModelKindAudio
		case "rerank", "reranker", "reranking":
			m.Kind = ModelKindRerank
		case "vlm":
			m.Kind, m.Vision = ModelKindChat, true
		case "llm", "chat", "text", "text-generation", "completion", "completions":
			m.Kind = ModelKindChat
			// Altres valors (Anthropic diu type: "model") no decideixen res.
		}
	}
	arch, _ := d["architecture"].(map[string]any)
	if m.Kind == "" && arch != nil {
		out := lowerStrings(arch["output_modalities"])
		switch {
		case hasStr(out, "image"):
			m.Kind = ModelKindImage
		case hasStr(out, "audio"):
			m.Kind = ModelKindAudio
		case hasStr(out, "embeddings") || hasStr(out, "embedding"):
			m.Kind = ModelKindEmbedding
		}
	}
	// capabilities a la manera d'Ollama: ["completion", "vision", "thinking"].
	caps := lowerStrings(d["capabilities"])
	if m.Kind == "" && hasStr(caps, "embedding") && !hasStr(caps, "completion") {
		m.Kind = ModelKindEmbedding
	}
	if m.Kind == "" {
		m.Kind = kindFromName(name)
	}
	if arch != nil && hasStr(lowerStrings(arch["input_modalities"]), "image") {
		m.Vision = true
	}
	if hasStr(caps, "vision") || visionName(name) {
		m.Vision = true
	}
	params := lowerStrings(d["supported_parameters"])
	if hasStr(params, "reasoning") || hasStr(params, "reasoning_effort") || hasStr(params, "include_reasoning") ||
		hasStr(caps, "thinking") || hasStr(caps, "reasoning") || reasoningName(name) {
		m.Reasoning = true
	}
	m.Context = windowFromModel(d)
	return m
}

// kindFromName és l'últim recurs, per als servidors que només donen l'id.
// L'ordre importa: «bge-reranker» és un rerank, no un embedding.
func kindFromName(name string) string {
	switch {
	case strings.Contains(name, "rerank"):
		return ModelKindRerank
	case strings.Contains(name, "embed") || hasToken(name, "bge-") || hasToken(name, "e5-") || hasToken(name, "gte-"):
		return ModelKindEmbedding
	case strings.Contains(name, "whisper") || hasToken(name, "tts") || strings.Contains(name, "kokoro") ||
		strings.Contains(name, "parakeet") || strings.Contains(name, "transcribe"):
		return ModelKindAudio
	}
	for _, s := range []string{"flux", "sdxl", "stable-diffusion", "dall-e", "gpt-image", "imagen", "kolors", "hidream", "qwen-image", "-image"} {
		if strings.Contains(name, s) {
			return ModelKindImage
		}
	}
	if hasToken(name, "sd3") || hasToken(name, "sd-") {
		return ModelKindImage
	}
	return ModelKindChat
}

func visionName(name string) bool {
	for _, s := range []string{"-vl", "vl-", "vision", "llava", "pixtral"} {
		if strings.Contains(name, s) {
			return true
		}
	}
	return false
}

func reasoningName(name string) bool {
	for _, s := range []string{"thinking", "reasoner", "qwq", "-think"} {
		if strings.Contains(name, s) {
			return true
		}
	}
	return hasToken(name, "r1")
}

// hasToken: tok comença una paraula del nom (a l'inici o després de /, -,
// _, . o :) i, si acaba en lletra o xifra, també n'acaba una. Així «r1» és
// deepseek-r1 però no un «r10», i «sd-» no casa a mig mot.
func hasToken(name, tok string) bool {
	sep := func(b byte) bool { return strings.IndexByte("/-_.:", b) >= 0 }
	open := sep(tok[len(tok)-1])
	for i := 0; i < len(name); {
		j := strings.Index(name[i:], tok)
		if j < 0 {
			return false
		}
		j += i
		end := j + len(tok)
		if (j == 0 || sep(name[j-1])) && (open || end == len(name) || sep(name[end])) {
			return true
		}
		i = j + 1
	}
	return false
}

func lowerStrings(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, strings.ToLower(strings.TrimSpace(s)))
		}
	}
	return out
}

func hasStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ShortIDs resumeix una llista d'IDs (8 + "… +N").
func ShortIDs(ids []string) string {
	if len(ids) > 8 {
		ids = append(ids[:8], fmt.Sprintf("… +%d", len(ids)-8))
	}
	return strings.Join(ids, ", ")
}

// netAmable tradueix l'error de xarxa a alguna cosa que digui què fer. El
// de Go ("dial tcp [::1]:8089: connectex: No connection could be made
// because the target machine actively refused it") és exacte i no serveix
// de res a qui només vol saber si el servidor està engegat.
func netAmable(url string, err error) error {
	host := url
	if u, e := neturl.Parse(url); e == nil && u.Host != "" {
		host = u.Host
	}
	s := err.Error()
	switch {
	case errors.Is(err, context.DeadlineExceeded) || strings.Contains(s, "context deadline exceeded"):
		return fmt.Errorf("%s no respon a temps", host)
	case strings.Contains(s, "refused"):
		return fmt.Errorf("%s no accepta connexions (el servidor no està engegat?)", host)
	case strings.Contains(s, "no such host"):
		return fmt.Errorf("%s no existeix (revisa l'adreça)", host)
	}
	return fmt.Errorf("%s: %w", host, err)
}

// ProbeModelWindows fa GET <base>/models i torna, per a cada model que ho
// declari, la finestra de context en tokens. Els servidors OpenAI-compatibles
// ho diuen amb noms diferents: context_length (llama-swap, OpenRouter,
// strix), context_window, max_model_len (vLLM), max_context_length,
// n_ctx / meta.n_ctx_train (llama.cpp), max_input_tokens. Els que no en
// diuen res (OpenAI, opencode zen) simplement no surten al mapa.
func ProbeModelWindows(base, key string) (map[string]int, error) {
	data, err := probeModelsRaw(base, key)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, d := range data {
		id, _ := d["id"].(string)
		if id == "" {
			continue
		}
		if n := windowFromModel(d); n > 0 {
			out[id] = n
		}
	}
	return out, nil
}

// windowFromModel busca la finestra als camps coneguts (també dins de
// meta i top_provider).
func windowFromModel(d map[string]any) int {
	num := func(v any) int {
		switch x := v.(type) {
		case float64:
			return int(x)
		case int:
			return x
		case string:
			var n int
			fmt.Sscanf(x, "%d", &n)
			return n
		}
		return 0
	}
	for _, k := range []string{"context_length", "context_window", "max_model_len", "max_context_length", "n_ctx", "max_input_tokens", "input_token_limit"} {
		if n := num(d[k]); n > 0 {
			return n
		}
	}
	for _, sub := range []string{"meta", "top_provider", "capabilities", "limits"} {
		if m, ok := d[sub].(map[string]any); ok {
			for _, k := range []string{"n_ctx_train", "n_ctx", "context_length", "context_window", "max_context_length", "context"} {
				if n := num(m[k]); n > 0 {
					return n
				}
			}
		}
	}
	return 0
}

// modelsURL és <base>/models; a Ollama natiu, <arrel>/v1/models (el
// base_url pot no portar /v1).
func modelsURL(base string) string {
	if ProviderTypeFor(base) == ProviderOllama {
		return serverRoot(base) + "/v1/models"
	}
	return endpointURL(base, "/models")
}

// LMStudioModel és el que diu GET /api/v0/models d'un model.
type LMStudioModel struct {
	ID string
	// MaxContextLength és el màxim del model.
	MaxContextLength int
	// LoadedContextLength és el context amb què està carregat (0 = no ho diu).
	LoadedContextLength int
	// State és «loaded» o «not-loaded».
	State string
	Type  string
}

// ProbeLMStudio fa GET <arrel>/api/v0/models (API REST de LM Studio).
func ProbeLMStudio(ctx context.Context, baseURL, apiKey string) ([]LMStudioModel, error) {
	var raw struct {
		Data []map[string]any `json:"data"`
	}
	if err := getJSON(ctx, serverRoot(baseURL)+"/api/v0/models", apiKey, &raw); err != nil {
		return nil, err
	}
	var out []LMStudioModel
	for _, d := range raw.Data {
		m := LMStudioModel{
			ID:                  strAny(d["id"]),
			MaxContextLength:    numAny(d["max_context_length"]),
			LoadedContextLength: numAny(d["loaded_context_length"]),
			State:               strAny(d["state"]),
			Type:                strAny(d["type"]),
		}
		if m.ID == "" || m.Type == "embeddings" {
			continue
		}
		out = append(out, m)
	}
	if out == nil && raw.Data == nil {
		return nil, fmt.Errorf("/api/v0/models sense data: no és LM Studio")
	}
	return out, nil
}

// Finestra efectiva d'un model segons LM Studio: la carregada si ho diu.
func (m LMStudioModel) Window() int {
	if m.State == "loaded" && m.LoadedContextLength > 0 {
		return m.LoadedContextLength
	}
	return m.MaxContextLength
}

// Tipus de servidor local detectats per ProbeLocalServer.
const (
	ServerLlamaCpp = "llama.cpp"
	ServerOllama   = "ollama"
	ServerLMStudio = "lmstudio"
)

// LocalServer és el que se sap d'un servidor local.
type LocalServer struct {
	Kind     string // ServerLlamaCpp, ServerOllama, ServerLMStudio o ""
	Props    LlamaProps
	Loaded   []OllamaLoaded
	LMStudio []LMStudioModel
}

// ProbeLocalServer endevina quin servidor local hi ha darrere d'un
// base_url: el tipus declarat primer i, si no, /props (llama.cpp), /api/ps
// (Ollama) i /api/v0/models (LM Studio). Kind buit = cap dels tres.
func ProbeLocalServer(ctx context.Context, baseURL, apiKey string) LocalServer {
	try := []string{ServerLlamaCpp, ServerOllama, ServerLMStudio}
	switch ProviderTypeFor(baseURL) {
	case ProviderOllama:
		try = []string{ServerOllama}
	case ProviderLlamaCpp:
		try = []string{ServerLlamaCpp}
	case ProviderAnthropic, ProviderOpenAIResponses:
		return LocalServer{}
	}
	for _, k := range try {
		switch k {
		case ServerLlamaCpp:
			if p, err := ProbeLlamaProps(ctx, baseURL, apiKey); err == nil {
				return LocalServer{Kind: k, Props: p}
			}
		case ServerOllama:
			if l, err := ProbeOllamaPS(ctx, baseURL, apiKey); err == nil {
				return LocalServer{Kind: k, Loaded: l}
			}
		case ServerLMStudio:
			if m, err := ProbeLMStudio(ctx, baseURL, apiKey); err == nil {
				return LocalServer{Kind: k, LMStudio: m}
			}
		}
	}
	return LocalServer{}
}

// LocalWindow torna la finestra real d'un model en un servidor local, la
// que el servidor fa servir i no la d'entrenament (que és el que /v1/models
// de llama.cpp declara a meta.n_ctx_train): llama.cpp /props n_ctx (per
// slot), Ollama el num_ctx que Gregal hi envia (natiu) o el del model
// carregat (/v1), LM Studio el context carregat. ok=false si no se sap.
func LocalWindow(ctx context.Context, srv LocalServer, baseURL, apiKey, model string) (int, bool) {
	switch srv.Kind {
	case ServerLlamaCpp:
		return srv.Props.NCtx, srv.Props.NCtx > 0
	case ServerOllama:
		if ProviderTypeFor(baseURL) == ProviderOllama {
			n := OllamaNumCtx(ctx, baseURL, apiKey, model)
			return n, n > 0
		}
		for _, l := range srv.Loaded {
			if OllamaSameModel(l.Name, model) && l.ContextLength > 0 {
				return l.ContextLength, true
			}
		}
	case ServerLMStudio:
		for _, m := range srv.LMStudio {
			if m.ID == model && m.Window() > 0 {
				return m.Window(), true
			}
		}
	}
	return 0, false
}
