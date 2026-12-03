package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xalgord/xalgorix/v4/internal/config"
)

func captureChatBody(t *testing.T, provider json.RawMessage) map[string]json.RawMessage {
	t.Helper()
	var captured map[string]json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &captured); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	client := NewClient(&config.Config{
		LLM:                "custom/anthropic/claude-opus-5",
		APIBase:            srv.URL + "/api/v1",
		APIKey:             "sk-test",
		MaxOutputTokens:    2048,
		OpenRouterProvider: provider,
	})
	if _, err := client.doChat([]Message{{Role: "user", Content: "hi"}}); err != nil {
		t.Fatalf("doChat: %v", err)
	}
	return captured
}

func TestDoChat_SendsOpenRouterProvider(t *testing.T) {
	const want = `{"only":["amazon-bedrock/us"],"allow_fallbacks":false,"zdr":true}`
	body := captureChatBody(t, json.RawMessage(want))
	got, ok := body["provider"]
	if !ok {
		t.Fatalf("provider missing from body: %v", body)
	}
	var gotObj, wantObj any
	_ = json.Unmarshal(got, &gotObj)
	_ = json.Unmarshal([]byte(want), &wantObj)
	if g, w := toJSON(t, gotObj), toJSON(t, wantObj); g != w {
		t.Fatalf("provider = %s, want %s", g, w)
	}
}

func TestDoChat_OmitsProviderWhenUnset(t *testing.T) {
	body := captureChatBody(t, nil)
	if _, ok := body["provider"]; ok {
		t.Fatalf("provider present with no config: %v", body)
	}
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
