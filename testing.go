package djonggo

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
)

// TestResponse wraps an httptest.ResponseRecorder with ergonomic helpers.
type TestResponse struct {
	Status  int
	Headers http.Header
	Body    []byte
}

// Text returns the response body as a string.
func (r *TestResponse) Text() string { return string(r.Body) }

// JSON unmarshals the response body into dst.
func (r *TestResponse) JSON(dst any) error { return json.Unmarshal(r.Body, dst) }

// TestClient executes in-process HTTP requests against an App without opening
// a network socket.
type TestClient struct {
	app *App
}

// NewTestClient creates an in-process TestClient for app.
func NewTestClient(app *App) *TestClient {
	return &TestClient{app: app}
}

// Do dispatches an arbitrary *http.Request against the App.
func (tc *TestClient) Do(req *http.Request) *TestResponse {
	rec := httptest.NewRecorder()
	tc.app.ServeHTTP(rec, req)
	return &TestResponse{
		Status:  rec.Code,
		Headers: rec.Header(),
		Body:    rec.Body.Bytes(),
	}
}

// Get sends an in-process GET request.
func (tc *TestClient) Get(path string, headers ...map[string]string) *TestResponse {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	applyHeaders(req, headers...)
	return tc.Do(req)
}

// PostJSON sends an in-process POST request with a JSON-encoded body.
func (tc *TestClient) PostJSON(path string, body any, headers ...map[string]string) *TestResponse {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	applyHeaders(req, headers...)
	return tc.Do(req)
}

// RPC invokes a registered Zero-API RPC action at POST /__djong/rpc/<action>.
func (tc *TestClient) RPC(action string, input map[string]any, headers ...map[string]string) *TestResponse {
	if input == nil {
		input = map[string]any{}
	}
	return tc.PostJSON("/__djong/rpc/"+action, input, headers...)
}

// applyHeaders copies optional request headers onto req.
func applyHeaders(req *http.Request, headers ...map[string]string) {
	if len(headers) == 0 || headers[0] == nil {
		return
	}
	for k, v := range headers[0] {
		req.Header.Set(k, v)
	}
}
