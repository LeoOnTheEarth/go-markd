package cmkblockrenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type ListRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewListRenderer(mainRenderer *renderers.MainRenderer) *ListRenderer {
	return &ListRenderer{mainRenderer}
}

func (r *ListRenderer) Render(node *ast.Node) string {
	listData := node.Data.(*cmkblocknodes.ListData)
	sb := strings.Builder{}

	if listData.ListType == cmkblocknodes.OrderedListType {
		if listData.StartNumber == 1 {
			sb.WriteString("<ol>\n")
		} else {
			sb.WriteString(fmt.Sprintf("<ol start=\"%d\">\n", listData.StartNumber))
		}
	} else {
		sb.WriteString("<ul>\n")
	}

	for _, listItemNode := range node.Children() {
		sb.WriteString("<li>")

		if listItemNode.FirstChild != nil && (!listItemNode.FirstChild.Is(blocknodes.Paragraph) || !listData.IsTight) {
			sb.WriteString("\n")
		}

		for i, child := range listItemNode.Children() {
			if i > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(r.mainRenderer.Render(child))
		}

		if listItemNode.LastChild != nil && (!listItemNode.LastChild.Is(blocknodes.Paragraph) || !listData.IsTight) {
			sb.WriteString("\n")
		}

		sb.WriteString("</li>\n")
	}

	if listData.ListType == cmkblocknodes.OrderedListType {
		sb.WriteString("</ol>")
	} else {
		sb.WriteString("</ul>")
	}

	return sb.String()
}
