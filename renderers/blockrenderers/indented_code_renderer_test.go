package blockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_IndentedCodeRenderer_Render(t *testing.T) {
	indentedCodeRenderer := NewIndentedCodeRenderer()
	node := blocknodes.NewIndentedCodeNode()
	node.Text = "<Hello World>"

	html := indentedCodeRenderer.Render(node)

	assert.Equal(t, html, "<pre><code>&lt;Hello World&gt;\n</code></pre>")
}
