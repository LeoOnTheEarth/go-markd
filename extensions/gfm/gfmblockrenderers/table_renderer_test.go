package gfmblockrenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfmblocknodes"
	"github.com/LeoOnTheEarth/go-markd/renderers"
	"github.com/LeoOnTheEarth/go-markd/renderers/inlinerenderers"

	"github.com/stretchr/testify/assert"
)

func Test_TableRenderer_Render1(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node1 := gfmblocknodes.NewTableNode()
	node1.Data = gfmblocknodes.NewTableData([]gfmblocknodes.TableAlign{
		gfmblocknodes.TableAlignCenter,
		gfmblocknodes.TableAlignLeft,
		gfmblocknodes.TableAlignRight,
	})
	node2 := gfmblocknodes.NewTableHeadRowNode(1)
	node21 := gfmblocknodes.NewTableHeadCellNode(1)
	node21t := inlinenodes.NewTextNode("foo")
	node22 := gfmblocknodes.NewTableHeadCellNode(1)
	node22t := inlinenodes.NewTextNode("bar")
	node23 := gfmblocknodes.NewTableHeadCellNode(1)
	node23t := inlinenodes.NewTextNode("123")
	node3 := gfmblocknodes.NewTableBodyRowNode(3)
	node31 := gfmblocknodes.NewTableBodyCellNode(3)
	node31t := inlinenodes.NewTextNode("cell11")
	node32 := gfmblocknodes.NewTableHeadCellNode(3)
	node32t := inlinenodes.NewTextNode("cell12")
	node33 := gfmblocknodes.NewTableHeadCellNode(3)
	node4 := gfmblocknodes.NewTableBodyRowNode(4)
	node41 := gfmblocknodes.NewTableBodyCellNode(4)
	node41t := inlinenodes.NewTextNode("cell21")
	node42 := gfmblocknodes.NewTableHeadCellNode(4)
	node42t := inlinenodes.NewTextNode("cell22")
	node43 := gfmblocknodes.NewTableHeadCellNode(4)
	node43t := inlinenodes.NewTextNode("cell23")
	node5 := gfmblocknodes.NewTableBodyRowNode(5)
	node51 := gfmblocknodes.NewTableBodyCellNode(5)
	node51t := inlinenodes.NewTextNode("cell31")
	node52 := gfmblocknodes.NewTableHeadCellNode(5)
	node53 := gfmblocknodes.NewTableHeadCellNode(5)

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)
	node1.AddChild(node5)

	node2.AddChild(node21)
	node21.AddChild(node21t)
	node2.AddChild(node22)
	node22.AddChild(node22t)
	node2.AddChild(node23)
	node23.AddChild(node23t)

	node3.AddChild(node31)
	node31.AddChild(node31t)
	node3.AddChild(node32)
	node32.AddChild(node32t)
	node3.AddChild(node33)

	node4.AddChild(node41)
	node41.AddChild(node41t)
	node4.AddChild(node42)
	node42.AddChild(node42t)
	node4.AddChild(node43)
	node43.AddChild(node43t)

	node5.AddChild(node51)
	node51.AddChild(node51t)
	node5.AddChild(node52)
	node5.AddChild(node53)

	html := `<table>
<thead>
<tr>
<th align="center">foo</th>
<th>bar</th>
<th align="right">123</th>
</tr>
</thead>
<tbody>
<tr>
<td align="center">cell11</td>
<td>cell12</td>
<td align="right"></td>
</tr>
<tr>
<td align="center">cell21</td>
<td>cell22</td>
<td align="right">cell23</td>
</tr>
<tr>
<td align="center">cell31</td>
<td></td>
<td align="right"></td>
</tr>
</tbody>
</table>`

	assert.Equal(t, html, NewTableRenderer(mainRenderer).Render(node1))
}

func Test_TableRenderer_Render2(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node1 := gfmblocknodes.NewTableNode()
	node1.Data = gfmblocknodes.NewTableData([]gfmblocknodes.TableAlign{
		gfmblocknodes.TableAlignCenter,
		gfmblocknodes.TableAlignLeft,
		gfmblocknodes.TableAlignRight,
	})
	node2 := gfmblocknodes.NewTableHeadRowNode(1)
	node21 := gfmblocknodes.NewTableHeadCellNode(1)
	node21t := inlinenodes.NewTextNode("foo")
	node22 := gfmblocknodes.NewTableHeadCellNode(1)
	node22t := inlinenodes.NewTextNode("bar")
	node23 := gfmblocknodes.NewTableHeadCellNode(1)
	node23t := inlinenodes.NewTextNode("123")

	node1.AddChild(node2)

	node2.AddChild(node21)
	node21.AddChild(node21t)
	node2.AddChild(node22)
	node22.AddChild(node22t)
	node2.AddChild(node23)
	node23.AddChild(node23t)

	html := `<table>
<thead>
<tr>
<th align="center">foo</th>
<th>bar</th>
<th align="right">123</th>
</tr>
</thead>
</table>`

	assert.Equal(t, html, NewTableRenderer(mainRenderer).Render(node1))
}

func Test_TableRenderer_Render3(t *testing.T) {
	mainRenderer := renderers.NewMainRenderer()
	mainRenderer.Add(inlinenodes.Text, inlinerenderers.NewTextRenderer())

	node1 := gfmblocknodes.NewTableNode()
	node1.Data = gfmblocknodes.NewTableData([]gfmblocknodes.TableAlign{
		gfmblocknodes.TableAlignLeft,
		gfmblocknodes.TableAlignLeft,
	})
	node2 := gfmblocknodes.NewTableHeadRowNode(1)
	node21 := gfmblocknodes.NewTableHeadCellNode(1)
	node21t := inlinenodes.NewTextNode("foo")
	node22 := gfmblocknodes.NewTableHeadCellNode(1)
	node22t := inlinenodes.NewTextNode("bar")
	node3 := gfmblocknodes.NewTableBodyRowNode(3)
	node31 := gfmblocknodes.NewTableBodyCellNode(3)
	node31t := inlinenodes.NewTextNode("cell11")
	node32 := gfmblocknodes.NewTableHeadCellNode(3)
	node32t := inlinenodes.NewTextNode("cell12")
	node33 := gfmblocknodes.NewTableHeadCellNode(3)
	node33t := inlinenodes.NewTextNode("cell12")
	node4 := gfmblocknodes.NewTableBodyRowNode(4)
	node41 := gfmblocknodes.NewTableBodyCellNode(4)
	node41t := inlinenodes.NewTextNode("cell21")
	node42 := gfmblocknodes.NewTableHeadCellNode(4)
	node42t := inlinenodes.NewTextNode("cell22")

	node1.AddChild(node2)
	node1.AddChild(node3)
	node1.AddChild(node4)

	node2.AddChild(node21)
	node21.AddChild(node21t)
	node2.AddChild(node22)
	node22.AddChild(node22t)

	node3.AddChild(node31)
	node31.AddChild(node31t)
	node3.AddChild(node32)
	node32.AddChild(node32t)
	node3.AddChild(node33)
	node33.AddChild(node33t)

	node4.AddChild(node41)
	node41.AddChild(node41t)
	node4.AddChild(node42)
	node42.AddChild(node42t)

	html := `<table>
<thead>
<tr>
<th>foo</th>
<th>bar</th>
</tr>
</thead>
<tbody>
<tr>
<td>cell11</td>
<td>cell12</td>
</tr>
<tr>
<td>cell21</td>
<td>cell22</td>
</tr>
</tbody>
</table>`

	assert.Equal(t, html, NewTableRenderer(mainRenderer).Render(node1))
}
