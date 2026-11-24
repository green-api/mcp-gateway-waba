package mcp

import (
	"encoding/json"
	"testing"
)

func TestRedactSettingsRemovesHiddenKeysOnly(t *testing.T) {
	out, err := redactSettings(json.RawMessage(`{"wid":"79001234567@c.us","webhookUrl":"https://example.com/hook","webhookUrlToken":"secret","incomingWebhook":"yes"}`))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("redacted settings are not a JSON object: %s", out)
	}
	for _, key := range hiddenSettingsKeys {
		if _, ok := got[key]; ok {
			t.Errorf("%s must be removed, got %v", key, got)
		}
	}
	if len(got) != 2 || got["webhookUrl"] != "https://example.com/hook" || got["incomingWebhook"] != "yes" {
		t.Errorf("other settings must stay unchanged, got %v", got)
	}
}

func TestRedactSettingsRefusesUnreadableResponse(t *testing.T) {
	for _, raw := range []string{`not json`, `[]`, `null`} {
		if _, err := redactSettings(json.RawMessage(raw)); err == nil {
			t.Errorf("redactSettings(%s) must fail instead of passing the response through", raw)
		}
	}
}
