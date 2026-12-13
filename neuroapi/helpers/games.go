// this is for associating games with clients, so that it can be determined to
// which sockets the action needs to be sent to
package helpers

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

func (gamesStore *GamesStore) InStoreUnlocked(key string, value *websocket.Conn) bool {
	for k, v := range gamesStore.Games {
		if k != key {
			continue
		}

		if slices.Contains(v, value) == true {
			return true
		}
	}

	return false
}

func (gamesStore *GamesStore) InStore(key string, value *websocket.Conn) bool {
	gamesStore.Mu.RLock()
	defer gamesStore.Mu.RUnlock()
	return gamesStore.InStoreUnlocked(key, value)
}

func (gamesStore *GamesStore) Register(key string, value *websocket.Conn) {
	gamesStore.Mu.Lock()
	defer gamesStore.Mu.Unlock()

	// do nothing if the value already exists in the store
	if gamesStore.InStoreUnlocked(key, value) == true {
		return
	}

	// add the connection with its associated game
	gamesStore.Games[key] = append(gamesStore.Games[key], value)
}

func (gamesStore *GamesStore) Unregister(key string, value *websocket.Conn) {
	gamesStore.Mu.Lock()
	defer gamesStore.Mu.Unlock()

	// do nothing if the value is not in the store
	if gamesStore.InStoreUnlocked(key, value) == false {
		return
	}

	// remove the item
	index := -1
	for i, conn := range gamesStore.Games[key] {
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
	gamesStore.Games[key] = append(gamesStore.Games[key][:index], gamesStore.Games[key][index+1:]...)
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewGamesStore() *GamesStore {
	return &GamesStore{Games: map[string][]*websocket.Conn{}}
}

var Games = NewGamesStore()
