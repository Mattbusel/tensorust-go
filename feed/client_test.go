package feed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type seen struct{ auth, ua, path, query string }

func server(t *testing.T, got *seen) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = seen{r.Header.Get("Authorization"), r.Header.Get("User-Agent"), r.URL.Path, r.URL.RawQuery}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestNewSetsAuthAndUserAgent(t *testing.T) {
	var got seen
	srv := server(t, &got)
	t.Setenv(KeyEnv, "")
	t.Setenv("TENSORUST_API_KEY", "")
	c, err := New("k_explicit", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.ScreenWithResponse(ctx, &ScreenParams{Name: "Acme & Co"}); err != nil {
		t.Fatal(err)
	}
	if got.auth != "Bearer k_explicit" {
		t.Errorf("Authorization = %q", got.auth)
	}
	if got.ua != "tensorust-go/"+Version {
		t.Errorf("User-Agent = %q", got.ua)
	}
	if want := "/v1/screen?name=Acme%20%26%20Co"; got.path+"?"+got.query != want && got.path != want {
		t.Errorf("URL = %s?%s, want %s", got.path, got.query, want)
	}
}

func TestNewReadsKeyFromEnv(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ product, fallback, want string }{
		{"k_product", "k_fallback", "Bearer k_product"},
		{"", "k_fallback", "Bearer k_fallback"},
		{"", "", ""},
	} {
		var got seen
		srv := server(t, &got)
		t.Setenv(KeyEnv, tc.product)
		t.Setenv("TENSORUST_API_KEY", tc.fallback)
		c, err := New("", WithBaseURL(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.ScreenWithResponse(ctx, &ScreenParams{Name: "Acme & Co"}); err != nil {
			t.Fatal(err)
		}
		if got.auth != tc.want {
			t.Errorf("product=%q fallback=%q: Authorization = %q, want %q", tc.product, tc.fallback, got.auth, tc.want)
		}
	}
}

func TestDefaultBaseURL(t *testing.T) {
	c, err := New("x")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.ClientInterface.(*Client).Server; got != DefaultBaseURL+"/" {
		t.Errorf("Server = %q, want %q", got, DefaultBaseURL+"/")
	}
}
