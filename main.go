package main

import (
	"embed"
	"encoding/base64"

	constellation "constellation/lib"
	"constellation/lib/middleware"
	"constellation/lib/status"
	"constellation/src/api"
	"constellation/src/web"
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
	constellation.AddEndpoint(api.GuessTheMistakePassage)
	constellation.AddEndpoint(api.GuessTheMistakeCheck)
	constellation.AddEndpoint(api.QuizRound)
	constellation.AddEndpoint(api.QuizCheck)
	constellation.AddEndpoint(api.OneWordRound)
	constellation.AddEndpoint(api.OneWordCheck)
	constellation.AddEndpoint(api.CapOrScriptureRound)
	constellation.AddEndpoint(api.CapOrScriptureCheck)

	css, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		panic(err)
	}

	favicon, err := StaticFS.ReadFile("static/favicon.svg")
	if err != nil {
		panic(err)
	}
	middleware.SetFavicon(base64.StdEncoding.EncodeToString(favicon))

	constellation.StartServer(css)
}
