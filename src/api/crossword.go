package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

var CrosswordRound = constellation.Endpoint{
	Path:   "/api/crossword",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: crosswordRoundHandler,
	},
}

var CrosswordCheck = constellation.Endpoint{
	Path:   "/api/crossword",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: crosswordCheckHandler,
	},
}

type crosswordRun struct {
	Number    int
	Direction string
	Row       int
	Col       int
	Length    int
	Answer    string
	Clue      string
	Reference string
}

type crosswordPuzzle struct {
	ID         string
	Difficulty difficulty
	Title      string
	Reference  string
	Rows       int
	Cols       int
	Grid       [][]string
	Layout     [][]int
	Numbers    [][]int
	Runs       []crosswordRun
}

func crosswordAnswerKey(value string) string {
	var key strings.Builder
	for _, r := range strings.ToUpper(value) {
		if r >= 'A' && r <= 'Z' {
			key.WriteRune(r)
		}
	}
	return key.String()
}

func isCrosswordLetter(cell string) bool {
	runes := []rune(cell)
	return len(runes) == 1 && unicode.IsLetter(runes[0])
}

type crosswordRawRun struct {
	direction string
	row       int
	col       int
	cells     [][2]int
	answer    string
	letters   int
}

func buildCrossword(definition bible_lib.CrosswordPuzzle) (crosswordPuzzle, error) {
	rows := len(definition.Grid)
	if rows == 0 {
		return crosswordPuzzle{}, fmt.Errorf("empty grid")
	}
	cols := len(definition.Grid[0])
	if rows != cols {
		return crosswordPuzzle{}, fmt.Errorf("grid is %dx%d, want a square grid", rows, cols)
	}
	if definition.Size != 0 && (rows != definition.Size || cols != definition.Size) {
		return crosswordPuzzle{}, fmt.Errorf("grid is %dx%d, want %dx%d", rows, cols, definition.Size, definition.Size)
	}

	grid := make([][]string, rows)
	layout := make([][]int, rows)
	for r, row := range definition.Grid {
		if len(row) != cols {
			return crosswordPuzzle{}, fmt.Errorf("row %d has %d cells, want %d", r, len(row), cols)
		}
		grid[r] = make([]string, cols)
		layout[r] = make([]int, cols)
		for c, cell := range row {
			cell = strings.TrimSpace(cell)
			switch {
			case cell == "":
				layout[r][c] = 0
			case cell == "_":
				grid[r][c] = "_"
				layout[r][c] = 2
			case isCrosswordLetter(cell):
				grid[r][c] = strings.ToUpper(cell)
				layout[r][c] = 1
			default:
				return crosswordPuzzle{}, fmt.Errorf("cell %d,%d is %q; use \"\", \"_\", or one letter", r, c, cell)
			}
		}
	}

	rawRuns := make([]crosswordRawRun, 0, rows+cols)

	// Across runs.
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if layout[r][c] == 0 || (c > 0 && layout[r][c-1] != 0) {
				continue
			}
			run := crosswordRawRun{direction: "across", row: r, col: c}
			for cc := c; cc < cols && layout[r][cc] != 0; cc++ {
				run.cells = append(run.cells, [2]int{r, cc})
				if layout[r][cc] == 1 {
					run.answer += grid[r][cc]
					run.letters++
				}
			}
			if run.letters >= 2 {
				rawRuns = append(rawRuns, run)
			}
		}
	}

	// Down runs.
	for c := 0; c < cols; c++ {
		for r := 0; r < rows; r++ {
			if layout[r][c] == 0 || (r > 0 && layout[r-1][c] != 0) {
				continue
			}
			run := crosswordRawRun{direction: "down", row: r, col: c}
			for rr := r; rr < rows && layout[rr][c] != 0; rr++ {
				run.cells = append(run.cells, [2]int{rr, c})
				if layout[rr][c] == 1 {
					run.answer += grid[rr][c]
					run.letters++
				}
			}
			if run.letters >= 2 {
				rawRuns = append(rawRuns, run)
			}
		}
	}

	starts := make(map[[2]int]bool, len(rawRuns))
	for _, run := range rawRuns {
		starts[[2]int{run.row, run.col}] = true
	}

	numbers := make([][]int, rows)
	for r := range numbers {
		numbers[r] = make([]int, cols)
	}
	numberAt := make(map[[2]int]int, len(starts))
	nextNumber := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if starts[[2]int{r, c}] {
				nextNumber++
				numbers[r][c] = nextNumber
				numberAt[[2]int{r, c}] = nextNumber
			}
		}
	}

	cluesByAnswer := make(map[string]bible_lib.CrosswordClue, len(definition.Clues))
	for _, clue := range definition.Clues {
		key := crosswordAnswerKey(clue.Answer)
		if key == "" || clue.Clue == "" {
			return crosswordPuzzle{}, fmt.Errorf("clue for %q is incomplete", clue.Answer)
		}
		if _, exists := cluesByAnswer[key]; exists {
			return crosswordPuzzle{}, fmt.Errorf("duplicate clue for %q", clue.Answer)
		}
		cluesByAnswer[key] = clue
	}

	usedClues := make(map[string]bool, len(rawRuns))
	runs := make([]crosswordRun, 0, len(rawRuns))
	for _, run := range rawRuns {
		clue, ok := cluesByAnswer[run.answer]
		if !ok {
			return crosswordPuzzle{}, fmt.Errorf("no clue for %q at %d,%d", run.answer, run.row, run.col)
		}
		usedClues[run.answer] = true
		runs = append(runs, crosswordRun{
			Number:    numberAt[[2]int{run.row, run.col}],
			Direction: run.direction,
			Row:       run.row,
			Col:       run.col,
			Length:    run.letters,
			Answer:    run.answer,
			Clue:      clue.Clue,
			Reference: clue.Reference,
		})
	}

	for key, clue := range cluesByAnswer {
		if !usedClues[key] {
			return crosswordPuzzle{}, fmt.Errorf("clue for %q does not appear in the grid", clue.Answer)
		}
	}

	return crosswordPuzzle{
		ID:         definition.ID,
		Difficulty: definition.Difficulty,
		Title:      definition.Title,
		Reference:  definition.Reference,
		Rows:       rows,
		Cols:       cols,
		Grid:       grid,
		Layout:     layout,
		Numbers:    numbers,
		Runs:       runs,
	}, nil
}

func buildCrosswordPuzzles(level difficulty) []crosswordPuzzle {
	puzzles := make([]crosswordPuzzle, 0)
	for _, definition := range bible_lib.CrosswordPuzzles {
		if definition.Difficulty != level {
			continue
		}
		puzzle, err := buildCrossword(definition)
		if err != nil {
			panic("crossword " + definition.ID + ": " + err.Error())
		}
		puzzles = append(puzzles, puzzle)
	}
	return puzzles
}

var crosswordByDifficulty = map[difficulty][]crosswordPuzzle{
	difficultyEasy:   buildCrosswordPuzzles(difficultyEasy),
	difficultyMedium: buildCrosswordPuzzles(difficultyMedium),
	difficultyHard:   buildCrosswordPuzzles(difficultyHard),
}

var crosswordByID = func() map[string]crosswordPuzzle {
	index := make(map[string]crosswordPuzzle)
	for level, set := range crosswordByDifficulty {
		for _, puzzle := range set {
			index[roundKey(level, puzzle.ID)] = puzzle
		}
	}
	return index
}()

var crosswordDecks = newDifficultyDecks(crosswordByDifficulty)

func crosswordRoundHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the crossword.",
		})
		return
	}

	puzzle, ok := crosswordDecks.next(level)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no crosswords for that difficulty yet.",
		})
		return
	}

	clues := make([]map[string]any, 0, len(puzzle.Runs))
	for _, run := range puzzle.Runs {
		clues = append(clues, map[string]any{
			"number":    run.Number,
			"direction": run.Direction,
			"row":       run.Row,
			"col":       run.Col,
			"length":    run.Length,
			"clue":      run.Clue,
		})
	}

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(puzzle.Difficulty, puzzle.ID),
		"difficulty": string(puzzle.Difficulty),
		"title":      puzzle.Title,
		"rows":       puzzle.Rows,
		"cols":       puzzle.Cols,
		"layout":     puzzle.Layout,
		"numbers":    puzzle.Numbers,
		"clues":      clues,
		"character":  nextCharacter(puzzle.Difficulty),
	})
}

type crosswordPayload struct {
	ID     string     `json:"id"`
	Grid   [][]string `json:"grid"`
	Reveal bool       `json:"reveal"`
}

func crosswordCheckHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload crosswordPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That grid could not be read. Try again.",
		})
		return
	}

	puzzle, ok := crosswordByID[payload.ID]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That crossword is no longer in the game.",
		})
		return
	}

	if payload.Reveal {
		middleware.SendApi(w, map[string]any{
			"correct":   false,
			"revealed":  true,
			"message":   "Solution revealed. " + puzzle.Title + " — " + puzzle.Reference + ".",
			"solution":  puzzle.Grid,
			"reference": puzzle.Reference,
		})
		return
	}

	if len(payload.Grid) != puzzle.Rows {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "The grid has the wrong number of rows.",
		})
		return
	}

	wrong := make([][2]int, 0)
	filled := 0
	total := 0
	for r := 0; r < puzzle.Rows; r++ {
		if len(payload.Grid[r]) != puzzle.Cols {
			w.WriteHeader(http.StatusBadRequest)
			middleware.SendApi(w, map[string]any{
				"correct": false,
				"message": "The grid has the wrong number of columns.",
			})
			return
		}
		for c := 0; c < puzzle.Cols; c++ {
			if puzzle.Layout[r][c] != 1 {
				continue
			}
			total++
			got := strings.ToUpper(strings.TrimSpace(payload.Grid[r][c]))
			if got != "" {
				filled++
			}
			if got != puzzle.Grid[r][c] {
				wrong = append(wrong, [2]int{r, c})
			}
		}
	}

	correct := len(wrong) == 0
	message := "Not yet. " + crosswordSquareCount(len(wrong)) + " need another look."
	if filled == 0 {
		message = "Fill in some letters before checking."
	}
	if correct {
		message = "Solved! " + puzzle.Title + " — " + puzzle.Reference + "."
	}

	result := map[string]any{
		"correct":    correct,
		"message":    message,
		"wrongCells": wrong,
		"filled":     filled,
		"total":      total,
	}
	if correct {
		result["reference"] = puzzle.Reference
	}
	middleware.SendApi(w, result)
}

func crosswordSquareCount(count int) string {
	if count == 1 {
		return "1 square"
	}
	return fmt.Sprintf("%d squares", count)
}
