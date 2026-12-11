package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
	bible_lib "bible-quest/src/lib"
)

const capOrScriptureScript = `(function () {
  var difficultyPanel = document.getElementById('caps-difficulty-panel');
  var gameArea = document.getElementById('caps-game-area');
  var difficultyButtons = document.querySelectorAll('[data-difficulty]');
  var changeDifficulty = document.getElementById('caps-change-difficulty');
  var passage = document.getElementById('caps-passage');
  var choices = document.getElementById('caps-choices');
  var submit = document.getElementById('caps-submit');
  var nextRound = document.getElementById('caps-next-round');
  var feedback = document.getElementById('caps-feedback');
  var guideBubble = document.getElementById('caps-guide-bubble');
  var guideSprite = document.getElementById('caps-guide-sprite');
  var guideName = document.getElementById('caps-guide-name');
  var guideRole = document.getElementById('caps-guide-role');
  var guideNote = document.getElementById('caps-guide-note');
  var guideTemplates = document.querySelectorAll('#caps-character-templates template');
  var roundValue = document.getElementById('caps-round-value');
  var scoreValue = document.getElementById('caps-score-value');
  var reference = document.getElementById('caps-reference');
  var explanation = document.getElementById('caps-explanation');
  if (!difficultyPanel || !gameArea || !changeDifficulty || !passage || !choices || !submit || !nextRound || !feedback || !explanation || !guideBubble || !guideSprite || !guideName || !guideRole || !guideNote) return;

  var current = null;
  var selectedText = '';
  var score = 0;
  var round = 0;
  var locked = true;
  var difficulty = '';

  function bindTap(element, handler) {
    var startX = 0;
    var startY = 0;
    var touched = false;
    element.addEventListener('touchstart', function (event) {
      startX = event.touches[0].clientX;
      startY = event.touches[0].clientY;
    }, { passive: true });
    element.addEventListener('touchend', function (event) {
      var touch = event.changedTouches[0];
      if (touched || Math.abs(touch.clientX - startX) > 10 || Math.abs(touch.clientY - startY) > 10) return;
      touched = true;
      handler(event);
      window.setTimeout(function () { touched = false; }, 700);
    }, { passive: true });
    element.addEventListener('click', function (event) {
      if (touched) return;
      handler(event);
    });
  }

  function setFeedback(message, state) {
    feedback.textContent = message;
    feedback.className = 'feedback' + (state ? ' ' + state : '');
  }

  function popGuide() {
    guideBubble.classList.remove('is-popping');
    void guideBubble.offsetWidth;
    guideBubble.classList.add('is-popping');
  }

  function setGuide(character, note) {
    if (!character) return;
    guideSprite.innerHTML = '';
    guideTemplates.forEach(function (template) {
      if (template.getAttribute('data-character-key') === character.key) {
        guideSprite.appendChild(template.content.cloneNode(true));
      }
    });
    guideName.textContent = character.name;
    guideRole.textContent = character.role;
    guideNote.textContent = note || character.verse;
    popGuide();
  }

  function loadRound() {
    if (!difficulty) return;

    locked = true;
    selectedText = '';
    current = null;
    nextRound.hidden = true;
    submit.disabled = true;
    choices.innerHTML = '';
    choices.classList.remove('is-locked');
    passage.textContent = 'Loading passage...';
    reference.textContent = '';
    explanation.textContent = '';
    explanation.hidden = true;
    guideSprite.innerHTML = '';
    guideName.textContent = 'Your guide';
    guideRole.textContent = '';
    guideNote.textContent = 'Finding a guide for this round...';
    setFeedback('Fetching a passage from the archive...');

    fetch('/api/cap-or-scripture?difficulty=' + encodeURIComponent(difficulty), { cache: 'no-store' })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (data) {
        current = data;
        round += 1;
        roundValue.textContent = String(round).padStart(2, '0');
        passage.textContent = data.text || '';
        setGuide(data.character, data.character ? data.character.verse : '');

        (data.choices || []).forEach(function (choice) {
          var button = document.createElement('button');
          button.type = 'button';
          button.className = 'quiz-choice';
          button.textContent = choice;
          button.setAttribute('aria-pressed', 'false');
          bindTap(button, function () {
            selectChoice(button);
          });
          choices.appendChild(button);
        });

        locked = false;
        setFeedback('Pick the reference — or Non-scripture if it is a cap.');
      })
      .catch(function () {
        setFeedback('Could not load the passage. Refresh to try again.', 'is-wrong');
      });
  }

  function selectChoice(button) {
    if (locked) return;

    selectedText = button.textContent;
    choices.querySelectorAll('.quiz-choice').forEach(function (choice) {
      choice.classList.remove('is-selected');
      choice.setAttribute('aria-pressed', 'false');
    });
    button.classList.add('is-selected');
    button.setAttribute('aria-pressed', 'true');
    submit.disabled = false;
    setFeedback('Answer selected. Submit when ready.');
  }

  function checkAnswer() {
    if (locked || !current || !selectedText) return;

    locked = true;
    choices.classList.add('is-locked');
    submit.disabled = true;
    setFeedback('Checking your answer...');

    fetch('/api/cap-or-scripture', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: current.id, answer: selectedText })
    })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (result) {
        if (result.correct) {
          score += 1;
          scoreValue.textContent = String(score);
        }

        setFeedback(result.message, result.correct ? 'is-correct' : 'is-wrong');

        choices.querySelectorAll('.quiz-choice').forEach(function (button) {
          button.disabled = true;
          if (button.textContent === result.answerText) {
            button.classList.add('is-answer');
          } else if (button.classList.contains('is-selected')) {
            button.classList.add('is-wrong-choice');
          }
        });

        reference.textContent = result.kind === 'cap' ? 'Non-scripture' : (result.reference || '');
        explanation.textContent = result.explanation || '';
        explanation.hidden = !result.explanation;
        if (current.character) {
          var note = result.kind === 'cap'
            ? current.character.name + ' says: “' + result.answerText + ' — not found in Scripture.”'
            : current.character.name + ' says: “' + result.reference + '.”';
          setGuide(current.character, note);
        }
        nextRound.hidden = false;
      })
      .catch(function () {
        setFeedback('Could not check that answer. Try the next passage.', 'is-wrong');
        nextRound.hidden = false;
      });
  }

  function startGame(level) {
    difficulty = level;
    score = 0;
    round = 0;
    scoreValue.textContent = '0';
    roundValue.textContent = '01';
    changeDifficulty.textContent = level.charAt(0).toUpperCase() + level.slice(1);
    difficultyButtons.forEach(function (button) {
      button.classList.toggle('is-selected', button.getAttribute('data-difficulty') === level);
    });
    difficultyPanel.hidden = true;
    gameArea.hidden = false;
    loadRound();
  }

  function showDifficulty() {
    locked = true;
    difficulty = '';
    current = null;
    difficultyPanel.hidden = false;
    gameArea.hidden = true;
    difficultyButtons.forEach(function (button) {
      button.classList.remove('is-selected');
    });
    setFeedback('Choose a difficulty to begin.');
  }

  bindTap(submit, checkAnswer);
  bindTap(nextRound, loadRound);
  bindTap(changeDifficulty, showDifficulty);
  difficultyButtons.forEach(function (button) {
    bindTap(button, function () {
      startGame(button.getAttribute('data-difficulty'));
    });
  });
})();`

func CapOrScripture() string {
	details := map[bible_lib.Difficulty]string{
		bible_lib.Easy:   "Source: " + bible_lib.Versions[bible_lib.Easy],
		bible_lib.Medium: "Source: " + bible_lib.Versions[bible_lib.Medium],
		bible_lib.Hard:   "Source: " + bible_lib.Versions[bible_lib.Hard],
	}

	return Parent([]any{
		Header(),
		elements.Section(constellation.WebComponent{
			Class: "game-page",
			Children: []any{
				elements.Div(constellation.WebComponent{
					Class: "game-wrap",
					Children: []any{
						elements.A(constellation.WebComponent{
							Class:      "back-link",
							Attributes: map[string]string{"href": "/"},
							Text:       "Back to quests",
						}),
						elements.Div(constellation.WebComponent{
							Class: "section-heading",
							Children: []any{
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "CAP OR SCRIPTURE"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Read it. Name it. Spot the cap."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Every passage is either from the Bible or a cap. Choose the reference it comes from, or pick Non-scripture when it is not really in the Word.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "difficulty-panel",
							Attributes: map[string]string{"id": "caps-difficulty-panel"},
							Children: []any{
								elements.H2(constellation.WebComponent{Class: "difficulty-heading", Text: "Choose your difficulty"}),
								elements.P(constellation.WebComponent{
									Class: "difficulty-lead",
									Text:  "Each level uses a different Bible source version. Pick the source you want to practice with.",
								}),
								elements.Div(constellation.WebComponent{
									Class:    "difficulty-options",
									Children: gameDifficultyButtons(details),
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Attributes: map[string]string{"id": "caps-game-area", "hidden": "hidden"},
							Children: []any{
								elements.Div(constellation.WebComponent{
									Class: "game-layout",
									Children: []any{
										elements.Div(constellation.WebComponent{
											Class: "game-board",
											Children: []any{
												elements.Div(constellation.WebComponent{
													Class: "round-bar",
													Children: []any{
														elements.Span(constellation.WebComponent{Text: "ROUND"}),
														elements.Span(constellation.WebComponent{Class: "round-value", Attributes: map[string]string{"id": "caps-round-value"}, Text: "01"}),
														elements.Span(constellation.WebComponent{Class: "score", Children: []any{
															elements.Span(constellation.WebComponent{Text: "SCORE"}),
															elements.Span(constellation.WebComponent{Class: "score-value", Attributes: map[string]string{"id": "caps-score-value"}, Text: "0"}),
														}}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button difficulty-change",
															Attributes: map[string]string{
																"id":   "caps-change-difficulty",
																"type": "button",
															},
															Text: "Difficulty",
														}),
														elements.Span(constellation.WebComponent{Class: "reference", Attributes: map[string]string{"id": "caps-reference"}, Text: ""}),
													},
												}),
												elements.H2(constellation.WebComponent{
													Class:      "cap-passage",
													Attributes: map[string]string{"id": "caps-passage"},
													Text:       "Loading passage...",
												}),
												elements.Div(constellation.WebComponent{
													Class:      "quiz-choices",
													Attributes: map[string]string{"id": "caps-choices"},
													Children: []any{
														elements.Span(constellation.WebComponent{Class: "loading", Text: "Loading passage..."}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "game-actions",
													Children: []any{
														elements.Button(constellation.WebComponent{
															Class: "pixel-button pixel-button-primary",
															Attributes: map[string]string{
																"id":       "caps-submit",
																"type":     "button",
																"disabled": "disabled",
															},
															Text: "Submit answer",
														}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "feedback",
													Attributes: map[string]string{
														"id":        "caps-feedback",
														"role":      "status",
														"aria-live": "polite",
													},
													Text: "Pick a difficulty to begin.",
												}),
												elements.Div(constellation.WebComponent{
													Class: "explanation",
													Attributes: map[string]string{
														"id":     "caps-explanation",
														"hidden": "hidden",
													},
													Text: "",
												}),
												elements.Button(constellation.WebComponent{
													Class: "pixel-button next-round",
													Attributes: map[string]string{
														"id":     "caps-next-round",
														"type":   "button",
														"hidden": "hidden",
													},
													Text: "Next passage",
												}),
											},
										}),
										elements.Aside(constellation.WebComponent{
											Class: "game-guide",
											Children: append(characterGuideIntro("caps"),
												elements.H3(constellation.WebComponent{Class: "guide-title", Text: "How to play"}),
												elements.Ol(constellation.WebComponent{
													Class: "guide-list",
													Children: []any{
														elements.Li(constellation.WebComponent{Text: "Pick a difficulty to begin."}),
														elements.Li(constellation.WebComponent{Text: "Read the passage carefully."}),
														elements.Li(constellation.WebComponent{Text: "Choose its Bible reference, or Non-scripture."}),
														elements.Li(constellation.WebComponent{Text: "Submit to learn whether it is Scripture or a cap."}),
														elements.Li(constellation.WebComponent{Text: "Move on to the next passage."}),
													},
												}),
											),
										}),
									},
								}),
							},
						}),
					},
				}),
			},
		}),
		elements.Script(constellation.WebComponent{Children: []any{capOrScriptureScript}}),
		Footer(),
	})
}
