package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
)

// openaiProvider speaks the OpenAI Chat Completions wire format, which OpenAI, OpenRouter,
// Ollama, vLLM and LM Studio all serve. Plain HTTP: no SDK, since the format is small and
// every server implements a slightly different subset of it.
type openaiProvider struct {
	cfg    Config
	base   string
	client *http.Client
}

func newOpenAI(c Config) *openaiProvider {
	return &openaiProvider{cfg: c, base: strings.TrimRight(c.BaseURL, "/"), client: http.DefaultClient}
}

func (p *openaiProvider) Config() Config { return p.cfg }

func (p *openaiProvider) key() string {
	if p.cfg.APIKey != "" {
		return p.cfg.APIKey
	}
	return os.Getenv("OPENAI_API_KEY")
}

func (p *openaiProvider) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.base+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if k := p.key(); k != "" {
		req.Header.Set("Authorization", "Bearer "+k)
	}
	res, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		defer res.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("%s %s: %s: %s", method, path, res.Status, apiError(msg))
	}
	return res, nil
}

// apiError pulls the message out of an OpenAI-style error body, or returns the body.
func apiError(body []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	return strings.TrimSpace(string(body))
}

func (p *openaiProvider) Models(ctx context.Context) ([]Model, error) {
	res, err := p.do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var body struct {
		Data []struct {
			ID      string `json:"id"`
			Name    string `json:"name"` // OpenRouter
			OwnedBy string `json:"owned_by"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, err
	}
	out := make([]Model, 0, len(body.Data))
	for _, m := range body.Data {
		name := m.Name
		if name == "" {
			name = m.ID
		}
		out = append(out, Model{ID: m.ID, Name: name, Vendor: m.OwnedBy})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model         string        `json:"model"`
	Messages      []chatMessage `json:"messages"`
	MaxTokens     int           `json:"max_tokens,omitempty"`
	Stream        bool          `json:"stream"`
	StreamOptions *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options,omitempty"`
}

type chatChunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (p *openaiProvider) Stream(ctx context.Context, req Request, onText func(string)) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	body := chatRequest{Model: req.Model, Stream: true}
	// Local servers (Ollama) treat max_tokens as a hard cap on a small default context, so
	// only send it when the caller set one.
	if req.MaxTokens > 0 {
		body.MaxTokens = req.MaxTokens
	}
	body.StreamOptions = &struct {
		IncludeUsage bool `json:"include_usage"`
	}{true}
	if req.System != "" {
		body.Messages = append(body.Messages, chatMessage{"system", req.System})
	}
	for _, m := range req.Messages {
		body.Messages = append(body.Messages, chatMessage{string(m.Role), m.Text})
	}
	res, err := p.do(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return Result{}, err
	}
	defer res.Body.Close()

	out := Result{Model: req.Model}
	var text strings.Builder
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var c chatChunk
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			return out, fmt.Errorf("bad stream chunk: %w", err)
		}
		if c.Error != nil {
			out.Text = text.String()
			return out, fmt.Errorf("stream error: %s", c.Error.Message)
		}
		if c.Model != "" {
			out.Model = c.Model
		}
		for _, ch := range c.Choices {
			if t := ch.Delta.Content; t != "" {
				text.WriteString(t)
				if onText != nil {
					onText(t)
				}
			}
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				out.StopReason = *ch.FinishReason
			}
		}
		if c.Usage != nil {
			out.InputTokens, out.OutputTokens = c.Usage.PromptTokens, c.Usage.CompletionTokens
		}
	}
	out.Text = text.String()
	if err := sc.Err(); err != nil {
		return out, err
	}
	return out, nil
}
