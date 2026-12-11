package web

import (
	constellation "github.com/RyannKim327/constellation"

	web_components "bible-quest/src/web/components"
)

var WhoSaid = constellation.Endpoint{
	Path:  "/who-said",
	Title: "Who Said This Line? · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: whoSaidPage,
	},
}

func whoSaidPage(_ *constellation.Request) string {
	return web_components.WhoSaid()
}
