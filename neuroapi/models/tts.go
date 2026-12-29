package models

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shellakajazzy/berry/neuroapi/config"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type TTSModel struct {
	Mu  sync.RWMutex
	Url string
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (ttsm *TTSModel) StreamAudio(
	ctx context.Context,
	text string,
	voiceConns []*websocket.Conn,
) error {
	ttsm.Mu.Lock()
	defer ttsm.Mu.Unlock()

	// create body for request
	body, err := json.Marshal(map[string]string{
		"model": config.TTSMODEL,
		"input": text,
	})
	if err != nil {
		return err
	}

	// create the request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		config.TTSURL,
		bytes.NewReader(body),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	// make request and get the result
	result, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer result.Body.Close()
	if result.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(result.Body, 4096))
		return fmt.Errorf("tts: %d: %s", result.StatusCode, msg)
	}

	// send the result to ffmpeg to transform into 48 kHz mono little endian audio
	cmd := exec.CommandContext(
		ctx,
		"ffmpeg",
		"-f", "wav", "-i", "pipe:0",
		"-filter:a", "volume=0.5",
		"-f", "f32le", "-acodec", "pcm_f32le", "-ar", "48000", "-ac", "1", "pipe:1",
	)
	cmd.Stdin = result.Body
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// start the ffmpeg command and get the WHOLE output
	// this should be pretty fast, which is why I am not streaming it
	audio, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("ffmpeg error: %w: %s", err, stderr.String())
	}

	// send 20 ms packets to the voice clients
	// 3840 = # of bytes in a 20ms packet
	for i, _ := range audio {
		if i == 0 || i%3840 != 0 {
			continue
		}

		for _, conn := range voiceConns {
			if err := conn.WriteMessage(websocket.BinaryMessage, audio[i-3840:i]); err != nil {
				// just skip the connections where the write fails
				fmt.Println(err)
				continue
			}
		}
	}

	// sleep before returning
	// 192000 because at 48000kHz * 4 bytes = 1 second
	length := time.Duration(len(audio)) * (time.Second / 192000)
	sleepCtx, stop := context.WithTimeout(ctx, length)
	defer stop()
	<-sleepCtx.Done()

	return nil
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func newTTSModel() *TTSModel {
	return &TTSModel{Url: config.TTSURL}
}

var TextToSpeech = newTTSModel()
