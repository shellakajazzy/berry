// this worker is for managing when actions get performed
// works through processing events from the store
package workers

import (
	"context"
	"fmt"

	"github.com/shellakajazzy/berry/neuroapi/config"
	"github.com/shellakajazzy/berry/neuroapi/models"
	"github.com/shellakajazzy/berry/neuroapi/stores"
)

func ActionsManagerWorker() {
	fmt.Println("Started actions manager worker...")
	for {
		// TODO: catch interrupts through a channel

		negIdx := -1

		stores.Events.Mu.Lock()
		for i, event := range stores.Events.Events {
			if i+1 >= len(stores.Events.Events) && event.Seen == true {
				break
			}

			if (i+1 == len(stores.Events.Events) && event.Seen == false) ||
				(event.Seen == false && stores.Events.Events[i+1].Seen == true) {

				// here we have the first unseen event in the store's stack
				stores.Events.Events[i].Seen = true // mark as seen

				// if the event is silent, ignore it and move onto the next one
				if event.Silent == true {
					continue
				}

				// get the negative index
				negIdx = len(stores.Events.Events) - 1 - i
				break
			}
		}
		stores.Events.Mu.Unlock()

		if negIdx == -1 {
			continue
		}

		go func() {
			// always run the actions path first to check if it is available
			if ActionManagerContexts["Actions"].Context == nil && false {
				// the context is closed only once the "action/result" command is sent back
				// from the game, otherwise the context remains and another action is unable
				// to be performed even if more events are added to the store
				ctx, cancel := context.WithCancel(context.Background())
				ActionManagerContexts["Actions"] = struct {
					Context *context.Context
					Cancel  *context.CancelFunc
				}{Context: &ctx, Cancel: &cancel}

				// choose and send the action over the websocket connection
				newNegIdx, err := actionPath(negIdx)
				if err != nil {
					ActionManagerContexts["Actions"] = struct {
						Context *context.Context
						Cancel  *context.CancelFunc
					}{Context: nil, Cancel: nil}
					fmt.Println(err)
				}
				if newNegIdx > -1 {
					negIdx = newNegIdx
				}
			}

			if ActionManagerContexts["Speech"].Context == nil {
				// lock the speech path with a context
				ctx, cancel := context.WithCancel(context.Background())
				ActionManagerContexts["Speech"] = struct {
					Context *context.Context
					Cancel  *context.CancelFunc
				}{Context: &ctx, Cancel: &cancel}

				// send it to the speech path that will make a response and read it out
				// loud to all of the voice clients
				if err := speechPath(negIdx); err != nil {
					fmt.Println(err)
				}

				// close the context
				cancel()
				ActionManagerContexts["Speech"] = struct {
					Context *context.Context
					Cancel  *context.CancelFunc
				}{Context: nil, Cancel: nil}
			}
		}()
	}
}

func actionPath(negEventIdx int) (int, error) {
	newNegIdx := -1

	event := stores.Events.NegIdxGet(negEventIdx)
	actionNames := stores.Actions.GetFromGame(event.Game)

	// if there are no available actions for the game, then skip
	if len(actionNames) == 0 {
		return newNegIdx, nil
	}

	// the state is the following:
	// - a very short character context
	// - maybe a couple of events before and after the event to respond to based on a budgeted surround get
	// - finally, the event to respond to
	state := ""
	for _, eventMsg := range stores.Events.SurroundNegIdxBudgetedGet(
		negEventIdx, config.LAYASTATETOKENBUDGET,
	) {
		state = state + "\n" + eventMsg
	}

	// first use laya to choose an action or if to pass to an LLM
	// there will be two options always provided:
	// - perform no action
	// - pass to LLM
	// additionally, if the highest ranking choice has a probability of < 0.5,
	// then it will automatically be passed to the LLM
	layaChoices := map[string]string{
		"system/pass to LLM": "Have a more powerful LLM choose an action",
		"system/do nothing":  "Do not perform an action",
	}
	for _, actionName := range actionNames {
		layaChoices[event.Game+"/"+actionName] =
			stores.Actions.GetDescriptionFromGame(event.Game, actionName)
	}

	choice, _, _, err := models.Laya.Choice(
		*ActionManagerContexts["Actions"].Context,
		config.SHORTCHARACTERPROMPT+"\n"+state,
		"Based on the last event, which is the last line of the state, choose an action.",
		layaChoices,
	)
	if err != nil {
		return -1, err
	}
	fmt.Println("Chose the following:", choice)

	// TODO: pass to LLM and

	return newNegIdx, nil
}

func speechPath(negEventIdx int) error {
	// first call to Laya to see if a quick response is appropriate
	// (most likely not)
	state := ""
	for _, eventMsg := range stores.Events.SurroundNegIdxBudgetedGet(
		negEventIdx, config.LAYASTATETOKENBUDGET,
	) {
		state = state + "\n" + eventMsg
	}
	fmt.Println(state)

	choice, probabilities, confidence, err := models.Laya.Choice(
		*ActionManagerContexts["Speech"].Context,
		config.SHORTCHARACTERPROMPT+state,
		"Based on the last event, choose a response. Try passing to the LLM when you are uncertain what option to choose.",
		config.QUICKRESPONSECHOICES,
	)
	if err != nil {
		return err
	}
	fmt.Println(choice, confidence, probabilities)

	if choice == "Pass to LLM" || confidence < 0.8 {
		// pass to the LLM
	} else {
		// randomly select from the
	}

	return nil
}

var ActionManagerContexts = map[string]struct {
	Context *context.Context
	Cancel  *context.CancelFunc
}{
	"Actions": {Context: nil, Cancel: nil},
	"Speech":  {Context: nil, Cancel: nil},
}
