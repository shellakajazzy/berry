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

func (speakerStore *SpeakersStore) InStoreUnlocked(speaker Speaker) int {
	for idx, storeSpeaker := range speakerStore.Speakers {
		if storeSpeaker.Id != speaker.Id || storeSpeaker.Game != speaker.Game {
			continue
		}

		return idx
	}

	return -1
}

func (speakerStore *SpeakersStore) InStore(speaker Speaker) int {
	speakerStore.Mu.RLock()
	defer speakerStore.Mu.RUnlock()

	return speakerStore.InStoreUnlocked(speaker)
}

func (speakerStore *SpeakersStore) Register(speaker Speaker) {
	speakerStore.Mu.Lock()
	defer speakerStore.Mu.Unlock()

	inSpeakerStore := speakerStore.InStoreUnlocked(speaker)
	if inSpeakerStore <= -1 {
		speakerStore.Speakers[inSpeakerStore] = speaker
	} else {
		speakerStore.Speakers = append(speakerStore.Speakers, speaker)
	}
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewSpeakersStore() *SpeakersStore {
	return &SpeakersStore{Speakers: []Speaker{}}
}

var Speakers = NewSpeakersStore()
