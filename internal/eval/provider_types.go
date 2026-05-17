package eval

import "context"

type CompletionRequest struct {
	Model        string
	SystemPrompt string
	UserPrompt   string
	Temperature  float64
	MaxTokens    int
}

type CompletionResponse struct {
	Content string
}

type Client interface {
	Name() string
	Complete(ctx context.Context, request CompletionRequest) (CompletionResponse, error)
}
