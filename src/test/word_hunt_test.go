package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode"

	"bible-quest/src/api"
	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
)

func TestWordHuntData(t *testing.T) {
	counts := make(map[api.Difficulty]int)
	seen := make(map[string]bool)

	for _, puzzle := range bible_lib.WordHuntPuzzles {
		counts[puzzle.Difficulty]++
		if _, ok := api.ParseDifficulty(string(puzzle.Difficulty)); !ok {
			t.Errorf("%s: unknown difficulty %q", puzzle.ID, puzzle.Difficulty)
		}

		key := api.RoundKey(puzzle.Difficulty, puzzle.ID)
		if seen[key] {
			t.Errorf("%s: duplicate puzzle key %q", puzzle.ID, key)
		}
		seen[key] = true

		wantSize := bible_lib.WordHuntSize[puzzle.Difficulty]
		if puzzle.Size != wantSize {
			t.Errorf("%s: size %d, want %d for %s", puzzle.ID, puzzle.Size, wantSize, puzzle.Difficulty)
		}
		if len(puzzle.Grid) != wantSize {
			t.Errorf("%s: grid has %d rows, want %d", puzzle.ID, len(puzzle.Grid), wantSize)
			continue
		}

		for r, row := range puzzle.Grid {
			if len(row) != wantSize {
				t.Errorf("%s: row %d has %d cells, want %d", puzzle.ID, r, len(row), wantSize)
				continue
			}
			for c, cell := range row {
				runes := []rune(cell)
				if len(runes) != 1 || !unicode.IsUpper(runes[0]) {
					t.Errorf("%s: cell %d,%d is %q; want one uppercase letter", puzzle.ID, r, c, cell)
				}
			}
		}

		if puzzle.Title == "" {
			t.Errorf("%s: missing title", puzzle.ID)
		}
		if len(puzzle.Words) == 0 {
			t.Errorf("%s: no words", puzzle.ID)
		}

		answers := make(map[string]bool)
		for _, word := range puzzle.Words {
			answer := strings.ToUpper(strings.ReplaceAll(word.Answer, "_", ""))
			if answer == "" || word.Clue == "" || word.Reference == "" {
				t.Errorf("%s: incomplete word %+v", puzzle.ID, word)
			}
			if answers[answer] {
				t.Errorf("%s: duplicate word %q", puzzle.ID, word.Answer)
			}
			answers[answer] = true
		}
	}

	for _, level := range api.Difficulties {
		if counts[level] == 0 {
			t.Errorf("difficulty %s has no word hunts", level)
		}
	}
}

func TestWordHuntBuiltPuzzles(t *testing.T) {
	for _, level := range api.Difficulties {
		puzzles := api.WordHuntPuzzlesFor(level)
		if len(puzzles) == 0 {
			t.Fatalf("difficulty %s has no built word hunts", level)
		}

		wantSize := bible_lib.WordHuntSize[level]
		for _, puzzle := range puzzles {
			if puzzle.Rows != wantSize || puzzle.Cols != wantSize {
				t.Errorf("%s: grid is %dx%d, want %dx%d", puzzle.ID, puzzle.Rows, puzzle.Cols, wantSize, wantSize)
			}
			if len(puzzle.Words) == 0 {
				t.Errorf("%s: no words were built", puzzle.ID)
				continue
			}

			for _, word := range puzzle.Words {
				if word.Length != len([]rune(word.Answer)) {
					t.Errorf("%s: %q length = %d, want %d", puzzle.ID, word.Answer, word.Length, len([]rune(word.Answer)))
				}
				if len(word.Cells) != word.Length {
					t.Errorf("%s: %q has %d cells, want %d", puzzle.ID, word.Answer, len(word.Cells), word.Length)
					continue
				}
				for i, pos := range word.Cells {
					if pos[0] < 0 || pos[0] >= puzzle.Rows || pos[1] < 0 || pos[1] >= puzzle.Cols {
						t.Errorf("%s: %q cell %d is out of bounds", puzzle.ID, word.Answer, i)
						continue
					}
					if puzzle.Grid[pos[0]][pos[1]] != string([]rune(word.Answer)[i]) {
						t.Errorf("%s: %q cell %d does not match the grid", puzzle.ID, word.Answer, i)
					}
				}
			}
		}
	}
}

type wordHuntRoundResponse struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Rows      int               `json:"rows"`
	Cols      int               `json:"cols"`
	Grid      [][]string        `json:"grid"`
	Words     []json.RawMessage `json:"words"`
	Total     int               `json:"total"`
	Character api.CharacterNote `json:"character"`
}

func fetchWordHuntRound(t *testing.T, level api.Difficulty) (int, map[string]any, wordHuntRoundResponse) {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, "/api/word-hunt?difficulty="+string(level), nil)
	recorder := httptest.NewRecorder()
	api.WordHuntRoundHandler((*constellation.Request)(request), recorder)

	var fields map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode fields: %v", err)
	}

	var round wordHuntRoundResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &round); err != nil {
		t.Fatalf("decode round: %v", err)
	}

	return recorder.Code, fields, round
}

func postWordHunt(t *testing.T, payload any) (int, map[string]any) {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/word-hunt", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	api.WordHuntCheckHandler((*constellation.Request)(request), recorder)

	var result map[string]any
	if recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode result: %v", err)
		}
	}
	return recorder.Code, result
}

func TestWordHuntUsesVerticalAndDiagonalPlacements(t *testing.T) {
	for _, level := range api.Difficulties {
		for _, puzzle := range api.WordHuntPuzzlesFor(level) {
			vertical := false
			diagonal := false
			for _, word := range puzzle.Words {
				if len(word.Cells) < 2 {
					continue
				}
				rowStep := word.Cells[1][0] - word.Cells[0][0]
				colStep := word.Cells[1][1] - word.Cells[0][1]
				if rowStep != 0 && colStep != 0 {
					diagonal = true
					continue
				}
				if rowStep != 0 {
					vertical = true
				}
			}
			if !vertical {
				t.Errorf("%s: no answer is hidden vertically", puzzle.ID)
			}
			if !diagonal {
				t.Errorf("%s: no answer is hidden diagonally", puzzle.ID)
			}
		}
	}
}

func TestWordHuntRoundAndCheck(t *testing.T) {
	for _, level := range api.Difficulties {
		code, fields, round := fetchWordHuntRound(t, level)
		if code != http.StatusOK {
			t.Fatalf("%s GET status = %d, want 200", level, code)
		}
		if round.ID == "" || round.Title == "" {
			t.Fatalf("%s: incomplete round: %+v", level, round)
		}
		if round.Rows != bible_lib.WordHuntSize[level] || round.Cols != round.Rows {
			t.Errorf("%s: grid is %dx%d, want %d", level, round.Rows, round.Cols, bible_lib.WordHuntSize[level])
		}
		if len(round.Grid) != round.Rows {
			t.Errorf("%s: grid has %d rows, want %d", level, len(round.Grid), round.Rows)
		}
		for r := range round.Grid {
			if len(round.Grid[r]) != round.Cols {
				t.Errorf("%s: row %d is not %d cells wide", level, r, round.Cols)
			}
		}
		if round.Total == 0 || len(round.Words) != round.Total {
			t.Errorf("%s: total = %d, words = %d", level, round.Total, len(round.Words))
		}
		if round.Character.Key == "" || round.Character.Name == "" {
			t.Errorf("%s: round has no character guide: %+v", level, round.Character)
		}
		if _, leaked := fields["answers"]; leaked {
			t.Errorf("%s: GET response leaked answers", level)
		}

		words, ok := fields["words"].([]any)
		if !ok {
			t.Fatalf("%s: GET response has no words list", level)
		}
		for _, raw := range words {
			word, ok := raw.(map[string]any)
			if !ok {
				t.Fatalf("%s: unexpected word entry %v", level, raw)
			}
			if _, leaked := word["answer"]; leaked {
				t.Errorf("%s: GET response leaked a word answer", level)
			}
			if _, leaked := word["cells"]; leaked {
				t.Errorf("%s: GET response leaked word cells", level)
			}
		}

		stored, ok := api.WordHuntPuzzleByID(round.ID)
		if !ok {
			t.Fatalf("word hunt %q is not indexed", round.ID)
		}
		if stored.Rows != round.Rows || stored.Cols != round.Cols {
			t.Errorf("%s: stored puzzle size does not match response", level)
		}

		answers := make([]string, 0, len(stored.Words))
		for _, word := range stored.Words {
			answers = append(answers, word.Answer)
		}

		code, result := postWordHunt(t, map[string]any{"id": round.ID, "answers": answers})
		if code != http.StatusOK {
			t.Fatalf("%s: correct POST status = %d, want 200", level, code)
		}
		if result["correct"] != true {
			t.Errorf("%s: all answers were not accepted: %v", level, result)
		}
		if result["found"] != float64(len(stored.Words)) {
			t.Errorf("%s: found = %v, want %d", level, result["found"], len(stored.Words))
		}

		code, result = postWordHunt(t, map[string]any{"id": round.ID, "answers": []string{answers[0]}})
		if code != http.StatusOK {
			t.Fatalf("%s: partial POST status = %d, want 200", level, code)
		}
		if result["correct"] != false {
			t.Errorf("%s: partial answer list was accepted", level)
		}
		if result["found"] != float64(1) {
			t.Errorf("%s: partial found = %v, want 1", level, result["found"])
		}

		reversed := []rune(answers[0])
		for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
			reversed[left], reversed[right] = reversed[right], reversed[left]
		}
		code, result = postWordHunt(t, map[string]any{"id": round.ID, "answers": []string{string(reversed)}})
		if code != http.StatusOK || result["found"] != float64(1) {
			t.Errorf("%s: reversed answer was not accepted: status %d, %v", level, code, result)
		}

		// Forward and reverse submissions for the same word should count once.
		code, result = postWordHunt(t, map[string]any{"id": round.ID, "answers": []string{answers[0], string(reversed)}})
		if code != http.StatusOK || result["found"] != float64(1) {
			t.Errorf("%s: duplicate forward/reverse answer was double-counted: status %d, %v", level, code, result)
		}

		code, result = postWordHunt(t, map[string]any{"id": round.ID, "answers": []string{"NOTAWORD"}})
		if code != http.StatusOK || result["found"] != float64(0) {
			t.Errorf("%s: unknown answer was accepted: status %d, %v", level, code, result)
		}

		code, result = postWordHunt(t, map[string]any{"id": round.ID, "reveal": true})
		if code != http.StatusOK {
			t.Fatalf("%s: reveal POST status = %d, want 200", level, code)
		}
		if result["revealed"] != true {
			t.Errorf("%s: reveal did not report revealed: %v", level, result)
		}
		if result["found"] != float64(len(stored.Words)) {
			t.Errorf("%s: reveal found = %v, want %d", level, result["found"], len(stored.Words))
		}
	}
}

func TestWordHuntEveryPuzzleAcceptsAllAnswers(t *testing.T) {
	for _, level := range api.Difficulties {
		for _, puzzle := range api.WordHuntPuzzlesFor(level) {
			key := api.RoundKey(level, puzzle.ID)
			if _, ok := api.WordHuntPuzzleByID(key); !ok {
				t.Errorf("%s: puzzle %q is not indexed", key, puzzle.ID)
				continue
			}

			answers := make([]string, 0, len(puzzle.Words))
			for _, word := range puzzle.Words {
				answers = append(answers, word.Answer)
			}

			code, result := postWordHunt(t, map[string]any{"id": key, "answers": answers})
			if code != http.StatusOK {
				t.Errorf("%s: answer POST status = %d, want 200", key, code)
				continue
			}
			if result["correct"] != true {
				t.Errorf("%s: answers were not accepted: %v", key, result)
			}
		}
	}
}

func TestWordHuntRejectsInvalidInput(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/word-hunt?difficulty=impossible", nil)
	recorder := httptest.NewRecorder()
	api.WordHuntRoundHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("invalid difficulty status = %d, want 400", recorder.Code)
	}

	code, _ := postWordHunt(t, map[string]any{"id": "missing/puzzle", "answers": []string{"PETER"}})
	if code != http.StatusNotFound {
		t.Errorf("unknown puzzle status = %d, want 404", code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/word-hunt", bytes.NewReader([]byte("{not json")))
	recorder = httptest.NewRecorder()
	api.WordHuntCheckHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("malformed body status = %d, want 400", recorder.Code)
	}
}
