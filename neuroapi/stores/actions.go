// structure of an action that is used to control games
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#action
package stores

import (
	"sync"

	"github.com/gorilla/websocket"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type Action struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Schema      map[string]any  `json:"schema,omitempty"`
	Game        string          `json:"-"`
	Conn        *websocket.Conn `json:"-"`
}

type ActionPair struct {
	// save actions alongside their associated connection
	Conn   *websocket.Conn
	Action Action
}

type ActionStore struct {
	Mu      sync.RWMutex
	Actions []Action
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (aps *ActionStore) unlockedInStore(conn *websocket.Conn, actName string, actGame string) int {
	for i, action := range aps.Actions {
		if action.Conn == conn && action.Name == actName && action.Game == actGame {
			return i
		}
	}
	return -1
}

func (aps *ActionStore) InStore(conn *websocket.Conn, actName string, actGame string) int {
	aps.Mu.RLock()
	defer aps.Mu.RUnlock()
	return aps.unlockedInStore(conn, actName, actGame)
}

func (aps *ActionStore) GetFromGame(gameName string) []string {
	// returns a list of action names under a game
	aps.Mu.RLock()
	defer aps.Mu.RUnlock()

	actionNames := []string{}
	for _, action := range aps.Actions {
		if gameName != action.Game {
			continue
		}

		actionNames = append(actionNames, action.Name)
	}

	return actionNames
}

func (aps *ActionStore) GetDescriptionFromGame(gameName string, actName string) string {
	aps.Mu.RLock()
	defer aps.Mu.RUnlock()

	for _, action := range aps.Actions {
		if gameName != action.Game || actName != action.Name {
			continue
		}

		return action.Description
	}
	return ""
}

func (aps *ActionStore) Register(conn *websocket.Conn, act Action) {
	aps.Mu.Lock()
	defer aps.Mu.Unlock()

	inStore := aps.unlockedInStore(conn, act.Name, act.Game)
	if inStore >= 0 {
		aps.Actions[inStore] = act
	} else {
		aps.Actions = append(aps.Actions, act)
	}
}

func (aps *ActionStore) Unregister(idx int) {
	aps.Mu.Lock()
	defer aps.Mu.Unlock()

	aps.Actions = append(aps.Actions[:idx], aps.Actions[idx+1:]...)
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewActionPairStore() *ActionStore {
	return &ActionStore{Actions: []Action{}}
}

var Actions = NewActionPairStore()
