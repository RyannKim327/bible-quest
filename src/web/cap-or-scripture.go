package web

import (
	constellation "constellation/lib"
	web_components "constellation/src/web/components"
)

var CapOrScripture = constellation.Endpoint{
	Path:  "/cap-or-scripture",
	Title: "Cap or Scripture · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: capOrScripturePage,
	},
}

func capOrScripturePage(_ *constellation.Request) string {
	return web_components.CapOrScripture()
}
