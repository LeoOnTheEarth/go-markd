package cmkinlinerenderers

import (
	"fmt"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
)

type ImageRenderer struct {
}

func NewImageRenderer() *ImageRenderer {
	return &ImageRenderer{}
}

func (r *ImageRenderer) Render(node *ast.Node) string {
	data := node.Data.(*cmkinlinenodes.ImageData)
	src := helpers.EscapeHtmlString(helpers.EscapeUrlString(data.Destination))
	alt := helpers.EscapeHtmlString(node.PlainText())

	if data.Title != "" {
		return fmt.Sprintf(`<img src="%s" alt="%s" title="%s" />`, src, alt, helpers.EscapeHtmlString(data.Title))
	}

	return fmt.Sprintf(`<img src="%s" alt="%s" />`, src, alt)
}
