package inlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/common"
)

type Context struct {
	parentNode                 *ast.Node
	delimiterStack             *ast.DelimiterStack
	linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap
	plainText                  *strings.Builder
}

func NewContext(parentNode *ast.Node, linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap) *Context {
	return &Context{
		parentNode:                 parentNode,
		delimiterStack:             ast.NewDelimiterStack(),
		linkReferenceDefinitionMap: linkReferenceDefinitionMap,
		plainText:                  &strings.Builder{},
	}
}

func (c *Context) ParentNode() *ast.Node {
	return c.parentNode
}

func (c *Context) DelimiterStack() *ast.DelimiterStack {
	return c.delimiterStack
}

func (c *Context) LinkReferenceDefinitionMap() *common.LinkReferenceDefinitionMap {
	return c.linkReferenceDefinitionMap
}

func (c *Context) PlainText() *strings.Builder {
	return c.plainText
}
