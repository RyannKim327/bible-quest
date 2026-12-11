package web_components

import (
	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func Parent(children []any) string {
	return elements.Div(constellation.WebComponent{
		Class:    "page-shell flex min-h-dvh w-full flex-col",
		Children: children,
	})
}
