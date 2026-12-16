# llm

The shared model layer for the cyberpunk_apps desktop apps. A Go module: `github.com/arkane-dev/neondeck/llm`.

One interface, three kinds of provider:

| Kind | What | Client |
|---|---|---|
| `anthropic` | Claude through Anthropic's API | Anthropic's official Go SDK |
| `bedrock` | Any text model on Amazon Bedrock | Claude 4.7 and later: the Anthropic SDK's Bedrock clients (Mantle, or bedrock-runtime for `global.` and `us.` ids). Every other model: Bedrock's Converse API |
| `openai` | Any OpenAI-compatible API: OpenAI, OpenRouter, Ollama, vLLM, LM Studio | Plain HTTP |

Every call streams. Text arrives through a callback as it's generated, and the call returns the full result.

```go
p, err := llm.New(ctx, llm.Config{Kind: llm.Anthropic})
res, err := p.Stream(ctx, llm.Request{
	Model:    "claude-opus-5-5",
	Messages: []llm.Message{{Role: llm.User, Text: "Hello"}},
}, func(t string) { fmt.Print(t) })
```

- **Credentials.** An empty API key falls back to the environment: `ant auth login` or `ANTHROPIC_API_KEY` for Anthropic, `OPENAI_API_KEY` for OpenAI. Bedrock uses AWS profiles (`~/.aws`), with a region and an optional profile name.
- **Refusals.** A declined request returns an error wrapping `llm.ErrRefused`. Current Claude models (Opus 5.5, Opus 5, Sonnet 5.5, Fable 5.1 and 5.2) get a refusal fallback: server-side on Anthropic's API, client-side on Bedrock (to Claude Opus 4.8).
- **Defaults.** Thinking and effort are left to each model's own defaults. `max_tokens` defaults to 32,000 for Claude and Bedrock, and isn't sent to OpenAI-compatible servers unless set.

## Use it from an app

Projects expect this repo in a folder named `sharable_assets`, beside them:

```sh
go mod edit -require=github.com/arkane-dev/neondeck/llm@v0.0.0 -replace=github.com/arkane-dev/neondeck/llm=../sharable_assets/llm
```

## Test

```sh
go test ./...                                         # fake servers, no network
LLM_LIVE_OLLAMA=qwen3:30b go test -run Live ./...      # against a local Ollama
```

Anthropic and Bedrock have no live test yet. They need credentials.
