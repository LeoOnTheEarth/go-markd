package gfminlineparsers

import (
	"fmt"
	"testing"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"

	"github.com/stretchr/testify/assert"
)

func Test_TaskListItemParser_Parse(t *testing.T) {
	parser := NewTaskListItemParser()
	cases := []struct {
		content               string
		inListItemNode        bool
		isParentHasFirstChild bool
		isNil                 bool
		cursorIndex           int
		nodeText              string
	}{
		{"[x] foobar", true, false, false, 3, gfminlinenodes.TaskListItemChecked},
		{"[ ] foobar", true, false, false, 3, gfminlinenodes.TaskListItemNotChecked},
		{"[x]  \t  foobar", true, false, false, 7, gfminlinenodes.TaskListItemChecked},
		{"[ ]  \t  foobar", true, false, false, 7, gfminlinenodes.TaskListItemNotChecked},
		{"[x]  \t  ", true, false, true, 0, ""},
		{"[ ]  \t  ", true, false, true, 0, ""},
		{"[x]  \t  \nfoobar", true, false, true, 0, ""},
		{"[ ]  \t  \nfoobar", true, false, true, 0, ""},
		{"[x ] foobar", true, false, true, 0, ""},
		{"[  ] foobar", true, false, true, 0, ""},
		{"{x} foobar", true, false, true, 0, ""},
		{"{ } foobar", true, false, true, 0, ""},
		{"[x] foobar", true, true, true, 0, ""},
		{"[ ] foobar", true, true, true, 0, ""},
		{"[x] foobar", false, false, true, 0, ""},
		{"[ ] foobar", false, false, true, 0, ""},
		{"[x] foobar", false, true, true, 0, ""},
		{"[ ] foobar", false, true, true, 0, ""},
	}

	for index, c := range cases {
		var parentNode *ast.Node

		if c.inListItemNode {
			listItemNode := cmkblocknodes.NewListItemNode(cmkblocknodes.BulletListType, '-')
			parentNode = blocknodes.NewParagraphNode()
			listItemNode.AddChild(parentNode)
		}
		if c.isParentHasFirstChild {
			if parentNode == nil {
				parentNode = blocknodes.NewParagraphNode()
			}
			parentNode.AddChild(inlinenodes.NewTextNode("foobar"))
		}

		message := fmt.Sprintf("case[%d] %q", index, c.content)
		cursor := common.NewCursor(c.content)
		ctx := inlineparsers.NewContext(parentNode, common.NewLinkReferenceDefinitionMap())

		node := parser.Parse(cursor, ctx)

		if c.isNil {
			assert.Nil(t, node, message)
		} else if node == nil {
			assert.NotNil(t, node, message)
		} else {
			assert.Equal(t, gfminlinenodes.TaskListItem, node.Code, message)
			assert.Equal(t, c.nodeText, node.Text, message)
		}

		assert.Equal(t, c.cursorIndex, cursor.Index(), message)
	}
}
