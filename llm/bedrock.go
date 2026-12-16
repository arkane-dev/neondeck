package llm

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	anthbedrock "github.com/anthropics/anthropic-sdk-go/v2/bedrock"
	"github.com/anthropics/anthropic-sdk-go/v2/lib/betafallback"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awsbedrock "github.com/aws/aws-sdk-go-v2/service/bedrock"
	bedrocktypes "github.com/aws/aws-sdk-go-v2/service/bedrock/types"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	rttypes "github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
)

// Bedrock routes each model to the client that serves it best:
//
//   - Claude 4.7 and later with a plain "anthropic." id: the Anthropic SDK's Mantle client
//     (Bedrock's Messages API endpoint).
//   - Claude 4.7 and later with a geographic prefix ("global.anthropic.", "us.anthropic.", …):
//     the Anthropic SDK's bedrock-runtime client. Some models, such as Claude Fable 5.2, are
//     served only there.
//   - Every other model, older Claude included: Bedrock's Converse API. The current Anthropic
//     SDK sends an API version that Bedrock accepts only for Claude 4.7 and later.
type bedrockProvider struct {
	cfg     Config
	aws     aws.Config
	runtime *bedrockruntime.Client
	mantle  *anthbedrock.MantleClient
	claude  anthropic.Client // bedrock-runtime through the Anthropic SDK
}

func newBedrock(ctx context.Context, c Config) (*bedrockProvider, error) {
	if c.Region == "" {
		return nil, fmt.Errorf("%s: Bedrock needs a region", c.Name)
	}
	opts := []func(*config.LoadOptions) error{config.WithRegion(c.Region)}
	if c.Profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(c.Profile))
	}
	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("%s: AWS config: %w", c.Name, err)
	}
	mantle, err := anthbedrock.NewMantleClient(ctx, anthbedrock.MantleClientConfig{AWSRegion: c.Region, AWSProfile: c.Profile})
	if err != nil {
		return nil, fmt.Errorf("%s: Bedrock Mantle client: %w", c.Name, err)
	}
	return &bedrockProvider{
		cfg:     c,
		aws:     awsCfg,
		runtime: bedrockruntime.NewFromConfig(awsCfg),
		mantle:  mantle,
		claude:  anthropic.NewClient(anthbedrock.WithConfig(awsCfg)),
	}, nil
}

func (p *bedrockProvider) Config() Config { return p.cfg }

// Models lists the account's text models: on-demand foundation models, then inference
// profiles (the geographic "us." / "global." ids that newer models need).
func (p *bedrockProvider) Models(ctx context.Context) ([]Model, error) {
	cl := awsbedrock.NewFromConfig(p.aws)
	fm, err := cl.ListFoundationModels(ctx, &awsbedrock.ListFoundationModelsInput{
		ByOutputModality: bedrocktypes.ModelModalityText,
	})
	if err != nil {
		return nil, err
	}
	var out []Model
	for _, m := range fm.ModelSummaries {
		if !onDemand(m.InferenceTypesSupported) {
			continue
		}
		out = append(out, Model{ID: aws.ToString(m.ModelId), Name: aws.ToString(m.ModelName), Vendor: aws.ToString(m.ProviderName)})
	}
	var next *string
	for {
		ip, err := cl.ListInferenceProfiles(ctx, &awsbedrock.ListInferenceProfilesInput{NextToken: next})
		if err != nil {
			return out, err
		}
		for _, m := range ip.InferenceProfileSummaries {
			out = append(out, Model{ID: aws.ToString(m.InferenceProfileId), Name: aws.ToString(m.InferenceProfileName), Vendor: "inference profile"})
		}
		if next = ip.NextToken; next == nil {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func onDemand(types []bedrocktypes.InferenceType) bool {
	for _, t := range types {
		if t == bedrocktypes.InferenceTypeOnDemand {
			return true
		}
	}
	return false
}

func (p *bedrockProvider) Stream(ctx context.Context, req Request, onText func(string)) (Result, error) {
	switch route, base := bedrockRoute(req.Model); route {
	case routeMantle:
		return streamClaude(ctx, p.mantle.Beta.Messages, req, false, onText, bedrockFallback(req.Model, "anthropic.", base)...)
	case routeRuntimeClaude:
		prefix := strings.TrimSuffix(req.Model, base)
		return streamClaude(ctx, p.claude.Beta.Messages, req, false, onText, bedrockFallback(req.Model, prefix, base)...)
	default:
		return p.converse(ctx, req, onText)
	}
}

// bedrockFallback is the client-side refusal fallback: Bedrock has no server-side one. A
// declined request to a current Claude model is retried on Claude Opus 4.8, in the same region
// form as the request. State is per call, since each call here carries the whole conversation.
func bedrockFallback(model, prefix, base string) []option.RequestOption {
	if !takesFallback(base) {
		return nil
	}
	chain := []anthropic.BetaFallbackParam{{Model: prefix + "claude-opus-4-8"}}
	return []option.RequestOption{
		option.WithMiddleware(betafallback.BetaRefusalFallbackMiddleware(chain)),
		betafallback.WithBetaFallbackState(&betafallback.BetaFallbackState{}),
	}
}

type route int

const (
	routeConverse route = iota
	routeMantle
	routeRuntimeClaude
)

// claudeID matches a Bedrock Claude id and captures the first-party part, e.g.
// "us.anthropic.claude-opus-5-5" → "claude-opus-5-5".
var claudeID = regexp.MustCompile(`^(?:[a-z]+\.)?anthropic\.(claude-(?:opus|sonnet|haiku|fable|mythos)-(\d+)(?:-(\d+))?)(?:$|[-:])`)

// bedrockRoute picks the client for a model id, and returns the id's first-party part.
func bedrockRoute(model string) (route, string) {
	m := claudeID.FindStringSubmatch(model)
	if m == nil {
		return routeConverse, ""
	}
	major, _ := strconv.Atoi(m[2])
	minor := 0
	// A third number is a minor version only when it's short; a date (20250929) is not.
	if len(m[3]) > 0 && len(m[3]) <= 2 {
		minor, _ = strconv.Atoi(m[3])
	}
	modern := m[1] != "" && (strings.Contains(m[1], "fable") || strings.Contains(m[1], "mythos") || major > 4 || (major == 4 && minor >= 7))
	// Only the exact first-party id form goes to the SDK. Versioned ids ("…-v1:0") use Converse.
	if !modern || !strings.HasSuffix(model, m[1]) {
		return routeConverse, ""
	}
	if strings.HasPrefix(model, "anthropic.") {
		return routeMantle, m[1]
	}
	return routeRuntimeClaude, m[1]
}

// converse runs any Bedrock text model through the Converse streaming API.
func (p *bedrockProvider) converse(ctx context.Context, req Request, onText func(string)) (Result, error) {
	if err := req.validate(); err != nil {
		return Result{}, err
	}
	in := &bedrockruntime.ConverseStreamInput{
		ModelId:         aws.String(req.Model),
		InferenceConfig: &rttypes.InferenceConfiguration{MaxTokens: aws.Int32(int32(min(req.maxTokens(), 8192)))},
	}
	if req.System != "" {
		in.System = []rttypes.SystemContentBlock{&rttypes.SystemContentBlockMemberText{Value: req.System}}
	}
	for _, m := range req.Messages {
		role := rttypes.ConversationRoleUser
		if m.Role == Assistant {
			role = rttypes.ConversationRoleAssistant
		}
		in.Messages = append(in.Messages, rttypes.Message{
			Role:    role,
			Content: []rttypes.ContentBlock{&rttypes.ContentBlockMemberText{Value: m.Text}},
		})
	}
	out, err := p.runtime.ConverseStream(ctx, in)
	if err != nil {
		return Result{}, err
	}
	stream := out.GetStream()
	defer stream.Close()
	res := Result{Model: req.Model}
	var text strings.Builder
	for ev := range stream.Events() {
		switch e := ev.(type) {
		case *rttypes.ConverseStreamOutputMemberContentBlockDelta:
			if d, ok := e.Value.Delta.(*rttypes.ContentBlockDeltaMemberText); ok && d.Value != "" {
				text.WriteString(d.Value)
				if onText != nil {
					onText(d.Value)
				}
			}
		case *rttypes.ConverseStreamOutputMemberMessageStop:
			res.StopReason = string(e.Value.StopReason)
		case *rttypes.ConverseStreamOutputMemberMetadata:
			if u := e.Value.Usage; u != nil {
				res.InputTokens = int(aws.ToInt32(u.InputTokens))
				res.OutputTokens = int(aws.ToInt32(u.OutputTokens))
			}
		}
	}
	res.Text = text.String()
	if err := stream.Err(); err != nil {
		return res, err
	}
	return res, nil
}
