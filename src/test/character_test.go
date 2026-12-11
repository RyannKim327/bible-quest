package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	constellation "github.com/RyannKim327/constellation"
	"bible-quest/src/api"
	bible_lib "bible-quest/src/lib"
)

func TestCharacterRosterHasAtLeastTwentyGuides(t *testing.T) {
	if len(bible_lib.Characters) < 20 {
		t.Fatalf("character roster has %d guides, want at least 20", len(bible_lib.Characters))
	}

	seen := make(map[string]bool, len(bible_lib.Characters))
	for _, character := range bible_lib.Characters {
		if seen[character.Key] {
			t.Errorf("duplicate character key %q", character.Key)
		}
		seen[character.Key] = true

		inPool := false
		for _, pool := range bible_lib.CharacterPools {
			for _, pooled := range pool {
				if pooled.Key == character.Key {
					inPool = true
					break
				}
			}
			if inPool {
				break
			}
		}
		if !inPool {
			t.Errorf("character %q is not in any difficulty pool", character.Key)
		}
	}
}

func TestNextCharacterUsesDifficultyPools(t *testing.T) {
	for _, level := range api.Difficulties {
		pool := bible_lib.CharacterPools[level]
		if len(pool) == 0 {
			t.Fatalf("difficulty %s has no characters", level)
		}

		seen := make(map[string]bool)
		for i := 0; i < 12; i++ {
			character := api.NextCharacter(level)
			found := false
			for _, expected := range pool {
				if character.Key == expected.Key && character.Name == expected.Name && character.Role == expected.Role && character.Verse == expected.Verse {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("difficulty %s returned unknown character: %+v", level, character)
			}
			seen[character.Key] = true
		}

		if len(seen) < 2 {
			t.Errorf("difficulty %s reused one character for every round", level)
		}
	}
}

func TestNextCharacterAvoidsImmediateRepeat(t *testing.T) {
	for _, level := range api.Difficulties {
		first := api.NextCharacter(level)
		second := api.NextCharacter(level)
		if first.Key == second.Key {
			t.Errorf("difficulty %s repeated %s back-to-back", level, first.Key)
		}
	}
}

func TestGuessTheMistakeRoundHasCharacter(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/guess-the-mistake?difficulty=hard", nil)
	recorder := httptest.NewRecorder()
	api.GuessTheMistakePassageHandler((*constellation.Request)(request), recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", recorder.Code)
	}

	var round struct {
		Character api.CharacterNote `json:"character"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &round); err != nil {
		t.Fatalf("decode round: %v", err)
	}
	if round.Character.Key == "" || round.Character.Name == "" {
		t.Fatalf("round has no character guide: %+v", round)
	}
}
