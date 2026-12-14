package feed

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestKybCheckPostsBody(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/kyb" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"decision":"clear"}`))
	}))
	defer srv.Close()
	c, err := New("urp_test", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	var body KybCheckJSONRequestBody
	if err := json.Unmarshal([]byte(`{"company":{"name":"Acme Trading Ltd","country":"GB"},"owners":[{"name":"Jane Doe","type":"person","pct":60}]}`), &body); err != nil {
		t.Fatal(err)
	}
	res, err := c.KybCheckWithResponse(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode() != 200 || got["company"].(map[string]any)["name"] != "Acme Trading Ltd" || got["owners"].([]any)[0].(map[string]any)["pct"] != float64(60) {
		t.Fatalf("status %d body %v", res.StatusCode(), got)
	}
}
