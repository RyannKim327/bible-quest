package api

import (
	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
)

type Difficulty = bible_lib.Difficulty

const (
	DifficultyEasy   = difficultyEasy
	DifficultyMedium = difficultyMedium
	DifficultyHard   = difficultyHard
)

var Difficulties = difficulties

func ParseDifficulty(value string) (Difficulty, bool) {
	return parseDifficulty(value)
}

func RoundKey(level Difficulty, id string) string {
	return roundKey(level, id)
}

type CharacterNote = characterNote

func NextCharacter(level Difficulty) CharacterNote {
	return nextCharacter(level)
}

func QuizRoundHandler(r *constellation.Request, w constellation.Response) {
	quizRoundHandler(r, w)
}

func QuizCheckHandler(r *constellation.Request, w constellation.Response) {
	quizCheckHandler(r, w)
}

type QuizRoundData = quizRound

func QuizRoundByID(id string) (QuizRoundData, bool) {
	round, ok := quizByID[id]
	return round, ok
}

type ShuffledDeck[T any] struct {
	inner *shuffledDeck[T]
}

func NewShuffledDeck[T any](items []T) *ShuffledDeck[T] {
	return &ShuffledDeck[T]{inner: newShuffledDeck(items)}
}

func (deck *ShuffledDeck[T]) Next() (T, bool) {
	return deck.inner.next()
}

func NormalizeAnswer(value string) string {
	return normalizeAnswer(value)
}

func OneWordRoundHandler(r *constellation.Request, w constellation.Response) {
	oneWordRoundHandler(r, w)
}

func OneWordCheckHandler(r *constellation.Request, w constellation.Response) {
	oneWordCheckHandler(r, w)
}

type OneWordRoundData = oneWordRound

func OneWordRoundByID(id string) (OneWordRoundData, bool) {
	round, ok := oneWordByID[id]
	return round, ok
}

func GuessTheMistakePassageHandler(r *constellation.Request, w constellation.Response) {
	guessTheMistakePassage(r, w)
}

type WordFix = wordFix
type GameRound = gameRound

func BuildRound(item bible_lib.Passage, level Difficulty) GameRound {
	return buildRound(item, level)
}

func BuildRounds(passages []bible_lib.Passage, level Difficulty) []GameRound {
	return buildRoundsFrom(passages, level)
}

const CapAnswer = capAnswer

type CapOrScripturePayload = capOrScripturePayload
type CapOrScriptureRoundData = capOrScriptureRound

func CapOrScriptureRoundHandler(r *constellation.Request, w constellation.Response) {
	capOrScriptureRoundHandler(r, w)
}

func CapOrScriptureCheckHandler(r *constellation.Request, w constellation.Response) {
	capOrScriptureCheckHandler(r, w)
}

func CapOrScriptureRounds(level Difficulty) []CapOrScriptureRoundData {
	return capOrScriptureByDifficulty[level]
}

func CapOrScriptureRoundByID(id string) (CapOrScriptureRoundData, bool) {
	round, ok := capOrScriptureByID[id]
	return round, ok
}

func CrosswordRoundHandler(r *constellation.Request, w constellation.Response) {
	crosswordRoundHandler(r, w)
}

func CrosswordCheckHandler(r *constellation.Request, w constellation.Response) {
	crosswordCheckHandler(r, w)
}

type CrosswordPuzzleData = crosswordPuzzle
type CrosswordRunData = crosswordRun

func CrosswordPuzzlesFor(level Difficulty) []CrosswordPuzzleData {
	return crosswordByDifficulty[level]
}

func CrosswordPuzzleByID(id string) (CrosswordPuzzleData, bool) {
	puzzle, ok := crosswordByID[id]
	return puzzle, ok
}

func WordHuntRoundHandler(r *constellation.Request, w constellation.Response) {
	wordHuntRoundHandler(r, w)
}

func WordHuntCheckHandler(r *constellation.Request, w constellation.Response) {
	wordHuntCheckHandler(r, w)
}

type WordHuntPuzzleData = wordHuntPuzzle
type WordHuntWordData = wordHuntWord

func WordHuntPuzzlesFor(level Difficulty) []WordHuntPuzzleData {
	return wordHuntByDifficulty[level]
}

func WordHuntPuzzleByID(id string) (WordHuntPuzzleData, bool) {
	puzzle, ok := wordHuntByID[id]
	return puzzle, ok
}
