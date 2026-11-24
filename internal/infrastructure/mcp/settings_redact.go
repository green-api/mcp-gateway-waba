package mcp

import (
	"encoding/json"
	"errors"
)

type resultFilter func(json.RawMessage) (json.RawMessage, error)

var errUnreadableSettings = errors.New(unreadableSettingsText)

func redactSettings(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return raw, nil
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(raw, &settings); err != nil || settings == nil {
		return nil, errUnreadableSettings
	}
	for _, key := range hiddenSettingsKeys {
		delete(settings, key)
	}
	return json.Marshal(settings)
}
