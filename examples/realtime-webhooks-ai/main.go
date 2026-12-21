// Example realtime-webhooks-ai demonstrates DjongGO's SSE LiveHub (/__djong/live),
// HMAC-SHA256 webhooks with replay protection, zero-SDK OpenAI-compatible AIClient,
// CircuitBreaker fault isolation, Prometheus telemetry (/__djong/metrics), and Studio (/__djong/studio).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Realtime Webhooks & AI Example").
		UseDefaults().
		EnableTelemetry()

	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	if webhookSecret == "" {
		webhookSecret = "whsec_djonggo_demo_secret"
	}
	webhooks := djonggo.NewWebhooks(webhookSecret)

	// Open the circuit after 2 consecutive upstream failures and probe again after 15s.
	breaker := djonggo.NewCircuitBreaker(djonggo.CircuitBreakerOptions{
		FailureThreshold: 2,
		ResetTimeout:     15 * time.Second,
		HalfOpenMaxCalls: 1,
	})

	// Configure AIClient. When OPENAI_API_KEY is unset, use an offline mock transport
	// so the example runs cleanly without external network access.
	aiOpts := djonggo.AIClientOptions{
		APIKey:  os.Getenv("OPENAI_API_KEY"),
		BaseURL: os.Getenv("OPENAI_BASE_URL"),
		Model:   "gpt-4o-mini",
		Timeout: 15 * time.Second,
	}
	if aiOpts.APIKey == "" {
		aiOpts.Transport = func(req *http.Request) (*http.Response, error) {
			mockBody := `{"model":"gpt-4o-mini","choices":[{"message":{"role":"assistant","content":"Offline mock reply from DjongGO AIClient."}}]}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(mockBody)),
				Request:    req,
			}, nil
		}
	}
	aiClient := djonggo.NewAIClient(aiOpts)

	// Service index listing application and built-in DjongGO endpoints.
	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{
			"ok": true,
			"endpoints": map[string]string{
				"live_sse":         "GET /__djong/live",
				"metrics":          "GET /__djong/metrics",
				"studio":           "GET /__djong/studio",
				"publish_event":    "POST /events/publish",
				"sign_webhook":     "POST /webhooks/sign",
				"receive_webhook":  "POST /webhooks/receive",
				"ai_chat":          "POST /ai/chat",
				"resilience_state": "GET /resilience/status",
				"resilience_reset": "POST /resilience/reset",
			},
		})
	})

	// Broadcast a realtime event to all connected /__djong/live SSE clients.
	app.Post("/events/publish", func(c *djonggo.Context) {
		eventName, _ := c.Body["event"].(string)
		if strings.TrimSpace(eventName) == "" {
			eventName = "notification"
		}
		delivered := app.Live.Publish(eventName, c.Body["data"])
		c.JSON(http.StatusOK, map[string]any{
			"ok":        true,
			"event":     eventName,
			"delivered": delivered,
			"clients":   app.Live.ClientCount(),
		})
	})

	// Sign a JSON payload using HMAC-SHA256 for webhook testing.
	app.Post("/webhooks/sign", func(c *djonggo.Context) {
		raw, err := json.Marshal(c.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON payload"})
			return
		}
		ts := time.Now().Unix()
		sig := webhooks.Sign(raw, ts)
		c.JSON(http.StatusOK, map[string]any{
			"ok":        true,
			"timestamp": ts,
			"signature": "sha256=" + sig,
			"payload":   c.Body,
		})
	})

	// Verify an inbound HMAC-SHA256 webhook with a 300-second replay window
	// and broadcast verified deliveries to SSE subscribers.
	app.Post("/webhooks/receive", func(c *djonggo.Context) {
		sig := c.Header("X-Webhook-Signature")
		tsRaw := c.Header("X-Webhook-Timestamp")
		ts, err := strconv.ParseInt(strings.TrimSpace(tsRaw), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, map[string]any{
				"ok":    false,
				"error": "Missing or invalid X-Webhook-Timestamp header",
			})
			return
		}

		raw, err := json.Marshal(c.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON payload"})
			return
		}
		if !webhooks.Verify(raw, sig, ts, 300) {
			c.JSON(http.StatusUnauthorized, map[string]any{
				"ok":    false,
				"error": "Invalid or expired webhook signature",
			})
			return
		}

		delivered := app.Live.Publish("webhook.verified", c.Body)
		c.JSON(http.StatusOK, map[string]any{
			"ok":        true,
			"verified":  true,
			"delivered": delivered,
		})
	})

	// Call the OpenAI-compatible AIClient guarded by the CircuitBreaker.
	// Send {"prompt":"Hello","simulate_failure":true} to trip the circuit breaker.
	app.Post("/ai/chat", func(c *djonggo.Context) {
		prompt, _ := c.Body["prompt"].(string)
		if strings.TrimSpace(prompt) == "" {
			prompt = "Summarize DjongGO in one sentence."
		}
		simulateFailure, _ := c.Body["simulate_failure"].(bool)

		var reply *djonggo.AIChatResponse
		err := breaker.Execute(func() error {
			if simulateFailure {
				return errors.New("simulated upstream AI outage")
			}
			var chatErr error
			reply, chatErr = aiClient.Chat([]djonggo.AIMessage{
				{Role: "system", Content: "You are a concise backend assistant."},
				{Role: "user", Content: prompt},
			})
			return chatErr
		})
		if err != nil {
			status := http.StatusBadGateway
			if errors.Is(err, djonggo.ErrCircuitOpen) {
				status = http.StatusServiceUnavailable
			}
			c.JSON(status, map[string]any{
				"ok":            false,
				"error":         err.Error(),
				"circuit_state": breaker.State(),
			})
			return
		}

		app.Live.Publish("ai.reply", map[string]any{
			"model":   reply.Model,
			"content": reply.Content,
		})
		c.JSON(http.StatusOK, map[string]any{
			"ok":            true,
			"model":         reply.Model,
			"content":       reply.Content,
			"circuit_state": breaker.State(),
		})
	})

	// Inspect current circuit breaker state and active SSE client count.
	app.Get("/resilience/status", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{
			"ok":            true,
			"circuit_state": breaker.State(),
			"sse_clients":   app.Live.ClientCount(),
		})
	})

	// Manually reset the circuit breaker back to the closed state.
	app.Post("/resilience/reset", func(c *djonggo.Context) {
		breaker.Reset()
		c.JSON(http.StatusOK, map[string]any{
			"ok":            true,
			"circuit_state": breaker.State(),
		})
	})

	port := djonggo.EnvInt("PORT", 3002)
	log.Printf("Realtime Webhooks & AI Example listening on http://127.0.0.1:%d", port)
	log.Printf("Studio: http://127.0.0.1:%d/__djong/studio | Metrics: /__djong/metrics | Live SSE: /__djong/live", port)
	if err := app.Listen("127.0.0.1", port); err != nil {
		log.Fatal(err)
	}
}
