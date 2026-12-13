package routes

import (
	"encoding/json"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/helpers"
)

func init() {
	RegCoreCmd("voice/start", CmdVoiceStart)
}

// voice route handler
// should only receive binary payloads
func VoiceRoute(conn *websocket.Conn, msg []byte) error {
	// runs every time a voice payload is received
	return nil
}

// "voice/start": https://github.com/VedalAI/neuro-sdk/blob/main/API/VOICE_CHAT.md#handshake
func CmdVoiceStart(conn *websocket.Conn, msg Message) error {
	// add the route
	newRoute := "/game/" + msg.Game + "/voice"
	helpers.Routes.Register(newRoute, VoiceRoute)

	// complete the handshake
	if err := conn.WriteJSON(map[string]any{
		"command": "voice/ready",
		"data": map[string]any{
			"sample_rate": 48000,
			"channels":    1,
		},
	}); err != nil {
		return err
	}

	return nil
}

// "voice/speakers/register": https://github.com/VedalAI/neuro-sdk/blob/main/API/VOICE_CHAT.md#registering-speakers
func CmdVoiceSpeakersRegister(conn *websocket.Conn, msg Message) error {
	// struct to demarshal the JSON data
	type VoiceSpeakersRegisterData struct {
		Speakers []helpers.Speaker `json:"speakers"`
	}
	data, err := json.Marshal(msg.Data)
	if err != nil {
		return err
	}
	var voiceSpeakersRegisterData VoiceSpeakersRegisterData
	if err := json.Unmarshal(data, &voiceSpeakersRegisterData); err != nil {
		return err
	}

	// save the speakers
	for _, speaker := range voiceSpeakersRegisterData.Speakers {
		helpers.Speakers.Register(helpers.Speaker{
			Id:      speaker.Id,
			Name:    speaker.Name,
			Game:    msg.Game,
			Samples: []float32{},
		})
	}

	return nil
}
