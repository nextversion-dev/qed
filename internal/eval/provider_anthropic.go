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

type AnthropicClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model       string             `json:"model"`
	System      string             `json:"system,omitempty"`
	Messages    []anthropicMessage `json:"messages"`
	Temperature float64            `json:"temperature,omitempty"`
	MaxTokens   int                `json:"max_tokens"`
}

type anthropicResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

func (c AnthropicClient) Name() string {
	return "anthropic"
}

func (c AnthropicClient) Complete(ctx context.Context, request CompletionRequest) (CompletionResponse, error) {
	response := CompletionResponse{}
	err := error(nil)
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{}
	}
	baseURL := strings.TrimSpace(c.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	apiKey := strings.TrimSpace(c.APIKey)
	if apiKey == "" {
		err = errors.New("anthropic api key is required")
	}
	maxTokens := request.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 512
	}
	reqBody := anthropicRequest{
		Model:  request.Model,
		System: request.SystemPrompt,
		Messages: []anthropicMessage{
			{
				Role:    "user",
				Content: request.UserPrompt,
			},
		},
		Temperature: request.Temperature,
		MaxTokens:   maxTokens,
	}
	bodyBytes := []byte{}
	if err == nil {
		bodyBytes, err = json.Marshal(reqBody)
	}
	httpRequest := (*http.Request)(nil)
	httpResponse := (*http.Response)(nil)
	if err == nil {
		httpRequest, err = http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/messages", bytes.NewReader(bodyBytes))
	}
	if err == nil {
		httpRequest.Header.Set("x-api-key", apiKey)
		httpRequest.Header.Set("anthropic-version", "2023-06-01")
		httpRequest.Header.Set("content-type", "application/json")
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
		err = fmt.Errorf("anthropic request failed: %s: %s", httpResponse.Status, string(bodyResponse))
	}
	parsed := anthropicResponse{}
	if err == nil {
		err = json.Unmarshal(bodyResponse, &parsed)
	}
	if err == nil {
		if len(parsed.Content) == 0 {
			err = errors.New("anthropic response has no content")
		}
	}
	if err == nil {
		response.Content = parsed.Content[0].Text
	}
	return response, err
}
