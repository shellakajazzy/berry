// core channel that handles everything in:
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md
package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/stores"
)

// ========================================================================= //
//                                   INIT                                    //
// ========================================================================= //

// structure of a message sent to the core route
type Message struct {
	Command string         `json:"command"`
	Game    string         `json:"game"`
	Data    map[string]any `json:"data,omitempty"`
}

// maps command names to functions
// does not have a lock because it is only appended to before the main()
// function, never through websocket commands that can run concurrently
var CoreCmds = map[string]func(conn *websocket.Conn, msg Message) error{}

func RegCoreCmd(key string, value func(conn *websocket.Conn, msg Message) error) {
	CoreCmds[key] = value
}

// register the route and core commands
func init() {
	stores.Routes.Register("/", CoreRoute)

	RegCoreCmd("startup", CmdStartup)
	RegCoreCmd("context", CmdContext)
	RegCoreCmd("actions/register", CmdActionsRegister)
	RegCoreCmd("actions/unregister", CmdActionsUnregister)
}

// ========================================================================= //
//                                  ROUTES                                   //
// ========================================================================= //

// main route handler
func CoreRoute(conn *websocket.Conn, msg []byte, path string) error {
	// the core route will only accept messages that match the JSON spec from:
	// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#neuro-api-specification
	dec := json.NewDecoder(bytes.NewReader(msg))
	var m Message
	if err := dec.Decode(&m); err != nil {
		return err // propogate error when
	}

	// pass the connection and message to the corerect command handler
	if err := CoreCmds[m.Command](conn, m); err != nil {
		return err
	}

	// return no error
	return nil
}

// ========================================================================= //
//                                 COMMANDS                                  //
// ========================================================================= //

// "startup": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#startup
func CmdStartup(conn *websocket.Conn, msg Message) error {
	// pairs a connection with a game
	stores.Games.Register(msg.Game, conn)
	fmt.Println("Registered game: " + msg.Game)

	// send ack back to client to complete handshake
	if err := conn.WriteJSON(map[string]any{
		"command": "startup",
		"data": map[string]any{
			"session": map[string]any{
				"sessionId":   fmt.Sprintf("%p", conn), // use the pointer as the sessionId
				"characterId": os.Getenv("CHARACTERID"),
				"displayName": os.Getenv("DISPLAYNAME"),
			},
		},
	}); err != nil {
		return err
	}

	return nil
}

// "context": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#context
func CmdContext(conn *websocket.Conn, msg Message) error {
	// get context information
	ctxMsg, ok := msg.Data["message"].(string)
	if ok != true {
		return errors.New("Requires `message` field in `data` of type string")
	}
	silent, ok := msg.Data["silent"].(bool)
	if ok != true {
		return errors.New("Requires `silent` field in `data` of type boolean")
	}

	stores.Events.Register(ctxMsg, msg.Game, silent)

	return nil
}

// "actions/register": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#register-actions
func CmdActionsRegister(conn *websocket.Conn, msg Message) error {
	// check for correct JSON data
	type ActionsRegisterData struct {
		Actions []stores.Action `json:"actions"`
	}
	data, err := json.Marshal(msg.Data)
	if err != nil {
		return err
	}
	var actionsRegisterData ActionsRegisterData
	if err := json.Unmarshal(data, &actionsRegisterData); err != nil {
		return err
	}

	// register the actions
	for i, action := range actionsRegisterData.Actions {
		actionsRegisterData.Actions[i].Game = msg.Game
		stores.Actions.Register(conn, action)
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
		idx := stores.Actions.InStore(conn, name, msg.Game)
		if idx >= 0 {
			stores.Actions.Unregister(idx)
		}
	}

	return nil
}

// "actions/force": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#force-actions
func CmdActionsForce(conn *websocket.Conn, msg Message) error {
	return nil
}

// "actions/result": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#action-result
func CmdActionsResult(conn *websocket.Conn, msg Message) error {
	return nil
}

// "speech/started": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#speech-started
func CmdSpeechStarted(conn *websocket.Conn, msg Message) error {
	return nil
}

// "speech/ended": https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#speech-ended
func CmdSpeechEnded(conn *websocket.Conn, msg Message) error {
	return nil
}
