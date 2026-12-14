package router

import (
	"os"

	"github.com/Mattbusel/tensorust-go/internal/sdkcore"
)

//go:generate go run ../scripts/downconvert ../specs/router.openapi.json ../specs/gen/router.openapi30.json
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 -config oapi-codegen.yaml ../specs/gen/router.openapi30.json

// DefaultBaseURL is the production endpoint for this API.
const DefaultBaseURL = "https://router.tensorust.com"

// KeyEnv is the environment variable read when New is given an empty key.
// Unlike the other packages, TENSORUST_API_KEY is not read: the router only
// accepts its own keys (trk_...).
const KeyEnv = "TENSORUST_ROUTER_API_KEY"

// Version is the SDK release sent in the User-Agent header.
const Version = sdkcore.Version

// New returns a typed client for DefaultBaseURL that sends
// "Authorization: Bearer <apiKey>" and "User-Agent: tensorust-go/<version>"
// on every request.
//
// If apiKey is empty it is read from KeyEnv. With no key, Route, Decide and
// CheckGrounding run as the rate-limited keyless demo.
//
// opts are the generated client options, applied after the defaults:
// WithBaseURL, WithHTTPClient and WithRequestEditorFn.
func New(apiKey string, opts ...ClientOption) (*ClientWithResponses, error) {
	key := apiKey
	if key == "" {
		key = os.Getenv(KeyEnv)
	}
	all := append([]ClientOption{WithRequestEditorFn(RequestEditorFn(sdkcore.Editor(key)))}, opts...)
	return NewClientWithResponses(DefaultBaseURL, all...)
}
