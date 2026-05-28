package cmkblocknodes

import (
	"github.com/LeoOnTheEarth/go-markd/ast"
)

type ListType string

const (
	BulletListType  ListType = "bullet"
	OrderedListType ListType = "ordered"
)

type ListData struct {
	ListType     ListType
	IsTight      bool
	StartNumber  int
	NumberSuffix rune
}

type ListItemData struct {
	ListType ListType
	IsTight  bool
}

func NewListNode(listType ListType, mark rune, startNumber int, numberSuffix rune) *ast.Node {
	n := ast.NewBlockNode(mark, List)
	n.Data = &ListData{
		ListType:     listType,
		IsTight:      true,
		StartNumber:  startNumber,
		NumberSuffix: numberSuffix,
	}

	return n
}

func NewListItemNode(listType ListType, mark rune) *ast.Node {
	n := ast.NewBlockNode(mark, ListItem)
	n.Data = &ListItemData{
		ListType: listType,
		IsTight:  true,
	}

	return n
}
