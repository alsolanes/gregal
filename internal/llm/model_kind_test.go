package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestClassifyModel: cada servidor diu la classe del model a la seva
// manera (task/type, architecture, supported_parameters) o gens (Ollama).
func TestClassifyModel(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want ModelInfo
	}{
		{"xat amb modalitats i context", `{"id":"qwen3-next-flash","architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},"context_length":122880}`,
			ModelInfo{ID: "qwen3-next-flash", Kind: "chat", Vision: true, Context: 122880}},
		{"task image", `{"id":"flux2-klein-4b","task":"image","backend":"npu","source":"black-forest-labs/FLUX.2-klein-4B"}`,
			ModelInfo{ID: "flux2-klein-4b", Kind: "image"}},
		{"task decideix per sobre del nom", `{"id":"flux-chat","task":"chat"}`,
			ModelInfo{ID: "flux-chat", Kind: "chat"}},
		{"task text-to-image", `{"id":"model-x","task":"text-to-image"}`, ModelInfo{ID: "model-x", Kind: "image"}},
		{"task embeddings", `{"id":"model-y","task":"embeddings"}`, ModelInfo{ID: "model-y", Kind: "embedding"}},
		{"task asr", `{"id":"model-z","task":"asr"}`, ModelInfo{ID: "model-z", Kind: "audio"}},
		{"task tts", `{"id":"model-w","task":"tts"}`, ModelInfo{ID: "model-w", Kind: "audio"}},
		{"task rerank", `{"id":"model-v","task":"rerank"}`, ModelInfo{ID: "model-v", Kind: "rerank"}},
		{"lm studio vlm", `{"id":"gemma-3-12b","type":"vlm","max_context_length":131072}`,
			ModelInfo{ID: "gemma-3-12b", Kind: "chat", Vision: true, Context: 131072}},
		{"lm studio llm", `{"id":"qwen3-8b","type":"llm"}`, ModelInfo{ID: "qwen3-8b", Kind: "chat"}},
		{"lm studio embeddings", `{"id":"text-model","type":"embeddings"}`, ModelInfo{ID: "text-model", Kind: "embedding"}},
		{"anthropic type model no decideix", `{"id":"claude-sonnet-4-5","type":"model"}`, ModelInfo{ID: "claude-sonnet-4-5", Kind: "chat"}},
		{"openrouter imatge", `{"id":"google/gemini-2.5-flash-image","architecture":{"input_modalities":["image","text"],"output_modalities":["image","text"]},"context_length":32768}`,
			ModelInfo{ID: "google/gemini-2.5-flash-image", Kind: "image", Vision: true, Context: 32768}},
		{"openrouter àudio", `{"id":"openai/gpt-4o-audio-preview","architecture":{"output_modalities":["text","audio"]}}`,
			ModelInfo{ID: "openai/gpt-4o-audio-preview", Kind: "audio"}},
		{"openrouter raonament", `{"id":"openai/gpt-5","architecture":{"output_modalities":["text"]},"supported_parameters":["tools","reasoning","include_reasoning"]}`,
			ModelInfo{ID: "openai/gpt-5", Kind: "chat", Reasoning: true}},
		{"vllm max_model_len", `{"id":"meta-llama/Llama-3.1-8B","max_model_len":8192}`, ModelInfo{ID: "meta-llama/Llama-3.1-8B", Kind: "chat", Context: 8192}},
		{"camp name del proveidor", `{"id":"hy4-flash","name":"Hy4.1 Flash"}`, ModelInfo{ID: "hy4-flash", Kind: "chat", Name: "Hy4.1 Flash"}},
		{"llama.cpp meta.n_ctx", `{"id":"local","meta":{"n_ctx":4096}}`, ModelInfo{ID: "local", Kind: "chat", Context: 4096}},
		{"ollama capabilities", `{"id":"llava:7b","capabilities":["completion","vision"]}`, ModelInfo{ID: "llava:7b", Kind: "chat", Vision: true}},
		// Només l'id (Ollama, molts servidors propis): pel nom.
		{"nom sdxl", `{"id":"sdxl-turbo"}`, ModelInfo{ID: "sdxl-turbo", Kind: "image"}},
		{"nom stable-diffusion", `{"id":"stabilityai/stable-diffusion-3.5"}`, ModelInfo{ID: "stabilityai/stable-diffusion-3.5", Kind: "image"}},
		{"nom sd3", `{"id":"sd3-medium"}`, ModelInfo{ID: "sd3-medium", Kind: "image"}},
		{"nom sd-", `{"id":"sd-turbo"}`, ModelInfo{ID: "sd-turbo", Kind: "image"}},
		{"nom dall-e", `{"id":"dall-e-3"}`, ModelInfo{ID: "dall-e-3", Kind: "image"}},
		{"nom gpt-image", `{"id":"gpt-image-1"}`, ModelInfo{ID: "gpt-image-1", Kind: "image"}},
		{"nom qwen-image", `{"id":"qwen-image-edit"}`, ModelInfo{ID: "qwen-image-edit", Kind: "image"}},
		{"nom embed", `{"id":"text-embedding-3-small"}`, ModelInfo{ID: "text-embedding-3-small", Kind: "embedding"}},
		{"nom nomic", `{"id":"nomic-embed-text:latest"}`, ModelInfo{ID: "nomic-embed-text:latest", Kind: "embedding"}},
		{"nom bge", `{"id":"BAAI/bge-m3"}`, ModelInfo{ID: "BAAI/bge-m3", Kind: "embedding"}},
		{"nom e5", `{"id":"multilingual-e5-large"}`, ModelInfo{ID: "multilingual-e5-large", Kind: "embedding"}},
		{"nom reranker abans que bge", `{"id":"bge-reranker-v2-m3"}`, ModelInfo{ID: "bge-reranker-v2-m3", Kind: "rerank"}},
		{"nom whisper", `{"id":"whisper-large-v3"}`, ModelInfo{ID: "whisper-large-v3", Kind: "audio"}},
		{"nom tts", `{"id":"gpt-4o-mini-tts"}`, ModelInfo{ID: "gpt-4o-mini-tts", Kind: "audio"}},
		{"nom kokoro", `{"id":"kokoro"}`, ModelInfo{ID: "kokoro", Kind: "audio"}},
		{"nom parakeet", `{"id":"nvidia/parakeet-tdt-0.6b"}`, ModelInfo{ID: "nvidia/parakeet-tdt-0.6b", Kind: "audio"}},
		{"nom visió", `{"id":"qwen2.5-vl-7b-instruct"}`, ModelInfo{ID: "qwen2.5-vl-7b-instruct", Kind: "chat", Vision: true}},
		{"nom raonament r1", `{"id":"deepseek-r1-distill-qwen-7b"}`, ModelInfo{ID: "deepseek-r1-distill-qwen-7b", Kind: "chat", Reasoning: true}},
		{"nom reasoner", `{"id":"deepseek-reasoner"}`, ModelInfo{ID: "deepseek-reasoner", Kind: "chat", Reasoning: true}},
		{"nom qwq", `{"id":"qwq-32b"}`, ModelInfo{ID: "qwq-32b", Kind: "chat", Reasoning: true}},
		{"nom thinking", `{"id":"qwen3-30b-a3b-thinking-2507"}`, ModelInfo{ID: "qwen3-30b-a3b-thinking-2507", Kind: "chat", Reasoning: true}},
		// Falsos positius que el nom no ha de fer.
		{"r10 no és r1", `{"id":"model-r10"}`, ModelInfo{ID: "model-r10", Kind: "chat"}},
		{"gpt-5 no és e5", `{"id":"gpt-5-mini"}`, ModelInfo{ID: "gpt-5-mini", Kind: "chat"}},
		{"xat pla", `{"id":"llama3.2:3b"}`, ModelInfo{ID: "llama3.2:3b", Kind: "chat"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var d map[string]any
			if err := json.Unmarshal([]byte(c.raw), &d); err != nil {
				t.Fatal(err)
			}
			if got := ClassifyModel(d); got != c.want {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// TestProbeModelInfo: una sola petició dona els IDs ordenats i la classe;
// ProbeModels continua tornant només els IDs.
func TestProbeModelInfo(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte(`{"data":[{"id":"zeta-chat"},{"id":"flux2-klein-4b","task":"image"},{"id":""}]}`))
	}))
	defer srv.Close()
	infos, err := ProbeModelInfo(srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(infos) != 2 || infos[0].ID != "flux2-klein-4b" || infos[0].Kind != "image" || infos[1].Kind != "chat" {
		t.Fatalf("calls=%d infos=%+v", calls, infos)
	}
	ids, err := ProbeModels(srv.URL, "")
	if err != nil || len(ids) != 2 || ids[0] != "flux2-klein-4b" || ids[1] != "zeta-chat" {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
}
