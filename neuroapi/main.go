// - entry point for the program
// - sends input packets to the correct routes
// - starts background tasks

package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
	"github.com/shellakajazzy/berry/neuroapi/config"
	_ "github.com/shellakajazzy/berry/neuroapi/routes"
	"github.com/shellakajazzy/berry/neuroapi/stores"
	"github.com/shellakajazzy/berry/neuroapi/workers"
)

// setup main websocket handler
var upgrader = websocket.Upgrader{}

func handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	// receive messages
	for {
		path := r.URL.Path // path of the request
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}

		if err := stores.Routes.Get(path)(conn, msg, path); err != nil {
			fmt.Printf("Error detected. TODO: send error message back to client\n")
		}
	}
}

func main() {
	// get dotenv variables
	if err := godotenv.Load("./.env"); err != nil {
		log.Fatal(err)
	}

	// start background tasks
	go workers.SpeechToTextWorker()
	go workers.ActionsManagerWorker()

	// run handler
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(config.HOST, nil))
}
