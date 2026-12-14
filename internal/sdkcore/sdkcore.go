// Package sdkcore holds the shared plumbing behind every tensorust-go client:
// version, API key resolution and the auth/User-Agent request editor.
package sdkcore

import (
	"context"
	"net/http"
	"os"
)

// Version is the SDK release, sent in the User-Agent header.
const Version = "0.4.0"

// UserAgent is the User-Agent value every client sends.
const UserAgent = "tensorust-go/" + Version

// FallbackEnv is read when the product-specific variable is empty.
const FallbackEnv = "TENSORUST_API_KEY"

// ResolveKey returns key if non-empty, else the value of productEnv, else the
// value of TENSORUST_API_KEY. An empty result means unauthenticated requests.
func ResolveKey(key, productEnv string) string {
	if key != "" {
		return key
	}
	if v := os.Getenv(productEnv); v != "" {
		return v
	}
	return os.Getenv(FallbackEnv)
}

// Editor returns a request editor that sets the User-Agent and, when key is
// non-empty, the Authorization: Bearer header.
func Editor(key string) func(context.Context, *http.Request) error {
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", UserAgent)
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		return nil
	}
}
