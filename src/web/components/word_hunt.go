package web_components

import (
	bible_lib "bible-quest/src/lib"
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const wordHuntScript = `(function () {
  var difficultyPanel = document.getElementById('word-hunt-difficulty-panel');
  var gameArea = document.getElementById('word-hunt-game-area');
  var difficultyButtons = document.querySelectorAll('[data-difficulty]');
  var changeDifficulty = document.getElementById('word-hunt-change-difficulty');
  var title = document.getElementById('word-hunt-title');
  var grid = document.getElementById('word-hunt-grid');
  var progress = document.getElementById('word-hunt-progress');
  var clueList = document.getElementById('word-hunt-clues');
  var clearSelectionButton = document.getElementById('word-hunt-clear');
  var reveal = document.getElementById('word-hunt-reveal');
  var nextRound = document.getElementById('word-hunt-next-round');
  var feedback = document.getElementById('word-hunt-feedback');
  var roundValue = document.getElementById('word-hunt-round-value');
  var scoreValue = document.getElementById('word-hunt-score-value');
  var reference = document.getElementById('word-hunt-reference');
  var guideBubble = document.getElementById('word-hunt-guide-bubble');
  var guideSprite = document.getElementById('word-hunt-guide-sprite');
  var guideName = document.getElementById('word-hunt-guide-name');
  var guideRole = document.getElementById('word-hunt-guide-role');
  var guideNote = document.getElementById('word-hunt-guide-note');
  var guideTemplates = document.querySelectorAll('#word-hunt-character-templates template');
  if (!difficultyPanel || !gameArea || !changeDifficulty || !title || !grid || !progress || !clueList || !clearSelectionButton || !reveal || !nextRound || !feedback || !roundValue || !scoreValue || !reference || !guideBubble || !guideSprite || !guideName || !guideRole || !guideNote) return;

  var current = null;
  var difficulty = '';
  var score = 0;
  var round = 0;
  var locked = true;
  var checking = false;
  var foundWords = [];
  var cellsByKey = {};
  var anchor = null;
  var end = null;
  var dragging = false;

  function keyOf(row, col) {
    return row + '-' + col;
  }

  function normalize(value) {
    return String(value || '').toUpperCase().replace(/[^A-Z]/g, '');
  }

  function reverse(value) {
    return value.split('').reverse().join('');
  }

  function sameCell(a, b) {
    return !!a && !!b && a.row === b.row && a.col === b.col;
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

  function cellCoords(cell) {
    return {
      row: Number(cell.getAttribute('data-row')),
      col: Number(cell.getAttribute('data-col'))
    };
  }

  function cellAt(row, col) {
    return cellsByKey[keyOf(row, col)] || null;
  }

  function lineCells(from, to) {
    var rowDelta = to.row - from.row;
    var colDelta = to.col - from.col;
    if (rowDelta !== 0 && colDelta !== 0 && Math.abs(rowDelta) !== Math.abs(colDelta)) return null;

    var steps = Math.max(Math.abs(rowDelta), Math.abs(colDelta));
    var rowStep = rowDelta === 0 ? 0 : (rowDelta > 0 ? 1 : -1);
    var colStep = colDelta === 0 ? 0 : (colDelta > 0 ? 1 : -1);
    var cells = [];
    for (var i = 0; i <= steps; i += 1) {
      var cell = cellAt(from.row + rowStep * i, from.col + colStep * i);
      if (!cell) return null;
      cells.push(cell);
    }
    return cells;
  }

  function renderSelection() {
    document.querySelectorAll('.word-hunt-cell.is-selected').forEach(function (cell) {
      cell.classList.remove('is-selected');
    });
    if (!anchor) return;

    var cells = lineCells(anchor, end || anchor) || [cellAt(anchor.row, anchor.col)];
    cells.forEach(function (cell) {
      if (cell) cell.classList.add('is-selected');
    });
  }

  function clearSelection() {
    anchor = null;
    end = null;
    dragging = false;
    document.querySelectorAll('.word-hunt-cell.is-selected').forEach(function (cell) {
      cell.classList.remove('is-selected');
    });
  }

  function foundByClue(clue) {
    for (var i = 0; i < foundWords.length; i += 1) {
      if (foundWords[i].clue === clue) return foundWords[i];
    }
    return null;
  }

  function updateProgress() {
    if (!current) return;
    progress.textContent = foundWords.length + ' / ' + current.total + ' found';
  }

  function renderClues() {
    clueList.innerHTML = '';
    if (!current) return;

    current.words.forEach(function (word, index) {
      var found = foundByClue(word.clue);
      var item = document.createElement('div');
      item.className = 'word-hunt-clue' + (found ? ' is-found' : '');

      var number = document.createElement('span');
      number.className = 'word-hunt-clue-number';
      number.textContent = String(index + 1).padStart(2, '0');

      var body = document.createElement('div');
      body.className = 'word-hunt-clue-body';

      var text = document.createElement('span');
      text.className = 'word-hunt-clue-text';
      text.textContent = word.clue;
      body.appendChild(text);

      var meta = document.createElement('span');
      meta.className = 'word-hunt-clue-meta';
      meta.textContent = word.length + ' letters';
      body.appendChild(meta);

      if (found) {
        var answer = document.createElement('span');
        answer.className = 'word-hunt-answer';
        answer.textContent = found.answer + ' · ' + found.reference;
        body.appendChild(answer);
      }

      item.appendChild(number);
      item.appendChild(body);
      clueList.appendChild(item);
    });
  }

  function highlightFound() {
    document.querySelectorAll('.word-hunt-cell.is-found').forEach(function (cell) {
      cell.classList.remove('is-found');
    });
    foundWords.forEach(function (word) {
      (word.cells || []).forEach(function (pos) {
        var cell = cellAt(pos[0], pos[1]);
        if (cell) cell.classList.add('is-found');
      });
    });
  }

  function applyFound(words) {
    foundWords = Array.isArray(words) ? words : [];
    highlightFound();
    renderClues();
    updateProgress();
  }

  function renderGrid(data) {
    cellsByKey = {};
    grid.innerHTML = '';
    grid.style.setProperty('--cols', String(data.cols));

    for (var row = 0; row < data.rows; row += 1) {
      for (var col = 0; col < data.cols; col += 1) {
        var cell = document.createElement('div');
        cell.className = 'word-hunt-cell';
        cell.setAttribute('data-row', String(row));
        cell.setAttribute('data-col', String(col));
        cell.setAttribute('role', 'gridcell');
        cell.setAttribute('aria-label', 'Row ' + (row + 1) + ', column ' + (col + 1) + ': ' + data.grid[row][col]);
        cell.textContent = data.grid[row][col];
        cellsByKey[keyOf(row, col)] = cell;
        grid.appendChild(cell);
      }
    }
    updateProgress();
  }

  function selectionWord(cells) {
    return cells.map(function (cell) {
      var coords = cellCoords(cell);
      return current.grid[coords.row][coords.col];
    }).join('');
  }

  function finishSelection() {
    if (!anchor || !end || sameCell(anchor, end)) return;
    if (checking || locked || !current) {
      clearSelection();
      return;
    }

    var cells = lineCells(anchor, end);
    if (!cells || cells.length < 3) {
      setFeedback('Select a straight line of at least three letters.', 'is-wrong');
      clearSelection();
      return;
    }

    var word = selectionWord(cells);
    var key = normalize(word);
    var alreadyFound = foundWords.some(function (found) {
      var foundKey = normalize(found.answer);
      return foundKey === key || foundKey === reverse(key);
    });

    clearSelection();

    if (alreadyFound) {
      setFeedback('That word is already highlighted.', 'is-correct');
      return;
    }

    checking = true;
    setFeedback('Searching for ' + key + '...');

    var answers = foundWords.map(function (found) { return found.answer; });
    answers.push(word);

    fetch('/api/word-hunt', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: current.id, answers: answers })
    })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (result) {
        var before = foundWords.length;
        applyFound(result.words);

        if (result.correct) {
          score += 1;
          scoreValue.textContent = String(score);
          reference.textContent = 'All words found';
          setFeedback(result.message, 'is-correct');
          nextRound.hidden = false;
          reveal.hidden = true;
          clearSelectionButton.disabled = true;
          locked = true;
        } else if (foundWords.length > before) {
          setFeedback('Found ' + key + '! ' + result.message, 'is-correct');
        } else {
          setFeedback('Not one of the hidden answers. Try another line.', 'is-wrong');
        }
      })
      .catch(function () {
        setFeedback('Could not check that word. Try again.', 'is-wrong');
      })
      .then(function () {
        checking = false;
      });
  }

  function onGridPointerDown(event) {
    if (locked || !current) return;
    var target = event.target.closest('.word-hunt-cell');
    if (!target) return;
    event.preventDefault();

    var cell = cellCoords(target);
    if (anchor && !sameCell(anchor, cell)) {
      end = cell;
      dragging = false;
      finishSelection();
      return;
    }

    if (sameCell(anchor, cell)) {
      clearSelection();
      return;
    }

    anchor = cell;
    end = cell;
    dragging = true;
    renderSelection();
  }

  function onGridPointerMove(event) {
    if (!dragging || !anchor || locked) return;
    if (typeof event.clientX !== 'number' || typeof event.clientY !== 'number') return;

    var element = document.elementFromPoint(event.clientX, event.clientY);
    var target = element && element.closest ? element.closest('.word-hunt-cell') : null;
    if (!target || !grid.contains(target)) return;

    var cell = cellCoords(target);
    if (!sameCell(cell, end)) {
      end = cell;
      renderSelection();
    }
  }

  function onPointerUp() {
    if (!dragging || !anchor) return;
    dragging = false;
    if (end && !sameCell(anchor, end)) {
      finishSelection();
    }
  }

  function revealAnswers() {
    if (locked || !current || checking) return;

    locked = true;
    reveal.disabled = true;
    clearSelectionButton.disabled = true;
    setFeedback('Revealing the hidden words...');

    fetch('/api/word-hunt', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: current.id, reveal: true })
    })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (result) {
        applyFound(result.words);
        reference.textContent = 'All words found';
        setFeedback(result.message, 'is-correct');
        nextRound.hidden = false;
        reveal.hidden = true;
      })
      .catch(function () {
        locked = false;
        reveal.disabled = false;
        clearSelectionButton.disabled = false;
        setFeedback('Could not reveal the answers. Try again.', 'is-wrong');
      });
  }

  function loadRound() {
    if (!difficulty) return;

    locked = true;
    checking = false;
    current = null;
    foundWords = [];
    clearSelection();
    reveal.disabled = true;
    clearSelectionButton.disabled = true;
    nextRound.hidden = true;
    reference.textContent = '';
    title.textContent = 'Loading puzzle...';
    grid.innerHTML = '';
    clueList.innerHTML = '';
    progress.textContent = 'Loading...';
    guideSprite.innerHTML = '';
    guideName.textContent = 'Your guide';
    guideRole.textContent = '';
    guideNote.textContent = 'Finding a guide for this puzzle...';
    setFeedback('Fetching a word hunt from the scroll...');

    fetch('/api/word-hunt?difficulty=' + encodeURIComponent(difficulty), { cache: 'no-store' })
      .then(function (response) {
        if (!response.ok) throw new Error('request failed');
        return response.json();
      })
      .then(function (data) {
        current = data;
        round += 1;
        roundValue.textContent = String(round).padStart(2, '0');
        title.textContent = data.title || 'Word Hunt';
        reference.textContent = data.total + ' hidden words';
        renderGrid(data);
        renderClues();
        setGuide(data.character, data.character ? data.character.verse : '');
        locked = false;
        reveal.disabled = false;
        clearSelectionButton.disabled = false;
        setFeedback('Read a clue, then drag across its hidden answer. Words run across, down, or diagonally, forward or backward.');
        updateProgress();
      })
      .catch(function () {
        setFeedback('Could not load the word hunt. Refresh to try again.', 'is-wrong');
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
    checking = false;
    difficulty = '';
    current = null;
    foundWords = [];
    clearSelection();
    difficultyPanel.hidden = false;
    gameArea.hidden = true;
    difficultyButtons.forEach(function (button) {
      button.classList.remove('is-selected');
    });
    setFeedback('Choose a difficulty to begin.');
  }

  grid.addEventListener('pointerdown', onGridPointerDown);
  grid.addEventListener('pointermove', onGridPointerMove);
  document.addEventListener('pointerup', onPointerUp);
  document.addEventListener('pointercancel', onPointerUp);

  bindTap(clearSelectionButton, function () {
    clearSelection();
    if (!locked) setFeedback('Selection cleared. Drag across a new answer.');
  });
  bindTap(reveal, revealAnswers);
  bindTap(nextRound, loadRound);
  bindTap(changeDifficulty, showDifficulty);
  difficultyButtons.forEach(function (button) {
    bindTap(button, function () {
      startGame(button.getAttribute('data-difficulty'));
    });
  });
})();`

func WordHunt() string {
	details := map[bible_lib.Difficulty]string{
		bible_lib.Easy:   "An 8x8 grid with 5 hidden names.",
		bible_lib.Medium: "A 10x10 grid with 7 hidden words.",
		bible_lib.Hard:   "A 12x12 grid with 10 hidden words.",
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
								elements.Span(constellation.WebComponent{Class: "eyebrow", Text: "WORD HUNT"}),
								elements.H1(constellation.WebComponent{Class: "section-title", Text: "Hunt the hidden names."}),
								elements.P(constellation.WebComponent{
									Class: "section-lead",
									Text:  "Read each clue, then drag across the letters that spell the answer. Words can run across, down, or diagonally, forward or backward. The counter shows how many hidden words you have found out of the total, so you always know how close you are. Larger grids hide more words.",
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Class:      "difficulty-panel",
							Attributes: map[string]string{"id": "word-hunt-difficulty-panel"},
							Children: []any{
								elements.H2(constellation.WebComponent{Class: "difficulty-heading", Text: "Choose your difficulty"}),
								elements.P(constellation.WebComponent{
									Class: "difficulty-lead",
									Text:  "Bigger grids hold more hidden words. Pick a size to begin.",
								}),
								elements.Div(constellation.WebComponent{
									Class:    "difficulty-options",
									Children: gameDifficultyButtons(details),
								}),
							},
						}),
						elements.Div(constellation.WebComponent{
							Attributes: map[string]string{"id": "word-hunt-game-area", "hidden": "hidden"},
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
														elements.Span(constellation.WebComponent{Class: "round-value", Attributes: map[string]string{"id": "word-hunt-round-value"}, Text: "01"}),
														elements.Span(constellation.WebComponent{Class: "score", Children: []any{
															elements.Span(constellation.WebComponent{Text: "SCORE"}),
															elements.Span(constellation.WebComponent{Class: "score-value", Attributes: map[string]string{"id": "word-hunt-score-value"}, Text: "0"}),
														}}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button difficulty-change",
															Attributes: map[string]string{
																"id":   "word-hunt-change-difficulty",
																"type": "button",
															},
															Text: "Difficulty",
														}),
														elements.Span(constellation.WebComponent{Class: "reference", Attributes: map[string]string{"id": "word-hunt-reference"}, Text: ""}),
													},
												}),
												elements.H2(constellation.WebComponent{
													Class:      "word-hunt-title",
													Attributes: map[string]string{"id": "word-hunt-title"},
													Text:       "Loading puzzle...",
												}),
												elements.Div(constellation.WebComponent{
													Class: "word-hunt-grid-wrap",
													Children: []any{
														elements.Div(constellation.WebComponent{
															Class:      "word-hunt-grid",
															Attributes: map[string]string{"id": "word-hunt-grid", "role": "grid"},
														}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "word-hunt-status",
													Children: []any{
														elements.Span(constellation.WebComponent{Class: "word-hunt-progress", Attributes: map[string]string{"id": "word-hunt-progress"}, Text: "0 / 0 found"}),
														elements.Span(constellation.WebComponent{Class: "word-hunt-legend", Text: "Words run across, down, or diagonally"}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "game-actions",
													Children: []any{
														elements.Button(constellation.WebComponent{
															Class: "pixel-button",
															Attributes: map[string]string{
																"id":       "word-hunt-clear",
																"type":     "button",
																"disabled": "disabled",
															},
															Text: "Clear selection",
														}),
														elements.Button(constellation.WebComponent{
															Class: "pixel-button",
															Attributes: map[string]string{
																"id":       "word-hunt-reveal",
																"type":     "button",
																"disabled": "disabled",
															},
															Text: "Reveal answers",
														}),
													},
												}),
												elements.Div(constellation.WebComponent{
													Class: "feedback",
													Attributes: map[string]string{
														"id":        "word-hunt-feedback",
														"role":      "status",
														"aria-live": "polite",
													},
													Text: "Pick a difficulty to begin.",
												}),
												elements.Button(constellation.WebComponent{
													Class: "pixel-button next-round",
													Attributes: map[string]string{
														"id":     "word-hunt-next-round",
														"type":   "button",
														"hidden": "hidden",
													},
													Text: "Next puzzle",
												}),
											},
										}),
										elements.Aside(constellation.WebComponent{
											Class: "game-guide",
											Children: append(characterGuideIntro("word-hunt"),
												elements.H3(constellation.WebComponent{Class: "guide-title", Text: "Clues"}),
												elements.Div(constellation.WebComponent{Class: "word-hunt-clue-list", Attributes: map[string]string{"id": "word-hunt-clues"}}),
												elements.H3(constellation.WebComponent{Class: "guide-title word-hunt-guide-title", Text: "How to play"}),
												elements.Ol(constellation.WebComponent{
													Class: "guide-list",
													Children: []any{
														elements.Li(constellation.WebComponent{Text: "Pick a difficulty to begin."}),
														elements.Li(constellation.WebComponent{Text: "Read a clue and look for its answer hidden in the grid."}),
														elements.Li(constellation.WebComponent{Text: "Drag across the letters in a straight line. Answers can run across, down, or diagonally, and forward or backward."}),
														elements.Li(constellation.WebComponent{Text: "Found words stay highlighted and the counter fills in."}),
														elements.Li(constellation.WebComponent{Text: "Use Reveal answers if you get stuck."}),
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
		elements.Script(constellation.WebComponent{Children: []any{wordHuntScript}}),
		Footer(),
	})
}
