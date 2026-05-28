package cmkblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_ThematicBreakRenderer_Render(t *testing.T) {
	node := cmkblocknodes.NewThematicBreakNode('-')

	assert.Equal(t, "<hr />", NewThematicBreakRenderer().Render(node))
}
