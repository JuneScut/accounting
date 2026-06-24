package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"accounting/apps/api/internal/classifier"
)

type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

type Client struct {
	config Config
	http   *http.Client
}

func New(config Config) *Client {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.deepseek.com"
	}
	if config.Model == "" {
		config.Model = "deepseek-v4-flash"
	}
	if config.Timeout <= 0 {
		config.Timeout = 15 * time.Second
	}

	return &Client{
		config: config,
		http:   &http.Client{Timeout: config.Timeout},
	}
}

func (c *Client) Classify(ctx context.Context, request classifier.Request) ([]classifier.Result, error) {
	if strings.TrimSpace(c.config.APIKey) == "" {
		return nil, errors.New("deepseek api key is not configured")
	}

	body := chatCompletionRequest{
		Model: c.config.Model,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: mustJSON(request)},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
		Temperature:    0.1,
		Stream:         false,
		Thinking:       map[string]string{"type": "disabled"},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.config.BaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("deepseek request failed with status %d: %s", resp.StatusCode, truncateErrorBody(respBody))
	}

	var completion chatCompletionResponse
	if err := json.Unmarshal(respBody, &completion); err != nil {
		return nil, err
	}
	if len(completion.Choices) == 0 {
		return nil, errors.New("deepseek response has no choices")
	}

	choice := completion.Choices[0]
	if choice.FinishReason != "stop" {
		return nil, fmt.Errorf("deepseek finish reason %q", choice.FinishReason)
	}
	if strings.TrimSpace(choice.Message.Content) == "" {
		return nil, errors.New("deepseek response content is empty")
	}

	var parsed classifyResponse
	if err := json.Unmarshal([]byte(choice.Message.Content), &parsed); err != nil {
		return nil, err
	}
	return parsed.Items, nil
}

const systemPrompt = `You classify personal accounting import items.
Return only a JSON object with an "items" array in this exact JSON shape:
{"items":[{"itemKey":"string","type":"expense|income|transfer|unknown","categoryId":123,"subcategoryId":456,"confidence":0.9,"reason":"short reason"}]}
Each result must use only category IDs provided in the input categories.
If uncertain, return type "unknown" with null categoryId and null subcategoryId.
Do not create categories. Do not return Markdown.`

type chatCompletionRequest struct {
	Model          string            `json:"model"`
	Messages       []message         `json:"messages"`
	ResponseFormat responseFormat    `json:"response_format"`
	Temperature    float64           `json:"temperature"`
	Stream         bool              `json:"stream"`
	Thinking       map[string]string `json:"thinking,omitempty"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatCompletionResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type classifyResponse struct {
	Items []classifier.Result `json:"items"`
}

func mustJSON(value any) string {
	payload, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(payload)
}

func truncateErrorBody(body []byte) string {
	const maxErrorBodyLength = 2048
	text := strings.TrimSpace(string(body))
	if len(text) <= maxErrorBodyLength {
		return text
	}
	return text[:maxErrorBodyLength] + "...(truncated)"
}
