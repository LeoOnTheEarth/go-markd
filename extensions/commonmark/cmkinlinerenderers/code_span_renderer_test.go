package cmkinlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_CodeSpanRenderer_Render(t *testing.T) {
	node := cmkinlinenodes.NewCodeSpanNode("<foo>")
	renderer := NewCodeSpanRenderer()

	assert.Equal(t, "<code>&lt;foo&gt;</code>", renderer.Render(node))
}
