// this is for associating games with clients, so that it can be determined to
// which sockets the action needs to be sent to
package stores

import (
	"slices"
	"sync"

	"github.com/gorilla/websocket"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type GamesStore struct {
	Mu    sync.RWMutex
	Games map[string][]*websocket.Conn
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (gs *GamesStore) unlockedInStore(key string, value *websocket.Conn) bool {
	for k, v := range gs.Games {
		if k != key {
			continue
		}

		if slices.Contains(v, value) == true {
			return true
		}
	}

	return false
}

func (gs *GamesStore) InStore(key string, value *websocket.Conn) bool {
	gs.Mu.RLock()
	defer gs.Mu.RUnlock()
	return gs.unlockedInStore(key, value)
}

func (gs *GamesStore) Register(key string, value *websocket.Conn) {
	gs.Mu.Lock()
	defer gs.Mu.Unlock()

	// do nothing if the value already exists in the store
	if gs.unlockedInStore(key, value) == true {
		return
	}

	// add the connection with its associated game
	gs.Games[key] = append(gs.Games[key], value)
}

func (gs *GamesStore) Unregister(key string, value *websocket.Conn) {
	gs.Mu.Lock()
	defer gs.Mu.Unlock()

	// do nothing if the value is not in the store
	if gs.unlockedInStore(key, value) == false {
		return
	}

	// remove the item
	index := -1
	for i, conn := range gs.Games[key] {
		if value == conn {
			index = i
			break
		}
	}
	// the value really wasn't in the store
	if index < 0 {
		return
	}

	// remove element at the index
	gs.Games[key] = append(gs.Games[key][:index], gs.Games[key][index+1:]...)
}

func (gs *GamesStore) NameGet(gameName string) []*websocket.Conn {
	gs.Mu.RLock()
	defer gs.Mu.RUnlock()

	conns := slices.Clone(gs.Games[gameName])
	return conns
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewGamesStore() *GamesStore {
	return &GamesStore{Games: map[string][]*websocket.Conn{}}
}

var Games = NewGamesStore()
var VoiceGames = NewGamesStore()
