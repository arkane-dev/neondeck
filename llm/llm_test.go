package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func sse(w http.ResponseWriter, events ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, e := range events {
		fmt.Fprint(w, e)
	}
}

// claudeStream is a minimal Messages API stream: two text deltas, then a stop.
func claudeStream(stop, details string) []string {
	ev := func(name, data string) string { return "event: " + name + "\ndata: " + data + "\n\n" }
	return []string{
		ev("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":1}}}`),
		ev("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`),
		ev("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}`),
		ev("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":", world"}}`),
		ev("content_block_stop", `{"type":"content_block_stop","index":0}`),
		ev("message_delta", `{"type":"message_delta","delta":{"stop_reason":"`+stop+`","stop_sequence":null`+details+`},"usage":{"output_tokens":7}}`),
		ev("message_stop", `{"type":"message_stop"}`),
	}
}

type captured struct {
	body   map[string]any
	header http.Header
}

func fakeClaude(t *testing.T, stop, details string) (*httptest.Server, *captured) {
	t.Helper()
	got := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got.body)
		got.header = r.Header.Clone()
		sse(w, claudeStream(stop, details)...)
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func TestAnthropicStream(t *testing.T) {
	srv, got := fakeClaude(t, "end_turn", "")
	p, err := New(context.Background(), Config{ID: "a", Kind: Anthropic, Name: "Claude", APIKey: "test", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	var pieces []string
	res, err := p.Stream(context.Background(), Request{
		Model:    "claude-opus-5-5",
		System:   "Be brief.",
		Messages: []Message{{User, "hi"}, {Assistant, "hello"}, {User, "again"}},
	}, func(s string) { pieces = append(pieces, s) })
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "Hello, world" || strings.Join(pieces, "|") != "Hello|, world" {
		t.Errorf("text %q, pieces %q", res.Text, pieces)
	}
	if res.StopReason != "end_turn" || res.InputTokens != 12 || res.OutputTokens != 7 {
		t.Errorf("result %+v", res)
	}
	if got.body["fallbacks"] != "default" {
		t.Errorf("claude-opus-5-5 should send fallbacks: default, got %v", got.body["fallbacks"])
	}
	if !strings.Contains(got.header.Get("anthropic-beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("missing fallback beta header: %q", got.header.Get("anthropic-beta"))
	}
	if _, ok := got.body["temperature"]; ok {
		t.Error("temperature must not be sent")
	}
	if msgs, _ := got.body["messages"].([]any); len(msgs) != 3 {
		t.Errorf("want 3 messages, got %v", got.body["messages"])
	}
	if got.body["max_tokens"] != float64(DefaultMaxTokens) {
		t.Errorf("max_tokens %v", got.body["max_tokens"])
	}
}

func TestAnthropicNoFallbackForOlderModels(t *testing.T) {
	srv, got := fakeClaude(t, "end_turn", "")
	p, _ := New(context.Background(), Config{Kind: Anthropic, APIKey: "test", BaseURL: srv.URL})
	if _, err := p.Stream(context.Background(), Request{Model: "claude-haiku-4-5", Messages: []Message{{User, "hi"}}}, nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.body["fallbacks"]; ok {
		t.Error("claude-haiku-4-5 must not send fallbacks")
	}
}

func TestAnthropicRefusal(t *testing.T) {
	srv, _ := fakeClaude(t, "refusal", `,"stop_details":{"type":"refusal","category":"cyber","explanation":"declined for testing"}`)
	p, _ := New(context.Background(), Config{Kind: Anthropic, APIKey: "test", BaseURL: srv.URL})
	res, err := p.Stream(context.Background(), Request{Model: "claude-opus-5-5", Messages: []Message{{User, "hi"}}}, nil)
	if !errors.Is(err, ErrRefused) || res.StopReason != "refusal" {
		t.Fatalf("want ErrRefused and stop reason refusal, got %v, %+v", err, res)
	}
}

func TestOpenAIStream(t *testing.T) {
	var body chatRequest
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"b-model","owned_by":"x"},{"id":"a-model","owned_by":"y"}]}`)
		case "/v1/chat/completions":
			auth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&body)
			sse(w,
				"data: {\"model\":\"a-model\",\"choices\":[{\"delta\":{\"content\":\"Hi\"},\"finish_reason\":null}]}\n\n",
				": keep-alive comment\n\n",
				"data: {\"choices\":[{\"delta\":{\"content\":\" there\"},\"finish_reason\":\"stop\"}]}\n\n",
				"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":2}}\n\n",
				"data: [DONE]\n\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	p, err := New(context.Background(), Config{Kind: OpenAI, BaseURL: srv.URL + "/v1/", APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	ms, err := p.Models(context.Background())
	if err != nil || len(ms) != 2 || ms[0].ID != "a-model" {
		t.Fatalf("models %v, %v", ms, err)
	}
	res, err := p.Stream(context.Background(), Request{Model: "a-model", System: "sys", Messages: []Message{{User, "hi"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "Hi there" || res.StopReason != "stop" || res.InputTokens != 5 || res.OutputTokens != 2 {
		t.Errorf("result %+v", res)
	}
	if auth != "Bearer k" || len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.MaxTokens != 0 {
		t.Errorf("request auth=%q body=%+v", auth, body)
	}
}

func TestOpenAIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"message":"model \"nope\" not found"}}`)
	}))
	defer srv.Close()
	p, _ := New(context.Background(), Config{Kind: OpenAI, BaseURL: srv.URL})
	_, err := p.Stream(context.Background(), Request{Model: "nope", Messages: []Message{{User, "hi"}}}, nil)
	if err == nil || !strings.Contains(err.Error(), `model "nope" not found`) {
		t.Fatalf("want the server's message, got %v", err)
	}
}

func TestBedrockRoute(t *testing.T) {
	cases := []struct {
		id   string
		want route
		base string
	}{
		{"anthropic.claude-opus-5-5", routeMantle, "claude-opus-5-5"},
		{"anthropic.claude-opus-4-8", routeMantle, "claude-opus-4-8"},
		{"anthropic.claude-sonnet-5", routeMantle, "claude-sonnet-5"},
		{"global.anthropic.claude-fable-5-2", routeRuntimeClaude, "claude-fable-5-2"},
		{"us.anthropic.claude-sonnet-5-5", routeRuntimeClaude, "claude-sonnet-5-5"},
		{"anthropic.claude-opus-4-6-v1", routeConverse, ""},
		{"anthropic.claude-sonnet-4-5-20250929-v1:0", routeConverse, ""},
		{"us.anthropic.claude-haiku-4-5-20251001-v1:0", routeConverse, ""},
		{"anthropic.claude-3-5-sonnet-20240620-v1:0", routeConverse, ""},
		{"meta.llama3-3-70b-instruct-v1:0", routeConverse, ""},
		{"amazon.nova-pro-v1:0", routeConverse, ""},
	}
	for _, c := range cases {
		r, base := bedrockRoute(c.id)
		if r != c.want || base != c.base {
			t.Errorf("%s: got route %d %q, want %d %q", c.id, r, base, c.want, c.base)
		}
	}
}

func TestBedrockNeedsRegion(t *testing.T) {
	if _, err := New(context.Background(), Config{Kind: Bedrock, Name: "B"}); err == nil {
		t.Fatal("want an error without a region")
	}
}

func TestValidate(t *testing.T) {
	p, _ := New(context.Background(), Config{Kind: OpenAI, BaseURL: "http://127.0.0.1:1"})
	if _, err := p.Stream(context.Background(), Request{Messages: []Message{{User, "x"}}}, nil); err == nil {
		t.Error("want an error with no model")
	}
	if _, err := New(context.Background(), Config{Kind: OpenAI}); err == nil {
		t.Error("want an error with no base URL")
	}
}

// TestLiveOllama runs against a local Ollama when LLM_LIVE_OLLAMA names a model.
func TestLiveOllama(t *testing.T) {
	model := os.Getenv("LLM_LIVE_OLLAMA")
	if model == "" {
		t.Skip("set LLM_LIVE_OLLAMA=<model> to run against http://localhost:11434")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p, _ := New(ctx, Config{Kind: OpenAI, BaseURL: "http://localhost:11434/v1"})
	ms, err := p.Models(ctx)
	if err != nil || len(ms) == 0 {
		t.Fatalf("models: %v %v", ms, err)
	}
	n := 0
	res, err := p.Stream(ctx, Request{Model: model, System: "Answer in one short sentence.",
		Messages: []Message{{User, "What colour is a clear daytime sky?"}}}, func(string) { n++ })
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d models; %d pieces; %q; stop=%s in=%d out=%d", len(ms), n, res.Text, res.StopReason, res.InputTokens, res.OutputTokens)
	if n < 2 || res.Text == "" || res.OutputTokens == 0 {
		t.Errorf("expected a streamed reply with usage, got %+v", res)
	}
}

// TestLiveAnthropic runs against the Anthropic API when LLM_LIVE_ANTHROPIC names a model. With
// no API key in the config, the SDK finds its own credentials: ANTHROPIC_API_KEY, or an
// `ant auth login` sign-in.
func TestLiveAnthropic(t *testing.T) {
	model := os.Getenv("LLM_LIVE_ANTHROPIC")
	if model == "" {
		t.Skip("set LLM_LIVE_ANTHROPIC=<model> to run against the Anthropic API")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	p, err := New(ctx, Config{Kind: Anthropic})
	if err != nil {
		t.Fatal(err)
	}
	ms, err := p.Models(ctx)
	if err != nil || len(ms) == 0 {
		t.Fatalf("models: %v %v", ms, err)
	}
	n := 0
	res, err := p.Stream(ctx, Request{Model: model, System: "Answer in one short sentence.", MaxTokens: 200,
		Messages: []Message{{User, "What colour is a clear daytime sky?"}}}, func(string) { n++ })
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d models; %d pieces; %q; stop=%s in=%d out=%d", len(ms), n, res.Text, res.StopReason, res.InputTokens, res.OutputTokens)
	if res.Text == "" || res.OutputTokens == 0 {
		t.Errorf("expected a reply with usage, got %+v", res)
	}
}
