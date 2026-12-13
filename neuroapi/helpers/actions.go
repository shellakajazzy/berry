// structure of an action that is used to control games
// https://github.com/VedalAI/neuro-sdk/blob/main/API/SPECIFICATION.md#action
package helpers

import (
	"sync"

	"github.com/gorilla/websocket"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type Action struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema,omitempty"`
}

type ActionPair struct {
	// save actions alongside their associated connection
	Conn   *websocket.Conn
	Action Action
}

type ActionPairStore struct {
	Mu          sync.RWMutex
	ActionPairs []ActionPair
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (aps *ActionPairStore) InStoreUnlocked(conn *websocket.Conn, actName string) int {
	for i, actPair := range aps.ActionPairs {
		if actPair.Conn == conn && actPair.Action.Name == actName {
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

	inStore := aps.InStoreUnlocked(conn, act.Name)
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

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewActionPairStore() *ActionPairStore {
	return &ActionPairStore{ActionPairs: []ActionPair{}}
}

var ActionPairs = NewActionPairStore()
