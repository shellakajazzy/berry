// for voice side channels, as specified in:
// https://github.com/VedalAI/neuro-sdk/blob/main/API/VOICE_CHAT.md
package routes

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/config"
	"github.com/shellakajazzy/berry/neuroapi/stores"
	"github.com/shellakajazzy/berry/neuroapi/workers"
)

// ========================================================================= //
//                                   INIT                                    //
// ========================================================================= //

func init() {
	RegCoreCmd("voice/start", CmdVoiceStart)
	RegCoreCmd("voice/speakers/register", CmdVoiceSpeakersRegister)
}

// ========================================================================= //
//                                  ROUTES                                   //
// ========================================================================= //

// voice route handler
// should only receive binary payloads
func VoiceRoute(conn *websocket.Conn, msg []byte, path string) error {
	// runs every time a voice payload is received
	// flags from the specification
	if msg[0] != 1 || msg[1] != 0 {
		return nil
	}

	// info to get the speaker
	gameName := strings.Split(path, "/")[2]
	speakerId := binary.LittleEndian.Uint16(msg[2:4])
	stores.VoiceGames.Register(gameName, conn)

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
	stores.Speakers.Mu.Lock()
	defer stores.Speakers.Mu.Unlock()

	// add samples to the store
	for i, storeSpeaker := range stores.Speakers.Speakers {
		if storeSpeaker.Id != speakerId || storeSpeaker.Game != gameName {
			continue
		}

		// update speaker with new samples, rms, and timestamp
		stores.Speakers.Speakers[i].Samples = append(storeSpeaker.Samples, samples...)
		var sum float64
		for _, sample := range stores.Speakers.Speakers[i].Samples {
			sum = sum + (float64(sample) * float64(sample))
		}
		stores.Speakers.Speakers[i].SampleRMS = math.Sqrt(
			sum / float64(len(stores.Speakers.Speakers[i].Samples)),
		)
		stores.Speakers.Speakers[i].EditTs = time.Now().UnixMilli()

		// check if interrupting
		if workers.ActionManagerContexts["Speech"].Cancel != nil &&
			len(stores.Speakers.Speakers[i].Samples) > config.INTERRUPTIONLENGTH &&
			stores.Speakers.Speakers[i].SampleRMS > config.RMSCUTOFF {

			(*workers.ActionManagerContexts["Speech"].Cancel)()
			workers.ActionManagerContexts["Speech"] = struct {
				Context *context.Context
				Cancel  *context.CancelFunc
			}{Context: nil, Cancel: nil}
			stores.Events.Register(storeSpeaker.Name+" interrupted your speech", "system/interruption", true)
		}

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
	stores.Routes.Register(newRoute, VoiceRoute)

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
		Speakers []stores.Speaker `json:"speakers"`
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
		stores.Speakers.Register(stores.Speaker{
			Id:        speaker.Id,
			Name:      speaker.Name,
			Game:      msg.Game,
			Conn:      conn,
			EditTs:    time.Now().UnixMilli(),
			SampleRMS: speaker.SampleRMS,
			Samples:   slices.Clone(speaker.Samples),
		})
	}

	return nil
}
