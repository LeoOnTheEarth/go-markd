package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_SoftLineBreakRenderer_Render(t *testing.T) {
	node := cmkinlinenodes.NewSoftLineBreakNode()
	renderer := NewSoftLineBreakRenderer()

	assert.Equal(t, "\n", renderer.Render(node))
}
