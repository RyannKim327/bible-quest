package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"unicode"

	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

var errWordHuntDuplicate = errors.New("word hunt word appears more than once")

var WordHuntRound = constellation.Endpoint{
	Path:   "/api/word-hunt",
	Method: constellation.GET,
	Handler: constellation.HandlerSetup{
		Api: wordHuntRoundHandler,
	},
}

var WordHuntCheck = constellation.Endpoint{
	Path:   "/api/word-hunt",
	Method: constellation.POST,
	Handler: constellation.HandlerSetup{
		Api: wordHuntCheckHandler,
	},
}

type wordHuntWord struct {
	Answer    string
	Display   string
	Clue      string
	Reference string
	Length    int
	Cells     [][2]int
}

type wordHuntPuzzle struct {
	ID         string
	Difficulty difficulty
	Title      string
	Rows       int
	Cols       int
	Grid       [][]string
	Words      []wordHuntWord
}

func wordHuntAnswerKey(value string) string {
	var key strings.Builder
	for _, r := range strings.ToUpper(value) {
		if unicode.IsLetter(r) {
			key.WriteRune(r)
		}
	}
	return key.String()
}

func reverseWordHuntKey(value string) string {
	runes := []rune(value)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}
	return string(runes)
}

func wordHuntDisplay(value string) string {
	return strings.ReplaceAll(strings.ToUpper(strings.TrimSpace(value)), "_", " ")
}

func buildWordHunt(definition bible_lib.WordHuntPuzzle) (wordHuntPuzzle, error) {
	rows := len(definition.Grid)
	if rows == 0 {
		return wordHuntPuzzle{}, fmt.Errorf("empty grid")
	}
	cols := len(definition.Grid[0])
	if rows != cols {
		return wordHuntPuzzle{}, fmt.Errorf("grid is %dx%d, want a square grid", rows, cols)
	}
	if definition.Size != 0 && (rows != definition.Size || cols != definition.Size) {
		return wordHuntPuzzle{}, fmt.Errorf("grid is %dx%d, want %dx%d", rows, cols, definition.Size, definition.Size)
	}

	grid := make([][]string, rows)
	for r, row := range definition.Grid {
		if len(row) != cols {
			return wordHuntPuzzle{}, fmt.Errorf("row %d has %d cells, want %d", r, len(row), cols)
		}
		grid[r] = make([]string, cols)
		for c, cell := range row {
			cell = strings.ToUpper(strings.TrimSpace(cell))
			if cell == "" {
				grid[r][c] = " "
				continue
			}
			runes := []rune(cell)
			if len(runes) != 1 || !unicode.IsLetter(runes[0]) {
				return wordHuntPuzzle{}, fmt.Errorf("cell %d,%d is %q; want one letter", r, c, cell)
			}
			grid[r][c] = cell
		}
	}

	words := make([]wordHuntWord, 0, len(definition.Words))
	seen := make(map[string]bool, len(definition.Words))
	for _, word := range definition.Words {
		answer := wordHuntAnswerKey(word.Answer)
		if answer == "" || word.Clue == "" || word.Reference == "" {
			return wordHuntPuzzle{}, fmt.Errorf("word %q is incomplete", word.Answer)
		}
		if len([]rune(answer)) < 3 {
			return wordHuntPuzzle{}, fmt.Errorf("word %q is too short; use at least three letters", word.Answer)
		}
		if seen[answer] {
			return wordHuntPuzzle{}, fmt.Errorf("duplicate word %q", answer)
		}
		seen[answer] = true

		cells, err := findWordInGrid(grid, answer)
		if err != nil {
			return wordHuntPuzzle{}, err
		}

		words = append(words, wordHuntWord{
			Answer:    answer,
			Display:   wordHuntDisplay(word.Answer),
			Clue:      word.Clue,
			Reference: word.Reference,
			Length:    len([]rune(answer)),
			Cells:     cells,
		})
	}

	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == " " {
				grid[r][c] = string(rune('A' + rand.Intn(26)))
			}
		}
	}

	return wordHuntPuzzle{
		ID:         definition.ID,
		Difficulty: definition.Difficulty,
		Title:      definition.Title,
		Rows:       rows,
		Cols:       cols,
		Grid:       grid,
		Words:      words,
	}, nil
}

func findWordInGrid(grid [][]string, answer string) ([][2]int, error) {
	rows := len(grid)
	cols := len(grid[0])
	letters := []rune(answer)

	directions := [][2]int{
		{0, 1}, {1, 0}, {0, -1}, {-1, 0},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	var found [][2]int
	matches := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			for _, dir := range directions {
				endRow := r + dir[0]*(len(letters)-1)
				endCol := c + dir[1]*(len(letters)-1)
				if endRow < 0 || endRow >= rows || endCol < 0 || endCol >= cols {
					continue
				}

				match := true
				cells := make([][2]int, 0, len(letters))
				for i, letter := range letters {
					rr := r + dir[0]*i
					cc := c + dir[1]*i
					if grid[rr][cc] != string(letter) {
						match = false
						break
					}
					cells = append(cells, [2]int{rr, cc})
				}
				if match {
					matches++
					found = cells
				}
			}
		}
	}

	if matches == 0 {
		return nil, fmt.Errorf("word %q is not present in the grid", answer)
	}
	if matches > 1 {
		// Duplicate placements make a match ambiguous, so reject them.
		return nil, fmt.Errorf("word %q appears more than once in the grid", answer)
	}
	return found, nil
}

func buildWordHuntPuzzles(level difficulty) []wordHuntPuzzle {
	puzzles := make([]wordHuntPuzzle, 0)
	for _, definition := range bible_lib.WordHuntPuzzles {
		if definition.Difficulty != level {
			continue
		}
		puzzle, err := buildWordHunt(definition)
		if err != nil {
			panic("word hunt " + definition.ID + ": " + err.Error())
		}
		puzzles = append(puzzles, puzzle)
	}
	return puzzles
}

var wordHuntByDifficulty = map[difficulty][]wordHuntPuzzle{
	difficultyEasy:   buildWordHuntPuzzles(difficultyEasy),
	difficultyMedium: buildWordHuntPuzzles(difficultyMedium),
	difficultyHard:   buildWordHuntPuzzles(difficultyHard),
}

var wordHuntByID = func() map[string]wordHuntPuzzle {
	index := make(map[string]wordHuntPuzzle)
	for level, set := range wordHuntByDifficulty {
		for _, puzzle := range set {
			index[roundKey(level, puzzle.ID)] = puzzle
		}
	}
	return index
}()

var wordHuntDecks = newDifficultyDecks(wordHuntByDifficulty)

func wordHuntRoundHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	level, ok := parseDifficulty(r.URL.Query().Get("difficulty"))
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"message": "Choose a difficulty before starting the word hunt.",
		})
		return
	}

	puzzle, ok := wordHuntDecks.next(level)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"message": "There are no word hunts for that difficulty yet.",
		})
		return
	}

	words := make([]map[string]any, 0, len(puzzle.Words))
	for _, word := range puzzle.Words {
		words = append(words, map[string]any{
			"clue":   word.Clue,
			"length": word.Length,
		})
	}

	middleware.SendApi(w, map[string]any{
		"id":         roundKey(puzzle.Difficulty, puzzle.ID),
		"difficulty": string(puzzle.Difficulty),
		"title":      puzzle.Title,
		"rows":       puzzle.Rows,
		"cols":       puzzle.Cols,
		"grid":       puzzle.Grid,
		"words":      words,
		"total":      len(puzzle.Words),
		"character":  nextCharacter(puzzle.Difficulty),
	})
}

type wordHuntPayload struct {
	ID      string   `json:"id"`
	Answers []string `json:"answers"`
	Reveal  bool     `json:"reveal"`
}

func wordHuntCheckHandler(r *constellation.Request, w constellation.Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var payload wordHuntPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That answer list could not be read. Try again.",
		})
		return
	}

	puzzle, ok := wordHuntByID[payload.ID]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		middleware.SendApi(w, map[string]any{
			"correct": false,
			"message": "That word hunt is no longer in the game.",
		})
		return
	}

	if payload.Reveal {
		words := make([]map[string]any, 0, len(puzzle.Words))
		for _, word := range puzzle.Words {
			words = append(words, map[string]any{
				"answer":    word.Display,
				"clue":      word.Clue,
				"reference": word.Reference,
				"cells":     word.Cells,
			})
		}
		middleware.SendApi(w, map[string]any{
			"correct":  false,
			"revealed": true,
			"message":  "Answers revealed. " + puzzle.Title + ".",
			"found":    len(puzzle.Words),
			"total":    len(puzzle.Words),
			"words":    words,
		})
		return
	}

	foundKeys := make(map[string]bool, len(puzzle.Words))
	found := make([]map[string]any, 0, len(payload.Answers))
	for _, raw := range payload.Answers {
		key := wordHuntAnswerKey(raw)
		if key == "" {
			continue
		}
		for _, word := range puzzle.Words {
			if foundKeys[word.Answer] {
				continue
			}
			if word.Answer == key || word.Answer == reverseWordHuntKey(key) {
				foundKeys[word.Answer] = true
				found = append(found, map[string]any{
					"answer":    word.Display,
					"clue":      word.Clue,
					"reference": word.Reference,
					"cells":     word.Cells,
				})
				break
			}
		}
	}

	total := len(puzzle.Words)
	correct := len(found) == total
	message := fmt.Sprintf("%d/%d found. Keep searching.", len(found), total)
	if len(found) == 0 {
		message = "No hidden names found yet. Try a name or book from the clues."
	}
	if correct {
		message = fmt.Sprintf("You found them all! %d/%d.", len(found), total)
	}

	middleware.SendApi(w, map[string]any{
		"correct": correct,
		"message": message,
		"found":   len(found),
		"total":   total,
		"words":   found,
	})
}
