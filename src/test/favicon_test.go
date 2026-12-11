package test

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	constellation "github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/middleware"
)

func TestFaviconIsEmbeddedInPages(t *testing.T) {
	asset, err := os.ReadFile("../../static/favicon.svg")
	if err != nil {
		t.Fatalf("read favicon: %v", err)
	}
	if !strings.Contains(string(asset), "<svg") {
		t.Fatal("favicon is not an SVG")
	}

	constellation.SetFavicon(asset)
	recorder := httptest.NewRecorder()
	middleware.WebPage(recorder, nil, 200, "Bible Quest", "body")

	if !strings.Contains(recorder.Body.String(), `href="data:image/svg+xml;base64,`) {
		t.Fatal("page has no embedded favicon link")
	}
}
