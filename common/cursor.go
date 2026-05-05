package common

import (
	"unicode/utf8"
)

type Cursor struct {
	content string
	length  int

	// The character position of content (0 <= index <= length - 1).
	index int

	// Current character.
	char rune
}

func NewCursor(content string) *Cursor {
	c := &Cursor{
		content: content,
		length:  len(content),
		index:   0,
		char:    0,
	}

	if char, size := utf8.DecodeRuneInString(content); size > 0 {
		c.char = char
	}

	return c
}

func (c *Cursor) Current() rune {
	return c.char
}

func (c *Cursor) Previous() rune {
	if c.index > 0 {
		if c.index == c.length {
			if char, size := utf8.DecodeLastRuneInString(c.content); size > 0 {
				return char
			}
		}

		if char, size := utf8.DecodeLastRuneInString(c.content[:c.index]); size > 0 {
			return char
		}
	}

	return 0
}

func (c *Cursor) Index() int {
	return c.index
}

func (c *Cursor) Length() int {
	return c.length
}

func (c *Cursor) Advance(count int) rune {
	if c.index == c.length || count <= 0 {
		return c.char
	}

	startIndex := c.index + utf8.RuneLen(c.char)

	for index, char := range c.content[startIndex:] {
		count--

		if count == 0 {
			c.index = startIndex + index
			c.char = char
			break
		}
	}

	if count > 0 {
		c.index = c.length
		c.char = 0
	}

	return c.char
}

func (c *Cursor) AdvanceTo(index int) rune {
	if index == c.index {
		return c.char
	}

	if index < 0 {
		index = 0
	}

	if index >= c.length {
		c.index = c.length
		c.char = 0
	} else if char, size := utf8.DecodeRuneInString(c.content[index:]); size > 0 {
		c.index = index
		c.char = char
	}

	return c.char
}

func (c *Cursor) AdvanceToEnd() {
	c.index = c.length
	c.char = 0
}

func (c *Cursor) Peek(count int) (char rune) {
	if c.index == c.length || count <= 0 {
		return c.char
	}

	for _, char = range c.content[c.index+utf8.RuneLen(c.char):] {
		count--

		if count == 0 {
			return char
		}
	}

	return 0
}

func (c *Cursor) Tail() string {
	return c.content[c.index:]
}

func (c *Cursor) Slice(startIndex, endIndex int) string {
	if endIndex > c.length {
		endIndex = c.length
	}

	return c.content[startIndex:endIndex]
}

func (c *Cursor) Clone() *Cursor {
	return &Cursor{
		content: c.content,
		length:  c.length,
		index:   c.index,
		char:    c.char,
	}
}

func (c *Cursor) Sync(from *Cursor) {
	c.content = from.content
	c.length = from.length
	c.index = from.index
	c.char = from.char
}
