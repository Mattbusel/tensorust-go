package uas

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Live tests call production. Run with TENSORUST_LIVE=1 and TENSORUST_UAS_API_KEY set.
func live(t *testing.T) (*ClientWithResponses, context.Context) {
	t.Helper()
	if os.Getenv("TENSORUST_LIVE") != "1" {
		t.Skip("set TENSORUST_LIVE=1 to call production")
	}
	c, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return c, ctx
}

// strict reports response fields the spec does not declare.
func strict(t *testing.T, body []byte, v any) {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		t.Logf("SPEC DRIFT: %v", err)
	}
}

func ok(t *testing.T, status int, body []byte, decoded bool) {
	t.Helper()
	if status != 200 || !decoded {
		t.Fatalf("status %d, decoded=%v: %.300s", status, decoded, body)
	}
}

func TestLiveMe(t *testing.T) {
	c, ctx := live(t)
	r, err := c.GetAccountWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &Account{})
}

func TestLiveAirspaceCheck(t *testing.T) {
	c, ctx := live(t)
	alt := 60.0
	r, err := c.AirspaceCheckWithResponse(ctx, nil, AirspaceCheckRequest{
		Points: []AirspacePoint{{Lat: 38.8977, Lon: -77.0365, AltM: &alt}},
	})
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &AirspaceResult{})
	t.Logf("airspace: %d hits", len(r.JSON200.Hits))
}
