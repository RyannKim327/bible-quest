package web_components

import (
	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const crosswordScript = `(function () {
  var difficultyPanel = document.getElementById('crossword-difficulty-panel');
  var gameArea = document.getElementById('crossword-game-area');
  var difficultyButtons = document.querySelectorAll('[data-difficulty]');
  var changeDifficulty = document.getElementById('crossword-change-difficulty');
  var title = document.getElementById('crossword-title');
  var grid = document.getElementById('crossword-grid');
  var progress = document.getElementById('crossword-progress');
  var acrossList = document.getElementById('crossword-across');
  var downList = document.getElementById('crossword-down');
  var submit = document.getElementById('crossword-submit');
  var reveal = document.getElementById('crossword-reveal');
  var nextRound = document.getElementById('crossword-next-round');
  var feedback = document.getElementById('crossword-feedback');
  var roundValue = document.getElementById('crossword-round-value');
  var scoreValue = document.getElementById('crossword-score-value');
  var reference = document.getElementById('crossword-reference');
  var guideBubble = document.getElementById('crossword-guide-bubble');
  var guideSprite = document.getElementById('crossword-guide-sprite');
  var guideName = document.getElementById('crossword-guide-name');
  var guideRole = document.getElementById('crossword-guide-role');
  var guideNote = document.getElementById('crossword-guide-note');
  var guideTemplates = document.querySelectorAll('#crossword-character-templates template');
  if (!difficultyPanel || !gameArea || !changeDifficulty || !title || !grid || !progress || !acrossList || !downList || !submit || !reveal || !nextRound || !feedback || !roundValue || !scoreValue || !reference || !guideBubble || !guideSprite || !guideName || !guideRole || !guideNote) return;

  var current = null;
  var difficulty = '';
  var score = 0;
  var round = 0;
  var locked = true;
  var direction = 'across';
  var inputsByKey = {};
  var cellsByKey = {};
  var cellRuns = {};

  function keyOf(row, col) {
    return row + '-' + col;
  }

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

  function clearClueHighlight() {
    document.querySelectorAll('.crossword-clue').forEach(function (button) {
      button.classList.remove('is-active');
    });
  }

  function highlightClue(number, clueDirection) {
    document.querySelectorAll('.crossword-clue').forEach(function (button) {
      var match = button.getAttribute('data-direction') === clueDirection &&
        Number(button.getAttribute('data-number')) === Number(number);
      button.classList.toggle('is-active', match);
    });
  }

  function cellsInClue(clue) {
    var cells = [];
    if (!current) return cells;

    var row = clue.row;
    var col = clue.col;
    while (row >= 0 && row < current.rows && col >= 0 && col < current.cols && current.layout[row][col] !== 0) {
      if (current.layout[row][col] === 1) cells.push([row, col]);
      if (clue.direction === 'across') col += 1;
      else row += 1;
    }
    return cells;
  }

  function markClueRuns(data) {
    cellRuns = {};
    (data.clues || []).forEach(function (clue) {
      cellsInClue(clue).forEach(function (pos) {
        var key = keyOf(pos[0], pos[1]);
        if (!cellRuns[key]) cellRuns[key] = {};
        cellRuns[key][clue.direction] = clue;
      });
    });
  }

  function focusClue(clue) {
    var cells = cellsInClue(clue);
    if (!cells.length) return;
    var input = inputsByKey[keyOf(cells[0][0], cells[0][1])];
    if (input) {
      input.focus();
      input.select();
    }
  }

  function updateProgress() {
    if (!current) return;
    var total = 0;
    var filled = 0;
    for (var row = 0; row < current.rows; row += 1) {
      for (var col = 0; col < current.cols; col += 1) {
        if (current.layout[row][col] !== 1) continue;
        total += 1;
        var input = inputsByKey[keyOf(row, col)];
        if (input && input.value) filled += 1;
      }
    }
    progress.textContent = filled + ' / ' + total + ' letters filled';
  }

  function moveStep(input, moveDirection, delta, stopAtBlock) {
    if (!current) return;
    var row = Number(input.getAttribute('data-row'));
    var col = Number(input.getAttribute('data-col'));
    var rowStep = moveDirection === 'down' ? delta : 0;
    var colStep = moveDirection === 'across' ? delta : 0;
    var nextRow = row + rowStep;
    var nextCol = col + colStep;

    while (nextRow >= 0 && nextRow < current.rows && nextCol >= 0 && nextCol < current.cols) {
      if (stopAtBlock && current.layout[nextRow][nextCol] === 0) return;
      var next = inputsByKey[keyOf(nextRow, nextCol)];
      if (next) {
        next.focus();
        next.select();
        return;
      }
      nextRow += rowStep;
      nextCol += colStep;
    }
  }

  function handleFocus(event) {
    var input = event.currentTarget;
    var row = Number(input.getAttribute('data-row'));
    var col = Number(input.getAttribute('data-col'));
    var runs = cellRuns[keyOf(row, col)] || {};

    if (!runs[direction]) {
      if (runs.across) direction = 'across';
      else if (runs.down) direction = 'down';
    }

    var clue = runs[direction];
    if (clue) highlightClue(clue.number, clue.direction);
    else clearClueHighlight();

    var active = document.querySelector('.crossword-cell.is-active');
    if (active) active.classList.remove('is-active');
    input.parentNode.classList.add('is-active');
  }

  function handleCellClick(event) {
    if (locked || !current) return;
    var input = event.currentTarget;
    var row = Number(input.getAttribute('data-row'));
    var col = Number(input.getAttribute('data-col'));
    var runs = cellRuns[keyOf(row, col)] || {};
    if (!runs.across || !runs.down) return;

    // Clicking an already-focused crossing square flips the entry direction.
    if (input.wasFocused) {
      direction = direction === 'across' ? 'down' : 'across';
      var clue = runs[direction];
      if (clue) highlightClue(clue.number, clue.direction);
    }
  }

  function handleInput(event) {
    var input = event.currentTarget;
    if (locked) {
      input.value = '';
      updateProgress();
      return;
    }

    var value = input.value.toUpperCase().replace(/[^A-Z]/g, '');
    if (value.length > 1) value = value.slice(-1);
    input.value = value;

    var cell = input.parentNode;
    cell.classList.toggle('is-filled', value !== '');
    cell.classList.remove('is-correct', 'is-wrong');
    updateProgress();

    if (value) moveStep(input, direction, 1, true);
  }

  function handleKeydown(event) {
    if (locked) return;
    var input = event.currentTarget;

    if (event.key === 'Backspace' && input.value === '') {
      event.preventDefault();
      moveStep(input, direction, -1, true);
      return;
    }
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      moveStep(input, 'across', 1, false);
      return;
    }
    if (event.key === 'ArrowLeft') {
      event.preventDefault();
      moveStep(input, 'across', -1, false);
      return;
    }
    if (event.key === 'ArrowDown') {
      event.preventDefault();
      moveStep(input, 'down', 1, false);
      return;
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault();
      moveStep(input, 'down', -1, false);
      return;
    }
    if (event.key === 'Enter') {
      event.preventDefault();
      checkAnswer();
      return;
    }
    if (event.key === ' ') event.preventDefault();
  }

  function renderGrid(data) {
    inputsByKey = {};
    cellsByKey = {};
    grid.innerHTML = '';
    grid.style.setProperty('--cols', String(data.cols));

    for (var row = 0; row < data.rows; row += 1) {
      for (var col = 0; col < data.cols; col += 1) {
        var key = keyOf(row, col);
        var cell = document.createElement('div');
        cell.className = 'crossword-cell';
        cell.setAttribute('data-row', String(row));
        cell.setAttribute('data-col', String(col));
        cellsByKey[key] = cell;

        var layout = data.layout[row][col];
        if (layout === 0) {
          cell.classList.add('is-block');
        } else if (layout === 2) {
          cell.classList.add('is-space');
        } else {
          var number = data.numbers[row][col];
          if (number) {
            var badge = document.createElement('span');
            badge.className = 'crossword-number';
            badge.textContent = String(number);
            cell.appendChild(badge);
          }

          var input = document.createElement('input');
          input.className = 'crossword-input';
          input.type = 'text';
          input.maxLength = 1;
          input.autocomplete = 'off';
          input.autocapitalize = 'characters';
          input.spellcheck = false;
          input.setAttribute('inputmode', 'text');
          input.setAttribute('data-row', String(row));
          input.setAttribute('data-col', String(col));
          input.setAttribute('aria-label', 'Row ' + (row + 1) + ', column ' + (col + 1));
          input.addEventListener('input', handleInput);
          input.addEventListener('keydown', handleKeydown);
          input.addEventListener('focus', handleFocus);
          input.addEventListener('mousedown', function () {
            input.wasFocused = document.activeElement === input;
          });
          input.addEventListener('touchstart', function () {
            input.wasFocused = document.activeElement === input;
          }, { passive: true });
          input.addEventListener('click', handleCellClick);
          cell.appendChild(input);
          inputsByKey[key] = input;
        }

        grid.appendChild(cell);
      }
    }

    updateProgress();
  }

  function renderClues(data) {
    acrossList.innerHTML = '';
    downList.innerHTML = '';
    var acrossCount = 0;
    var downCount = 0;

    (data.clues || []).forEach(function (clue) {
      var button = document.createElement('button');
      button.type = 'button';
      button.className = 'crossword-clue';
      button.setAttribute('data-number', String(clue.number));
      button.setAttribute('data-direction', clue.direction);

      var number = document.createElement('span');
      number.className = 'crossword-clue-number';
      number.textContent = String(clue.number);

      var text = document.createElement('span');
      text.className = 'crossword-clue-text';
      text.textContent = clue.clue;

      button.appendChild(number);
      button.appendChild(text);
      bindTap(button, function () {
        if (locked) return;
        direction = clue.direction;
        highlightClue(clue.number, clue.direction);
        focusClue(clue);
      });

      if (clue.direction === 'across') {
        acrossList.appendChild(button);
        acrossCount += 1;
      } else {
        downList.appendChild(button);
        downCount += 1;
      }
    });

    if (!acrossCount) acrossList.innerHTML = '<span class="crossword-empty">No across clues.</span>';
    if (!downCount) downList.innerHTML = '<span class="crossword-empty">No down clues.</span>';
  }

  function clearMarks() {
    for (var key in cellsByKey) {
      if (!Object.prototype.hasOwnProperty.call(cellsByKey, key)) continue;
      var cell = cellsByKey[key];
      cell.classList.remove('is-correct', 'is-wrong', 'is-filled');
      var input = inputsByKey[key];
      if (input && input.value) cell.classList.add('is-filled');
    }
  }

  function markResult(wrongCells) {
    var wrong = {};
    (wrongCells || []).forEach(function (pos) {
      wrong[keyOf(pos[0], pos[1])] = true;
    });

    for (var row = 0; row < current.rows; row += 1) {
      for (var col = 0; col < current.cols; col += 1) {
        if (current.layout[row][col] !== 1) continue;
        var key = keyOf(row, col);
        var cell = cellsByKey[key];
        if (!cell) continue;
        cell.classList.remove('is-correct', 'is-wrong');
        if (wrong[key]) cell.classList.add('is-wrong');
        else cell.classList.add('is-correct');
      }
    }
  }

  function collectGrid() {
    var rows = [];
    for (var row = 0; row < current.rows; row += 1) {
      var values = [];
      for (var col = 0; col < current.cols; col += 1) {
        var input = inputsByKey[keyOf(row, col)];
        values.push(input ? input.value.toUpperCase() : '');
      }
      rows.push(values);
    }
    return rows;
  }

  function filledCount() {
    var count = 0;
    for (var key in inputsByKey) {
      if (!Object.prototype.hasOwnProperty.call(inputsByKey, key)) continue;
      if (inputsByKey[key].value) count += 1;
    }
    return count;
  }

  function checkAnswer() {
    if (locked || !current) return;

    if (filledCount() === 0) {
      setFeedback('Fill in some letters before checking.', 'is-wrong');
      return;
    }

    locked = true;
    submit.disabled = true;
    reveal.disabled = true;
    setFeedback('Checking your answers...');

    fetch('/api/crossword', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: current.id, grid: collectGrid() })
    })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (result) {
        markResult(result.wrongCells);

        if (result.correct) {
          for (var key in inputsByKey) {
            if (Object.prototype.hasOwnProperty.call(inputsByKey, key)) inputsByKey[key].disabled = true;
          }
          score += 1;
          scoreValue.textContent = String(score);
          reference.textContent = result.reference || '';
          setFeedback(result.message, 'is-correct');
          nextRound.hidden = false;
          reveal.hidden = true;
        } else {
          setFeedback(result.message, 'is-wrong');
          locked = false;
          submit.disabled = false;
          reveal.disabled = false;
          nextRound.hidden = true;
          if (result.wrongCells && result.wrongCells.length) {
            var pos = result.wrongCells[0];
            var input = inputsByKey[keyOf(pos[0], pos[1])];
            if (input) {
              input.focus();
              input.select();
            }
          }
        }
        updateProgress();
      })
      .catch(function () {
        setFeedback('Could not check the grid. Try again.', 'is-wrong');
        locked = false;
        submit.disabled = false;
        reveal.disabled = false;
      });
  }

  function revealSolution() {
    if (locked || !current) return;

    locked = true;
    submit.disabled = true;
    reveal.disabled = true;
    setFeedback('Revealing the solution...');

    fetch('/api/crossword', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: current.id, reveal: true })
    })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (result) {
        var solution = result.solution || [];
        for (var row = 0; row < current.rows; row += 1) {
          for (var col = 0; col < current.cols; col += 1) {
            if (current.layout[row][col] !== 1) continue;
            var input = inputsByKey[keyOf(row, col)];
            if (!input) continue;
            input.value = solution[row] && solution[row][col] ? solution[row][col] : '';
            input.disabled = true;
            var cell = input.parentNode;
            cell.classList.remove('is-wrong');
            cell.classList.add('is-correct', 'is-filled');
          }
        }
        reference.textContent = result.reference || '';
        setFeedback(result.message, 'is-correct');
        nextRound.hidden = false;
        reveal.hidden = true;
        updateProgress();
      })
      .catch(function () {
        setFeedback('Could not reveal the solution. Try again.', 'is-wrong');
        locked = false;
        submit.disabled = false;
        reveal.disabled = false;
      });
  }

  function loadRound() {
    if (!difficulty) return;

    locked = true;
    current = null;
    submit.disabled = true;
    reveal.disabled = true;
    nextRound.hidden = true;
    reference.textContent = '';
    title.textContent = 'Loading puzzle...';
    grid.innerHTML = '';
    acrossList.innerHTML = '';
    downList.innerHTML = '';
    progress.textContent = 'Loading...';
    guideSprite.innerHTML = '';
    guideName.textContent = 'Your guide';
    guideRole.textContent = '';
    guideNote.textContent = 'Finding a guide for this puzzle...';
    setFeedback('Fetching a crossword from the scroll...');

    fetch('/api/crossword?difficulty=' + encodeURIComponent(difficulty), { cache: 'no-store' })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (data) {
        current = data;
        round += 1;
        roundValue.textContent = String(round).padStart(2, '0');
        title.textContent = data.title || 'Crossword';
        markClueRuns(data);
        renderGrid(data);
        renderClues(data);
        setGuide(data.character, data.character ? data.character.verse : '');
        locked = false;
        submit.disabled = false;
        reveal.disabled = false;
        setFeedback('Read the clues, fill every square, then check your answers.');
        updateProgress();
      })
      .catch(function () {
        setFeedback('Could not load the puzzle. Refresh to try again.', 'is-wrong');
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
  bindTap(reveal, revealSolution);
  bindTap(nextRound, loadRound);
  bindTap(changeDifficulty, showDifficulty);
  difficultyButtons.forEach(function (button) {
    bindTap(button, function () {
      startGame(button.getAttribute('data-difficulty'));
    });
  });
})();`

func Crossword() string {
	details := map[bible_lib.Difficulty]string{
		bible_lib.Easy:   "A 9x9 grid with a familiar opening theme.",
		bible_lib.Medium: "An 11x11 grid with more words to cross.",
		bible_lib.Hard:   "A 15x15 grid that fills the whole page.",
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
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "CROSSWORD"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Fill the story."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Read the clues, type one letter per square, and check the whole grid when you are ready. Difficulties are chosen by grid size: easy is 9x9, medium is 11x11, and hard is 15x15.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "difficulty-panel",
							Attributes: map[string]string{"id": "crossword-difficulty-panel"},
							Children: []any{
								elements.H2(constellation.WebComponent{Class: "difficulty-heading", Text: "Choose your difficulty"}),
								elements.P(constellation.WebComponent{
									Class: "difficulty-lead",
									Text:  "Bigger grids mean more clues and more crossings. Pick a size to begin.",
								}),
								elements.Div(constellation.WebComponent{
									Class:    "difficulty-options",
									Children: gameDifficultyButtons(details),
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Attributes: map[string]string{"id": "crossword-game-area", "hidden": "hidden"},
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
														elements.Span(constellation.WebComponent{Class: "round-value", Attributes: map[string]string{"id": "crossword-round-value"}, Text: "01"}),
														elements.Span(constellation.WebComponent{Class: "score", Children: []any{
															elements.Span(constellation.WebComponent{Text: "SCORE"}),
															elements.Span(constellation.WebComponent{Class: "score-value", Attributes: map[string]string{"id": "crossword-score-value"}, Text: "0"}),
														}}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button difficulty-change",
															Attributes: map[string]string{
																"id":   "crossword-change-difficulty",
																"type": "button",
															},
															Text: "Difficulty",
														}),
														elements.Span(constellation.WebComponent{Class: "reference", Attributes: map[string]string{"id": "crossword-reference"}, Text: ""}),
													},
												}),
												elements.H2(constellation.WebComponent{
													Class:      "crossword-title",
													Attributes: map[string]string{"id": "crossword-title"},
													Text:       "Loading puzzle...",
												}),
												elements.Div(constellation.WebComponent{
													Class: "crossword-grid-wrap",
													Children: []any{
														elements.Div(constellation.WebComponent{
															Class:      "crossword-grid",
															Attributes: map[string]string{"id": "crossword-grid"},
														}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "crossword-status",
													Children: []any{
														elements.Span(constellation.WebComponent{Class: "crossword-progress", Attributes: map[string]string{"id": "crossword-progress"}, Text: "Loading..."}),
														elements.Span(constellation.WebComponent{Class: "crossword-legend", Text: "_ marks a space between words"}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "game-actions",
													Children: []any{
														elements.Button(constellation.WebComponent{
															Class: "pixel-button pixel-button-primary",
															Attributes: map[string]string{
																"id":       "crossword-submit",
																"type":     "button",
																"disabled": "disabled",
															},
															Text: "Check grid",
														}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button",
															Attributes: map[string]string{
																"id":       "crossword-reveal",
																"type":     "button",
																"disabled": "disabled",
															},
															Text: "Reveal solution",
														}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "feedback",
													Attributes: map[string]string{
														"id":        "crossword-feedback",
														"role":      "status",
														"aria-live": "polite",
													},
													Text: "Pick a difficulty to begin.",
												}),
												elements.Button(constellation.WebComponent{
													Class: "pixel-button next-round",
													Attributes: map[string]string{
														"id":     "crossword-next-round",
														"type":   "button",
														"hidden": "hidden",
													},
													Text: "Next puzzle",
												}),
											},
										}),
										elements.Aside(constellation.WebComponent{
											Class: "game-guide",
											Children: append(characterGuideIntro("crossword"),
												elements.H3(constellation.WebComponent{Class: "guide-title", Text: "Clues"}),
												elements.H4(constellation.WebComponent{Class: "crossword-clue-heading", Text: "Across"}),
												elements.Div(constellation.WebComponent{Class: "crossword-clue-list", Attributes: map[string]string{"id": "crossword-across"}}),
												elements.H4(constellation.WebComponent{Class: "crossword-clue-heading", Text: "Down"}),
												elements.Div(constellation.WebComponent{Class: "crossword-clue-list", Attributes: map[string]string{"id": "crossword-down"}}),
												elements.H3(constellation.WebComponent{Class: "guide-title crossword-guide-title", Text: "How to play"}),
												elements.Ol(constellation.WebComponent{
													Class: "guide-list",
													Children: []any{
														elements.Li(constellation.WebComponent{Text: "Pick a difficulty to begin."}),
														elements.Li(constellation.WebComponent{Text: "Tap a clue to jump to its first square."}),
														elements.Li(constellation.WebComponent{Text: "Type letters, or use the arrow keys to move."}),
														elements.Li(constellation.WebComponent{Text: "A small _ marks a space inside a multi-word answer."}),
														elements.Li(constellation.WebComponent{Text: "Check the grid, fix any red squares, or reveal the solution."}),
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
		elements.Script(constellation.WebComponent{Children: []any{crosswordScript}}),
		Footer(),
	})
}
