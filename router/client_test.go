package router

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouteSendsPromptAndOnlyRouterKey(t *testing.T) {
	var auth, ua, path string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ua, path = r.Header.Get("Authorization"), r.Header.Get("User-Agent"), r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"decision_id":"dec_1","demo":true,"model":"openai/gpt-4o-mini","est_savings_usd":0.004}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(KeyEnv, "")
	t.Setenv("TENSORUST_API_KEY", "k_other_product")
	c, err := New("", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	p := "What is 2+2?"
	r, err := c.RouteWithResponse(context.Background(), RouteJSONRequestBody{Prompt: &p})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" {
		t.Errorf("Authorization = %q, want none (TENSORUST_API_KEY must not be sent to the router)", auth)
	}
	if ua != "tensorust-go/"+Version || path != "/v1/route" || body["prompt"] != p {
		t.Errorf("ua=%q path=%q body=%v", ua, path, body)
	}
	if r.JSON200 == nil || r.JSON200.Model == nil || *r.JSON200.Model != "openai/gpt-4o-mini" {
		t.Fatalf("decoded %+v", r.JSON200)
	}
	t.Setenv(KeyEnv, "trk_test")
	c, _ = New("", WithBaseURL(srv.URL))
	if _, err := c.RouteWithResponse(context.Background(), RouteJSONRequestBody{Prompt: &p}); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer trk_test" {
		t.Errorf("Authorization = %q", auth)
	}
}
