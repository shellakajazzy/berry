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

func (rs *RoutesStore) Register(key string, value func(conn *websocket.Conn, msg []byte, path string) error) {
	rs.Mu.Lock()
	defer rs.Mu.Unlock()
	rs.Routes[key] = value
}

func (rs *RoutesStore) Get(key string) func(conn *websocket.Conn, msg []byte, path string) error {
	rs.Mu.RLock()
	defer rs.Mu.RUnlock()
	return rs.Routes[key]
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewRoutesStore() *RoutesStore {
	return &RoutesStore{Routes: map[string]func(conn *websocket.Conn, msg []byte, path string) error{}}
}

var Routes = NewRoutesStore()
