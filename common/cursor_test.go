package common

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewCursor(t *testing.T) {
	cases := []struct {
		content string
		char    rune
	}{
		{"> foobar", '>'},
		{"  > foobar", ' '},
		{"- foobar", '-'},
		{`\- foobar`, '\\'},
		{"  \t  > foobar", ' '},
		{"  \t  ", ' '},
		{"あiueo", 'あ'},
		{"", rune(0)},
	}

	for _, c := range cases {
		cursor := NewCursor(c.content)

		assert.Equal(t, c.content, cursor.content)
		assert.Equal(t, len(c.content), cursor.length)
		assert.Equal(t, len(c.content), cursor.Length())
		assert.Equal(t, 0, cursor.index)
		assert.Equal(t, 0, cursor.Index())
		assert.Equal(t, c.char, cursor.char)
		assert.Equal(t, c.char, cursor.Current())
	}
}

func Test_Cursor_Previous(t *testing.T) {
	content := "> foo"
	cases := []struct {
		index        int
		char         rune
		previousChar rune
	}{
		{0, '>', rune(0)},
		{1, ' ', '>'},
		{2, 'f', ' '},
		{3, 'o', 'f'},
		{4, 'o', 'o'},
		{5, rune(0), 'o'},
	}

	for _, c := range cases {
		cursor := NewCursor(content)
		cursor.index = c.index
		cursor.char = c.char

		assert.Equal(t, c.previousChar, cursor.Previous())
	}
}

func Test_Cursor_Advance(t *testing.T) {
	cases := []struct {
		content     string
		count       int
		index       int
		returnValue rune
	}{
		{"> foo", -1, 0, '>'},
		{"> foo", -10, 0, '>'},
		{"> foo", 0, 0, '>'},
		{"> foo", 1, 1, ' '},
		{"> foo", 2, 2, 'f'},
		{"> foo", 3, 3, 'o'},
		{"> foo", 5, 5, rune(0)},
		{"> foo", 10, 5, rune(0)},
		{"> \t foo", 4, 4, 'f'},
		{"> \t foo", 5, 5, 'o'},
		{"> \t \n foo", 6, 6, 'f'},
		{"> \t \n foo", 9, 9, rune(0)},
		{"> \t \n foo", 10, 9, rune(0)},
	}

	for i, c := range cases {
		cursor := NewCursor(c.content)
		char := cursor.Advance(c.count)
		message := fmt.Sprintf("case[%d] %q", i, c.content)

		assert.Equal(t, c.index, cursor.index, message)
		assert.Equal(t, c.returnValue, char, message)
		assert.Equal(t, c.returnValue, cursor.char, message)
		assert.Equal(t, c.returnValue, cursor.Current(), message)

		if c.returnValue == rune(0) {
			char = cursor.Advance(1)
			assert.Equal(t, rune(0), char, message)
		}
	}
}

func Test_Cursor_AdvanceTo(t *testing.T) {
	cases := []struct {
		content     string
		advance     int
		newIndex    int
		index       int
		returnValue rune
	}{
		{"> foo", 3, 3, 3, 'o'},
		{"> foo", 0, -1, 0, '>'},
		{"> foo", 3, -1, 0, '>'},
		{"> foo", 3, 0, 0, '>'},
		{"> foo", 0, 5, 5, rune(0)},
		{"> foo", 3, 5, 5, rune(0)},
		{"> foo", 0, 6, 5, rune(0)},
		{"> foo", 5, 2, 2, 'f'},
		{"> foo bar", 3, 5, 5, ' '},
		{"> あabc漢123", 2, 8, 8, '漢'},
	}

	for i, c := range cases {
		message := fmt.Sprintf("case[%d] %q", i, c.content)
		cursor := NewCursor(c.content)
		cursor.Advance(c.advance)
		char := cursor.AdvanceTo(c.newIndex)

		assert.Equal(t, c.index, cursor.index, message)
		assert.Equal(t, c.returnValue, char, message)
		assert.Equal(t, c.returnValue, cursor.char, message)
		assert.Equal(t, c.returnValue, cursor.Current(), message)
	}
}

func Test_Cursor_AdvanceToEnd(t *testing.T) {
	str := "fooあいう123"
	c := NewCursor(str)
	c.Advance(4)
	c.AdvanceToEnd()

	assert.Equal(t, len(str), c.index)
	assert.Equal(t, rune(0), c.char)
}

func Test_Cursor_Peek(t *testing.T) {
	c := NewCursor("fooあいう123")

	assert.Equal(t, 'f', c.Peek(-1))
	assert.Equal(t, 'f', c.Peek(0))
	assert.Equal(t, 'o', c.Peek(1))
	assert.Equal(t, 'o', c.Peek(2))
	assert.Equal(t, 'あ', c.Peek(3))
	assert.Equal(t, 'い', c.Peek(4))
	assert.Equal(t, 'う', c.Peek(5))
	assert.Equal(t, '1', c.Peek(6))
	assert.Equal(t, '2', c.Peek(7))
	assert.Equal(t, '3', c.Peek(8))
	assert.Equal(t, rune(0), c.Peek(9))
	assert.Equal(t, rune(0), c.Peek(10))

	assert.Equal(t, '3', c.Advance(8))
	assert.Equal(t, '3', c.Peek(-1))
	assert.Equal(t, '3', c.Peek(0))
	assert.Equal(t, rune(0), c.Peek(1))
	assert.Equal(t, rune(0), c.Peek(2))

	assert.Equal(t, rune(0), c.Advance(1))
	assert.Equal(t, rune(0), c.Peek(-1))
	assert.Equal(t, rune(0), c.Peek(0))
	assert.Equal(t, rune(0), c.Peek(1))
	assert.Equal(t, rune(0), c.Peek(2))
}

func Test_Cursor_Tail(t *testing.T) {
	c1 := NewCursor("\tあいう123")
	c1.Advance(3)
	assert.Equal(t, "う123", c1.Tail())
}

func Test_Cursor_Slice(t *testing.T) {
	c1 := NewCursor("012三六九23四七")

	assert.Equal(t, "", c1.Slice(0, 0))
	assert.Equal(t, "0", c1.Slice(0, 1))
	assert.Equal(t, "1", c1.Slice(1, 2))
	assert.Equal(t, "012三六", c1.Slice(0, 9))
	assert.Equal(t, "三六九23", c1.Slice(3, 14))
	assert.Equal(t, "九23四七", c1.Slice(9, 20))
	assert.Equal(t, "九23四七", c1.Slice(9, 21))
	assert.Equal(t, "九23四七", c1.Slice(9, 30))
}

func Test_Cursor_Clone(t *testing.T) {
	c1 := NewCursor("fooあいう123")
	c1.Advance(4)
	c2 := c1.Clone()

	assert.Equal(t, c1.content, c2.content)
	assert.Equal(t, c1.length, c2.length)
	assert.Equal(t, c1.index, c2.index)
	assert.Equal(t, c1.char, c2.char)
}

func Test_Cursor_Sync(t *testing.T) {
	c1 := NewCursor("fooあいう123")
	c2 := c1.Clone()

	c1.Advance(4)
	c2.Sync(c1)

	assert.Equal(t, c1.content, c2.content)
	assert.Equal(t, c1.length, c2.length)
	assert.Equal(t, c1.index, c2.index)
	assert.Equal(t, c1.char, c2.char)
}
