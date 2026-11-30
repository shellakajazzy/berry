package helpers

import "github.com/gorilla/websocket"

var Routes = map[string]func(conn *websocket.Conn, msg []byte) error{}

func RegRoute(key string, value func(conn *websocket.Conn, msg []byte) error) {
	Routes[key] = value
}
