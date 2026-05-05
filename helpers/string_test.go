package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_IsPunctuation(t *testing.T) {
	asciiPunctuations := "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
	for _, c := range asciiPunctuations {
		assert.True(t, IsPunctuation(c))
	}

	others := "‰‱‵‶‷⁈⁋⁕⁘⁝⁞₤€₿⭠⭡⭢⭣漢，、あ※"
	for _, c := range others {
		assert.False(t, IsPunctuation(c))
	}
}

func Test_IsPunctuationByte(t *testing.T) {
	asciiPunctuations := "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
	for i := 0; i < len(asciiPunctuations); i++ {
		assert.True(t, IsPunctuationByte(asciiPunctuations[i]))
	}

	others := "‰‱‵‶‷⁈⁋⁕⁘⁝⁞₤€₿⭠⭡⭢⭣漢，、あ※"
	for i := 0; i < len(others); i++ {
		assert.False(t, IsPunctuationByte(others[i]))
	}
}

func Test_IsLetter(t *testing.T) {
	asciiLetters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, c := range asciiLetters {
		assert.True(t, IsLetter(c))
	}

	others := `漢，、あ※0123!"#$αβγδε`
	for _, c := range others {
		assert.False(t, IsLetter(c))
	}
}

func Test_IsLetterByte(t *testing.T) {
	asciiLetters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := 0; i < len(asciiLetters); i++ {
		assert.True(t, IsLetterByte(asciiLetters[i]))
	}

	others := `漢，、あ※0123!"#$αβγδε`
	for i := 0; i < len(others); i++ {
		assert.False(t, IsLetterByte(others[i]))
	}
}

func Test_IsLetterOrDigit(t *testing.T) {
	asciiLettersAndDigits := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for _, c := range asciiLettersAndDigits {
		assert.True(t, IsLetterOrDigit(c))
	}

	others := `漢，、あ※!"#$αβγδε`
	for _, c := range others {
		assert.False(t, IsLetterOrDigit(c))
	}
}

func Test_IsLetterOrDigitByte(t *testing.T) {
	asciiLettersAndDigits := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for i := 0; i < len(asciiLettersAndDigits); i++ {
		assert.True(t, IsLetterOrDigitByte(asciiLettersAndDigits[i]))
	}

	others := `漢，、あ※!"#$αβγδε`
	for i := 0; i < len(others); i++ {
		assert.False(t, IsLetterOrDigitByte(others[i]))
	}
}

func Test_IsControl(t *testing.T) {
	asciiControls := "\x00\x01\x02\x03\x04\x05\x06\a\b\t\n\v\f\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f"
	for _, c := range asciiControls {
		assert.True(t, IsControl(c))
	}

	others := `abcdeABCDE漢，、あ※0123!"#$αβγδε`
	for _, c := range others {
		assert.False(t, IsControl(c))
	}
}

func Test_IsControlByte(t *testing.T) {
	asciiControls := "\x00\x01\x02\x03\x04\x05\x06\a\b\t\n\v\f\r\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f"
	for i := 0; i < len(asciiControls); i++ {
		assert.True(t, IsControlByte(asciiControls[i]))
	}

	others := `abcdeABCDE漢，、あ※0123!"#$αβγδε`
	for i := 0; i < len(others); i++ {
		assert.False(t, IsControlByte(others[i]))
	}
}

func Test_IsSpace(t *testing.T) {
	chars := "!#$%&'()*+,-./:;<=>?@[]^_`{|}~漢，、あ※αβγδε"
	for _, c := range chars {
		assert.False(t, IsSpace(c))
	}

	assert.True(t, IsSpace(' '))
	assert.True(t, IsSpace('\t'))
	assert.True(t, IsSpace('\n'))
}

func Test_IsSpaceByte(t *testing.T) {
	chars := "!#$%&'()*+,-./:;<=>?@[]^_`{|}~漢，、あ※αβγδε"
	for i := 0; i < len(chars); i++ {
		assert.False(t, IsSpaceByte(chars[i]))
	}

	assert.True(t, IsSpaceByte(' '))
	assert.True(t, IsSpaceByte('\t'))
	assert.True(t, IsSpaceByte('\n'))
}

func Test_IsNotSpace(t *testing.T) {
	chars := "!#$%&'()*+,-./:;<=>?@[]^_`{|}~漢，、あ※αβγδε"
	for _, c := range chars {
		assert.True(t, IsNotSpace(c))
	}

	assert.False(t, IsNotSpace(' '))
	assert.False(t, IsNotSpace('\t'))
	assert.False(t, IsNotSpace('\n'))
}

func Test_IsNotSpaceByte(t *testing.T) {
	chars := "!#$%&'()*+,-./:;<=>?@[]^_`{|}~漢，、あ※αβγδε"
	for i := 0; i < len(chars); i++ {
		assert.True(t, IsNotSpaceByte(chars[i]))
	}

	assert.False(t, IsNotSpaceByte(' '))
	assert.False(t, IsNotSpaceByte('\t'))
	assert.False(t, IsNotSpaceByte('\n'))
}
