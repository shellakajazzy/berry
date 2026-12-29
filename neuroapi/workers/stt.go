// speech to text worker
// this checks the speakers store for any valid snippets, then transcribes it
package workers

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/shellakajazzy/berry/neuroapi/models"
	"github.com/shellakajazzy/berry/neuroapi/stores"
)

func SpeechToTextWorker() {
	fmt.Println("Started speech to text worker...")

	// convert environment variables to their correct types
	snippetCooldownCutoff, err := strconv.ParseInt(os.Getenv("SNIPPETCOOLDOWNCUTOFF"), 10, 64)
	if err != nil {
		panic(err)
	}
	snippetLenCutoff, err := strconv.Atoi(os.Getenv("SNIPPETLENCUTOFF"))
	if err != nil {
		panic(err)
	}
	rmsCutoff, err := strconv.ParseFloat(os.Getenv("RMSCUTOFF"), 64)
	if err != nil {
		panic(err)
	}

	// main loop
	for {
		stores.Speakers.Mu.RLock()

		// check for valid snippets
		toTranscribe := []stores.Speaker{}
		for i, speaker := range stores.Speakers.Speakers {
			curTs := time.Now().UnixMilli()

			// if not enough time has elapsed since the last sample of the snippet was
			// added, leave it untouched and skip it
			if curTs-speaker.EditTs <= snippetCooldownCutoff {
				continue
			}
			// fmt.Println(speaker.SampleRMS, len(speaker.Samples), speaker.Samples)

			// if enough time has elapsed since the last sample but the snippet is not
			// loud enough (measured through RMS) or is not long enough, then clear out
			// the snippet and begin collecting new samples
			if speaker.SampleRMS <= rmsCutoff || len(speaker.Samples) <= snippetLenCutoff {
				stores.Speakers.Speakers[i] = stores.Speaker{
					Id:        speaker.Id,
					Name:      speaker.Name,
					Game:      speaker.Game,
					Conn:      speaker.Conn,
					EditTs:    curTs,
					SampleRMS: 0.0,
					Samples:   []float32{},
				}

				continue
			}

			// otherwise, the snippet is valid and can be transcribed
			toTranscribe = append(toTranscribe, stores.Speaker{
				Id:        speaker.Id,
				Name:      speaker.Name,
				Game:      speaker.Game,
				Conn:      speaker.Conn,
				EditTs:    speaker.EditTs,
				SampleRMS: speaker.SampleRMS,
				Samples:   slices.Clone(speaker.Samples),
			})

			// clean the snippet
			stores.Speakers.Speakers[i] = stores.Speaker{
				Id:        speaker.Id,
				Name:      speaker.Name,
				Game:      speaker.Game,
				Conn:      speaker.Conn,
				EditTs:    curTs,
				SampleRMS: 0.0,
				Samples:   []float32{},
			}
		}

		stores.Speakers.Mu.RUnlock()

		for _, speaker := range toTranscribe {
			// spawn new goroutines for every piece that can be transcribed
			go func() {
				transcription, err := models.SpeechToText.Transcribe(speaker.Samples)
				if err != nil {
					fmt.Println("transcription error")
					fmt.Println(err)
					return
				}

				fmt.Println(transcription)

				// voice chat should never be a silent event
				stores.Events.Register(speaker.Name+" said: "+transcription, speaker.Game+"/voice", false)
			}()
		}
	}
}
