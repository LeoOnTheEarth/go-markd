package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_RawHtmlRenderer_Render(t *testing.T) {
	node := cmkinlinenodes.NewRawHtmlNode("<span>")
	renderer := NewRawHtmlRenderer()

	assert.Equal(t, "<span>", renderer.Render(node))
}
