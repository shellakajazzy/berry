// save context  messages alongside their token length the server will get a
// certain number of context items within the token budget that will be sent
// to the LLM
package stores

// using https://github.com/qujing226/gotokenizer because for now I am using
// Qwen3.5 as the main LLM accessed through llama.cpp
import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
	tokenizer "github.com/qujing226/gotokenizer"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type Event struct {
	Msg             string
	Game            string // game associated with event
	TokenLen        int
	Silent          bool
	Seen            bool // if the actions manager worker has seen this event
	InterruptAction bool
	InterruptSpeech bool
}

type EventsStore struct {
	Mu        sync.RWMutex
	Events    []Event
	Tokenizer tokenizer.Tokenizer
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (es *EventsStore) Register(eventMsg string, gameName string, silent bool) (int, error) {
	// lock the store
	es.Mu.Lock()
	defer es.Mu.Unlock()

	msg := "[" + gameName + "]: " + eventMsg

	// get token length of the event message
	ids, err := es.Tokenizer.Encode(msg)
	if err != nil {
		return -1, err
	}

	// store the event to the start of the list
	es.Events = append([]Event{Event{
		Msg:      msg,
		Game:     gameName,
		TokenLen: len(ids),
		Silent:   silent,
		Seen:     false, // always initialize as false
	}}, es.Events...)

	negIdx := len(es.Events) - 1

	// TODO: clear out older events so they don't take up so much memory
	// will probably do it when i implement storing logs
	fmt.Println(msg)

	return negIdx, nil
}

func (es *EventsStore) SurroundNegIdxBudgetedGet(negIdx int, tokenBudget int) []string {
	es.Mu.RLock()
	defer es.Mu.RUnlock()

	events := []string{}

	// get the number of events alloted within the token budget
	tokenUsage := es.Events[len(es.Events)-1-negIdx].TokenLen + 20 // 20 because "RESPOND TO THIS" is 15 tokens i think (just a guess, too lazy to verify)
	idxDistance := 1
	for {
		// alternate between the events before and after the main event to study
		if tokenUsage >= tokenBudget {
			break
		}
		postIdx := len(es.Events) - 1 - negIdx - idxDistance
		if postIdx >= 0 && es.Events[postIdx].TokenLen+tokenUsage < tokenBudget {
			events = append(events, es.Events[postIdx].Msg)
			tokenUsage += es.Events[postIdx].TokenLen
		}

		if tokenUsage >= tokenBudget {
			break
		}
		preIdx := len(es.Events) - 1 - negIdx + idxDistance
		if preIdx < len(es.Events) && es.Events[preIdx].TokenLen+tokenUsage < tokenBudget {
			events = append([]string{es.Events[preIdx].Msg}, events...)
			tokenUsage += es.Events[preIdx].TokenLen
		}

		if postIdx < 0 && preIdx >= len(es.Events) {
			break
		}

		idxDistance = idxDistance + 1
	}

	events = append(events, "RESPOND TO THIS: "+es.Events[len(es.Events)-1-negIdx].Msg)
	return events
}

func (es *EventsStore) NegIdxGet(negIdx int) Event {
	es.Mu.RLock()
	defer es.Mu.RUnlock()

	// since there are no complex data types, we can just do an indirect copy
	copy := es.Events[len(es.Events)-1-negIdx]
	return copy
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewEventsStore() *EventsStore {
	// ensure environment variables are loaded
	if err := godotenv.Load("./.env"); err != nil {
		log.Fatal(err)
	}

	// create tokenizer so that we can determine the number of events to pass to the LLM
	tok, err := tokenizer.NewQwenTokenizer(tokenizer.QwenTokenizerConfig{
		VocabPath:           os.Getenv("QWENVOCABPATH"),
		MergesPath:          os.Getenv("QWENMERGESPATH"),
		TokenizerConfigPath: os.Getenv("QWENTOKENIZERCONFIGPATH"),
	})
	if err != nil {
		// worthy of panic, should be run at startup
		panic(err)
	}

	return &EventsStore{Events: []Event{}, Tokenizer: tok}
}

var Events = NewEventsStore()
