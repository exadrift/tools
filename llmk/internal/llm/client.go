// Package llm provides the client used to make LLM calls.
//
// All calls go through the official OpenAI SDK
// (github.com/openai/openai-go), pointed at the base URL from the llmk
// configuration file.
package llm

import (
	"context"
	"fmt"
	"strings"
	"text/template"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"

	"github.com/exadrift/llmk/internal/config"
)

// translatePrompt is the template rendered into the user prompt for
// translation requests.
const translatePrompt = "translate the following into {{ .Language }}: {{ .Input }}"

// translatePromptTmpl is the parsed translation prompt template. Parsing can
// only fail because the template is a constant.
var translatePromptTmpl = template.Must(template.New("translate").Parse(translatePrompt))

// translatePromptData are the values supplied to translatePromptTmpl.
type translatePromptData struct {
	Language string
	Input    string
}

// Client wraps the official OpenAI client and the configured conversational
// model.
type Client struct {
	sdk   openai.Client
	model string
}

// New builds an LLM client from the loaded configuration.
func New(cfg *config.Config) (*Client, error) {
	if cfg.APIBaseURL == "" {
		return nil, fmt.Errorf("api_base_url is not set in the llmk config")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api_key is not set in the llmk config")
	}
	if cfg.ChatModel == "" {
		return nil, fmt.Errorf("chat_model is not set in the llmk config")
	}

	sdk := openai.NewClient(
		option.WithBaseURL(cfg.APIBaseURL),
		option.WithAPIKey(cfg.APIKey),
	)
	return &Client{sdk: sdk, model: cfg.ChatModel}, nil
}

// SDK exposes the underlying OpenAI client for future command implementations.
func (c *Client) SDK() openai.Client {
	return c.sdk
}

// Translate renders the translation prompt for input and asks the configured
// conversational model to translate it into language, returning the
// translated phrase.
func (c *Client) Translate(ctx context.Context, input, language string) (string, error) {
	var prompt strings.Builder
	if err := translatePromptTmpl.Execute(&prompt, translatePromptData{
		Language: language,
		Input:    input,
	}); err != nil {
		return "", fmt.Errorf("rendering translation prompt: %w", err)
	}

	completion, err := c.sdk.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: shared.ChatModel(c.model),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt.String()),
		},
	})
	if err != nil {
		return "", fmt.Errorf("calling model %q: %w", c.model, err)
	}
	if len(completion.Choices) == 0 {
		return "", fmt.Errorf("model %q returned no completions", c.model)
	}
	return completion.Choices[0].Message.Content, nil
}
