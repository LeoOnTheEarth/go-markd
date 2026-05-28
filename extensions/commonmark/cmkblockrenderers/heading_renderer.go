package cmkblockrenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type HeadingRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewHeadingRenderer(mainRenderer *renderers.MainRenderer) *HeadingRenderer {
	return &HeadingRenderer{mainRenderer}
}

func (r *HeadingRenderer) Render(node *ast.Node) string {
	level := node.Data.(*cmkblocknodes.HeadingData).Level
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	return fmt.Sprintf("<h%d>%s</h%d>", level, sb.String(), level)
}
