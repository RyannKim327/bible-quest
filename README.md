# Bible Quest

Bible Quest is a small Go web app for a pixel-style Bible adventure site.
It includes a landing page and seven games with difficulty levels:

- **Bible Quiz** — answer a multiple-choice question.
- **One Word** — identify the Bible character or book behind a single word.
- **Guess the Mistake** — find the changed words in a Bible passage.
- **Cap or Scripture** — match a passage to its Bible reference, or flag it as a non-biblical cap.
- **Who Said This Line?** — name the speaker of a Bible line, or spot a line that isn't in Scripture.
- **Crossword** — fill a Bible-themed grid from across and down clues.
- **Word Hunt** — find Bible names and words hidden in a grid of letters.

It is built on [Constellation](https://github.com/RyannKim327/constellation), a Go framework for web applications.
The framework code is included under `lib/`, and the app has no third-party Go module dependencies.
Pages are rendered on the server with Constellation's HTML component helper, styles are embedded into the binary at build time, and the browser game uses vanilla JavaScript.
Tailwind CSS is loaded from a CDN at runtime by the page template.

## Features

- Server-rendered landing page with links to all seven games
- Three difficulty levels shared by every game: easy, medium, and hard
- A randomized Bible character guide in every game whose side notes point back to the verse
- Bible Quiz with four randomly ordered choices, answer review, and the Bible reference after each question
- One Word clues that ask for a character or a book, with case-insensitive answers and aliases
- Guess the Mistake with translations that change by difficulty:
  - Easy — NIV
  - Medium — NLT
  - Hard — KJV
- Who Said This Line? with famous quotes, confusing lookalikes, and a "No one in the Bible said this" choice
- Six crossword puzzles, two per difficulty, sized 9x9, 11x11, and 15x15, with across and down clues, keyboard navigation, per-square checking, and a reveal option
- Multi-word crossword answers use `_` to mark the space between words
- Word Hunt grids sized by difficulty (8x8, 10x10, and 12x12) with hidden Bible names and words, clue lengths, drag-to-select checking, a found-words counter, and a reveal option
- Word Hunt words can run across, down, or diagonally, and can be hidden forward or backward; selections are accepted in either direction and progress shows as `found / total` (for example, `2 / 10 found`)
- Scripture text sourced from BibleGateway: [NIV](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+4%3A8&version=NIV), [NLT](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+4%3A8&version=NLT), [KJV](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+1%3A1%3B1+John+4%3A8%3BJohn+11%3A35%3B1+Corinthians+13%3A4%3BProverbs+27%3A17%3BPsalm+119%3A105&version=KJV)
- Shuffled decks that avoid repeating a round back-to-back
- Multi-word mistake detection and phrase corrections
- Immediate feedback and scoring in the browser
- Custom 404 and 403 pages
- Built-in development server with hot reload

## Requirements

- Go 1.27.0 or newer
- A modern browser with JavaScript enabled

No third-party Go modules are required.

## Getting started

Run the app:

```bash
go run .
```

Then open <http://localhost:8000>.

To use a different port:

```bash
PORT=3000 go run .
```

Build a binary:

```bash
go build -o bible-quest .
./bible-quest
```

## Development

The repository includes a small hot-reload wrapper:

```bash
go run ./lib/dev
```

It watches `.go`, `.css`, and `.md` files, rebuilds the app, and reloads connected browser tabs. It serves the reloaded app at `http://localhost:$PORT` (default `8000`) while running the actual server on an internal free port.

## Tests and checks

```bash
go test ./...
go vet ./...
```

## Routes

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Landing page |
| `GET` | `/quiz` | Bible Quiz page |
| `GET` | `/one-word` | One Word page |
| `GET` | `/guess-the-mistake` | Guess the Mistake page |
| `GET` | `/cap-or-scripture` | Cap or Scripture page |
| `GET` | `/who-said` | Who Said This Line? page |
| `GET` | `/crossword` | Crossword page |
| `GET` | `/word-hunt` | Word Hunt page |
| `GET` | `/api/quiz?difficulty=easy` | Get a quiz question |
| `POST` | `/api/quiz` | Check a quiz answer |
| `GET` | `/api/one-word?difficulty=easy` | Get a One Word clue |
| `POST` | `/api/one-word` | Check a One Word answer |
| `GET` | `/api/guess-the-mistake?difficulty=easy` | Get a passage round |
| `POST` | `/api/guess-the-mistake` | Check a submitted answer |
| `GET` | `/api/cap-or-scripture?difficulty=easy` | Get a Cap or Scripture round |
| `POST` | `/api/cap-or-scripture` | Check a Cap or Scripture answer |
| `GET` | `/api/who-said?difficulty=easy` | Get a Who Said This Line? round |
| `POST` | `/api/who-said` | Check a Who Said This Line? answer |
| `GET` | `/api/crossword?difficulty=easy` | Get a crossword grid and clues |
| `POST` | `/api/crossword` | Check a crossword grid or reveal its solution |
| `GET` | `/api/word-hunt?difficulty=easy` | Get a word-hunt grid and clues |
| `POST` | `/api/word-hunt` | Check found words or reveal the answers |

Every GET endpoint accepts `difficulty` values `easy`, `medium`, or `hard` and returns an opaque round `id`. POST endpoints use that ID so the difficulty cannot be forged by the client.

Each GET response also includes a `character` with a `key`, `name`, `role`, and `verse`. The games use it to show a randomized guide on the side and to deliver the answer note as if the character were speaking.

Quiz choices are shuffled on the server for every question. POST body:

```json
{
  "id": "easy/ark-builder",
  "answer": "Noah"
}
```

`answer` is the text of the selected choice, compared case-insensitively. The response reports whether the answer was correct, the right answer text, and the Bible reference.

One Word POST body:

```json
{
  "id": "easy/ark-noah",
  "answer": "Noah"
}
```

Answers are case-insensitive. The response reports correctness, the expected answer, its kind, and the Bible reference.

Crossword POST body:

```json
{
  "id": "easy/in-the-beginning",
  "grid": [["", "", "", "", "B", "R", "E", "A", "D"]]
}
```

`grid` is a two-dimensional array the same size as the puzzle, with one string per cell. The server ignores blocked and space cells, so the client can send empty strings for them. The response reports whether the whole grid is correct, the list of wrong `[row, column]` cells, and the puzzle reference when solved. Send `{"id": "...", "reveal": true}` to receive the solution without scoring the puzzle.

In crossword data, an empty string is a blocked square, `_` marks a space inside a multi-word answer, and a single letter is an editable answer square. The player types letters only; the `_` dividers are shown but not editable.

Word Hunt POST body:

```json
{
  "id": "easy/faithful-names",
  "answers": ["PETER", "NOAH"]
}
```

`answers` is the list of words found so far and may be partial. The server checks each answer against the hidden words in either direction (forward or reverse) and returns `correct`, `found`, `total`, and details for the matched words. The GET response includes the letter grid and clues, plus each clue's answer length, but never the hidden answers. Send `{"id": "...", "reveal": true}` to receive every answer and its highlighted cells without scoring the round.

Cap or Scripture POST body:

```json
{
  "id": "easy/easy-john-3-16",
  "answer": "John 3:16"
}
```

`answer` is one of the displayed choices. Choose `Non-scripture` when the passage is a cap. The response reports whether the answer was correct, the expected choice, and the true reference for Scripture rounds. Cap rounds also include an `explanation` telling why the passage is not Scripture.

Guess the Mistake POST body:

```json
{
  "id": "easy/john-3-16",
  "words": [4]
}
```

`words` contains zero-based indexes into the `words` array from the GET response. The response reports whether the answer was correct, the mistake indexes, and the expected corrections. A legacy `word` integer field is also accepted for single-word guesses.

## Project structure

```text
main.go                     Registers routes and embeds static assets
lib/                        Constellation web framework and dev hot-reload server
src/api/                    Game APIs, round building, difficulty helpers, and decks
src/lib/passage.go          Passage texts, translations, and deliberate mistakes
src/lib/characters.go       20-character Bible guide roster and difficulty pools
src/lib/quiz.go             Quiz questions and choices
src/lib/one_word.go         One Word clues and answers
src/lib/cap_or_scripture.go Scripture and cap passages with answer choices
src/lib/who_said.go        Who Said This Line? quotes and speakers
src/lib/crossword.go       Crossword grids, answers, and clues
src/lib/word_hunt.go        Word Hunt grids, hidden words, and clues
src/web/                    Page endpoints
src/web/components/         Server-rendered UI components and browser game scripts
src/web/components/character.go  Shared character guide markup and sprite templates
src/web/components/crossword.go  Crossword page and browser script
src/web/components/word_hunt.go  Word Hunt page and browser script
src/web/components/cap_or_scripture.go  Cap or Scripture page and browser script
src/test/                   External tests for games and guides
static/                     Embedded CSS, logo, and favicon
```

## License

This project is licensed under the Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International License (CC BY-NC-SA 4.0).

You may share and adapt the material for noncommercial purposes, with attribution, and under the same license. See [LICENSE.md](LICENSE.md) for the full legal text.
