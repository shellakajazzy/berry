package models

import (
	"context"
	"sync"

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

	return nil
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func newTTSModel() *TTSModel {
	return &TTSModel{Url: config.TTSURL}
}

var TextToSpeech = newTTSModel()
