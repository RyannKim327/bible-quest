package web

import (
	constellation "github.com/RyannKim327/constellation"

	web_components "bible-quest/src/web/components"
)

var WordHunt = constellation.Endpoint{
	Path:  "/word-hunt",
	Title: "Word Hunt · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: wordHuntPage,
	},
}

func wordHuntPage(_ *constellation.Request) string {
	return web_components.WordHunt()
}
