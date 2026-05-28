package cmkblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"

	"github.com/stretchr/testify/assert"
)

func Test_FencedCodeRenderer_Render(t *testing.T) {
	node := cmkblocknodes.NewFencedCodeNode('~', `go {"foo":"bar"}`)
	node.Text = `fmt.Println("Hello World")`

	assert.Equal(t, `<pre><code class="language-go">fmt.Println(&quot;Hello World&quot;)</code></pre>`, NewFencedCodeRenderer().Render(node))
}

func Test_FencedCodeRenderer_Render_WithoutInfo(t *testing.T) {
	node := cmkblocknodes.NewFencedCodeNode('~', "")
	node.Text = `fmt.Println("Hello World")`

	assert.Equal(t, `<pre><code>fmt.Println(&quot;Hello World&quot;)</code></pre>`, NewFencedCodeRenderer().Render(node))
}
