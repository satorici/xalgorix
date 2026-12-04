package agent

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xalgord/xalgorix/v4/internal/config"
	"github.com/xalgord/xalgorix/v4/internal/llm"
)

func TestOverBudget_StopsAtCostCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1000,"completion_tokens":10,"cost":0.6}}`))
	}))
	defer srv.Close()

	cfg := &config.Config{
		LLM:                "custom/amazon/ergo-1.0",
		APIBase:            srv.URL + "/api/v1",
		APIKey:             "sk-test",
		MaxOutputTokens:    2048,
		MaxCostUSD:         1,
		PriceInputPerMTok:  1,
		PriceOutputPerMTok: 3,
	}
	a := &Agent{cfg: cfg, client: llm.NewClient(cfg), scanBudget: newScanBudget()}
	chat := func() {
		if _, _, err := a.client.ChatWithUsage([]llm.Message{{Role: "user", Content: "hi"}}); err != nil {
			t.Fatalf("ChatWithUsage: %v", err)
		}
	}

	chat()
	if over, why := a.overBudget(0); over {
		t.Fatalf("stopped at $0.60 of a $1 cap: %s", why)
	}
	chat()
	over, why := a.overBudget(0)
	if !over || !strings.Contains(why, "$1.2000 spent") {
		t.Fatalf("overBudget = %v %q, want a stop at $1.20", over, why)
	}
	if got := a.CostUSD(); got < 1.199 || got > 1.201 {
		t.Fatalf("CostUSD = %v, want 1.2", got)
	}
}
