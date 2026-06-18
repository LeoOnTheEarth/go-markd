package gfminlineparsers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/ast"
	"github.com/LeoOnTheEarth/go-markd/ast/inlinenodes"
	"github.com/LeoOnTheEarth/go-markd/common"
	"github.com/LeoOnTheEarth/go-markd/extensions/commonmark/cmkinlinenodes"
	"github.com/LeoOnTheEarth/go-markd/helpers"
	"github.com/LeoOnTheEarth/go-markd/parsers/inlineparsers"
)

const validUrlPathTrailingPunctuations = `?!.,:*_~'"`

const (
	// For "mailto" protocol
	emailProtocolMailto = 1
	// For "xmpp" protocol
	emailProtocolXmpp = 2
)

type AutoLinkParser struct {
}

func NewAutoLinkParser() *AutoLinkParser {
	return &AutoLinkParser{}
}

func (p *AutoLinkParser) Parse(cursor *common.Cursor, ctx *inlineparsers.Context) *ast.Node {
	content := cursor.Tail()

	if cursor.Current() == 'w' && len(content) >= 4 && content[:4] == "www." {
		if ok, endIndex := p.parseLink(content); ok && endIndex > 3 {
			cursor.AdvanceTo(cursor.Index() + endIndex)
			text := content[:endIndex+1]
			return p.newLinkNode(text, "https://"+text)
		}

		ctx.PlainText().WriteString("www.")
		cursor.Advance(3)
	} else if cursor.Current() == 'h' {
		startIndex := 0

		if len(content) >= 8 && content[:8] == "https://" {
			startIndex = 8
		} else if len(content) >= 7 && content[:7] == "http://" {
			startIndex = 7
		} else {
			return nil
		}

		if ok, endIndex := p.parseLink(content[startIndex:]); ok {
			cursor.AdvanceTo(cursor.Index() + startIndex + endIndex)
			text := content[:startIndex+endIndex+1]
			return p.newLinkNode(text, text)
		}

		ctx.PlainText().WriteString(content[:startIndex])
		cursor.AdvanceTo(cursor.Index() + startIndex - 1)
	} else if cursor.Current() == '@' {
		if ok, endIndex, local := p.parseEmailLinkWithoutProtocol(content, ctx.ParentNode().LastChild); ok {
			domain := content[:endIndex+1]
			linkNode := cmkinlinenodes.NewLinkNode("mailto:"+local.string()+domain, "")

			if local.endIndex > 0 {
				local.endNode.AddNext(inlinenodes.NewTextNode(local.endNode.Text[local.endIndex:]))
				local.endNode.Text = local.endNode.Text[:local.endIndex]
				local.endNode = local.endNode.Next
			}

			for n := local.endNode; n != nil; {
				next := n.Next
				linkNode.AddChild(n)
				n = next
			}
			linkNode.AddChild(inlinenodes.NewTextNode(domain))

			cursor.AdvanceTo(cursor.Index() + endIndex)

			return linkNode
		}
	} else if cursor.Current() == 'm' && len(content) >= 7 && content[:7] == "mailto:" {
		if ok, endIndex := p.parseEmailLinkWithProtocol(content, 6, emailProtocolMailto, ctx.ParentNode().LastChild); ok {
			cursor.AdvanceTo(cursor.Index() + endIndex)
			return p.newLinkNode(content[:endIndex+1], content[:endIndex+1])
		}
	} else if cursor.Current() == 'x' && len(content) >= 5 && content[:5] == "xmpp:" {
		if ok, endIndex := p.parseEmailLinkWithProtocol(content, 4, emailProtocolXmpp, ctx.ParentNode().LastChild); ok {
			cursor.AdvanceTo(cursor.Index() + endIndex)
			return p.newLinkNode(content[:endIndex+1], content[:endIndex+1])
		}
	}

	return nil
}

func (p *AutoLinkParser) parseLink(content string) (ok bool, endIndex int) {
	if ok, endIndex = p.validateDomain(content); ok {
		return true, p.validatePath(content, endIndex)
	}
	return false, 0
}

func (p *AutoLinkParser) validateDomain(content string) (ok bool, endIndex int) {
	segmentCount := 1
	segmentHasUnderscore := []bool{false}

	for i := 0; i < len(content); i++ {
		if content[i] == '.' {
			segmentHasUnderscore = append(segmentHasUnderscore, false)
			segmentCount++
		} else if content[i] == '_' {
			segmentHasUnderscore[segmentCount-1] = true
		} else if !helpers.IsLetterOrDigitByte(content[i]) && content[i] != '-' {
			break
		}

		endIndex = i
	}

	endIndex++

	if segmentCount >= 2 && (!segmentHasUnderscore[segmentCount-1] && !segmentHasUnderscore[segmentCount-2]) {
		return true, endIndex
	}

	return false, 0
}

func (p *AutoLinkParser) validatePath(content string, startIndex int) int {
	parenthesisSum := 0
	endIndex := len(content)

	for index, c := range content[startIndex:] {
		if c == ' ' || c == '<' {
			endIndex = startIndex + index
			break
		} else if c == '(' {
			parenthesisSum--
		} else if c == ')' {
			parenthesisSum++
		}
	}

	for i := endIndex - 1; i >= 0; i-- {
		if content[i] == ')' {
			if parenthesisSum == 0 {
				endIndex = i
				break
			}
			parenthesisSum--
		} else if content[i] == ';' {
			if pos := strings.LastIndexByte(content[startIndex:i], '&'); pos != -1 {
				if p.validateEntity(content[startIndex+pos+1 : i]) {
					i = startIndex + pos
				}
			}
		} else if strings.IndexByte(validUrlPathTrailingPunctuations, content[i]) == -1 {
			endIndex = i
			break
		}
	}

	return endIndex
}

func (p *AutoLinkParser) validateEntity(content string) bool {
	if content == "" {
		return false
	}

	for i := 0; i < len(content); i++ {
		if !helpers.IsLetterOrDigitByte(content[i]) {
			return false
		}
	}

	return true
}

// content start with `@`
func (p *AutoLinkParser) parseEmailLinkWithoutProtocol(content string, parentLastNode *ast.Node) (ok bool, endIndex int, local *localPart) {
	if local = newLocalPart(parentLastNode); local == nil {
		return false, 0, nil
	}

	if ok, endIndex = p.parseEmailDomainPart(content, 0, local.canExcludeEndUnderscore); ok {
		if content[endIndex] == '-' || content[endIndex] == '_' {
			return false, 0, nil
		}
		if endIndex+1 < len(content) && content[endIndex+1] == '_' && local.canExcludeEndUnderscore {
			if !local.trimStartUnderscores() {
				return false, 0, nil
			}
		}

		return true, endIndex, local
	}

	return false, 0, nil
}

// startIndex is the index of `:`.
func (p *AutoLinkParser) parseEmailLinkWithProtocol(content string, startIndex, protocol int, parentLastNode *ast.Node) (ok bool, endIndex int) {
	if !p.isValidEmailProtocolPrefix(parentLastNode) {
		return false, 0
	}

	excludeEndUnderscore := parentLastNode != nil && parentLastNode.Code == inlinenodes.Text &&
		len(parentLastNode.Text) > 0 && parentLastNode.Text[len(parentLastNode.Text)-1] == '_'

	if ok, endIndex = p.parseEmailLocalPartWithProtocol(content, startIndex); ok {
		if ok, endIndex = p.parseEmailDomainPart(content, endIndex, excludeEndUnderscore); ok {
			if protocol == emailProtocolXmpp && endIndex < len(content)-1 && content[endIndex+1] == '/' {
				if ok, endIndex = p.parseEmailResourcePart(content, endIndex+1); !ok {
					return false, 0
				}
			}

			if content[endIndex] == '-' || (endIndex+1 < len(content) && content[endIndex+1] == '-') ||
				(!excludeEndUnderscore && (content[endIndex] == '_' || (endIndex+1 < len(content) && content[endIndex+1] == '_'))) {
				return false, 0
			}

			return true, endIndex
		}
	}

	return false, 0
}

// startIndex is the index of `:`, endIndex is the index of `@`.
func (p *AutoLinkParser) parseEmailLocalPartWithProtocol(content string, startIndex int) (ok bool, endIndex int) {
	for i := startIndex + 1; i < len(content); i++ {
		if content[i] == '@' {
			return true, i
		} else if !isValidEmailLocalPartByte(content[i]) {
			break
		}
	}

	return false, 0
}

func (p *AutoLinkParser) isValidEmailProtocolPrefix(parentLastNode *ast.Node) bool {
	return parentLastNode == nil ||
		parentLastNode.Code != inlinenodes.Text ||
		len(parentLastNode.Text) == 0 ||
		parentLastNode.Text[len(parentLastNode.Text)-1] == '_' ||
		!isValidEmailLocalPartByte(parentLastNode.Text[len(parentLastNode.Text)-1])
}

// startIndex is the index of `@`.
func (p *AutoLinkParser) parseEmailDomainPart(content string, startIndex int, excludeEndUnderscore bool) (ok bool, endIndex int) {
	if startIndex+1 == len(content) {
		return false, 0
	}

	i := startIndex + 1
	periodCount := 0
	segmentLength := 0

	for ; i < len(content); i++ {
		if content[i] == '.' {
			if segmentLength == 0 {
				break
			}
			periodCount++
			segmentLength = 0
		} else if helpers.IsLetterOrDigitByte(content[i]) || content[i] == '-' || content[i] == '_' {
			segmentLength++
		} else {
			break
		}
	}

	if excludeEndUnderscore == true && segmentLength > 0 && content[i-1] == '_' {
		for j := i - 1; j >= 0; j-- {
			if content[j] == '_' {
				i--
				segmentLength--
			}
		}
	}

	if periodCount >= 1 && segmentLength > 0 {
		return true, i - 1
	} else if periodCount >= 2 && segmentLength == 0 { // Remove the last "period"
		return true, i - 2
	}

	return false, 0
}

// startIndex is the index of `/`.
func (p *AutoLinkParser) parseEmailResourcePart(content string, startIndex int) (ok bool, endIndex int) {
	if startIndex+1 == len(content) {
		return false, 0
	}

	for i := startIndex + 1; i < len(content); i++ {
		if !helpers.IsLetterOrDigitByte(content[i]) && content[i] != '.' && content[i] != '@' {
			if i == startIndex+1 {
				return false, 0
			}
			return true, i - 1
		}
	}

	return true, len(content) - 1
}

func (p *AutoLinkParser) newLinkNode(text, destination string) *ast.Node {
	linkNode := cmkinlinenodes.NewLinkNode(destination, "")
	textNode := inlinenodes.NewTextNode(text)
	linkNode.AddChild(textNode)
	return linkNode
}

type localPart struct {
	endNode                 *ast.Node
	endIndex                int
	canExcludeEndUnderscore bool
}

func newLocalPart(startNode *ast.Node) *localPart {
	local := &localPart{}

	if local.parse(startNode) == true {
		local.canExcludeEndUnderscore = local.endNode != nil && len(local.endNode.Text) > 0 && local.endNode.Text[local.endIndex] == '_'

		return local
	}

	return nil
}

func (l *localPart) parse(startNode *ast.Node) bool {
	if startNode == nil || startNode.Code != inlinenodes.Text {
		return false
	}

	length := 0

	for n := startNode; n != nil; n = n.Previous {
		if n.Code != inlinenodes.Text {
			return length > 0
		}

		l.endNode = n

		for i := len(n.Text) - 1; i >= 0; i-- {
			if !isValidEmailLocalPartByte(n.Text[i]) {
				if length > 0 {
					if i == len(n.Text)-1 {
						l.endNode = n.Next
						l.endIndex = 0
					} else {
						l.endIndex = i + 1
					}
					return true
				}
				return false
			}

			length++
			l.endIndex = i
		}
	}

	return length > 0
}

func (l *localPart) trimStartUnderscores() bool {
	if l.canExcludeEndUnderscore == false {
		return true
	}

	startIndex := l.endIndex

	for n := l.endNode; n != nil; n = n.Next {
		for i := startIndex; i < len(n.Text); i++ {
			if n.Text[i] != '_' {
				l.endNode = n
				l.endIndex = i
				return true
			}
		}
		if n.Next != nil {
			startIndex = 0
		}
	}

	l.endNode = nil
	l.endIndex = 0

	return false
}

func (l *localPart) string() string {
	startIndex := l.endIndex
	sb := strings.Builder{}

	for n := l.endNode; n != nil; n = n.Next {
		sb.WriteString(n.Text[startIndex:])

		if n.Next != nil {
			startIndex = 0
		}
	}

	return sb.String()
}

func isValidEmailLocalPartByte(b byte) bool {
	return helpers.IsLetterOrDigitByte(b) || strings.IndexByte(".-_+", b) != -1
}
