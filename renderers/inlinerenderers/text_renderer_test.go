package inlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_TextRenderer_Render(t *testing.T) {
	textRenderer := NewTextRenderer()
	node := inlinenodes.NewTextNode("<Hello World>")
	html := textRenderer.Render(node)

	assert.Equal(t, html, "&lt;Hello World&gt;")
}
