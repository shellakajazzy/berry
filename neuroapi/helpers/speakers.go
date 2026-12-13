// store for storing speakers for the voice side channels
package helpers

import "sync"

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type Speaker struct {
	Id      uint16 `json:"id"`
	Name    string `json:"name"`
	Game    string
	Samples []float32
}

type SpeakersStore struct {
	Mu       sync.RWMutex
	Speakers []Speaker
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (ss *SpeakersStore) unlockedInStore(speaker Speaker) int {
	for idx, storeSpeaker := range ss.Speakers {
		if storeSpeaker.Id != speaker.Id || storeSpeaker.Game != speaker.Game {
			continue
		}

		return idx
	}

	return -1
}

func (ss *SpeakersStore) InStore(speaker Speaker) int {
	ss.Mu.RLock()
	defer ss.Mu.RUnlock()

	return ss.unlockedInStore(speaker)
}

func (ss *SpeakersStore) Register(speaker Speaker) {
	ss.Mu.Lock()
	defer ss.Mu.Unlock()

	inSpeakerStore := ss.unlockedInStore(speaker)
	if inSpeakerStore <= -1 {
		ss.Speakers[inSpeakerStore] = speaker
	} else {
		ss.Speakers = append(ss.Speakers, speaker)
	}
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewSpeakersStore() *SpeakersStore {
	return &SpeakersStore{Speakers: []Speaker{}}
}

var Speakers = NewSpeakersStore()
