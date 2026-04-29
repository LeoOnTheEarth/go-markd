package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Delimiter_DecreaseLength(t *testing.T) {
	node := NewInlineNode(0, 1201, "")
	delimiter := NewDelimiter(1201, '*', 3, true, false, false, true, 0, 'F', 0, node)

	assert.Equal(t, 3, delimiter.Length)
	assert.Equal(t, 3, delimiter.OriginalLength)

	delimiter.DecreaseLength(1)
	assert.Equal(t, 2, delimiter.Length)
	assert.Equal(t, 3, delimiter.OriginalLength)

	delimiter.DecreaseLength(1)
	assert.Equal(t, 1, delimiter.Length)
	assert.Equal(t, 3, delimiter.OriginalLength)

	delimiter.DecreaseLength(1)
	assert.Equal(t, 0, delimiter.Length)
	assert.Equal(t, 3, delimiter.OriginalLength)

	delimiter.DecreaseLength(1)
	assert.Equal(t, 0, delimiter.Length)
	assert.Equal(t, 3, delimiter.OriginalLength)
}

func Test_Delimiter_Detach(t *testing.T) {
	delimiter1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'a', 0, nil)
	delimiter2 := NewDelimiter(1201, '*', 2, true, true, true, true, 'c', 'd', 4, nil)
	delimiter3 := NewDelimiter(1201, '*', 3, false, true, false, true, 'f', 0, 9, nil)

	delimiter1.Bottom = delimiter2
	delimiter2.Top = delimiter1
	delimiter2.Bottom = delimiter3
	delimiter3.Top = delimiter2

	delimiter2.Detach()
	assert.Nil(t, delimiter2.Top)
	assert.Nil(t, delimiter2.Bottom)
	assert.Nil(t, delimiter1.Top)
	assert.Equal(t, delimiter3, delimiter1.Bottom)
	assert.Equal(t, delimiter1, delimiter3.Top)
	assert.Nil(t, delimiter3.Bottom)

	delimiter3.Detach()
	assert.Nil(t, delimiter3.Top)
	assert.Nil(t, delimiter3.Bottom)
	assert.Nil(t, delimiter1.Top)
	assert.Nil(t, delimiter1.Bottom)
}
