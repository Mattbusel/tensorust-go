package spend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Mattbusel/tensorust-go/internal/sdkcore"
)

//go:generate go run ../scripts/downconvert ../specs/spend.openapi.json ../specs/gen/spend.openapi30.json
//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 -config oapi-codegen.yaml ../specs/gen/spend.openapi30.json

// DefaultBaseURL is the production endpoint for this API.
const DefaultBaseURL = "https://spend.tensorust.com"

// KeyEnv is the environment variable read when New is given an empty key.
// TENSORUST_API_KEY is not read: AI Spend only accepts its own keys (asp_live_...).
const KeyEnv = "TENSORUST_SPEND_API_KEY"

// CheckoutURL is where a Team plan key comes from.
const CheckoutURL = "https://spend.tensorust.com/checkout?plan=team&channel=sdk-go"

// Version is the SDK release sent in the User-Agent header.
const Version = sdkcore.Version

// New returns a typed client for DefaultBaseURL that sends
// "Authorization: Bearer <apiKey>" and "User-Agent: tensorust-go/<version>".
//
// If apiKey is empty it is read from KeyEnv. FreeAudit and Audit work without a key;
// every /v1 route needs one.
func New(apiKey string, opts ...ClientOption) (*ClientWithResponses, error) {
	key := apiKey
	if key == "" {
		key = os.Getenv(KeyEnv)
	}
	all := append([]ClientOption{WithRequestEditorFn(RequestEditorFn(sdkcore.Editor(key)))}, opts...)
	return NewClientWithResponses(DefaultBaseURL, all...)
}

// AuditResult is the free audit answer: totals and the size of the savings found.
type AuditResult struct {
	Sources []string `json:"sources"`
	Period  struct {
		FirstDay string `json:"first_day"`
		LastDay  string `json:"last_day"`
		Days     int    `json:"days"`
	} `json:"period"`
	TotalUSD               float64  `json:"total_usd"`
	MonthlyUSD             float64  `json:"monthly_usd"`
	Models                 int      `json:"models"`
	SavingsFoundMonthlyUSD float64  `json:"savings_found_monthly_usd"`
	SavingsFoundYearlyUSD  float64  `json:"savings_found_yearly_usd"`
	SavingsPct             float64  `json:"savings_pct"`
	Recommendations        int      `json:"recommendations"`
	PricesAsOf             string   `json:"prices_as_of"`
	Unlock                 string   `json:"unlock"`
	IncludedWithPlan       []string `json:"included_with_plan"`
}

// Audit runs the free audit on a usage or billing export (OpenAI or Anthropic
// usage JSON, AWS CUR, Google Cloud billing export, Azure cost export,
// OpenRouter activity, or CSV with date, model, input_tokens, output_tokens; up
// to 4 MB). No key needed.
func Audit(ctx context.Context, c *ClientWithResponses, export []byte) (*AuditResult, error) {
	ct := "text/csv"
	if t := strings.TrimSpace(string(export)); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		ct = "application/json"
	}
	ch := "sdk-go"
	r, err := c.FreeAuditWithBodyWithResponse(ctx, &FreeAuditParams{Channel: &ch}, ct, bytes.NewReader(export))
	if err != nil {
		return nil, err
	}
	if r.StatusCode() != 200 {
		return nil, fmt.Errorf("ai spend audit: HTTP %d: %s", r.StatusCode(), strings.TrimSpace(string(r.Body)))
	}
	var out AuditResult
	if err := json.Unmarshal(r.Body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
