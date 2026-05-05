package helpers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_ParseHtmlTagName(t *testing.T) {
	cases := []struct {
		text         string
		ok           bool
		isClosingTag bool
		isComplete   bool
		tagName      string
		endIndex     int
	}{
		{"<", false, false, false, "", 0},
		{"!<", false, false, false, "", 0},
		{"</", false, true, false, "", 1},
		{"<=", false, false, false, "", 1},
		{"</=", false, true, false, "", 2},
		{"<foo123", true, false, false, "foo123", 7},
		{"</foo123", true, true, false, "foo123", 8},
		{"<foo ", true, false, false, "foo", 4},
		{"</foo ", true, true, false, "foo", 5},
		{"</foo\t", true, true, false, "foo", 5},
		{"<foo\t", true, false, false, "foo", 4},
		{"<foo\n", true, false, false, "foo", 4},
		{"</foo\n", true, true, false, "foo", 5},
		{"<foo_123", false, false, false, "", 4},
		{"</foo_123", false, true, false, "", 5},
		{"<foo>", true, false, true, "foo", 5},
		{"<foo/>", true, false, true, "foo", 6},
		{"<foo-bar", true, false, false, "foo-bar", 8},
		{"<FOO-bar", true, false, false, "foo-bar", 8},
		{"<Foo-123", true, false, false, "foo-123", 8},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %s", index, c.text)
		ok, isClosingTag, isComplete, tagName, endIndex := ParseHtmlTagName(c.text)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.isClosingTag, isClosingTag, message)
		assert.Equal(t, c.isComplete, isComplete, message)
		assert.Equal(t, c.tagName, tagName, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_ValidateHtmlOpenAndClosingTag(t *testing.T) {
	cases := []struct {
		text         string
		startIndex   int
		isClosingTag bool
		isComplete   bool
		ok           bool
		endIndex     int
	}{
		{"<foo>", 5, false, true, true, 5},
		{"<foo \t\n >", 4, false, false, true, 9},
		{"</foo>", 6, true, true, true, 6},
		{"</foo \t >", 5, true, false, true, 9},
		{"<foo/>", 6, false, true, true, 6},
		{"<foo \t\n />", 4, false, false, true, 10},
		{"</foo/>", 7, true, true, true, 7},
		{"</foo \t />", 5, true, false, true, 10},
		// not a completed tag
		{"<foo \t\n ", 4, false, false, false, 8},
		{"</foo \t\n ", 5, true, false, false, 7},
		{"</foo \t ", 5, true, false, false, 8},
		// invalid attribute name
		{"<foo !k=v>", 4, false, false, false, 5},
		{"</foo !k=v>", 5, true, false, false, 6},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %s", index, c.text)
		ok, endIndex := ValidateHtmlOpenAndClosingTag(c.text, c.startIndex, c.isClosingTag, c.isComplete)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_ParseHtmlTagAttributes(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		isComplete bool
		endIndex   int
	}{
		{`<div 	bar= 123  >  `, 4, true, true, 17},
		{`<div 	bar= 123 />  `, 4, true, true, 17},
		{`<div 	bar= 123  foo= bar  >  `, 4, true, true, 27},
		{`<div 	bar= 123  foo= bar />  `, 4, true, true, 27},
		{`<div 	bar= "123"  >  `, 4, true, true, 19},
		{`<div 	bar= "123" />  `, 4, true, true, 19},
		{`<div 	bar= "123" foo="bar"  >  `, 4, true, true, 29},
		{`<div 	bar= "123" foo="bar" />  `, 4, true, true, 29},
		{`<div 	bar= '123'  >  `, 4, true, true, 19},
		{`<div 	bar= '123' />  `, 4, true, true, 19},
		{`<div 	bar= '123' foo='bar'  >  `, 4, true, true, 29},
		{`<div 	bar= '123' foo='bar' />  `, 4, true, true, 29},
		{`<div 	bar= 123  `, 4, true, false, 16},
		{`<div 	bar= "123"  `, 4, true, false, 18},
		{`<div 	bar= '123'  `, 4, true, false, 18},
		{`<div 	bar  `, 4, true, false, 11},
		{`<div 	:  `, 4, true, false, 9},
		{`<div 	bar >  `, 4, true, true, 11},
		{`<div 	: >  `, 4, true, true, 9},
		{`<div 	bar />  `, 4, true, true, 12},
		{`<div 	: />  `, 4, true, true, 10},
		{`<div  >  `, 4, true, true, 7},
		{`<div />  `, 4, true, true, 7},
		{`<div :=x>  `, 4, true, true, 9},
		{`<div :=/>  `, 4, true, true, 9},
		{`<div :=bar`, 4, true, false, 10},
		{"<div \n bar \n = \n abc  ", 4, true, false, 22},
		{"<div \n \n  ", 4, false, false, 7},
		{"<div \n bar \n \n = \n abc  ", 4, false, false, 13},
		{"<div \n bar \n = \n \n abc  ", 4, false, false, 17},
		{"<div \n bar \n = \n abc \n\n  ", 4, false, false, 22},
		{"<div -bar=123 ", 4, false, false, 5},
		{"<div b@r=123 ", 4, false, false, 6},
		{"<div bar==123 ", 4, false, false, 9},
		{"<div bar=> ", 4, false, false, 9},
		{"<div bar='123", 4, false, false, 13},
		{`<div bar="123`, 4, false, false, 13},
		{`<div bar="123"foo="223"`, 4, false, false, 14},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, isComplete, endIndex := ValidateHtmlTagAttributes(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.isComplete, isComplete, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_validateHtmlTagAttribute(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		isComplete bool
		endIndex   int
	}{
		{"<div foo>", 5, true, true, 9},
		{"<div foo bar>", 9, true, true, 13},
		{"<div foo=bar>", 5, true, true, 13},
		{"<div foo=bar bar=foo>", 5, true, false, 13},
		{"<div foo=bar bar=foo>", 13, true, true, 21},
		{"<div foo=bar", 5, true, false, 12},
		// startIndex >= len(text)
		{"<div", 4, false, false, 4},
		{"<div", 5, false, false, 5},
		// invalid attribute name
		{"<div !foo=123>", 5, false, false, 5},
		{"<div f!oo=123>", 5, true, false, 6},
		// invalid attribute value
		{"<div foo=b'ar>", 5, false, false, 10},
		// invalid newlines
		{"<div foo=bar \n\n>", 5, false, false, 14},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, isComplete, endIndex := validateHtmlTagAttribute(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.isComplete, isComplete, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_isValidHtmlTagAttributeName(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		isComplete bool
		endIndex   int
	}{
		{`<div foo="bar">`, 5, true, false, 8},
		{"<div foo \t\n", 5, true, false, 11},
		{"<div foo \t\n>", 5, true, true, 12},
		{`<div foo`, 5, true, false, 8},
		// invalid first character
		{`<div !foo="bar">`, 5, false, false, 5},
		// invalid second character
		{`<div f!oo="bar">`, 5, true, false, 6},
		// invalid spaces
		{"<div foo\n\n='bar'>", 5, false, false, 9},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, isComplete, endIndex := isValidHtmlTagAttributeName(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.isComplete, isComplete, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_isValidHtmlTagAttributeValue(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"<div foo='bar'>", 9, true, 14},
		{"<div foo='bar' >", 9, true, 14},
		{`<div foo="bar">`, 9, true, 14},
		{`<div foo="bar" >`, 9, true, 14},
		{"<div foo=bar>", 9, true, 12},
		{"<div foo=bar >", 9, true, 12},
		{"<div foo= \t\n'bar'>", 9, true, 17},
		{"<div foo= \t\n'bar' >", 9, true, 17},
		{"<div foo= \t\n\"bar\">", 9, true, 17},
		{"<div foo= \t\n\"bar\" >", 9, true, 17},
		{"<div foo= \t\nbar>", 9, true, 15},
		{"<div foo= \t\nbar >", 9, true, 15},
		// invalid spaces
		{"<div foo= \t\n\n'bar'>", 9, false, 12},
		// invalid single quoted value
		{"<div foo='bar>", 9, false, 14},
		// invalid double quoted value
		{`<div foo="bar>`, 9, false, 14},
		// invalid unquoted value
		{"<div foo=b'ar>", 9, false, 10},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, endIndex := isValidHtmlTagAttributeValue(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_validateHtmlTagSingleQuotedAttributeValue(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"<div foo='bar'>", 10, true, 14},
		{"<div foo='bar' >", 10, true, 14},
		{`<div foo='"bar"' >`, 10, true, 16},
		{"<div foo=''>", 10, true, 11},
		{"<div foo='bar  ", 10, false, 15},
		{"<div foo='     ", 10, false, 15},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, endIndex := validateHtmlTagSingleQuotedAttributeValue(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_validateHtmlTagDoubleQuotedAttributeValue(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{`<div foo="bar">`, 10, true, 14},
		{`<div foo="bar" >`, 10, true, 14},
		{`<div foo="'bar'" >`, 10, true, 16},
		{`<div foo="">`, 10, true, 11},
		{`<div foo="bar  `, 10, false, 15},
		{`<div foo="     `, 10, false, 15},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, endIndex := validateHtmlTagDoubleQuotedAttributeValue(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_validateHtmlTagUnquotedAttributeValue(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"<div foo=bar>", 9, true, 12},
		{"<div foo=bar >", 9, true, 12},
		{"<div foo=bar\tbar=foo>", 9, true, 12},
		{"<div foo=bar\nbar=foo>", 9, true, 12},
		// invalid characters
		{`<div foo=b"ar>`, 9, false, 10},
		{`<div foo=b'ar>`, 9, false, 10},
		{`<div foo=b=ar>`, 9, false, 10},
		{`<div foo=b<ar>`, 9, false, 10},
		{"<div foo=b`ar>", 9, false, 10},
		// value is empty
		{"<div foo=>", 9, false, 9},
		{"<div foo=", 9, false, 9},
		// invalid close mark
		{"<div foo=bar", 9, true, 12},
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, endIndex := validateHtmlTagUnquotedAttributeValue(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_isHtmlTagComplete(t *testing.T) {
	cases := []struct {
		text       string
		startIndex int
		ok         bool
		endIndex   int
	}{
		{"  >", 3, false, 3}, // Invalid startIndex
		{"  >", 4, false, 3}, // Invalid startIndex
		{"  >", 5, false, 3}, // Invalid startIndex
		{"  >", 2, true, 3},
		{"  >  ", 2, true, 3},
		{"  />", 2, true, 4},
		{"  />  ", 2, true, 4},
		{"  ]", 3, false, 3},    // Invalid startIndex & invalid end character
		{"  ]", 4, false, 3},    // Invalid startIndex & invalid end character
		{"  ]", 5, false, 3},    // Invalid startIndex & invalid end character
		{"  ]", 2, false, 2},    // Invalid end character
		{"  ]  ", 2, false, 2},  // Invalid end character
		{"  /]", 2, false, 2},   // Invalid end character
		{"  /]  ", 2, false, 2}, // Invalid end character
	}

	for index, c := range cases {
		message := fmt.Sprintf("Case[%d] %q", index, c.text)
		ok, endIndex := isHtmlTagComplete(c.text, c.startIndex)

		assert.Equal(t, c.ok, ok, message)
		assert.Equal(t, c.endIndex, endIndex, message)
	}
}

func Test_isValidFirstCharacterOfHtmlTagName(t *testing.T) {
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := 0; i < len(valid); i++ {
		assert.True(t, isValidFirstCharacterOfHtmlTagName(valid[i]))
	}

	invalid := "0123456789~!@#$%^&*()+{}|<>?"
	for i := 0; i < len(invalid); i++ {
		assert.False(t, isValidFirstCharacterOfHtmlTagName(invalid[i]))
	}
}

func Test_isValidCharacterOfHtmlTagName(t *testing.T) {
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"
	for i := 0; i < len(valid); i++ {
		assert.True(t, isValidCharacterOfHtmlTagName(valid[i]))
	}

	invalid := "_.:~!@#$%^&*()+{}|<>?"
	for i := 0; i < len(invalid); i++ {
		assert.False(t, isValidCharacterOfHtmlTagName(invalid[i]))
	}
}

func Test_isValidFirstCharacterOfHtmlTagAttributeName(t *testing.T) {
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_:"
	for i := 0; i < len(valid); i++ {
		assert.True(t, isValidFirstCharacterOfHtmlTagAttributeName(valid[i]))
	}

	invalid := "0123456789~!@#$%^&*()+{}|<>?.-"
	for i := 0; i < len(invalid); i++ {
		assert.False(t, isValidFirstCharacterOfHtmlTagAttributeName(invalid[i]))
	}
}

func Test_isValidCharacterOfHtmlTagNameAttributeName(t *testing.T) {
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.:-"
	for i := 0; i < len(valid); i++ {
		assert.True(t, isValidCharacterOfHtmlTagNameAttributeName(valid[i]))
	}

	invalid := "~!@#$%^&*()+{}|<>?"
	for i := 0; i < len(invalid); i++ {
		assert.False(t, isValidCharacterOfHtmlTagNameAttributeName(invalid[i]))
	}
}
