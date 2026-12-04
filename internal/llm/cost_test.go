package llm

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xalgord/xalgorix/v4/internal/config"
)

// costAfter sends one chat per reply body to a fake OpenAI-compatible server
// and returns the client's spend afterwards.
func costAfter(t *testing.T, cfg *config.Config, replies ...string) float64 {
	t.Helper()
	next := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(replies[next]))
		next++
	}))
	defer srv.Close()

	cfg.LLM = "custom/amazon/ergo-1.0"
	cfg.APIBase = srv.URL + "/api/v1"
	cfg.APIKey = "sk-test"
	cfg.MaxOutputTokens = 2048
	client := NewClient(cfg)
	for range replies {
		if _, _, err := client.ChatWithUsage([]Message{{Role: "user", Content: "hi"}}); err != nil {
			t.Fatalf("ChatWithUsage: %v", err)
		}
	}
	return client.CostUSD()
}

func assertUSD(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("CostUSD = %.9f, want %.9f", got, want)
	}
}

func TestCostUSD_UsesReportedCost(t *testing.T) {
	// The reported cost wins over the token prices: it already reflects caching.
	got := costAfter(t, &config.Config{PriceInputPerMTok: 1, PriceOutputPerMTok: 3},
		`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":100000,"completion_tokens":1000,"cost":0.0123}}`)
	assertUSD(t, got, 0.0123)
}

func TestCostUSD_AddsUpstreamCostForBYOK(t *testing.T) {
	got := costAfter(t, &config.Config{PriceInputPerMTok: 1, PriceOutputPerMTok: 3},
		`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":10,"cost":0.001,"is_byok":true,"cost_details":{"upstream_inference_cost":0.02}}}`)
	assertUSD(t, got, 0.021)
}

func TestCostUSD_PricesResponsesWithoutCost(t *testing.T) {
	got := costAfter(t, &config.Config{PriceInputPerMTok: 1, PriceOutputPerMTok: 3},
		`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":100000,"completion_tokens":1000,"cost":0.05}}`,
		`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":200000,"completion_tokens":2000}}`)
	// 0.05 reported + 200k input at $1/M + 2k output at $3/M.
	assertUSD(t, got, 0.05+0.2+0.006)
}
