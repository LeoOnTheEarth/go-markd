package gfmblockrenderers

import (
	"fmt"
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
)

type TableRenderer struct {
	mainRenderer *renderers.MainRenderer
}

func NewTableRenderer(mainRenderer *renderers.MainRenderer) *TableRenderer {
	return &TableRenderer{mainRenderer}
}

func (r *TableRenderer) Render(node *ast.Node) string {
	data := node.Data.(*gfmblocknodes.TableData)
	sb := strings.Builder{}

	sb.WriteString("<table>\n")
	sb.WriteString("<thead>\n<tr>\n")

	// TableHeadRow > TableHeadCell
	for i, cell := range node.FirstChild.Children() {
		sb.WriteString(fmt.Sprintf("<th%s>", r.renderAlign(data.Aligns[i])))
		for _, child := range cell.Children() {
			sb.WriteString(r.mainRenderer.Render(child))
		}
		sb.WriteString("</th>\n")
	}

	sb.WriteString("</tr>\n</thead>\n")

	if node.FirstChild.Next != nil {
		sb.WriteString("<tbody>\n")
		// TableBodyRow > TableBodyCell
		for row := node.FirstChild.Next; row != nil; row = row.Next {
			sb.WriteString("<tr>\n")
			for i, cell := range row.Children() {
				if i >= data.ColumnCount {
					break
				}
				sb.WriteString(fmt.Sprintf("<td%s>", r.renderAlign(data.Aligns[i])))
				for _, child := range cell.Children() {
					sb.WriteString(r.mainRenderer.Render(child))
				}
				sb.WriteString("</td>\n")
			}
			sb.WriteString("</tr>\n")
		}
		sb.WriteString("</tbody>\n")
	}

	sb.WriteString("</table>")

	return sb.String()
}

func (r *TableRenderer) renderAlign(align gfmblocknodes.TableAlign) string {
	if align == gfmblocknodes.TableAlignCenter {
		return ` align="center"`
	} else if align == gfmblocknodes.TableAlignRight {
		return ` align="right"`
	}
	return ""
}
