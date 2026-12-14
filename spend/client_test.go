package spend

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAuditPostsCSVWithoutOtherProductKey(t *testing.T) {
	var auth, ct, path, q string
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ct, path, q = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), r.URL.Path, r.URL.RawQuery
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"monthly_usd":634.11,"savings_found_monthly_usd":456.82,"period":{"days":3},"unlock":"https://spend.tensorust.com/checkout"}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(KeyEnv, "")
	t.Setenv("TENSORUST_API_KEY", "k_other_product")
	c, err := New("", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	csv := []byte("date,model,input_tokens,output_tokens\n2026-11-01,gpt-4o,1000,10\n")
	r, err := Audit(context.Background(), c, csv)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" || ct != "text/csv" || path != "/audit" || q != "channel=sdk-go" || string(body) != string(csv) {
		t.Errorf("auth=%q ct=%q path=%q q=%q body=%q", auth, ct, path, q, body)
	}
	if r.MonthlyUSD != 634.11 || r.SavingsFoundMonthlyUSD != 456.82 || r.Period.Days != 3 {
		t.Errorf("decoded %+v", r)
	}
}

func TestPlanRoutesSendKey(t *testing.T) {
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c, _ := New("asp_live_x", WithBaseURL(srv.URL))
	if _, err := c.GetSavingsWithResponse(context.Background()); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer asp_live_x" || path != "/v1/savings" {
		t.Errorf("auth=%q path=%q", auth, path)
	}
}

// TestLiveAudit runs against production when TENSORUST_LIVE=1.
func TestLiveAudit(t *testing.T) {
	if os.Getenv("TENSORUST_LIVE") != "1" {
		t.Skip("set TENSORUST_LIVE=1")
	}
	c, _ := New("")
	r, err := Audit(context.Background(), c, []byte("date,model,input_tokens,output_tokens\n2026-11-01,gpt-4o,4000000,900000\n2026-11-02,gpt-4o,5200000,1100000\n"))
	if err != nil {
		t.Fatal(err)
	}
	if r.MonthlyUSD <= 0 || r.Unlock == "" {
		t.Errorf("live %+v", r)
	}
	t.Logf("monthly $%.2f, savings $%.2f/month", r.MonthlyUSD, r.SavingsFoundMonthlyUSD)
}
