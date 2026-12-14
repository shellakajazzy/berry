package stores

import (
	"strconv"
	"testing"
)

// ========================================================================= //
//                                 ACTIONS                                   //
// ========================================================================= //

func TestActionsStoreUnlockedInStore0(t *testing.T) {
	testAS := NewActionPairStore()

	testAS.Mu.Lock()
	defer testAS.Mu.Unlock()

	testAS.ActionPairs = []ActionPair{
		ActionPair{
			Conn: nil,
			Action: Action{
				Name:        "test name",
				Description: "test description",
				Schema: map[string]any{
					"type":       "object",
					"test value": 1,
				},
			},
		},
	}

	idx := testAS.unlockedInStore(nil, "test name")
	if idx != 0 {
		t.Errorf(`testAS(nil, "test name") == %d, wanted 0`, idx)
	}
}

func TestActionsStoreUnlockedInStore99(t *testing.T) {
	testAS := NewActionPairStore()

	testAS.Mu.Lock()
	defer testAS.Mu.Unlock()

	for i := range 100 {
		testAS.ActionPairs = append(testAS.ActionPairs, ActionPair{
			Conn: nil,
			Action: Action{
				Name:        "test " + strconv.Itoa(i),
				Description: "test description",
				Schema: map[string]any{
					"type":       "object",
					"test value": i,
				},
			},
		})
	}

	idx := testAS.unlockedInStore(nil, "test 99")
	if idx != 99 {
		t.Errorf(`testAS(nil, "test 99") == %d, wanted 99`, idx)
	}
}

func TestActionsStoreUnlockedInStoreNotInStore(t *testing.T) {
	testAS := NewActionPairStore()

	testAS.Mu.Lock()
	defer testAS.Mu.Unlock()

	testAS.ActionPairs = []ActionPair{
		ActionPair{
			Conn: nil,
			Action: Action{
				Name:        "test name",
				Description: "test description",
				Schema: map[string]any{
					"type":       "object",
					"test value": 1,
				},
			},
		},
	}

	idx := testAS.unlockedInStore(nil, "test name not in store")
	if idx != -1 {
		t.Errorf(`testAS(nil, "test name not in store") == %d, wanted -1`, idx)
	}
}
