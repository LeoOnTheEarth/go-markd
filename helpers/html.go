package helpers

import (
	"html"
	"strings"
)

const replacementCharacter = "\uFFFD"

var htmlEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
)

func EscapeHtmlString(text string) string {
	return htmlEscaper.Replace(text)
}

func UnescapeHtmlEntity(entity string) string {
	if len(entity) < 2 || entity[len(entity)-1] != ';' || entity == "&;" || entity == "&#;" || entity == "&#x;" {
		return entity
	}

	if entity == "&#0;" {
		return replacementCharacter
	}

	if entity[0:2] == "&#" && len(entity) > 10 {
		return entity
	}

	return html.UnescapeString(entity)
}

func skipSpaces(text string, startIndex int) (ok bool, endIndex int) {
	hasNewline := false

	for index, c := range text[startIndex:] {
		if c == '\n' {
			if hasNewline {
				return false, startIndex + index
			}
			hasNewline = true
		} else if c != ' ' && c != '\t' {
			return true, startIndex + index
		}
	}

	return true, len(text)
}
