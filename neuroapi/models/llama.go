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

type LlamaModel struct {
	Mu  sync.RWMutex
	Url string
}

// ========================================================================= //
//                                 METHODS                                   //
// ========================================================================= //

func (lm *LlamaModel) Prompt(
	ctx context.Context,
	sysPrompt string, userPrompt string,
) (string, error) {
	lm.Mu.Lock()
	defer lm.Mu.Unlock()

	// create the body of the request
	body, err := json.Marshal(map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature":    0.7,
		"max_tokens":     512,
		"repeat_penalty": 1.1,
		"repeat_last_n":  512,
		"chat_template_kwargs": map[string]bool{
			"enable_thinking": false,
		},
	})
	if err != nil {
		return "", nil
	}

	// setup the request
	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost,
		lm.Url,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", nil
	}
	req.Header.Set("Content-Type", "application/json")

	// make request and get result
	result, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer result.Body.Close()

	// demarshal the request
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(result.Body).Decode(&out); err != nil {
		return "", err
	}

	return out.Choices[0].Message.Content, nil
}

// ========================================================================= //
//                                 GLOBALS                                   //
// ========================================================================= //

func newLlamaModel() *LlamaModel {
	return &LlamaModel{Url: config.LLAMAURL}
}

var Llama = newLlamaModel()
