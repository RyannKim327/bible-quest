package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"unicode"

	"bible-quest/src/api"
	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
)

func TestCrosswordData(t *testing.T) {
	counts := make(map[api.Difficulty]int)
	seen := make(map[string]bool)
	hasSpaceCell := false

	for _, puzzle := range bible_lib.CrosswordPuzzles {
		counts[puzzle.Difficulty]++
		if _, ok := api.ParseDifficulty(string(puzzle.Difficulty)); !ok {
			t.Errorf("%s: unknown difficulty %q", puzzle.ID, puzzle.Difficulty)
		}

		key := api.RoundKey(puzzle.Difficulty, puzzle.ID)
		if seen[key] {
			t.Errorf("%s: duplicate puzzle key %q", puzzle.ID, key)
		}
		seen[key] = true

		wantSize := bible_lib.CrosswordSize[puzzle.Difficulty]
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
				switch {
				case cell == "":
				case cell == "_":
					hasSpaceCell = true
				case len([]rune(cell)) == 1 && unicode.IsLetter([]rune(cell)[0]):
				default:
					t.Errorf("%s: cell %d,%d is %q; want \"\", \"_\", or one letter", puzzle.ID, r, c, cell)
				}
			}
		}

		if puzzle.Title == "" || puzzle.Reference == "" {
			t.Errorf("%s: missing title or reference", puzzle.ID)
		}
		for _, clue := range puzzle.Clues {
			if clue.Answer == "" || clue.Clue == "" || clue.Reference == "" {
				t.Errorf("%s: incomplete clue %+v", puzzle.ID, clue)
			}
		}
	}

	for _, level := range api.Difficulties {
		if counts[level] == 0 {
			t.Errorf("difficulty %s has no crosswords", level)
		}
	}
	if !hasSpaceCell {
		t.Error("no puzzle demonstrates the \"_\" space divider")
	}
}

func TestCrosswordBuiltPuzzles(t *testing.T) {
	for _, level := range api.Difficulties {
		puzzles := api.CrosswordPuzzlesFor(level)
		if len(puzzles) == 0 {
			t.Fatalf("difficulty %s has no built crosswords", level)
		}

		wantSize := bible_lib.CrosswordSize[level]
		for _, puzzle := range puzzles {
			if puzzle.Rows != wantSize || puzzle.Cols != wantSize {
				t.Errorf("%s: grid is %dx%d, want %dx%d", puzzle.ID, puzzle.Rows, puzzle.Cols, wantSize, wantSize)
			}
			if len(puzzle.Layout) != puzzle.Rows || len(puzzle.Numbers) != puzzle.Rows {
				t.Errorf("%s: layout and numbers do not match the grid", puzzle.ID)
			}
			if len(puzzle.Runs) == 0 {
				t.Errorf("%s: no clues were built", puzzle.ID)
				continue
			}

			for _, run := range puzzle.Runs {
				if run.Number == 0 || run.Answer == "" || run.Clue == "" {
					t.Errorf("%s: incomplete run %+v", puzzle.ID, run)
				}
				if run.Direction != "across" && run.Direction != "down" {
					t.Errorf("%s: unknown run direction %q", puzzle.ID, run.Direction)
				}
				if run.Length < 2 {
					t.Errorf("%s: run %s/%d is too short", puzzle.ID, run.Direction, run.Number)
				}
			}
		}
	}
}

type crosswordRoundResponse struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Rows      int               `json:"rows"`
	Cols      int               `json:"cols"`
	Layout    [][]int           `json:"layout"`
	Numbers   [][]int           `json:"numbers"`
	Clues     []json.RawMessage `json:"clues"`
	Character api.CharacterNote `json:"character"`
}

func fetchCrosswordRound(t *testing.T, level api.Difficulty) (int, map[string]any, crosswordRoundResponse) {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, "/api/crossword?difficulty="+string(level), nil)
	recorder := httptest.NewRecorder()
	api.CrosswordRoundHandler((*constellation.Request)(request), recorder)

	var fields map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode fields: %v", err)
	}

	var round crosswordRoundResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &round); err != nil {
		t.Fatalf("decode round: %v", err)
	}

	return recorder.Code, fields, round
}

func postCrossword(t *testing.T, payload any) (int, map[string]any) {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/crossword", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	api.CrosswordCheckHandler((*constellation.Request)(request), recorder)

	var result map[string]any
	if recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode result: %v", err)
		}
	}
	return recorder.Code, result
}

func TestCrosswordRoundAndCheck(t *testing.T) {
	for _, level := range api.Difficulties {
		code, fields, round := fetchCrosswordRound(t, level)
		if code != http.StatusOK {
			t.Fatalf("%s GET status = %d, want 200", level, code)
		}
		if round.ID == "" || round.Title == "" {
			t.Fatalf("%s: incomplete round: %+v", level, round)
		}
		if round.Rows != bible_lib.CrosswordSize[level] || round.Cols != round.Rows {
			t.Errorf("%s: grid is %dx%d, want %d", level, round.Rows, round.Cols, bible_lib.CrosswordSize[level])
		}
		if len(round.Layout) != round.Rows || len(round.Numbers) != round.Rows {
			t.Errorf("%s: layout or numbers do not match the rows", level)
		}
		for r := range round.Layout {
			if len(round.Layout[r]) != round.Cols || len(round.Numbers[r]) != round.Cols {
				t.Errorf("%s: row %d is not %d cells wide", level, r, round.Cols)
			}
		}
		if len(round.Clues) == 0 {
			t.Errorf("%s: no clues in round", level)
		}
		if round.Character.Key == "" || round.Character.Name == "" {
			t.Errorf("%s: round has no character guide: %+v", level, round.Character)
		}
		if _, leaked := fields["grid"]; leaked {
			t.Errorf("%s: GET response leaked the answer grid", level)
		}
		if _, leaked := fields["solution"]; leaked {
			t.Errorf("%s: GET response leaked the solution", level)
		}

		if level == api.DifficultyHard {
			// Hard puzzles may include a "_" space divider; when present the
			// layout should expose it as cell type 2.
			for _, row := range round.Layout {
				for _, cell := range row {
					if cell != 0 && cell != 1 && cell != 2 {
						t.Errorf("%s: unexpected layout cell value %d", level, cell)
					}
				}
			}
		}

		stored, ok := api.CrosswordPuzzleByID(round.ID)
		if !ok {
			t.Fatalf("puzzle %q is not indexed", round.ID)
		}
		if stored.Rows != round.Rows || stored.Cols != round.Cols {
			t.Errorf("%s: stored puzzle size does not match response", level)
		}

		code, result := postCrossword(t, map[string]any{"id": round.ID, "grid": stored.Grid})
		if code != http.StatusOK {
			t.Fatalf("%s: correct POST status = %d, want 200", level, code)
		}
		if result["correct"] != true {
			t.Errorf("%s: correct grid was not accepted: %v", level, result)
		}
		if result["reference"] != stored.Reference {
			t.Errorf("%s: reference = %v, want %q", level, result["reference"], stored.Reference)
		}

		wrongGrid := cloneCrosswordGrid(stored.Grid)
		changed := false
		for r := 0; r < stored.Rows && !changed; r++ {
			for c := 0; c < stored.Cols; c++ {
				if stored.Layout[r][c] != 1 {
					continue
				}
				if wrongGrid[r][c] == "Q" {
					wrongGrid[r][c] = "Z"
				} else {
					wrongGrid[r][c] = "Q"
				}
				changed = true
				break
			}
		}
		if !changed {
			t.Fatalf("%s: puzzle has no editable cells", level)
		}

		code, result = postCrossword(t, map[string]any{"id": round.ID, "grid": wrongGrid})
		if code != http.StatusOK {
			t.Fatalf("%s: wrong POST status = %d, want 200", level, code)
		}
		if result["correct"] != false {
			t.Errorf("%s: wrong grid was accepted", level)
		}
		wrongCells, ok := result["wrongCells"].([]any)
		if !ok || len(wrongCells) != 1 {
			t.Errorf("%s: wrongCells = %v, want one cell", level, result["wrongCells"])
		}

		code, result = postCrossword(t, map[string]any{"id": round.ID, "reveal": true})
		if code != http.StatusOK {
			t.Fatalf("%s: reveal POST status = %d, want 200", level, code)
		}
		if result["revealed"] != true {
			t.Errorf("%s: reveal did not report revealed: %v", level, result)
		}
		solution, ok := result["solution"].([]any)
		if !ok || len(solution) != stored.Rows {
			t.Errorf("%s: reveal solution has the wrong shape: %v", level, result["solution"])
		}
	}
}

func TestCrosswordEveryPuzzleAcceptsSolution(t *testing.T) {
	for _, level := range api.Difficulties {
		for _, puzzle := range api.CrosswordPuzzlesFor(level) {
			key := api.RoundKey(level, puzzle.ID)
			if _, ok := api.CrosswordPuzzleByID(key); !ok {
				t.Errorf("%s: puzzle %q is not indexed", key, puzzle.ID)
				continue
			}

			code, result := postCrossword(t, map[string]any{"id": key, "grid": puzzle.Grid})
			if code != http.StatusOK {
				t.Errorf("%s: solution POST status = %d, want 200", key, code)
				continue
			}
			if result["correct"] != true {
				t.Errorf("%s: solution was rejected: %v", key, result)
			}
		}
	}
}

func TestCrosswordRejectsInvalidInput(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/crossword?difficulty=impossible", nil)
	recorder := httptest.NewRecorder()
	api.CrosswordRoundHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("invalid difficulty status = %d, want 400", recorder.Code)
	}

	code, _ := postCrossword(t, map[string]any{"id": "missing/puzzle", "grid": [][]string{{""}}})
	if code != http.StatusNotFound {
		t.Errorf("unknown puzzle status = %d, want 404", code)
	}

	code, _ = postCrossword(t, map[string]any{"id": "easy/in-the-beginning", "grid": [][]string{{""}}})
	if code != http.StatusBadRequest {
		t.Errorf("wrong row count status = %d, want 400", code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/crossword", bytes.NewReader([]byte("{not json")))
	recorder = httptest.NewRecorder()
	api.CrosswordCheckHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("malformed body status = %d, want 400", recorder.Code)
	}
}

func cloneCrosswordGrid(grid [][]string) [][]string {
	clone := make([][]string, len(grid))
	for r, row := range grid {
		clone[r] = append([]string(nil), row...)
	}
	return clone
}
