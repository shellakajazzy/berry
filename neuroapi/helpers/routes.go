// these handle routes for websocket URLs and pass them to the correct handlers
package helpers

import (
	"sync"

	"github.com/gorilla/websocket"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type RoutesStore struct {
	Mu     sync.RWMutex
	Routes map[string]func(conn *websocket.Conn, msg []byte, path string) error
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (routesStore *RoutesStore) Register(key string, value func(conn *websocket.Conn, msg []byte, path string) error) {
	routesStore.Mu.Lock()
	defer routesStore.Mu.Unlock()
	routesStore.Routes[key] = value
}

func (routesStore *RoutesStore) Get(key string) func(conn *websocket.Conn, msg []byte, path string) error {
	routesStore.Mu.RLock()
	defer routesStore.Mu.RUnlock()
	return routesStore.Routes[key]
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewRoutesStore() *RoutesStore {
	return &RoutesStore{Routes: map[string]func(conn *websocket.Conn, msg []byte, path string) error{}}
}

var Routes = NewRoutesStore()
