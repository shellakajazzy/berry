// structure of an action that is used to control games
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#action
package helpers

import (
	"bytes"
	"encoding/json"
	"errors"
	"sync"

	"github.com/gorilla/websocket"
)

var ActionPairs = NewActionPairStore()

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

type ActionPairStore struct {
	Mu          sync.RWMutex
	ActionPairs []ActionPair
}

func NewActionPairStore() *ActionPairStore {
	return &ActionPairStore{ActionPairs: []ActionPair{}}
}

func (aps *ActionPairStore) InStoreUnlocked(conn *websocket.Conn, actName string) int {
	for i, actPair := range aps.ActionPairs {
		if actPair.Conn == conn && *actPair.Action.Name == actName {
			return i
		}
	}
	return -1
}

func (aps *ActionPairStore) InStore(conn *websocket.Conn, actName string) int {
	aps.Mu.RLock()
	defer aps.Mu.RUnlock()
	return aps.InStoreUnlocked(conn, actName)
}

func (aps *ActionPairStore) Register(conn *websocket.Conn, act Action) {
	aps.Mu.Lock()
	defer aps.Mu.Unlock()

	inStore := aps.InStoreUnlocked(conn, *act.Name)
	if inStore >= 0 {
		aps.ActionPairs[inStore].Action = act
	} else {
		aps.ActionPairs = append(aps.ActionPairs, ActionPair{Conn: conn, Action: act})
	}
}

func (aps *ActionPairStore) Unregister(idx int) {
	aps.Mu.Lock()
	defer aps.Mu.Unlock()

	aps.ActionPairs = append(aps.ActionPairs[:idx], aps.ActionPairs[idx+1:]...)
}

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
