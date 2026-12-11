package main

import (
	"embed"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/status"

	"bible-quest/src/api"
	"bible-quest/src/web"
)

// StaticFS contains the assets under static, embedded at build time.
//
//go:embed all:static
var StaticFS embed.FS

func main() {
	constellation.SetErrorPages(constellation.ErrorPages{
		NotFound:  status.Status404,
		Forbidden: status.Status403,
	})

	constellation.AddEndpoint(web.Index)
	constellation.AddEndpoint(web.GuessTheMistake)
	constellation.AddEndpoint(web.Quiz)
	constellation.AddEndpoint(web.OneWord)
	constellation.AddEndpoint(web.CapOrScripture)
	constellation.AddEndpoint(web.WhoSaid)
	constellation.AddEndpoint(web.Crossword)
	constellation.AddEndpoint(web.WordHunt)
	constellation.AddEndpoint(api.GuessTheMistakePassage)
	constellation.AddEndpoint(api.GuessTheMistakeCheck)
	constellation.AddEndpoint(api.QuizRound)
	constellation.AddEndpoint(api.QuizCheck)
	constellation.AddEndpoint(api.OneWordRound)
	constellation.AddEndpoint(api.OneWordCheck)
	constellation.AddEndpoint(api.CapOrScriptureRound)
	constellation.AddEndpoint(api.CapOrScriptureCheck)
	constellation.AddEndpoint(api.WhoSaidRound)
	constellation.AddEndpoint(api.WhoSaidCheck)
	constellation.AddEndpoint(api.CrosswordRound)
	constellation.AddEndpoint(api.CrosswordCheck)
	constellation.AddEndpoint(api.WordHuntRound)
	constellation.AddEndpoint(api.WordHuntCheck)

	css, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		panic(err)
	}

	favicon, err := StaticFS.ReadFile("static/favicon.svg")
	if err != nil {
		panic(err)
	}

	constellation.StartServer(css, favicon)
}
