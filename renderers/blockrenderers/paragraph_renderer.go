package blockrenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type RenderParagraphTagDecisionMaker interface {
	ShouldRender(n *ast.Node) bool
}

type ParagraphRenderer struct {
	mainRenderer                    *renderers.MainRenderer
	renderParagraphTagDecisionMaker RenderParagraphTagDecisionMaker
}

func NewParagraphRenderer(mainRenderer *renderers.MainRenderer, renderParagraphTagDecisionMaker RenderParagraphTagDecisionMaker) *ParagraphRenderer {
	return &ParagraphRenderer{
		mainRenderer:                    mainRenderer,
		renderParagraphTagDecisionMaker: renderParagraphTagDecisionMaker,
	}
}

func (r *ParagraphRenderer) Render(node *ast.Node) string {
	sb := strings.Builder{}

	for _, child := range node.Children() {
		sb.WriteString(r.mainRenderer.Render(child))
	}

	if r.renderParagraphTagDecisionMaker == nil || r.renderParagraphTagDecisionMaker.ShouldRender(node) {
		return fmt.Sprintf("<p>%s</p>", sb.String())
	}

	return sb.String()
}
