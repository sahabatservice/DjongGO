package djonggo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AIMessage represents a single message in an OpenAI-compatible chat conversation.
type AIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AIClientOptions configures a zero-SDK OpenAI-compatible AIClient.
type AIClientOptions struct {
	// APIKey is sent as the Bearer token in the Authorization header when non-empty.
	APIKey string
	// BaseURL is the OpenAI-compatible API base URL (default "https://api.openai.com/v1").
	BaseURL string
	// Model is the default model identifier (default "gpt-4o-mini").
	Model string
	// Timeout is the HTTP request timeout (default 30s).
	Timeout time.Duration
	// AllowPrivateURLs disables the IsSafeExternalURL SSRF guard (e.g. for local servers).
	AllowPrivateURLs bool
	// Transport optionally overrides HTTP execution for offline testing.
	Transport func(*http.Request) (*http.Response, error)
}

// AIChatResponse holds the parsed assistant reply from a chat completion request.
type AIChatResponse struct {
	Content string         `json:"content"`
	Model   string         `json:"model,omitempty"`
	Raw     map[string]any `json:"raw,omitempty"`
}

// AIClient calls OpenAI-compatible chat completion endpoints using net/http only.
type AIClient struct {
	APIKey           string
	BaseURL          string
	Model            string
	AllowPrivateURLs bool
	Transport        func(*http.Request) (*http.Response, error)

	client *http.Client
}

// NewAIClient creates an OpenAI-compatible AIClient with safe defaults.
func NewAIClient(opts AIClientOptions) *AIClient {
	baseURL := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	model := strings.TrimSpace(opts.Model)
	if model == "" {
		model = "gpt-4o-mini"
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &AIClient{
		APIKey:           opts.APIKey,
		BaseURL:          baseURL,
		Model:            model,
		AllowPrivateURLs: opts.AllowPrivateURLs,
		Transport:        opts.Transport,
		client:           &http.Client{Timeout: timeout},
	}
}

// Chat sends messages to POST <BaseURL>/chat/completions and returns the parsed reply.
// Unless AllowPrivateURLs is true, the target URL is enforced against IsSafeExternalURL.
func (c *AIClient) Chat(messages []AIMessage) (*AIChatResponse, error) {
	endpoint := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	if !c.AllowPrivateURLs && !IsSafeExternalURL(endpoint) {
		return nil, errors.New("AI endpoint URL blocked by SSRF guard")
	}

	payload, err := json.Marshal(map[string]any{
		"model":    c.Model,
		"messages": messages,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	var resp *http.Response
	if c.Transport != nil {
		resp, err = c.Transport(req)
	} else {
		cli := c.client
		if cli == nil {
			cli = &http.Client{Timeout: 30 * time.Second}
		}
		resp, err = cli.Do(req)
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("AI API returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(rawBytes)))
	}

	var raw map[string]any
	if err := json.Unmarshal(rawBytes, &raw); err != nil {
		return nil, err
	}

	out := &AIChatResponse{Raw: raw}
	if m, ok := raw["model"].(string); ok {
		out.Model = m
	}
	if choices, ok := raw["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if msg, ok := first["message"].(map[string]any); ok {
				if content, ok := msg["content"].(string); ok {
					out.Content = content
				}
			}
		}
	}
	return out, nil
}
