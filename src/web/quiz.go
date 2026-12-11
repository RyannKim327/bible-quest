package web

import (
	constellation "github.com/RyannKim327/constellation"
	web_components "bible-quest/src/web/components"
)

var Quiz = constellation.Endpoint{
	Path:  "/quiz",
	Title: "Bible Quiz · Bible Quest",
	Handler: constellation.HandlerSetup{
		Web: quizPage,
	},
}

func quizPage(_ *constellation.Request) string {
	return web_components.Quiz()
}
