package common

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewLineCursor(t *testing.T) {
	cases := []struct {
		line       string
		char       rune
		mark       rune
		markIndex  int
		indent     int
		isBlank    bool
		lineNumber int
	}{
		{"> foobar", '>', '>', 0, 0, false, 1},
		{"  > foobar", ' ', '>', 2, 2, false, 2},
		{"  \t  > foobar", ' ', '>', 5, 6, false, 3},
		{"  \t  ", ' ', rune(0), -1, 6, true, 4},
		{"", rune(0), rune(0), -1, 0, true, 5},
	}

	for _, c := range cases {
		cursor := NewLineCursor(c.line, c.lineNumber)

		assert.Equal(t, c.line, cursor.content)
		assert.Equal(t, len(c.line), cursor.length)
		assert.Equal(t, len(c.line), cursor.Length())
		assert.Equal(t, 0, cursor.index)
		assert.Equal(t, 0, cursor.Index())
		assert.Equal(t, c.char, cursor.char)
		assert.Equal(t, c.char, cursor.Current())
		assert.Equal(t, c.mark, cursor.mark)
		assert.Equal(t, c.mark, cursor.Mark())
		assert.Equal(t, c.markIndex, cursor.markIndex)
		assert.Equal(t, c.markIndex, cursor.MarkIndex())
		assert.Equal(t, c.indent, cursor.indent)
		assert.Equal(t, c.indent, cursor.Indent())
		assert.Equal(t, c.isBlank, cursor.isBlank)
		assert.Equal(t, c.isBlank, cursor.IsBlank())
		assert.Equal(t, 0, cursor.column[0])
		assert.Equal(t, 0, cursor.column[1])
		assert.Equal(t, c.lineNumber, cursor.LineNumber())
	}
}

func Test_LineCursor_AdvanceToNextMark(t *testing.T) {
	c := NewLineCursor("  >  >  foobar", 1)

	assert.Equal(t, ' ', c.Current())
	assert.Equal(t, '>', c.Mark())
	assert.Equal(t, 2, c.MarkIndex())
	assert.Equal(t, 2, c.Indent())
	assert.Equal(t, false, c.IsBlank())
	assert.Equal(t, 0, c.column[0])
	assert.Equal(t, 0, c.column[1])

	c.AdvanceToNextMark()

	assert.Equal(t, '>', c.Current())
	assert.Equal(t, '>', c.Mark())
	assert.Equal(t, 2, c.MarkIndex())
	assert.Equal(t, 2, c.Indent())
	assert.Equal(t, false, c.IsBlank())
	assert.Equal(t, 2, c.column[0])
	assert.Equal(t, 2, c.column[1])

	c.Advance(1)
	c.AdvanceSpaces(1)

	assert.Equal(t, ' ', c.Current())
	assert.Equal(t, '>', c.Mark())
	assert.Equal(t, 5, c.MarkIndex())
	assert.Equal(t, 1, c.Indent())
	assert.Equal(t, false, c.IsBlank())
	assert.Equal(t, 4, c.column[0])
	assert.Equal(t, 4, c.column[1])

	c.AdvanceToNextMark()

	assert.Equal(t, '>', c.Current())
	assert.Equal(t, '>', c.Mark())
	assert.Equal(t, 5, c.MarkIndex())
	assert.Equal(t, 1, c.Indent())
	assert.Equal(t, false, c.IsBlank())
	assert.Equal(t, 5, c.column[0])
	assert.Equal(t, 5, c.column[1])
}

func Test_LineCursor_Advance(t *testing.T) {
	cases := []struct {
		content     string
		advance     int
		index       int
		returnValue rune
		markIndex   int
		column0     int
		column1     int
	}{
		{"> foo", -1, 0, '>', 0, 0, 0},
		{"> foo", -10, 0, '>', 0, 0, 0},
		{"> foo", 0, 0, '>', 0, 0, 0},
		{"> foo", 1, 1, ' ', -1, 1, 1},
		{"> foo", 2, 2, 'f', -1, 2, 2},
		{"> foo", 3, 3, 'o', -1, 3, 3},
		{"> foo", 5, 5, rune(0), -1, 5, 5},
		{"> foo", 10, 5, rune(0), -1, 5, 5},
		{"> \t foo", 4, 4, 'f', -1, 5, 5},
		{"> \t foo", 5, 5, 'o', -1, 6, 6},
		{"> \t \n foo", 6, 6, 'f', -1, 7, 7},
		{"> \t \n foo", 9, 9, rune(0), -1, 10, 10},
		{"> \t \n foo", 10, 9, rune(0), -1, 10, 10},
	}

	for i, c := range cases {
		cursor := NewLineCursor(c.content, 1)
		char := cursor.Advance(c.advance)
		message := fmt.Sprintf("case[%d] %q", i, c.content)

		assert.Equal(t, c.index, cursor.index, message)
		assert.Equal(t, c.returnValue, char, message)
		assert.Equal(t, c.returnValue, cursor.char, message)
		assert.Equal(t, c.returnValue, cursor.Current(), message)
		assert.Equal(t, c.markIndex, cursor.markIndex, message)
		assert.Equal(t, c.column0, cursor.column[0], message)
		assert.Equal(t, c.column1, cursor.column[1], message)

		if c.returnValue == rune(0) {
			char = cursor.Advance(1)
			assert.Equal(t, rune(0), char, message)
		}
	}
}

func Test_LineCursor_AdvanceTo(t *testing.T) {
	cases := []struct {
		content     string
		advance     int
		newIndex    int
		index       int
		returnValue rune
		markIndex   int
		column0     int
		column1     int
	}{
		{"> foo", 2, 2, 2, 'f', 2, 2, 2},
		{"> foo", 0, -1, 0, '>', -1, 0, 0},
		{"> foo", 2, -1, 0, '>', -1, 0, 0},
		{"> foo", 2, 0, 0, '>', -1, 0, 0},
		{"> foo", 0, 5, 5, rune(0), -1, 5, 5},
		{"> foo", 3, 5, 5, rune(0), -1, 5, 5},
		{"> foo", 0, 6, 5, rune(0), -1, 5, 5},
		{"> foo", 5, 2, 2, 'f', -1, 2, 2},
		{">\tfoo", 1, 3, 3, 'o', -1, 5, 5},
		{"> foo bar", 3, 5, 5, ' ', -1, 5, 5},
		{"> あabc漢123", 2, 8, 8, '漢', -1, 6, 6},
	}

	for i, c := range cases {
		message := fmt.Sprintf("case[%d] %q", i, c.content)
		cursor := NewLineCursor(c.content, 1)
		cursor.Advance(c.advance)
		cursor.Cut()
		char := cursor.AdvanceTo(c.newIndex)

		assert.Equal(t, c.index, cursor.index, message)
		assert.Equal(t, c.returnValue, char, message)
		assert.Equal(t, c.returnValue, cursor.char, message)
		assert.Equal(t, c.returnValue, cursor.Current(), message)
		assert.Equal(t, c.markIndex, cursor.markIndex, message)
		assert.Equal(t, c.column0, cursor.column[0], message)
		assert.Equal(t, c.column1, cursor.column[1], message)
	}
}

func Test_LineCursor_AdvanceSpaces(t *testing.T) {
	cases := []struct {
		content    string
		advance    int
		spaces     int
		index      int
		char       rune
		column0    int
		column1    int
		spaceCount int
		markIndex  int
	}{
		{"> \t bar", 1, -1, 1, ' ', 1, 1, 0, 4},
		{"> \t bar", 1, 0, 1, ' ', 1, 1, 0, 4},
		{"> \t bar", 1, 1, 2, '\t', 2, 2, 1, -1},
		{"> \t bar", 1, 2, 2, '\t', 3, 2, 2, -1},
		{"> \t bar", 1, 3, 3, ' ', 4, 4, 3, -1},
		{"> \t bar", 1, 4, 4, 'b', 5, 5, 4, -1},
		{"> \t bar", 1, 5, 4, 'b', 5, 5, 4, -1},
		{"> \t bar", 2, 1, 2, '\t', 3, 2, 1, 4},
		{"> \t bar", 2, 2, 3, ' ', 4, 4, 2, -1},
		{"> \t bar", 2, 3, 4, 'b', 5, 5, 3, -1},
		{"> \t bar", 6, 1, 6, 'r', 7, 7, 0, 6},
		{"> \t bar", 7, 1, 7, rune(0), 8, 8, 0, -1},
		{"> \t bar", 7, 2, 7, rune(0), 8, 8, 0, -1},
		{"> \t bar ", 7, 1, 8, rune(0), 9, 9, 1, -1},
		{"> \t bar\t", 7, 1, 7, '\t', 9, 8, 1, -1},
		{"> \t bar\t", 7, 4, 8, rune(0), 12, 12, 4, -1},
	}

	for i, c := range cases {
		cursor := NewLineCursor(c.content, 1)
		cursor.Advance(c.advance)
		cursor.Cut()
		spaceCount := cursor.AdvanceSpaces(c.spaces)
		message := fmt.Sprintf("case[%d] %q", i, c.content)

		assert.Equal(t, c.index, cursor.index, message)
		assert.Equal(t, c.char, cursor.char, message)
		assert.Equal(t, c.char, cursor.Current(), message)
		assert.Equal(t, c.column0, cursor.column[0], message)
		assert.Equal(t, c.column1, cursor.column[1], message)
		assert.Equal(t, c.spaceCount, spaceCount, message)
		assert.Equal(t, c.markIndex, cursor.markIndex, message)
	}
}

func Test_LineCursor_AdvanceToEnd(t *testing.T) {
	cursor := NewLineCursor("  > foo", 1)
	cursor.AdvanceToEnd()

	assert.Equal(t, 7, cursor.index)
	assert.Equal(t, rune(0), cursor.char)
	assert.Equal(t, 2, cursor.indent)
	assert.Equal(t, false, cursor.isBlank)
	assert.Equal(t, '>', cursor.mark)
	assert.Equal(t, -1, cursor.markIndex)
	assert.Equal(t, 0, cursor.column[0])
	assert.Equal(t, 0, cursor.column[1])
}

func Test_LineCursor_Tail(t *testing.T) {
	cursor1 := NewLineCursor("\tあいう123", 1)
	cursor1.Advance(3)
	assert.Equal(t, "う123", cursor1.Tail())

	cursor2 := NewLineCursor("\tあいう123", 1)
	cursor2.AdvanceSpaces(2)
	assert.Equal(t, "  あいう123", cursor2.Tail())
}

func Test_LineCursor_Cut(t *testing.T) {
	cursor1 := NewLineCursor("   >\tfoo", 1)
	cursor1.Cut()

	assert.Equal(t, 0, cursor1.index)
	assert.Equal(t, '>', cursor1.mark)
	assert.Equal(t, 3, cursor1.markIndex)
	assert.Equal(t, 3, cursor1.indent)
	assert.Equal(t, false, cursor1.isBlank)
	assert.Equal(t, 0, cursor1.column[0])
	assert.Equal(t, 0, cursor1.column[1])

	cursor1.Advance(1)

	assert.Equal(t, 1, cursor1.index)
	assert.Equal(t, '>', cursor1.mark)
	assert.Equal(t, -1, cursor1.markIndex)
	assert.Equal(t, 3, cursor1.indent)
	assert.Equal(t, false, cursor1.isBlank)
	assert.Equal(t, 1, cursor1.column[0])
	assert.Equal(t, 1, cursor1.column[1])

	cursor1.Cut()

	assert.Equal(t, 1, cursor1.index)
	assert.Equal(t, '>', cursor1.mark)
	assert.Equal(t, 3, cursor1.markIndex)
	assert.Equal(t, 2, cursor1.indent)
	assert.Equal(t, false, cursor1.isBlank)
	assert.Equal(t, 1, cursor1.column[0])
	assert.Equal(t, 1, cursor1.column[1])

	cursor1.Advance(3)
	cursor1.AdvanceSpaces(1)

	assert.Equal(t, 4, cursor1.index)
	assert.Equal(t, '>', cursor1.mark)
	assert.Equal(t, -1, cursor1.markIndex)
	assert.Equal(t, 2, cursor1.indent)
	assert.Equal(t, false, cursor1.isBlank)
	assert.Equal(t, 5, cursor1.column[0])
	assert.Equal(t, 4, cursor1.column[1])

	cursor1.Cut()

	assert.Equal(t, 4, cursor1.index)
	assert.Equal(t, 'f', cursor1.mark)
	assert.Equal(t, 5, cursor1.markIndex)
	assert.Equal(t, 3, cursor1.indent)
	assert.Equal(t, false, cursor1.isBlank)
	assert.Equal(t, 5, cursor1.column[0])
	assert.Equal(t, 4, cursor1.column[1])

	cursor1.Advance(4)
	cursor1.Cut()

	assert.Equal(t, 8, cursor1.index)
	assert.Equal(t, rune(0), cursor1.mark)
	assert.Equal(t, -1, cursor1.markIndex)
	assert.Equal(t, 0, cursor1.indent)
	assert.Equal(t, true, cursor1.isBlank)
	assert.Equal(t, 11, cursor1.column[0])
	assert.Equal(t, 11, cursor1.column[1])

	cursor2 := NewLineCursor(">  \t  ", 1)
	cursor2.Advance(2)
	cursor2.Cut()

	assert.Equal(t, 2, cursor2.index)
	assert.Equal(t, rune(0), cursor2.mark)
	assert.Equal(t, -1, cursor2.markIndex)
	assert.Equal(t, 4, cursor2.indent)
	assert.Equal(t, true, cursor2.isBlank)
	assert.Equal(t, 2, cursor2.column[0])
	assert.Equal(t, 2, cursor2.column[1])
}

func Test_LineCursor_Clone(t *testing.T) {
	cursor1 := NewLineCursor(" > foo", 1)
	cursor1.Advance(3)
	cursor1.Cut()
	cursor2 := cursor1.Clone()

	assert.Equal(t, cursor1.content, cursor2.content)
	assert.Equal(t, cursor1.length, cursor2.length)
	assert.Equal(t, cursor1.index, cursor2.index)
	assert.Equal(t, cursor1.char, cursor2.char)
	assert.Equal(t, cursor1.mark, cursor2.mark)
	assert.Equal(t, cursor1.markIndex, cursor2.markIndex)
	assert.Equal(t, cursor1.column[0], cursor2.column[0])
	assert.Equal(t, cursor1.column[1], cursor2.column[1])
	assert.Equal(t, cursor1.indent, cursor2.indent)
	assert.Equal(t, cursor1.isBlank, cursor2.isBlank)
	assert.Equal(t, cursor1.lineNumber, cursor2.lineNumber)
}

func Test_LineCursor_Sync(t *testing.T) {
	cursor1 := NewLineCursor(" > foo", 1)
	cursor2 := cursor1.Clone()
	cursor1.Advance(3)
	cursor1.Cut()
	cursor2.Sync(cursor1)

	assert.Equal(t, cursor1.content, cursor2.content)
	assert.Equal(t, cursor1.length, cursor2.length)
	assert.Equal(t, cursor1.index, cursor2.index)
	assert.Equal(t, cursor1.char, cursor2.char)
	assert.Equal(t, cursor1.mark, cursor2.mark)
	assert.Equal(t, cursor1.markIndex, cursor2.markIndex)
	assert.Equal(t, cursor1.column[0], cursor2.column[0])
	assert.Equal(t, cursor1.column[1], cursor2.column[1])
	assert.Equal(t, cursor1.indent, cursor2.indent)
	assert.Equal(t, cursor1.isBlank, cursor2.isBlank)
	assert.Equal(t, cursor1.lineNumber, cursor2.lineNumber)
}
