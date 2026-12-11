package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"

	bible_lib "bible-quest/src/lib"
)

const whoSaidScript = `(function () {
  var difficultyPanel = document.getElementById('whosaid-difficulty-panel');
  var gameArea = document.getElementById('whosaid-game-area');
  var difficultyButtons = document.querySelectorAll('[data-difficulty]');
  var changeDifficulty = document.getElementById('whosaid-change-difficulty');
  var line = document.getElementById('whosaid-line');
  var choices = document.getElementById('whosaid-choices');
  var submit = document.getElementById('whosaid-submit');
  var nextRound = document.getElementById('whosaid-next-round');
  var feedback = document.getElementById('whosaid-feedback');
  var roundValue = document.getElementById('whosaid-round-value');
  var scoreValue = document.getElementById('whosaid-score-value');
  var reference = document.getElementById('whosaid-reference');
  var guideBubble = document.getElementById('whosaid-guide-bubble');
  var guideSprite = document.getElementById('whosaid-guide-sprite');
  var guideName = document.getElementById('whosaid-guide-name');
  var guideRole = document.getElementById('whosaid-guide-role');
  var guideNote = document.getElementById('whosaid-guide-note');
  var guideTemplates = document.querySelectorAll('#whosaid-character-templates template');
  if (!difficultyPanel || !gameArea || !changeDifficulty || !line || !choices || !submit || !nextRound || !feedback || !roundValue || !scoreValue || !reference || !guideBubble || !guideSprite || !guideName || !guideRole || !guideNote) return;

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
    line.textContent = 'Loading line...';
    reference.textContent = '';
    guideSprite.innerHTML = '';
    guideName.textContent = 'Your guide';
    guideRole.textContent = '';
    guideNote.textContent = 'Finding a guide for this round...';
    setFeedback('Fetching a line from the scroll...');

    fetch('/api/who-said?difficulty=' + encodeURIComponent(difficulty), { cache: 'no-store' })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (data) {
        current = data;
        round += 1;
        roundValue.textContent = String(round).padStart(2, '0');
        line.textContent = '“' + (data.line || '') + '”';
        reference.textContent = data.reference || '';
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
        setFeedback('Pick who said this line.');
      })
      .catch(function () {
        setFeedback('Could not load the line. Refresh to try again.', 'is-wrong');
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

    fetch('/api/who-said', {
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

        reference.textContent = result.reference || '';
        if (current.character) {
          setGuide(current.character, current.character.name + ' says: “' + result.answerText + ' — ' + result.reference + '.”');
        }
        nextRound.hidden = false;
      })
      .catch(function () {
        setFeedback('Could not check that answer. Try the next line.', 'is-wrong');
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

func WhoSaid() string {
	details := map[bible_lib.Difficulty]string{
		bible_lib.Easy:   "Famous lines with clear speakers.",
		bible_lib.Medium: "Close voices and a fake line may appear.",
		bible_lib.Hard:   "Tricky speakers and confusing lookalikes.",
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
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "WHO SAID THIS LINE?"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Know the voice."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Read the line and pick who said it. One choice is always \"No one in the Bible said this\" — so watch for lines that were never spoken in Scripture.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "difficulty-panel",
							Attributes: map[string]string{"id": "whosaid-difficulty-panel"},
							Children: []any{
								elements.H2(constellation.WebComponent{Class: "difficulty-heading", Text: "Choose your difficulty"}),
								elements.P(constellation.WebComponent{
									Class: "difficulty-lead",
									Text:  "Easy lines are famous. Medium gets confusing. Hard is meant to test your memory.",
								}),
								elements.Div(constellation.WebComponent{
									Class:    "difficulty-options",
									Children: gameDifficultyButtons(details),
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Attributes: map[string]string{"id": "whosaid-game-area", "hidden": "hidden"},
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
														elements.Span(constellation.WebComponent{Class: "round-value", Attributes: map[string]string{"id": "whosaid-round-value"}, Text: "01"}),
														elements.Span(constellation.WebComponent{Class: "score", Children: []any{
															elements.Span(constellation.WebComponent{Text: "SCORE"}),
															elements.Span(constellation.WebComponent{Class: "score-value", Attributes: map[string]string{"id": "whosaid-score-value"}, Text: "0"}),
														}}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button difficulty-change",
															Attributes: map[string]string{
																"id":   "whosaid-change-difficulty",
																"type": "button",
															},
															Text: "Difficulty",
														}),
														elements.Span(constellation.WebComponent{Class: "reference", Attributes: map[string]string{"id": "whosaid-reference"}, Text: ""}),
													},
												}),
												elements.H2(constellation.WebComponent{
													Class:      "quiz-prompt",
													Attributes: map[string]string{"id": "whosaid-line"},
													Text:       "Loading line...",
												}),
												elements.Div(constellation.WebComponent{
													Class:      "quiz-choices",
													Attributes: map[string]string{"id": "whosaid-choices"},
													Children: []any{
														elements.Span(constellation.WebComponent{Class: "loading", Text: "Loading line..."}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "game-actions",
													Children: []any{
														elements.Button(constellation.WebComponent{
															Class: "pixel-button pixel-button-primary",
															Attributes: map[string]string{
																"id":       "whosaid-submit",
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
														"id":        "whosaid-feedback",
														"role":      "status",
														"aria-live": "polite",
													},
													Text: "Pick a difficulty to begin.",
												}),
												elements.Button(constellation.WebComponent{
													Class: "pixel-button next-round",
													Attributes: map[string]string{
														"id":     "whosaid-next-round",
														"type":   "button",
														"hidden": "hidden",
													},
													Text: "Next line",
												}),
											},
										}),
										elements.Aside(constellation.WebComponent{
											Class: "game-guide",
											Children: append(characterGuideIntro("whosaid"),
												elements.H3(constellation.WebComponent{Class: "guide-title", Text: "How to play"}),
												elements.Ol(constellation.WebComponent{
													Class: "guide-list",
													Children: []any{
														elements.Li(constellation.WebComponent{Text: "Pick a difficulty to begin."}),
														elements.Li(constellation.WebComponent{Text: "Read the line carefully."}),
														elements.Li(constellation.WebComponent{Text: "Choose who said it — or pick \"No one in the Bible said this.\""}),
														elements.Li(constellation.WebComponent{Text: "Submit and see the reference."}),
														elements.Li(constellation.WebComponent{Text: "Move on to the next line."}),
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
		elements.Script(constellation.WebComponent{Children: []any{whoSaidScript}}),
		Footer(),
	})
}
