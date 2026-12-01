// core channel that handles everything in:
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md

package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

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
// does not have a lock because it is only appended to before the main()
// function, never through websocket commands that can run concurrently
var CoreCmds = map[string]func(conn *websocket.Conn, msg Message) error{}

func RegCoreCmd(key string, value func(conn *websocket.Conn, msg Message) error) {
	CoreCmds[key] = value
}

func init() {
	helpers.Routes.Register("/", CoreRoute)

	RegCoreCmd("actions/register", CmdActionsRegister)
	RegCoreCmd("actions/unregister", CmdActionsUnregister)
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
		helpers.ActionPairs.Register(conn, action)
	}

	return nil
}

// "actions/unregister": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#unregister-actions
func CmdActionsUnregister(conn *websocket.Conn, msg Message) error {
	// get the names
	namesAny, ok := msg.Data["action_names"]
	if ok != true {
		return errors.New("expected field `action_names` in `data`")
	}
	arr, ok := namesAny.([]any)
	if ok != true {
		return errors.New("expected `action_names` to be an array")
	}
	names := make([]string, len(arr))
	for i, v := range arr {
		s, ok := v.(string)
		if ok != true {
			return fmt.Errorf("`action_names[%d]` is not a string", i)
		}
		names[i] = s
	}

	// unregister the names
	for _, name := range names {
		idx := helpers.ActionPairs.InStore(conn, name)
		if idx >= 0 {
			helpers.ActionPairs.Unregister(idx)
		}
	}

	return nil
}
