package helpers

import (
	"strings"
)

func ParseHtmlTagName(text string) (ok, isClosingTag, isComplete bool, tagName string, endIndex int) {
	length := len(text)
	startIndex := 1

	if length < 2 || text[0] != '<' {
		return false, false, false, "", 0
	}

	if text[1] == '/' {
		if length < 3 {
			return false, true, false, "", 1
		}
		startIndex = 2
		isClosingTag = true
	}

	if !isValidFirstCharacterOfHtmlTagName(text[startIndex]) {
		return false, isClosingTag, false, "", startIndex
	}

	for i := startIndex + 1; i < length; i++ {
		if IsSpaceByte(text[i]) {
			return true, isClosingTag, false, strings.ToLower(text[startIndex:i]), i
		} else if text[i] == '>' {
			return true, isClosingTag, true, strings.ToLower(text[startIndex:i]), i + 1
		} else if text[i] == '/' && i+1 < length && text[i+1] == '>' {
			return true, isClosingTag, true, strings.ToLower(text[startIndex:i]), i + 2
		} else if !isValidCharacterOfHtmlTagName(text[i]) {
			return false, isClosingTag, false, "", i
		}
	}

	return true, isClosingTag, false, strings.ToLower(text[startIndex:length]), length
}

// ValidateHtmlOpenAndClosingTag validates HTML open tags and closing tags with ParseHtmlTagName() results.
func ValidateHtmlOpenAndClosingTag(text string, startIndex int, isClosingTag, isComplete bool) (ok bool, endIndex int) {
	if isClosingTag {
		if isComplete {
			return true, startIndex
		}

		for i := startIndex; i < len(text); i++ {
			if text[i] == '>' {
				return true, i + 1
			} else if text[i] == '/' && i+1 < len(text) && text[i+1] == '>' {
				return true, i + 2
			} else if text[i] != ' ' && text[i] != '\t' {
				return false, i
			}
		}

		return false, len(text)
	} else if !isComplete {
		ok, isComplete, endIndex = ValidateHtmlTagAttributes(text, startIndex)

		return ok && isComplete, endIndex
	}

	return true, startIndex
}

func ValidateHtmlTagAttributes(text string, startIndex int) (ok, isComplete bool, endIndex int) {
	if ok, endIndex = skipSpaces(text, startIndex); ok == false {
		return false, false, endIndex
	}
	if ok, endIndex = isHtmlTagComplete(text, endIndex); ok == true {
		return true, true, endIndex
	}

	count := 0
	startIndex = endIndex

	for {
		if ok, isComplete, endIndex = validateHtmlTagAttribute(text, startIndex); ok == false {
			return false, false, endIndex
		}

		if count > 0 && IsNotSpaceByte(text[startIndex-1]) {
			return false, false, startIndex
		}

		count++
		startIndex = endIndex

		if endIndex == len(text) || isComplete {
			break
		}
	}

	return true, isComplete, endIndex
}

func validateHtmlTagAttribute(text string, startIndex int) (ok, isComplete bool, endIndex int) {
	if startIndex >= len(text) {
		return false, false, startIndex
	}

	if ok, isComplete, endIndex = isValidHtmlTagAttributeName(text, startIndex); !ok {
		return false, isComplete, endIndex
	} else if isComplete {
		return true, true, endIndex
	}

	if endIndex < len(text) && text[endIndex] == '=' {
		if ok, endIndex = isValidHtmlTagAttributeValue(text, endIndex+1); !ok {
			return false, false, endIndex
		}
	}

	if ok, endIndex = skipSpaces(text, endIndex); !ok {
		return false, false, endIndex
	}
	if ok, endIndex = isHtmlTagComplete(text, endIndex); ok {
		return true, true, endIndex
	}

	return true, false, endIndex
}

func isValidHtmlTagAttributeName(text string, startIndex int) (ok, isComplete bool, endIndex int) {
	if !isValidFirstCharacterOfHtmlTagAttributeName(text[startIndex]) {
		return false, false, startIndex
	}

	for i := startIndex + 1; i < len(text); i++ {
		if !isValidCharacterOfHtmlTagNameAttributeName(text[i]) {
			if ok, endIndex = skipSpaces(text, i); !ok {
				return false, false, endIndex
			}

			if ok, endIndex = isHtmlTagComplete(text, endIndex); ok {
				return true, true, endIndex
			}

			return true, false, endIndex
		}
	}

	return true, false, len(text)
}

func isValidHtmlTagAttributeValue(text string, startIndex int) (ok bool, endIndex int) {
	if ok, endIndex = skipSpaces(text, startIndex); !ok {
		return false, endIndex
	}

	startIndex = endIndex

	if startIndex < len(text) {
		if text[startIndex] == '\'' {
			if ok, endIndex = validateHtmlTagSingleQuotedAttributeValue(text, startIndex+1); !ok {
				return false, endIndex
			}
		} else if text[startIndex] == '"' {
			if ok, endIndex = validateHtmlTagDoubleQuotedAttributeValue(text, startIndex+1); !ok {
				return false, endIndex
			}
		} else {
			if ok, endIndex = validateHtmlTagUnquotedAttributeValue(text, startIndex); !ok {
				return false, endIndex
			}
		}
	}

	return true, endIndex
}

func validateHtmlTagSingleQuotedAttributeValue(text string, startIndex int) (ok bool, endIndex int) {
	for i, c := range text[startIndex:] {
		if c == '\'' {
			return true, startIndex + i + 1
		}
	}

	return false, len(text)
}

func validateHtmlTagDoubleQuotedAttributeValue(text string, startIndex int) (ok bool, endIndex int) {
	for i, c := range text[startIndex:] {
		if c == '"' {
			return true, startIndex + i + 1
		}
	}

	return false, len(text)
}

func validateHtmlTagUnquotedAttributeValue(text string, startIndex int) (ok bool, endIndex int) {
	length := 0

	for i, c := range text[startIndex:] {
		switch c {
		case '"', '\'', '=', '<', '`':
			return false, startIndex + i
		case '>':
			if length > 0 {
				return true, startIndex + i
			}
			return false, startIndex + i
		case ' ', '\t', '\n':
			return true, startIndex + i
		}

		length++
	}

	if length > 0 {
		return true, len(text)
	}

	return false, len(text)
}

func isHtmlTagComplete(text string, startIndex int) (ok bool, endIndex int) {
	if startIndex >= len(text) {
		return false, len(text)
	}

	if text[startIndex] == '>' {
		return true, startIndex + 1
	}

	if text[startIndex] == '/' && startIndex+1 < len(text) && text[startIndex+1] == '>' {
		return true, startIndex + 2
	}

	return false, startIndex
}

func isValidFirstCharacterOfHtmlTagName(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isValidCharacterOfHtmlTagName(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || c == '-'
}

func isValidFirstCharacterOfHtmlTagAttributeName(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || c == '_' || c == ':'
}

func isValidCharacterOfHtmlTagNameAttributeName(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') || c == '_' || c == '.' || c == ':' || c == '-'
}
