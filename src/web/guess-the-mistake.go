package web

import (
	constellation "github.com/RyannKim327/constellation"
	web_components "bible-quest/src/web/components"
)

var GuessTheMistake = constellation.Endpoint{
	Path:  "/guess-the-mistake",
	Title: "Guess the Mistake · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: guessTheMistakePage,
	},
}

func guessTheMistakePage(_ *constellation.Request) string {
	return web_components.GuessTheMistake()
}
