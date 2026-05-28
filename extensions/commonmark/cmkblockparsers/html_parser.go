package cmkblockparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/blocknodes"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkblocknodes"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/settings"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/blockparsers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

type htmlBlockType int

const (
	htmlBlockType1 htmlBlockType = 1
	htmlBlockType2 htmlBlockType = 2
	htmlBlockType3 htmlBlockType = 3
	htmlBlockType4 htmlBlockType = 4
	htmlBlockType5 htmlBlockType = 5
	htmlBlockType6 htmlBlockType = 6
	htmlBlockType7 htmlBlockType = 7
)

var htmlStartCondition1TagNames = map[string]bool{
	"pre":      true,
	"script":   true,
	"style":    true,
	"textarea": true,
}
var htmlCloseCondition1Tags = []string{
	"</pre>",
	"</script>",
	"</style>",
	"</textarea>",
}
var htmlStartCondition6TagNames = map[string]bool{
	"address":    true,
	"article":    true,
	"aside":      true,
	"base":       true,
	"basefont":   true,
	"blockquote": true,
	"body":       true,
	"caption":    true,
	"center":     true,
	"col":        true,
	"colgroup":   true,
	"dd":         true,
	"details":    true,
	"dialog":     true,
	"dir":        true,
	"div":        true,
	"dl":         true,
	"dt":         true,
	"fieldset":   true,
	"figcaption": true,
	"figure":     true,
	"footer":     true,
	"form":       true,
	"frame":      true,
	"frameset":   true,
	"h1":         true,
	"h2":         true,
	"h3":         true,
	"h4":         true,
	"h5":         true,
	"h6":         true,
	"head":       true,
	"header":     true,
	"hr":         true,
	"html":       true,
	"iframe":     true,
	"legend":     true,
	"li":         true,
	"link":       true,
	"main":       true,
	"menu":       true,
	"menuitem":   true,
	"nav":        true,
	"noframes":   true,
	"ol":         true,
	"optgroup":   true,
	"option":     true,
	"p":          true,
	"param":      true,
	"search":     true,
	"section":    true,
	"summary":    true,
	"table":      true,
	"tbody":      true,
	"td":         true,
	"tfoot":      true,
	"th":         true,
	"thead":      true,
	"title":      true,
	"tr":         true,
	"track":      true,
	"ul":         true,
}

type HtmlStartParser struct {
	tagFilterSetting *settings.HtmlTagFilterSetting
}

func NewHtmlStartParser(tagFilterSetting *settings.HtmlTagFilterSetting) *HtmlStartParser {
	return &HtmlStartParser{
		tagFilterSetting: tagFilterSetting,
	}
}

func (p *HtmlStartParser) Start(cursor *common.LineCursor, ctx *blockparsers.Context) []blockparsers.ContinueParser {
	text := cursor.Slice(cursor.MarkIndex(), cursor.Length())

	if isHtmlStartCondition2(text) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType2, false)}
	}

	if isHtmlStartCondition3(text) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType3, false)}
	}

	if isHtmlStartCondition5(text) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType5, false)}
	}

	if isHtmlStartCondition4(text) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType4, false)}
	}

	ok, isClosingTag, isComplete, tagName, endIndex := helpers.ParseHtmlTagName(text)
	if !ok {
		return nil
	}

	filtered := p.tagFilterSetting.IsFiltered(tagName)

	if isHtmlStartCondition1(tagName, isClosingTag) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType1, filtered)}
	}

	if isHtmlStartCondition6(tagName) {
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType6, filtered)}
	}

	if isHtmlStartCondition7(text, endIndex, isClosingTag, isComplete) {
		if ctx.ContinueParserList().Last().Node().Is(blocknodes.Paragraph) {
			return nil
		}
		return []blockparsers.ContinueParser{NewHtmlContinueParser(htmlBlockType7, filtered)}
	}

	return nil
}

func (p *HtmlStartParser) BeforeAddNode(continueParser blockparsers.ContinueParser, ctx *blockparsers.Context) {
}

type HtmlContinueParser struct {
	node          *ast.Node
	htmlBlockType htmlBlockType
	lines         []string
	continuable   bool
}

func NewHtmlContinueParser(htmlBlockType htmlBlockType, filtered bool) *HtmlContinueParser {
	var node *ast.Node

	if filtered {
		node = inlinenodes.NewTextNode("")
	} else {
		node = cmkblocknodes.NewHtmlNode()
	}

	return &HtmlContinueParser{
		node:          node,
		htmlBlockType: htmlBlockType,
		lines:         []string{},
		continuable:   true,
	}
}

func (p *HtmlContinueParser) Node() *ast.Node {
	return p.node
}

func (p *HtmlContinueParser) IsContainer() bool {
	return false
}

func (p *HtmlContinueParser) CanAddLazyContinuationLine() bool {
	return false
}

func (p *HtmlContinueParser) ShouldParseInlineNodes() bool {
	return false
}

func (p *HtmlContinueParser) Continue(cursor *common.LineCursor, ctx *blockparsers.Context) blockparsers.ContinueType {
	switch p.htmlBlockType {
	case htmlBlockType1, htmlBlockType2, htmlBlockType3, htmlBlockType4, htmlBlockType5:
		if !p.continuable {
			return blockparsers.Discontinue
		}
	case htmlBlockType6, htmlBlockType7:
		if cursor.IsBlank() {
			return blockparsers.Discontinue
		}
	}

	return blockparsers.Continue
}

func (p *HtmlContinueParser) AddLine(line string) {
	p.lines = append(p.lines, line)

	switch p.htmlBlockType {
	case htmlBlockType1:
		for _, pattern := range htmlCloseCondition1Tags {
			if strings.Contains(line, pattern) {
				p.continuable = false
				break
			}
		}
	case htmlBlockType2:
		if strings.Contains(line, "-->") {
			p.continuable = false
		}
	case htmlBlockType3:
		if strings.Contains(line, "?>") {
			p.continuable = false
		}
	case htmlBlockType4:
		if strings.Contains(line, ">") {
			p.continuable = false
		}
	case htmlBlockType5:
		if strings.Contains(line, "]]>") {
			p.continuable = false
		}
	}
}

func (p *HtmlContinueParser) CanAddNode(node *ast.Node) bool {
	return false
}

func (p *HtmlContinueParser) Close(ctx *blockparsers.Context) {
	if p.lines[len(p.lines)-1] == "" {
		p.node.Text = strings.Join(p.lines[0:len(p.lines)-1], "\n")
	} else {
		p.node.Text = strings.Join(p.lines, "\n")
	}
}

func (p *HtmlContinueParser) ParseInlineNodes(mainInlineParser inlineparsers.MainInlineParserInterface) {
}

func isHtmlStartCondition1(tagName string, isClosingTag bool) bool {
	_, ok := htmlStartCondition1TagNames[tagName]

	return ok && !isClosingTag
}

func isHtmlStartCondition2(text string) bool {
	return len(text) >= 4 && text[0:4] == "<!--"
}

func isHtmlStartCondition3(text string) bool {
	return len(text) >= 2 && text[0:2] == "<?"
}

func isHtmlStartCondition4(text string) bool {
	return len(text) >= 3 && text[0:2] == "<!" && (('a' <= text[2] && text[2] <= 'z') || ('A' <= text[2] && text[2] <= 'Z'))
}

func isHtmlStartCondition5(text string) bool {
	return len(text) >= 9 && text[0:9] == "<![CDATA["
}

func isHtmlStartCondition6(tagName string) bool {
	_, ok := htmlStartCondition6TagNames[tagName]

	return ok
}

func isHtmlStartCondition7(text string, startIndex int, isClosingTag, isComplete bool) bool {
	if ok, endIndex := helpers.ValidateHtmlOpenAndClosingTag(text, startIndex, isClosingTag, isComplete); !ok {
		return false
	} else {
		for i := endIndex; i < len(text); i++ {
			if text[i] != ' ' && text[i] != '\t' {
				return false
			}
		}
	}

	return true
}
