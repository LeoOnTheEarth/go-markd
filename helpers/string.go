package helpers

import (
	"unicode"
)

// IsPunctuation checks ASCII punctuation characters.
func IsPunctuation(rune rune) bool {
	return rune <= unicode.MaxASCII && (ascii[uint8(rune)]&pP != 0 || ascii[uint8(rune)]&pS != 0)
}

// IsPunctuationByte checks ASCII punctuation characters.
func IsPunctuationByte(b byte) bool {
	return b <= unicode.MaxASCII && (ascii[b]&pP != 0 || ascii[b]&pS != 0)
}

// IsLetter checks ASCII letter characters (a-zA-Z).
func IsLetter(rune rune) bool {
	return rune <= unicode.MaxASCII && ascii[uint8(rune)]&pL != 0
}

// IsLetterByte checks ASCII letter characters (a-zA-Z).
func IsLetterByte(b byte) bool {
	return b <= unicode.MaxASCII && ascii[b]&pL != 0
}

// IsLetterOrDigit checks ASCII letter (a-zA-Z) or digit (0-9) characters.
func IsLetterOrDigit(rune rune) bool {
	return rune <= unicode.MaxASCII && ascii[uint8(rune)]&pLN != 0
}

// IsLetterOrDigitByte checks ASCII letter (a-zA-Z) or digit (0-9) characters.
func IsLetterOrDigitByte(b byte) bool {
	return b <= unicode.MaxASCII && ascii[b]&pLN != 0
}

// IsControl checks ASCII control characters.
func IsControl(rune rune) bool {
	return rune <= unicode.MaxASCII && (ascii[uint8(rune)]&pC != 0)
}

// IsControlByte checks ASCII control characters.
func IsControlByte(b byte) bool {
	return b <= unicode.MaxASCII && (ascii[b]&pC != 0)
}

// IsSpace checks character is ' ', '\t', or '\n'.
func IsSpace(rune rune) bool {
	return rune == ' ' || rune == '\t' || rune == '\n'
}

// IsSpaceByte checks character is ' ', '\t', or '\n'.
func IsSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n'
}

// IsNotSpace checks character is not ' ', '\t', and '\n'.
func IsNotSpace(rune rune) bool {
	return rune != ' ' && rune != '\t' && rune != '\n'
}

// IsNotSpaceByte checks character is not ' ', '\t', and '\n'.
func IsNotSpaceByte(b byte) bool {
	return b != ' ' && b != '\t' && b != '\n'
}
