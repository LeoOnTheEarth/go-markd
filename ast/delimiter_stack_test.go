package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_DelimiterStack_Bottom(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)

	assert.Nil(t, s.Bottom())

	s.Push(d1)

	assert.Equal(t, d1, s.Bottom())

	s.Push(d2)

	assert.Equal(t, d1, s.Bottom())
}

func Test_DelimiterStack_Push(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)

	s.Push(d1)

	assert.Equal(t, d1, s.Top)
	assert.Nil(t, d1.Bottom)

	s.Push(d2)

	assert.Equal(t, d2, s.Top)
	assert.Equal(t, d2, d1.Top)
	assert.Equal(t, d1, d2.Bottom)
	assert.Nil(t, d2.Top)
}

func Test_DelimiterStack_Pop(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)
	d3 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)

	assert.Nil(t, s.Pop())

	s.Push(d1)
	s.Push(d2)
	s.Push(d3)

	p := s.Pop()

	assert.Equal(t, d3, p)
	assert.Nil(t, d3.Top)
	assert.Nil(t, d3.Bottom)
	assert.Nil(t, s.Top.Top)
	assert.Equal(t, d1, s.Top.Bottom)

	p = s.Pop()

	assert.Equal(t, d2, p)
	assert.Nil(t, d2.Top)
	assert.Nil(t, d2.Bottom)
	assert.Nil(t, s.Top.Top)
	assert.Nil(t, s.Top.Bottom)

	p = s.Pop()

	assert.Equal(t, d1, p)
	assert.Nil(t, d1.Top)
	assert.Nil(t, d1.Bottom)
	assert.Nil(t, s.Top)
}

func Test_DelimiterStack_Find(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)
	d3 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)

	assert.Nil(t, s.Find('*', nil))

	s.Push(d3)
	s.Push(d2)
	s.Push(d1)

	assert.Nil(t, s.Find('~', nil))
	assert.Nil(t, s.Find('~', d2))

	assert.Equal(t, d1, s.Find('*', nil))
	assert.Equal(t, d2, s.Find('_', nil))
	assert.Equal(t, d3, s.Find('*', d2))
}

func Test_DelimiterStack_DetachUntil(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)
	d3 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d4 := NewDelimiter(1201, '~', 1, true, false, false, true, 0, 'F', 0, nil)

	s.Push(d3)
	s.Push(d2)
	s.Push(d1)

	assert.Equal(t, 1, s.DetachUntil(d1))
	assert.Equal(t, d2, s.Top)
	assert.Equal(t, d3, s.Top.Bottom)

	assert.Equal(t, 2, s.DetachUntil(d3))
	assert.Nil(t, s.Top)

	assert.Equal(t, 0, s.DetachUntil(d1))

	s.Push(d3)
	s.Push(d2)
	s.Push(d1)

	assert.Equal(t, 0, s.DetachUntil(d4))
	assert.Equal(t, d1, s.Top)
	assert.Equal(t, d2, s.Top.Bottom)
	assert.Equal(t, d3, s.Top.Bottom.Bottom)
}

func Test_DelimiterStack_Detach(t *testing.T) {
	s := NewDelimiterStack()
	d1 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d2 := NewDelimiter(1201, '_', 1, true, false, false, true, 0, 'F', 0, nil)
	d3 := NewDelimiter(1201, '*', 1, true, false, false, true, 0, 'F', 0, nil)
	d4 := NewDelimiter(1201, '~', 1, true, false, false, true, 0, 'F', 0, nil)

	s.Push(d3)
	s.Push(d2)
	s.Push(d1)

	s.Detach(d1)
	assert.Equal(t, d2, s.Top)
	assert.Equal(t, d3, s.Top.Bottom)
	assert.Nil(t, d1.Top)
	assert.Nil(t, d1.Bottom)

	s.Detach(d3)
	assert.Equal(t, d2, s.Top)
	assert.Nil(t, s.Top.Bottom)
	assert.Nil(t, d3.Top)
	assert.Nil(t, d3.Bottom)

	s.Detach(d4)
	assert.Equal(t, d2, s.Top)
	assert.Nil(t, s.Top.Bottom)

	s.Detach(d2)
	assert.Nil(t, s.Top)
	assert.Nil(t, d2.Top)
	assert.Nil(t, d2.Bottom)

	s.Detach(d4)
	assert.Nil(t, s.Top)
	s.Detach(nil)
	assert.Nil(t, s.Top)

	s.Push(d2)
	s.Push(d3)
	s.Push(d1)

	s.Detach(d3)
	assert.Equal(t, d1, s.Top)
	assert.Equal(t, d2, s.Top.Bottom)
	assert.Nil(t, d3.Top)
	assert.Nil(t, d3.Bottom)
}
