package cmkinlinerenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type LinkRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewLinkRenderer(mainRenderer *renderers.MainRenderer) *LinkRenderer {
	return &LinkRenderer{mainRenderer: mainRenderer}
}

func (r *LinkRenderer) Render(node *ast.Node) string {
	data := node.Data.(*cmkinlinenodes.LinkData)
	href := helpers.UnescapeHtmlEntity(data.Destination)
	href = helpers.EscapeUrlString(href)
	href = helpers.EscapeHtmlString(href)
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	if data.Title != "" {
		title := helpers.UnescapeHtmlEntity(data.Title)
		title = helpers.EscapeHtmlString(title)
		return fmt.Sprintf(`<a href="%s" title="%s">%s</a>`, href, title, sb.String())
	}

	return fmt.Sprintf(`<a href="%s">%s</a>`, href, sb.String())
}
