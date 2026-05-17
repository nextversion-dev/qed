package eval

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenAICompatibleClientComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"choices\":[{\"message\":{\"role\":\"assistant\",\"content\":\"hello\"}}]}"))
	}))
	defer server.Close()

	client := OpenAICompatibleClient{
		BaseURL:    server.URL,
		APIKey:     "key",
		HTTPClient: server.Client(),
	}
	response, err := client.Complete(context.Background(), CompletionRequest{
		Model:        "gpt-test",
		SystemPrompt: "be helpful",
		UserPrompt:   "say hello",
	})
	if err != nil {
		t.Fatalf("complete error: %v", err)
	}
	if response.Content != "hello" {
		t.Fatalf("unexpected response: %s", response.Content)
	}
}

func TestAnthropicClientComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"content\":[{\"type\":\"text\",\"text\":\"judge output\"}]}"))
	}))
	defer server.Close()

	client := AnthropicClient{
		BaseURL:    server.URL,
		APIKey:     "key",
		HTTPClient: server.Client(),
	}
	response, err := client.Complete(context.Background(), CompletionRequest{
		Model:      "claude-test",
		UserPrompt: "score this",
		MaxTokens:  128,
	})
	if err != nil {
		t.Fatalf("complete error: %v", err)
	}
	if response.Content != "judge output" {
		t.Fatalf("unexpected response: %s", response.Content)
	}
}
