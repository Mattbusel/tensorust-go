package pro

import "github.com/Mattbusel/tensorust-go/internal/sdkcore"

//go:generate go run ../scripts/downconvert ../specs/pro.openapi.json ../specs/gen/pro.openapi30.json
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 -config oapi-codegen.yaml ../specs/gen/pro.openapi30.json

// DefaultBaseURL is the production endpoint for this API.
const DefaultBaseURL = "https://sbom.tensorust.com"

// KeyEnv is the environment variable read when New is given an empty key.
// TENSORUST_API_KEY is read after it.
const KeyEnv = "TENSORUST_PRO_API_KEY"

// Version is the SDK release sent in the User-Agent header.
const Version = sdkcore.Version

// Base URLs for the other Pro products that share this API. Pass one with
// WithBaseURL to New; DefaultBaseURL is SBOM Attest Pro.
const (
	SBOMBaseURL   = "https://sbom.tensorust.com"
	BudgetBaseURL = "https://budget.tensorust.com"
	FinBaseURL    = "https://fin.tensorust.com"
	ScoutBaseURL  = "https://scout.tensorust.com"
)

// New returns a typed client for DefaultBaseURL that sends
// "Authorization: Bearer <apiKey>" and "User-Agent: tensorust-go/<version>"
// on every request.
//
// If apiKey is empty it is read from KeyEnv, then TENSORUST_API_KEY. With no
// key at all, requests are sent without Authorization (public endpoints only).
//
// opts are the generated client options, applied after the defaults:
// WithBaseURL, WithHTTPClient and WithRequestEditorFn.
func New(apiKey string, opts ...ClientOption) (*ClientWithResponses, error) {
	key := sdkcore.ResolveKey(apiKey, KeyEnv)
	all := append([]ClientOption{WithRequestEditorFn(RequestEditorFn(sdkcore.Editor(key)))}, opts...)
	return NewClientWithResponses(DefaultBaseURL, all...)
}
