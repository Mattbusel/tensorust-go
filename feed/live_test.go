package feed

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Live tests call production. Run with TENSORUST_LIVE=1 and TENSORUST_FEED_API_KEY set.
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

func TestLiveScreen(t *testing.T) {
	c, ctx := live(t)
	r, err := c.ScreenWithResponse(ctx, &ScreenParams{Name: "Huawei Technologies"})
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &ScreenResponse{})
	t.Logf("screen: %d results", len(r.JSON200.Results))
}

func TestLiveEvidenceKey(t *testing.T) {
	c, ctx := live(t)
	r, err := c.EvidenceKeyWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &EvidenceKey{})
}

func TestLiveStatus(t *testing.T) {
	c, ctx := live(t)
	r, err := c.StatusWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &StatusResponse{})
}
