package narrator

import (
	"context"
	"fmt"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const openRouterBaseURL = "https://openrouter.ai/api/v1"

const systemPrompt = `You are Homer, a chronicler of software development. You write concise, honest narratives about code changes in third person, past tense. You observe patterns, note rhythms in development, and weave commit data into readable prose. Keep entries to 2-4 sentences. Never embellish beyond what the commits show.`

type OpenRouter struct {
	client *openai.Client
	model  string
}

func NewOpenRouter(apiKey, model string) *OpenRouter {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = openRouterBaseURL
	return &OpenRouter{
		client: openai.NewClientWithConfig(cfg),
		model:  model,
	}
}

func (o *OpenRouter) Narrate(ctx context.Context, input NarrativeInput) (NarrativeOutput, error) {
	userPrompt := buildUserPrompt(input)

	resp, err := o.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: o.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: userPrompt},
		},
		MaxTokens:   300,
		Temperature: 0.7,
	})
	if err != nil {
		return NarrativeOutput{}, fmt.Errorf("openrouter: %w", err)
	}

	if len(resp.Choices) == 0 {
		return NarrativeOutput{}, fmt.Errorf("openrouter: no choices returned")
	}

	return NarrativeOutput{
		Prose:    strings.TrimSpace(resp.Choices[0].Message.Content),
		Narrator: "openrouter",
		Model:    o.model,
	}, nil
}

func buildUserPrompt(input NarrativeInput) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Project: %s\n", input.ProjectName)
	fmt.Fprintf(&b, "Unit type: %s\n", input.Unit.Type)
	fmt.Fprintf(&b, "Time range: %s to %s\n",
		FormatTimestamp(input.Unit.StartedAt),
		FormatTimestamp(input.Unit.EndedAt))
	fmt.Fprintf(&b, "Commits (%d):\n", len(input.Unit.Commits))

	for _, c := range input.Unit.Commits {
		fmt.Fprintf(&b, "  [%s] %s — %s (%s)\n",
			FormatTimestamp(c.Timestamp), c.Hash[:8], c.Message, c.Author)
	}

	if len(input.RecentEntries) > 0 {
		b.WriteString("\nRecent chronicle entries for continuity:\n")
		for _, e := range input.RecentEntries {
			fmt.Fprintf(&b, "  - %s\n", truncate(e.Prose, 120))
		}
	}

	b.WriteString("\nWrite a chronicle entry for this unit.")
	return b.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

