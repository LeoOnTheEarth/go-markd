package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_HardLineBreakRenderer_Render(t *testing.T) {
	node := cmkinlinenodes.NewHardLineBreakNode()
	renderer := NewHardLineBreakRenderer()

	assert.Equal(t, "<br />\n", renderer.Render(node))
}
