package blockparsers

import (
	"github.com/LeoOnTheEarth/go-markd/common"
)

type Context struct {
	cursor                     *common.LineCursor
	continueParserList         *ContinueParserList
	linkReferenceDefinitionMap *common.LinkReferenceDefinitionMap
}

func NewContext(continueParserList *ContinueParserList) *Context {
	return &Context{
		continueParserList:         continueParserList,
		linkReferenceDefinitionMap: common.NewLinkReferenceDefinitionMap(),
	}
}

func (c *Context) Cursor() *common.LineCursor {
	return c.cursor
}

func (c *Context) SetCursor(line string, lineNumber int) *common.LineCursor {
	c.cursor = common.NewLineCursor(line, lineNumber)

	return c.cursor
}

func (c *Context) LinkReferenceDefinitionMap() *common.LinkReferenceDefinitionMap {
	return c.linkReferenceDefinitionMap
}

func (c *Context) ContinueParserList() *ContinueParserList {
	return c.continueParserList
}
