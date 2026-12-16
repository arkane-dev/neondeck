// Package llm is the shared model layer for the cyberpunk_apps desktop apps.
//
// One interface, three kinds of provider:
//
//   - anthropic: Claude through Anthropic's API, with the official Go SDK.
//   - bedrock:   models on Amazon Bedrock. Claude through the Anthropic SDK's Bedrock clients,
//     every other model through Bedrock's Converse API. Credentials come from AWS profiles.
//   - openai:    any OpenAI-compatible API: OpenAI, OpenRouter, Ollama, vLLM, LM Studio.
//
// Every call streams. Text arrives through a callback as it's generated, and the call returns
// the full result when the model stops. Keys stay in Go: the webview never sees them.
package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Kind names a provider type.
type Kind string

const (
	Anthropic Kind = "anthropic"
	Bedrock   Kind = "bedrock"
	OpenAI    Kind = "openai"
)

// Config is one configured provider, as the app stores it.
type Config struct {
	ID   string `json:"id"`   // stable id, chosen by the app
	Kind Kind   `json:"kind"` // anthropic | bedrock | openai
	Name string `json:"name"` // shown in the UI

	// anthropic and openai. An empty key falls back to the environment
	// (ANTHROPIC_API_KEY, or the Anthropic SDK's other credential sources; OPENAI_API_KEY).
	APIKey  string `json:"apiKey,omitempty"`
	BaseURL string `json:"baseURL,omitempty"` // openai: required. anthropic: optional override.

	// bedrock. An empty profile uses the default AWS credential chain.
	Region  string `json:"region,omitempty"`
	Profile string `json:"profile,omitempty"`
}

// Model is one model a provider offers.
type Model struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Vendor string `json:"vendor,omitempty"` // for Bedrock: Anthropic, Meta, Amazon, …
}

// Role of a message in a conversation.
type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is one turn of a text conversation.
type Message struct {
	Role Role   `json:"role"`
	Text string `json:"text"`
}

// Request is one call to a model.
type Request struct {
	Model    string    `json:"model"`
	System   string    `json:"system,omitempty"`
	Messages []Message `json:"messages"`
	// MaxTokens caps the reply. 0 means the package default (DefaultMaxTokens).
	MaxTokens int `json:"maxTokens,omitempty"`
}

// DefaultMaxTokens is generous on purpose: every call streams, so there's no HTTP timeout to
// stay under, and a low cap cuts replies off mid-sentence.
const DefaultMaxTokens = 32000

// Result is what a finished call returns.
type Result struct {
	Text         string `json:"text"`
	StopReason   string `json:"stopReason"` // end_turn, max_tokens, refusal, … as the provider reports it
	InputTokens  int    `json:"inputTokens"`
	OutputTokens int    `json:"outputTokens"`
	// Model that answered. It can differ from the request's model when a refusal fallback answered.
	Model string `json:"model"`
}

// ErrRefused is returned (wrapped, with the provider's explanation) when a model declines.
var ErrRefused = errors.New("the model declined to answer")

// Provider is a configured connection to one provider.
type Provider interface {
	Config() Config
	// Models lists what the provider offers to this account.
	Models(ctx context.Context) ([]Model, error)
	// Stream runs one request. onText gets each piece of text as it arrives; it may be nil.
	Stream(ctx context.Context, req Request, onText func(string)) (Result, error)
}

// New builds a provider from its config.
func New(ctx context.Context, c Config) (Provider, error) {
	switch c.Kind {
	case Anthropic:
		return newAnthropic(c), nil
	case Bedrock:
		return newBedrock(ctx, c)
	case OpenAI:
		if strings.TrimSpace(c.BaseURL) == "" {
			return nil, fmt.Errorf("%s: an OpenAI-compatible provider needs a base URL", c.Name)
		}
		return newOpenAI(c), nil
	default:
		return nil, fmt.Errorf("unknown provider kind %q", c.Kind)
	}
}

func (r Request) maxTokens() int {
	if r.MaxTokens > 0 {
		return r.MaxTokens
	}
	return DefaultMaxTokens
}

func (r Request) validate() error {
	if r.Model == "" {
		return errors.New("no model chosen")
	}
	if len(r.Messages) == 0 {
		return errors.New("no messages to send")
	}
	return nil
}
