package models

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/shellakajazzy/berry/neuroapi/config"
)

// ========================================================================= //
//                                  TYPES                                    //
// ========================================================================= //

type LayaModel struct {
	Mu  sync.RWMutex
	Url string
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (lm *LayaModel) Choice(
	ctx context.Context,
	state string, instructions string,
	choices map[string]string,
) (string, map[string]float64, float64, error) {
	// setup the JSON body
	// TODO: do it how we do it in llama.go, so that it is better
	body, err := json.Marshal(struct {
		State     string `json:"state"`
		Questions map[string]struct {
			Type         string            `json:"type"`
			Instructions string            `json:"instructions"`
			Criteria     map[string]string `json:"criteria"`
		} `json:"questions"`
	}{
		State: state,
		Questions: map[string]struct {
			Type         string            `json:"type"`
			Instructions string            `json:"instructions"`
			Criteria     map[string]string `json:"criteria"`
		}{
			"question": {
				Type:         "choice",
				Instructions: instructions,
				Criteria:     choices,
			},
		},
	})

	// setup the request
	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost,
		lm.Url,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", map[string]float64{}, 0.0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// make the request and get the result
	result, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", map[string]float64{}, 0.0, err
	}
	defer result.Body.Close()

	// demarshal the request
	var out struct {
		Answers struct {
			Question struct {
				Type          string             `json:"type"`
				Choice        string             `json:"choice"`
				Probabilities map[string]float64 `json:"probabilities"`
				Confidence    float64            `json:"confidence"`
			} `json:"question"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(result.Body).Decode(&out); err != nil {
		return "", map[string]float64{}, 0.0, err
	}

	return out.Answers.Question.Choice, out.Answers.Question.Probabilities, out.Answers.Question.Confidence, nil
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func newLayaModel() *LayaModel {
	return &LayaModel{Url: config.LAYAURL}
}

var Laya = newLayaModel()
