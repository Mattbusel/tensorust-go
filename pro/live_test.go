package pro

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Live tests call production. Run with TENSORUST_LIVE=1 and TENSORUST_PRO_API_KEY set.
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

func TestLiveVerifyKey(t *testing.T) {
	c, ctx := live(t)
	r, err := c.SbomGetVerifyKeyWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ok(t, r.StatusCode(), r.Body, r.JSON200 != nil)
	strict(t, r.Body, &VerifyKey{})
}

func TestLiveMeWithoutKeyIs401(t *testing.T) {
	if os.Getenv("TENSORUST_LIVE") != "1" {
		t.Skip("set TENSORUST_LIVE=1 to call production")
	}
	t.Setenv(KeyEnv, "")
	t.Setenv("TENSORUST_API_KEY", "")
	_, ctx := live(t)
	c, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.AccountGetMeWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode() != 401 || r.JSON401 == nil {
		t.Fatalf("status %d, JSON401=%v: %.300s", r.StatusCode(), r.JSON401, r.Body)
	}
	strict(t, r.Body, r.JSON401)
	t.Logf("401 error: %+v", *r.JSON401)
}
