package cmkblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_RawHtmlRenderer_Render(t *testing.T) {
	node := cmkblocknodes.NewHtmlNode()
	node.Text = "<div>Hello World</div>"

	assert.Equal(t, "<div>Hello World</div>", NewHtmlRenderer().Render(node))
}
