package helpers

import (
	"strings"

	"github.com/LeoOnTheEarth/go-markd/common"
)

var linkTitleOpenCloseMarks = map[rune]rune{
	'"':  '"',
	'\'': '\'',
	'(':  ')',
}

func ParseLinkReferenceDefinitions(text string) (links []*common.Link, endIndex int) {
	var ok bool
	var link *common.Link
	startIndex := 0
	links = []*common.Link{}

	for {
		if ok, link, endIndex = ParseLinkReferenceDefinition(text, startIndex); ok {
			links = append(links, link)
			startIndex = endIndex
		} else {
			endIndex = startIndex
			break
		}
	}

	return links, endIndex
}

func ParseLinkReferenceDefinition(text string, startIndex int) (ok bool, link *common.Link, endIndex int) {
	var label string
	var destination string
	var title string

	if ok, label, endIndex = ParseLinkLabel(text, startIndex); !ok || endIndex == len(text) || text[endIndex] != ':' {
		return false, nil, startIndex
	}

	startIndex = endIndex + 1

	if ok, destination, endIndex = ParseLinkDestination(text, startIndex, false); !ok {
		return false, nil, startIndex
	}

	startIndex = endIndex

	if ok, title, endIndex = parseLinkReferenceDefinitionTitle(text, startIndex); !ok {
		return false, nil, startIndex
	}

	return true, common.NewLink(label, destination, title), endIndex
}

func parseLinkReferenceDefinitionTitle(text string, startIndex int) (ok bool, title string, endIndex int) {
	var spaceCount int
	var canIgnoreTitle bool
	var canIgnoreTitleIndex int

	// skip ' ', '\t', and '\n'
	for index, c := range text[startIndex:] {
		if c == '\n' {
			canIgnoreTitle = true
			canIgnoreTitleIndex = startIndex + index + 1
		} else if c != ' ' && c != '\t' {
			if spaceCount == 0 {
				return false, "", startIndex
			}
			endIndex = startIndex + index
			break
		}
		spaceCount++
	}
	if endIndex == 0 {
		return true, "", len(text)
	}

	if ok, title, endIndex = ParseLinkTitle(text, endIndex); ok {
		for _, c := range text[endIndex:] {
			endIndex++
			if c == '\n' {
				break
			} else if c != ' ' && c != '\t' { // only allow ' ' or '\t' between title and line ending
				ok = false
				title = ""
				endIndex = startIndex
				break
			}
		}
	}
	if !ok {
		if !canIgnoreTitle {
			return false, "", startIndex
		}
		endIndex = canIgnoreTitleIndex
	}

	return true, title, endIndex
}

func ParseLinkLabel(text string, startIndex int) (ok bool, label string, endIndex int) {
	if index := strings.IndexFunc(text[startIndex:], IsNotSpace); index == -1 || text[startIndex+index] != '[' {
		return false, "", startIndex
	} else {
		startIndex += index + 1
	}

	escaped := false
	sb := strings.Builder{}

	for index, c := range text[startIndex:] {
		if escaped {
			escaped = false
		} else if c == '\\' && startIndex+index+1 < len(text) && IsPunctuationByte(text[startIndex+index+1]) {
			escaped = true
		} else if c == '[' {
			return false, "", startIndex + index
		} else if c == ']' {
			label = sb.String()
			if index > 999 || len(strings.TrimSpace(label)) == 0 {
				return false, "", startIndex + index
			}
			return true, label, startIndex + index + 1
		}

		sb.WriteRune(c)
	}

	return false, "", len(text)
}

func ParseLinkDestination(text string, startIndex int, canEndByRightParenthesis bool) (ok bool, destination string, endIndex int) {
	if index := strings.IndexFunc(text[startIndex:], IsNotSpace); index == -1 {
		return false, "", len(text)
	} else {
		startIndex += index
	}

	if text[startIndex] == '<' {
		return parseLinkDestinationType1(text, startIndex+1)
	}

	return parseLinkDestinationType2(text, startIndex, canEndByRightParenthesis)
}

// parseLinkDestinationType1 parses link destination that start with '<'.
// Parameter `startIndex` is the index after '<' (e.g. text = "( <foobar> )", startIndex = 3).
func parseLinkDestinationType1(text string, startIndex int) (ok bool, destination string, endIndex int) {
	sb := strings.Builder{}
	escaped := false

	for index, c := range text[startIndex:] {
		if escaped {
			escaped = false
		} else if c == '\\' && startIndex+index+1 < len(text) && IsPunctuationByte(text[startIndex+index+1]) {
			escaped = true
			continue
		} else if c == '\n' || c == '<' {
			return false, "", startIndex + index
		} else if c == '>' {
			return true, sb.String(), startIndex + index + 1
		}

		sb.WriteRune(c)
	}

	return false, "", len(text)
}

// parseLinkDestinationType2 parses link destination that start with any character but not '<', ' ', '\t', or '\n'.
// Parameter `startIndex` is the index of first character (e.g. text = "( /foo )", startIndex = 2).
func parseLinkDestinationType2(text string, startIndex int, canEndByRightParenthesis bool) (ok bool, destination string, endIndex int) {
	sb := strings.Builder{}
	escaped := false
	leftParenthesisCount := 0

	for index, c := range text[startIndex:] {
		if escaped {
			escaped = false
		} else if c == '\\' && startIndex+index+1 < len(text) && IsPunctuationByte(text[startIndex+index+1]) {
			escaped = true
			continue
		} else if (0 <= c && c <= 8) || (11 <= c && c <= 31) || c == 127 { // cannot include ASCII control characters
			return false, "", startIndex + index
		} else if IsSpace(c) {
			if leftParenthesisCount == 0 {
				return true, sb.String(), startIndex + index
			}
			return false, "", startIndex + index
		} else if c == '(' {
			leftParenthesisCount++
		} else if c == ')' {
			if leftParenthesisCount > 0 {
				leftParenthesisCount--
			} else {
				if canEndByRightParenthesis {
					return true, sb.String(), startIndex + index
				}
				return false, "", startIndex + index
			}
		}
		sb.WriteRune(c)
	}

	if leftParenthesisCount == 0 {
		return true, sb.String(), len(text)
	}
	return false, "", len(text)
}

// ParseLinkTitle parses link title part. Parameter `text` must start with a `"`, `'` or `(`.
func ParseLinkTitle(text string, startIndex int) (ok bool, title string, endIndex int) {
	if startIndex >= len(text) {
		return true, "", len(text)
	}

	openMark := rune(text[startIndex])
	closeMark := rune(0)

	if closeMark, ok = linkTitleOpenCloseMarks[openMark]; !ok {
		return false, "", startIndex
	}

	startIndex++
	escaped := false
	sb := strings.Builder{}

	for index, c := range text[startIndex:] {
		if escaped {
			escaped = false
		} else if c == '\\' && startIndex+index+1 < len(text) && IsPunctuationByte(text[startIndex+index+1]) {
			escaped = true
			continue
		} else if c == closeMark {
			return true, sb.String(), startIndex + index + 1
		} else if c == openMark { // for '('
			return false, "", startIndex + index
		}

		sb.WriteRune(c)
	}

	return false, "", len(text)
}
