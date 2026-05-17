package eval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type OpenAICompatibleClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRequest struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
}

type openAIResponse struct {
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
}

func (c OpenAICompatibleClient) Name() string {
	return "openai-compatible"
}

func (c OpenAICompatibleClient) Complete(ctx context.Context, request CompletionRequest) (CompletionResponse, error) {
	response := CompletionResponse{}
	err := error(nil)
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{}
	}
	baseURL := strings.TrimSpace(c.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	apiKey := strings.TrimSpace(c.APIKey)
	if apiKey == "" {
		err = errors.New("openai-compatible api key is required")
	}
	reqBody := openAIRequest{
		Model: request.Model,
		Messages: []openAIMessage{
			{
				Role:    "system",
				Content: request.SystemPrompt,
			},
			{
				Role:    "user",
				Content: request.UserPrompt,
			},
		},
		Temperature: request.Temperature,
		MaxTokens:   request.MaxTokens,
	}
	bodyBytes := []byte{}
	if err == nil {
		bodyBytes, err = json.Marshal(reqBody)
	}
	httpRequest := (*http.Request)(nil)
	httpResponse := (*http.Response)(nil)
	if err == nil {
		httpRequest, err = http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(bodyBytes))
	}
	if err == nil {
		httpRequest.Header.Set("Authorization", "Bearer "+apiKey)
		httpRequest.Header.Set("Content-Type", "application/json")
		httpResponse, err = client.Do(httpRequest)
	}
	bodyResponse := []byte{}
	if err == nil {
		bodyResponse, err = io.ReadAll(httpResponse.Body)
	}
	if httpResponse != nil && httpResponse.Body != nil {
		closeErr := httpResponse.Body.Close()
		if err == nil && closeErr != nil {
			err = closeErr
		}
	}
	if err == nil && httpResponse.StatusCode >= 300 {
		err = fmt.Errorf("openai-compatible request failed: %s: %s", httpResponse.Status, string(bodyResponse))
	}
	parsed := openAIResponse{}
	if err == nil {
		err = json.Unmarshal(bodyResponse, &parsed)
	}
	if err == nil {
		if len(parsed.Choices) == 0 {
			err = errors.New("openai-compatible response has no choices")
		}
	}
	if err == nil {
		response.Content = parsed.Choices[0].Message.Content
	}
	return response, err
}
