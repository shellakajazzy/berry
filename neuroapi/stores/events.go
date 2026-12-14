// save event (context) messages alongside their token length
// the server will get a certain number of context items within the token
// budget that will be sent to the LLM
package stores

// using https://github.com/qujing226/gotokenizer because for now I am using
// Qwen3.5 as the main LLM accessed through llama.cpp
import (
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
	Msg      string
	TokenLen int
}

type EventsStore struct {
	Mu        sync.RWMutex
	Events    []Event
	Tokenizer tokenizer.Tokenizer
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (es *EventsStore) Register(eventMsg string) error {
	// lock the store
	es.Mu.Lock()
	defer es.Mu.Unlock()

	// get token length of the event message
	ids, err := es.Tokenizer.Encode(eventMsg)
	if err != nil {
		return err
	}

	// store the event to the start of the list
	es.Events = append([]Event{Event{
		Msg:      eventMsg,
		TokenLen: len(ids),
	}}, es.Events...)

	// TODO: clear out older events so they don't take up so much memory
	// will probably do it when i implement storing logs

	return nil
}

func (es *EventsStore) BudgetedGet(tokenBudget int) []Event {
	es.Mu.RLock()
	defer es.Mu.RUnlock()

	// get the number of events alloted within the token budget
	tokenUsage := 0
	stopIndex := 0
	for i, event := range es.Events {
		stopIndex = i
		if tokenUsage+event.TokenLen >= tokenBudget {
			break
		}

		tokenUsage += event.TokenLen
	}

	// copy the events so that we can stop taking up the read lock
	// shouldn't be enough to overwhelm memory usage and will be garbage
	// collected anyways I think hopefully
	newEvents := make([]Event, stopIndex)
	copy(newEvents, es.Events[:stopIndex])
	return newEvents
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func NewEventsStore() *EventsStore {
	// ensure environment variables are loaded
	if err := godotenv.Load("../.env"); err != nil {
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
