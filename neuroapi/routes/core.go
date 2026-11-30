// core channel that handles everything in:
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md

package routes

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/helpers"
)

// structure of a message sent to the core route
type Message struct {
	Command *string        `json:"command"`
	Game    *string        `json:"game"`
	Data    map[string]any `json:"data,omitempty"`
}

// maps command names to functions
var CoreCmds = map[string]func(conn *websocket.Conn, msg Message) error{}

func RegCoreCmd(key string, value func(conn *websocket.Conn, msg Message) error) {
	CoreCmds[key] = value
}

func init() {
	helpers.RegRoute("/", CoreRoute)
	RegCoreCmd("/actions/register", CmdActionsRegister)
}

// main route handler
func CoreRoute(conn *websocket.Conn, msg []byte) error {
	// the core route will only accept messages that match the JSON spec from:
	// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#neuro-api-specification
	dec := json.NewDecoder(bytes.NewReader(msg))
	var m Message
	if err := dec.Decode(&m); err != nil {
		return err // propogate error when
	}
	if m.Command == nil {
		return errors.New("Expected a string in field `command`")
	}
	if m.Game == nil {
		return errors.New("Expected a string in field `game`")
	}

	// pass the connection and message to the corerect command handler
	if err := CoreCmds[*m.Command](conn, m); err != nil {
		return err
	}

	// return no error
	return nil
}

// "actions/register": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#register-actions
func CmdActionsRegister(conn *websocket.Conn, msg Message) error {
	// receive actions from the data section of the message
	unvalidatedActions, ok := msg.Data["actions"]
	if ok != true {
		return errors.New("Could not find field `actions` in `data`")
	}

	// validate actions before registering any of them
	actions, err := helpers.ValidateActions(unvalidatedActions)
	if err != nil {
		return err
	}

	// register the actions
	for _, action := range actions {
		skip := false
		for _, regdActionPair := range helpers.ActionPairs {
			// replace action with updated version if it already exists
			if action.Name == regdActionPair.Action.Name && conn == regdActionPair.Conn {
				regdActionPair = helpers.ActionPair{
					Conn:   conn,
					Action: action,
				}
				skip = true
			}
		}
		if skip == true {
			continue
		}

		helpers.ActionPairs = append(helpers.ActionPairs, helpers.ActionPair{
			Conn:   conn,
			Action: action,
		})
	}

	return nil
}
