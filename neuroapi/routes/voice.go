// for voice side channels, as specified in:
// https://github.com/VedalAI/neuro-sdk/blob/main/API/VOICE_CHAT.md
package routes

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/helpers"
)

// ========================================================================= //
//                                   INIT                                    //
// ========================================================================= //

func init() {
	RegCoreCmd("voice/start", CmdVoiceStart)
}

// ========================================================================= //
//                                  ROUTES                                   //
// ========================================================================= //

// voice route handler
// should only receive binary payloads
func VoiceRoute(conn *websocket.Conn, msg []byte, path string) error {
	// runs every time a voice payload is received

	// flags from the specification
	if msg[0] != 1 || msg[1] == 0 {
		return nil
	}

	// info to get the speaker
	gameName := strings.Split(path, "/")[1]
	speakerId := binary.LittleEndian.Uint16(msg[2:4])

	// turn samples into float32 slice
	sampleBytes := msg[4:]
	var samples []float32
	if len(sampleBytes)%4 != 0 {
		return nil
	}
	for i := range len(sampleBytes) / 4 {
		samples = append(
			samples,
			math.Float32frombits(binary.LittleEndian.Uint32(sampleBytes[i*4:(i*4)+4])),
		)
	}

	// get access to the speakers store
	helpers.Speakers.Mu.Lock()
	defer helpers.Speakers.Mu.Unlock()

	// add samples to the store
	for _, storeSpeaker := range helpers.Speakers.Speakers {
		if storeSpeaker.Id != speakerId || storeSpeaker.Game != gameName {
			continue
		}

		storeSpeaker.Samples = append(storeSpeaker.Samples, samples...)
		return nil
	}

	// speaker not found, but do not error out, would spam the client with errors
	return nil
}

// ========================================================================= //
//                                 COMMANDS                                  //
// ========================================================================= //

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
	// check for correct JSON data
	type VoiceSpeakersRegisterData struct {
		// struct to demarshal the JSON data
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
