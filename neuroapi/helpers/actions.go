// structure of an action that is used to control games
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#action
package helpers

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/gorilla/websocket"
)

type Action struct {
	Name        *string        `json:"name"`
	Description *string        `json:"description"`
	Schema      map[string]any `json:"schema,omitempty"`
}

// save actions alongside their associated connection
type ActionPair struct {
	Conn   *websocket.Conn
	Action Action
}

var ActionPairs []ActionPair

// validate a list of actions, can pass in a single element array
func ValidateActions(toValidate any) ([]Action, error) {
	// check if input is an array
	if _, ok := toValidate.([]any); ok != true {
		return nil, errors.New("expected to validate an array of actions")
	}

	// convert to the correct format using JSON as an IR
	b, err := json.Marshal(toValidate)
	if err != nil {
		return nil, err
	}
	var raws []json.RawMessage
	if err := json.Unmarshal(b, &raws); err != nil {
		return nil, err
	}

	// collect the correctly formatted actions
	actions := make([]Action, 0, len(raws))
	for _, raw := range raws {
		// validate actions individually
		dec := json.NewDecoder(bytes.NewReader(raw))
		var action Action
		if err := dec.Decode(&action); err != nil {
			return nil, err
		}

		// check for correct field values
		if action.Name == nil {
			return nil, errors.New("`name` field is required")
		}
		if action.Description == nil {
			return nil, errors.New("`description` field is required")
		}
		if action.Schema != nil {
			typ, ok := action.Schema["type"].(string)
			if ok != true || typ != "object" {
				return nil, errors.New("`schema.type` is required and must be the value `object`")
			}
		}

		actions = append(actions, action)
	}

	return actions, nil
}
