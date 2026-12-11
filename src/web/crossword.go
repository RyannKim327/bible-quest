package web

import (
	constellation "github.com/RyannKim327/constellation"

	web_components "bible-quest/src/web/components"
)

var Crossword = constellation.Endpoint{
	Path:  "/crossword",
	Title: "Crossword · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: crosswordPage,
	},
}

func crosswordPage(_ *constellation.Request) string {
	return web_components.Crossword()
}
