package common

import (
	"strings"
	"unicode/utf8"
)

type LineCursor struct {
	Cursor

	// A character which is not space, tab, or newline after index position.
	mark      rune
	markIndex int

	// The number of rune characters before index position (column[0] >= column[1]).
	// column[0]: partial count
	// column[1]: full count
	column []int

	// The number of spaces after index position.
	indent int

	isBlank bool

	lineNumber int
}

func NewLineCursor(line string, lineNumber int) *LineCursor {
	c := &LineCursor{
		Cursor: Cursor{
			content: line,
			length:  len(line),
			index:   0,
			char:    0,
		},
		mark:       0,
		markIndex:  -1,
		column:     make([]int, 2),
		indent:     0,
		isBlank:    false,
		lineNumber: lineNumber,
	}

	if char, size := utf8.DecodeRuneInString(line); size > 0 {
		c.char = char
	}

	c.Cut()

	return c
}

func (c *LineCursor) Mark() rune {
	c.Cut()

	return c.mark
}

func (c *LineCursor) MarkIndex() int {
	c.Cut()

	return c.markIndex
}

func (c *LineCursor) Indent() int {
	c.Cut()

	return c.indent
}

func (c *LineCursor) IsBlank() bool {
	c.Cut()

	return c.isBlank
}

func (c *LineCursor) LineNumber() int {
	return c.lineNumber
}

func (c *LineCursor) AdvanceToNextMark() rune {
	c.Cut()

	if c.index != c.markIndex && c.index != c.length {
		c.index = c.markIndex
		c.char = c.mark
		c.column[0] += c.indent
		c.column[1] = c.column[0]
	}

	return c.char
}

func (c *LineCursor) Advance(count int) rune {
	if c.index == c.length || count <= 0 {
		return c.char
	}

	for index, char := range c.content[c.index:] {
		count--

		if count == -1 {
			c.index += index
			c.char = char
			break
		}

		if char == '\t' {
			c.column[1] += 4 - c.column[1]%4
		} else {
			c.column[1]++
		}
	}

	if count > -1 {
		c.index = c.length
		c.char = 0
	}

	c.column[0] = c.column[1]
	c.markIndex = -1

	return c.char
}

func (c *LineCursor) AdvanceTo(index int) rune {
	if index == c.index {
		return c.char
	}

	if index < 0 {
		index = 0
	}

	startIndex := index

	if index < c.index {
		startIndex = 0
		c.column[1] = 0
	} else {
		startIndex = c.index
	}

	for i, char := range c.content[startIndex:] {
		if startIndex+i == index {
			c.index = index
			c.char = char
			break
		}

		if char == '\t' {
			c.column[1] += 4 - c.column[1]%4
		} else {
			c.column[1]++
		}
	}

	if index >= c.length {
		c.index = c.length
		c.char = 0
	}

	c.column[0] = c.column[1]
	c.markIndex = -1

	return c.char
}

func (c *LineCursor) AdvanceSpaces(count int) (spaceCount int) {
	if count <= 0 {
		return 0
	}

	oldIndex := c.index

	for {
		if c.char == ' ' {
			c.column[0]++
			c.column[1] = c.column[0]
			c.index++
			if char, size := utf8.DecodeRuneInString(c.content[c.index:]); size > 0 {
				c.char = char
			} else {
				c.char = rune(0)
			}
			spaceCount++
		} else if c.char == '\t' {
			spaces := 4 - c.column[0]%4

			if spaces > (count - spaceCount) {
				c.column[0] += count - spaceCount
				spaceCount = count
			} else {
				c.column[0] += spaces
				c.column[1] = c.column[0]
				c.index++
				if char, size := utf8.DecodeRuneInString(c.content[c.index:]); size > 0 {
					c.char = char
				} else {
					c.char = rune(0)
				}
				spaceCount += spaces
			}
		} else {
			break
		}

		if count == spaceCount {
			break
		}
	}

	if oldIndex != c.index {
		c.markIndex = -1
	}

	return spaceCount
}

func (c *LineCursor) AdvanceToEnd() {
	c.Cursor.AdvanceToEnd()
	c.markIndex = -1
}

func (c *LineCursor) Tail() string {
	b := strings.Builder{}

	if c.char == '\t' && c.column[0] > c.column[1] {
		for count := 4 - c.column[0] + c.column[1]; count > 0; count-- {
			b.WriteByte(' ')
		}
		b.WriteString(c.content[c.index+1:])

		return b.String()
	}

	return c.content[c.index:]
}

func (c *LineCursor) Cut() {
	if c.markIndex > -1 {
		return
	}

	c.isBlank = true

	if c.index == c.length {
		c.mark = 0
		c.indent = 0
	} else {
		column := c.column[0]

		for index, char := range c.content[c.index:] {
			if char == ' ' {
				column++
			} else if char == '\t' {
				column += 4 - (column % 4)
			} else {
				c.mark = char
				c.markIndex = c.index + index
				c.isBlank = false
				break
			}
		}

		if c.isBlank {
			c.mark = 0
		}

		c.indent = column - c.column[0]
	}
}

func (c *LineCursor) Clone() *LineCursor {
	cursor := &LineCursor{
		Cursor: Cursor{
			content: c.content,
			length:  c.length,
			index:   c.index,
			char:    c.char,
		},
		mark:       c.mark,
		markIndex:  c.markIndex,
		column:     make([]int, 2),
		indent:     c.indent,
		isBlank:    c.isBlank,
		lineNumber: c.lineNumber,
	}

	cursor.column[0] = c.column[0]
	cursor.column[1] = c.column[1]

	return cursor
}

func (c *LineCursor) Sync(from *LineCursor) {
	c.content = from.content
	c.length = from.length
	c.index = from.index
	c.char = from.char
	c.mark = from.mark
	c.markIndex = from.markIndex
	c.column[0] = from.column[0]
	c.column[1] = from.column[1]
	c.indent = from.indent
	c.isBlank = from.isBlank
}
