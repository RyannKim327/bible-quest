package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	constellation "github.com/RyannKim327/constellation"
	"bible-quest/src/api"
	bible_lib "bible-quest/src/lib"
	web_components "bible-quest/src/web/components"
)

type capOrScriptureRoundResponse struct {
	ID         string            `json:"id"`
	Difficulty string            `json:"difficulty"`
	Text       string            `json:"text"`
	Choices    []string          `json:"choices"`
	Character  api.CharacterNote `json:"character"`
}

type capOrScriptureCheckResponse struct {
	Correct     bool   `json:"correct"`
	Message     string `json:"message"`
	AnswerText  string `json:"answerText"`
	Kind        string `json:"kind"`
	Reference   string `json:"reference"`
	Explanation string `json:"explanation"`
}

func TestCapOrScriptureData(t *testing.T) {
	if len(bible_lib.CapOrScriptureItems) < 18 {
		t.Fatalf("Cap or Scripture has %d rounds, want at least 18", len(bible_lib.CapOrScriptureItems))
	}

	keys := make(map[string]bool, len(bible_lib.CapOrScriptureItems))
	for _, level := range api.Difficulties {
		set := api.CapOrScriptureRounds(level)
		if len(set) < 4 {
			t.Fatalf("difficulty %s has %d rounds, want at least 4", level, len(set))
		}

		scripture := 0
		caps := 0
		for _, round := range set {
			key := api.RoundKey(level, round.ID)
			if keys[key] {
				t.Errorf("duplicate round key %q", key)
			}
			keys[key] = true

			if len(round.Choices) != 4 {
				t.Errorf("round %q has %d choices, want 4", key, len(round.Choices))
			}

			choices := make(map[string]bool, len(round.Choices))
			nonScripture := 0
			for _, choice := range round.Choices {
				if choices[api.NormalizeAnswer(choice)] {
					t.Errorf("round %q has duplicate choice %q", key, choice)
				}
				choices[api.NormalizeAnswer(choice)] = true
				if api.NormalizeAnswer(choice) == api.NormalizeAnswer(api.CapAnswer) {
					nonScripture++
				}
			}
			if nonScripture != 1 {
				t.Errorf("round %q has %d Non-scripture choices, want 1", key, nonScripture)
			}

			expected := api.CapAnswer
			if round.Scripture {
				expected = round.Reference
				scripture++
				if round.Reference == "" {
					t.Errorf("scripture round %q has no reference", key)
				}
				if round.Explanation != "" {
					t.Errorf("scripture round %q has explanation %q", key, round.Explanation)
				}
			} else {
				caps++
				if round.Reference != "" {
					t.Errorf("cap round %q has reference %q", key, round.Reference)
				}
				if round.Explanation == "" {
					t.Errorf("cap round %q has no explanation", key)
				}
			}

			if round.Answer != expected {
				t.Errorf("round %q answer = %q, want %q", key, round.Answer, expected)
			}
			if !choices[api.NormalizeAnswer(expected)] {
				t.Errorf("round %q answer %q is missing from choices", key, expected)
			}
		}

		if scripture == 0 || caps == 0 {
			t.Errorf("difficulty %s has %d scripture and %d cap rounds, want both", level, scripture, caps)
		}
	}
}

func TestCapOrScriptureScriptDeclaresElementsBeforeGuard(t *testing.T) {
	page := web_components.CapOrScripture()
	guard := "if (!difficultyPanel || !gameArea || !changeDifficulty || !passage || !choices || !submit || !nextRound || !feedback || !explanation || !guideBubble || !guideSprite || !guideName || !guideRole || !guideNote) return;"
	guardIndex := strings.Index(page, guard)
	if guardIndex == -1 {
		t.Fatal("Cap or Scripture script guard not found")
	}

	for _, name := range []string{
		"difficultyPanel", "gameArea", "changeDifficulty", "passage", "choices", "submit", "nextRound", "feedback", "explanation", "guideBubble", "guideSprite", "guideName", "guideRole", "guideNote",
	} {
		declarationIndex := strings.Index(page, "var "+name+" = document.")
		if declarationIndex == -1 {
			t.Errorf("%q is not declared", name)
			continue
		}
		if declarationIndex > guardIndex {
			t.Errorf("%q is declared after the script guard", name)
		}
	}
}

func TestCapIDsUseReferenceSlugs(t *testing.T) {
	pattern := regexp.MustCompile(`-[1-9][0-9]*-[0-9]+(?:-|$)`)
	for _, item := range bible_lib.CapOrScriptureItems {
		if item.Scripture {
			continue
		}
		prefix := string(item.Difficulty) + "-cap-"
		if !strings.HasPrefix(item.ID, prefix) {
			t.Errorf("cap ID %q does not start with %q", item.ID, prefix)
			continue
		}
		if !pattern.MatchString(item.ID) {
			t.Errorf("cap ID %q does not contain a reference slug", item.ID)
		}
	}
}

func TestCapOrScriptureScriptureUsesPassageText(t *testing.T) {
	passageTexts := make(map[string]bible_lib.PassageTexts, len(bible_lib.Passages))
	for _, passage := range bible_lib.Passages {
		passageTexts[passage.Reference] = passage.Texts
	}

	for _, item := range bible_lib.CapOrScriptureItems {
		if !item.Scripture {
			continue
		}
		texts, ok := passageTexts[item.Reference]
		if !ok {
			continue
		}
		want, ok := texts[item.Difficulty]
		if !ok {
			continue
		}
		if item.Text != want {
			t.Errorf("%s %s text = %q, want %q", item.Difficulty, item.Reference, item.Text, want)
		}
	}
}

func fetchCapOrScriptureRound(t *testing.T, level string) capOrScriptureRoundResponse {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, "/api/cap-or-scripture?difficulty="+level, nil)
	recorder := httptest.NewRecorder()
	api.CapOrScriptureRoundHandler((*constellation.Request)(request), recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200: %s", recorder.Code, recorder.Body.String())
	}

	var round capOrScriptureRoundResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &round); err != nil {
		t.Fatalf("decode round: %v", err)
	}
	if round.ID == "" || round.Character.Key == "" {
		t.Fatalf("incomplete round: %+v", round)
	}
	return round
}

func TestCapOrScriptureRoundHidesAnswer(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/cap-or-scripture?difficulty=easy", nil)
	recorder := httptest.NewRecorder()
	api.CapOrScriptureRoundHandler((*constellation.Request)(request), recorder)

	var fields map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode round: %v", err)
	}
	for _, key := range []string{"answer", "reference", "scripture", "isScripture", "kind", "explanation"} {
		if _, ok := fields[key]; ok {
			t.Errorf("GET response leaks %q", key)
		}
	}
}

func checkCapOrScriptureAnswer(t *testing.T, id, answer string) (capOrScriptureCheckResponse, int) {
	t.Helper()

	body, err := json.Marshal(api.CapOrScripturePayload{ID: id, Answer: answer})
	if err != nil {
		t.Fatalf("encode answer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/cap-or-scripture", strings.NewReader(string(body)))
	recorder := httptest.NewRecorder()
	api.CapOrScriptureCheckHandler((*constellation.Request)(request), recorder)

	var result capOrScriptureCheckResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	return result, recorder.Code
}

func TestCapOrScriptureRoundAndCheck(t *testing.T) {
	for _, level := range api.Difficulties {
		round := fetchCapOrScriptureRound(t, string(level))
		if round.Difficulty != string(level) {
			t.Errorf("difficulty = %q, want %q", round.Difficulty, level)
		}

		expected, ok := api.CapOrScriptureRoundByID(round.ID)
		if !ok {
			t.Fatalf("unknown round id %q", round.ID)
		}

		result, status := checkCapOrScriptureAnswer(t, round.ID, expected.Answer)
		if status != http.StatusOK {
			t.Fatalf("POST status = %d, want 200", status)
		}
		if !result.Correct {
			t.Errorf("correct answer %q was marked wrong: %+v", expected.Answer, result)
		}
		if result.AnswerText != expected.Answer {
			t.Errorf("answerText = %q, want %q", result.AnswerText, expected.Answer)
		}

		wantKind := "cap"
		wantReference := ""
		if expected.Scripture {
			wantKind = "scripture"
			wantReference = expected.Reference
		}
		if result.Kind != wantKind || result.Reference != wantReference {
			t.Errorf("result kind/reference = %q/%q, want %q/%q", result.Kind, result.Reference, wantKind, wantReference)
		}

		wantExplanation := ""
		if !expected.Scripture {
			wantExplanation = expected.Explanation
		}
		if result.Explanation != wantExplanation {
			t.Errorf("explanation = %q, want %q", result.Explanation, wantExplanation)
		}

		for _, choice := range expected.Choices {
			if api.NormalizeAnswer(choice) == api.NormalizeAnswer(expected.Answer) {
				continue
			}
			result, status := checkCapOrScriptureAnswer(t, round.ID, choice)
			if status != http.StatusOK {
				t.Fatalf("POST status = %d, want 200", status)
			}
			if result.Correct {
				t.Errorf("wrong answer %q was marked correct", choice)
			}
			break
		}

		if !expected.Scripture {
			result, _ := checkCapOrScriptureAnswer(t, round.ID, "cap")
			if !result.Correct {
				t.Errorf("cap alias was marked wrong: %+v", result)
			}
		}
	}
}

func TestCapOrScriptureInvalidRequests(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/cap-or-scripture?difficulty=impossible", nil)
	recorder := httptest.NewRecorder()
	api.CapOrScriptureRoundHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("bad difficulty status = %d, want 400", recorder.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/cap-or-scripture", strings.NewReader("{"))
	recorder = httptest.NewRecorder()
	api.CapOrScriptureCheckHandler((*constellation.Request)(request), recorder)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("bad JSON status = %d, want 400", recorder.Code)
	}

	result, status := checkCapOrScriptureAnswer(t, "easy/unknown-round", "cap")
	if status != http.StatusNotFound {
		t.Errorf("unknown id status = %d, want 404", status)
	}
	if result.Correct {
		t.Error("unknown id was marked correct")
	}

	round := fetchCapOrScriptureRound(t, "medium")
	result, status = checkCapOrScriptureAnswer(t, round.ID, "   ")
	if status != http.StatusBadRequest {
		t.Errorf("blank answer status = %d, want 400", status)
	}
	if result.Correct {
		t.Error("blank answer was marked correct")
	}

	result, status = checkCapOrScriptureAnswer(t, round.ID, "not a real choice")
	if status != http.StatusOK {
		t.Errorf("unknown answer status = %d, want 200", status)
	}
	if result.Correct {
		t.Error("unknown answer was marked correct")
	}
}
