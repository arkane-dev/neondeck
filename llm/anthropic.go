package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// fallbackModels are the models that take the server-side refusal fallback. A request to one
// of them that a safety classifier declines is answered by a fallback model in the same call.
// The fallbacks parameter is sent only to these, and only on Anthropic's own API.
var fallbackModels = []string{"claude-fable-5-2", "claude-fable-5-1", "claude-opus-5-5", "claude-opus-5", "claude-sonnet-5-5"}

func takesFallback(model string) bool {
	for _, m := range fallbackModels {
		if model == m {
			return true
		}
	}
	return false
}

type anthropicProvider struct {
	cfg    Config
	client anthropic.Client
}

func newAnthropic(c Config) *anthropicProvider {
	var opts []option.RequestOption
	if c.APIKey != "" {
		opts = append(opts, option.WithAPIKey(c.APIKey))
	}
	if c.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(c.BaseURL))
	}
	return &anthropicProvider{cfg: c, client: anthropic.NewClient(opts...)}
}

func (p *anthropicProvider) Config() Config { return p.cfg }

func (p *anthropicProvider) Models(ctx context.Context) ([]Model, error) {
	var out []Model
	it := p.client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
	for it.Next() {
		m := it.Current()
		out = append(out, Model{ID: m.ID, Name: m.DisplayName, Vendor: "Anthropic"})
	}
	return out, it.Err()
}

func (p *anthropicProvider) Stream(ctx context.Context, req Request, onText func(string)) (Result, error) {
	return streamClaude(ctx, p.client.Beta.Messages, req, takesFallback(req.Model), onText)
}

// claudeParams turns a Request into the SDK's params. Thinking and effort are left unset, so
// each model runs its own default (adaptive thinking on current models).
func claudeParams(req Request) anthropic.BetaMessageNewParams {
	msgs := make([]anthropic.BetaMessageParam, 0, len(req.Messages))
	for _, m := range req.Messages {
		block := anthropic.NewBetaTextBlock(m.Text)
		if m.Role == Assistant {
			msgs = append(msgs, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{
				Content: []anthropic.BetaContentBlockParamUnion{block},
			}})
		} else {
			msgs = append(msgs, anthropic.NewBetaUserMessage(block))
		}
	}
	params := anthropic.BetaMessageNewParams{
		Model:     req.Model,
		MaxTokens: int64(req.maxTokens()),
		Messages:  msgs,
	}
	if req.System != "" {
		params.System = []anthropic.BetaTextBlockParam{{Text: req.System}}
	}
	return params
}

// streamClaude runs one streaming request through any of the SDK's Claude clients:
// Anthropic's API, Bedrock Mantle or Bedrock runtime. They share the Beta message service.
func streamClaude(ctx context.Context, svc anthropic.BetaMessageService, req Request, fallback bool, onText func(string), opts ...option.RequestOption) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	params := claudeParams(req)
	if fallback {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}

	stream := svc.NewStreaming(ctx, params, opts...)
	defer stream.Close()
	msg := anthropic.BetaMessage{}
	var text strings.Builder
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return Result{}, err
		}
		if d, ok := ev.AsAny().(anthropic.BetaRawContentBlockDeltaEvent); ok {
			if t, ok := d.Delta.AsAny().(anthropic.BetaTextDelta); ok && t.Text != "" {
				text.WriteString(t.Text)
				if onText != nil {
					onText(t.Text)
				}
			}
		}
	}
	if err := stream.Err(); err != nil {
		return Result{Text: text.String()}, err
	}
	res := Result{
		Text:         text.String(),
		StopReason:   string(msg.StopReason),
		InputTokens:  int(msg.Usage.InputTokens),
		OutputTokens: int(msg.Usage.OutputTokens),
		Model:        string(msg.Model),
	}
	if msg.StopReason == anthropic.BetaStopReasonRefusal {
		why := msg.StopDetails.Explanation
		if why == "" {
			why = string(msg.StopDetails.Category)
		}
		return res, fmt.Errorf("%w: %s", ErrRefused, why)
	}
	return res, nil
}
