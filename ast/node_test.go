package ast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testBlockNode1  NodeCode = 101
	testBlockNode2  NodeCode = 102
	testBlockNode3  NodeCode = 103
	testBlockNode4  NodeCode = 104
	testBlockNode5  NodeCode = 105
	testBlockNode6  NodeCode = 106
	testBlockNode7  NodeCode = 107
	testInlineNode1 NodeCode = 201
	testInlineNode2 NodeCode = 202
)

func Test_NewNode(t *testing.T) {
	n1 := NewBlockNode('#', testBlockNode1)
	assert.Equal(t, NodeTypeBlock, n1.Type)
	assert.Equal(t, testBlockNode1, n1.Code)
	assert.Equal(t, '#', n1.Mark)
	assert.Nil(t, n1.Previous)
	assert.Nil(t, n1.Next)
	assert.Nil(t, n1.Parent)
	assert.Nil(t, n1.FirstChild)
	assert.Nil(t, n1.LastChild)
	assert.Nil(t, n1.Data)

	n2 := NewInlineNode('`', testInlineNode1, "foobar")
	assert.Equal(t, NodeTypeInline, n2.Type)
	assert.Equal(t, testInlineNode1, n2.Code)
	assert.Equal(t, '`', n2.Mark)
	assert.Equal(t, "foobar", n2.Text)
	assert.Nil(t, n2.Previous)
	assert.Nil(t, n2.Next)
	assert.Nil(t, n2.Parent)
	assert.Nil(t, n2.FirstChild)
	assert.Nil(t, n2.LastChild)
	assert.Nil(t, n2.Data)
}

func Test_Node_HasChildren(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)

	n1.AddChild(n2)
	n2.AddChild(n3)
	n2.AddChild(n4)

	assert.True(t, n1.HasChildren())
	assert.True(t, n2.HasChildren())
	assert.False(t, n3.HasChildren())
	assert.False(t, n4.HasChildren())
}

func Test_Node_Children(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)
	children := []*Node{n2, n3, n4}

	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)

	var index int
	var child *Node

	for index, child = range n1.Children() {
		assert.Equal(t, children[index], child)
	}

	assert.Equal(t, 2, index)

	for index, child = range n1.Children() {
		assert.Equal(t, children[index], child)
		if 1 == index {
			break
		}
	}

	assert.Equal(t, 1, index)
}

func Test_Node_CountChildren(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)

	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)

	assert.Equal(t, 3, n1.ChildCount())
	assert.Equal(t, 0, n2.ChildCount())
}

func Test_Node_NextSiblings(t *testing.T) {
	var index int
	var node *Node

	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)

	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)

	count := 0
	siblings := []*Node{n4}
	for index, node = range n3.NextSiblings() {
		assert.Equal(t, index, count)
		assert.Equal(t, siblings[index], node)
		count++
	}

	count = 0
	siblings = []*Node{n3, n4}
	for index, node = range n2.NextSiblings() {
		assert.Equal(t, index, count)
		assert.Equal(t, siblings[index], node)
		count++
	}

	count = 0
	for index, node = range n2.NextSiblings() {
		assert.Equal(t, index, count)
		assert.Equal(t, siblings[index], node)
		count++
		break
	}
	assert.Equal(t, 0, index)
	assert.Equal(t, 1, count)
}

func Test_Node_AddChild(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)
	children := []*Node{n2, n3, n4}

	//       n1
	//  /    |    \
	// n2 -> n3 -> n4
	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)
	n1.AddChild(nil)

	for index, child := range n1.Children() {
		assert.Equal(t, children[index], child)
		assert.False(t, child.HasChildren())
	}

	assert.Nil(t, n1.Parent)

	assert.Equal(t, n1, n2.Parent)
	assert.Equal(t, n1, n3.Parent)
	assert.Equal(t, n1, n4.Parent)

	assert.Nil(t, n2.Previous)
	assert.Equal(t, n3, n2.Next)
	assert.Equal(t, n2, n3.Previous)
	assert.Equal(t, n4, n3.Next)
	assert.Equal(t, n3, n4.Previous)
	assert.Nil(t, n4.Next)

	assert.Equal(t, n2, n1.FirstChild)
	assert.Equal(t, n4, n1.LastChild)
}

func Test_Node_AddNext(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode('>', testBlockNode4)
	children := []*Node{n2, n4, n3}

	//       n1
	//  /    |    \
	// n2 -> n4 -> n3
	n1.AddChild(n2)
	n2.AddNext(n3)
	n2.AddNext(n4)

	for index, child := range n1.Children() {
		assert.Equal(t, children[index], child)
		assert.False(t, child.HasChildren())
	}

	assert.Equal(t, n1, n2.Parent)
	assert.Equal(t, n1, n3.Parent)
	assert.Equal(t, n1, n4.Parent)

	assert.Nil(t, n2.Previous)
	assert.Equal(t, n4, n2.Next)
	assert.Equal(t, n4, n3.Previous)
	assert.Nil(t, n3.Next)
	assert.Equal(t, n2, n4.Previous)
	assert.Equal(t, n3, n4.Next)

	assert.Equal(t, n2, n1.FirstChild)
	assert.Equal(t, n3, n1.LastChild)
}

func Test_Node_ReplaceWith(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode(' ', testBlockNode4)
	n5 := NewBlockNode('`', testBlockNode5)
	n6 := NewBlockNode('>', testBlockNode6)
	n7 := NewBlockNode(' ', testBlockNode7)

	//       n1
	//  /    |    \
	// n2 -> n3 -> n4
	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)

	//       n1
	//  /    |    \
	// n2 -> n5 -> n4
	n3.ReplaceWith(n5)

	assert.Nil(t, n1.Previous)
	assert.Nil(t, n1.Next)
	assert.Nil(t, n1.Parent)
	assert.Equal(t, n2, n1.FirstChild)
	assert.Equal(t, n4, n1.LastChild)
	assert.Nil(t, n3.Previous)
	assert.Nil(t, n3.Next)
	assert.Nil(t, n3.Parent)
	assert.Nil(t, n2.Previous)
	assert.Equal(t, n5, n2.Next)
	assert.Equal(t, n1, n2.Parent)
	assert.Equal(t, n2, n5.Previous)
	assert.Equal(t, n4, n5.Next)
	assert.Equal(t, n1, n5.Parent)
	assert.Equal(t, n5, n4.Previous)
	assert.Nil(t, n4.Next)
	assert.Equal(t, n1, n4.Parent)

	//       n1
	//  /    |    \
	// n6 -> n5 -> n4
	n2.ReplaceWith(n6)

	assert.Nil(t, n1.Previous)
	assert.Nil(t, n1.Next)
	assert.Nil(t, n1.Parent)
	assert.Equal(t, n6, n1.FirstChild)
	assert.Equal(t, n4, n1.LastChild)
	assert.Nil(t, n2.Previous)
	assert.Nil(t, n2.Next)
	assert.Nil(t, n2.Parent)
	assert.Nil(t, n6.Previous)
	assert.Equal(t, n5, n6.Next)
	assert.Equal(t, n1, n6.Parent)
	assert.Equal(t, n6, n5.Previous)
	assert.Equal(t, n4, n5.Next)
	assert.Equal(t, n1, n5.Parent)
	assert.Equal(t, n5, n4.Previous)
	assert.Nil(t, n4.Next)
	assert.Equal(t, n1, n4.Parent)

	//       n1
	//  /    |    \
	// n6 -> n5 -> n7
	n4.ReplaceWith(n7)

	assert.Nil(t, n1.Previous)
	assert.Nil(t, n1.Next)
	assert.Nil(t, n1.Parent)
	assert.Equal(t, n6, n1.FirstChild)
	assert.Equal(t, n7, n1.LastChild)
	assert.Nil(t, n4.Previous)
	assert.Nil(t, n4.Next)
	assert.Nil(t, n4.Parent)
	assert.Nil(t, n6.Previous)
	assert.Equal(t, n5, n6.Next)
	assert.Equal(t, n1, n6.Parent)
	assert.Equal(t, n6, n5.Previous)
	assert.Equal(t, n7, n5.Next)
	assert.Equal(t, n1, n5.Parent)
	assert.Equal(t, n5, n7.Previous)
	assert.Nil(t, n7.Next)
	assert.Equal(t, n1, n7.Parent)
}

func Test_Node_Detach(t *testing.T) {
	n1 := NewBlockNode(0, testBlockNode1)
	n2 := NewBlockNode('#', testBlockNode2)
	n3 := NewBlockNode('>', testBlockNode3)
	n4 := NewBlockNode(' ', testBlockNode4)
	n5 := NewBlockNode('`', testBlockNode5)
	n6 := NewBlockNode('>', testBlockNode6)
	n7 := NewBlockNode(' ', testBlockNode7)

	//       n1
	//  /    |    \
	// n2 -> n3 -> n4
	n1.AddChild(n2)
	n1.AddChild(n3)
	n1.AddChild(n4)

	// n1
	// |    \
	// n2 -> n4
	n3.Detach()

	assert.Nil(t, n3.Previous)
	assert.Nil(t, n3.Next)
	assert.Nil(t, n3.Parent)
	assert.Nil(t, n3.FirstChild)
	assert.Nil(t, n3.LastChild)
	assert.Equal(t, n2, n1.FirstChild)
	assert.Equal(t, n4, n1.LastChild)
	assert.Nil(t, n2.Previous)
	assert.Equal(t, n4, n2.Next)
	assert.Equal(t, n1, n2.Parent)
	assert.Equal(t, n2, n4.Previous)
	assert.Nil(t, n4.Next)
	assert.Equal(t, n1, n4.Parent)

	// n1
	// |
	// n4
	n2.Detach()

	assert.Nil(t, n2.Previous)
	assert.Nil(t, n2.Next)
	assert.Nil(t, n2.Parent)
	assert.Nil(t, n2.FirstChild)
	assert.Nil(t, n2.LastChild)
	assert.Equal(t, n4, n1.FirstChild)
	assert.Equal(t, n4, n1.LastChild)
	assert.Nil(t, n4.Previous)
	assert.Nil(t, n4.Next)
	assert.Equal(t, n1, n4.Parent)

	// n1
	// |    \
	// n4 -> n5
	n1.AddChild(n5)
	n1.AddChild(n6)
	n6.Detach()

	assert.Nil(t, n6.Previous)
	assert.Nil(t, n6.Next)
	assert.Nil(t, n6.Parent)
	assert.Nil(t, n6.FirstChild)
	assert.Nil(t, n6.LastChild)
	assert.Equal(t, n4, n1.FirstChild)
	assert.Equal(t, n5, n1.LastChild)
	assert.Nil(t, n4.Previous)
	assert.Equal(t, n5, n4.Next)
	assert.Equal(t, n1, n4.Parent)
	assert.Equal(t, n4, n5.Previous)
	assert.Nil(t, n5.Next)
	assert.Equal(t, n1, n5.Parent)

	// n4 -> n5 -> n7
	n1.AddChild(n7)
	n1.Detach()

	assert.Nil(t, n1.Previous)
	assert.Nil(t, n1.Next)
	assert.Nil(t, n1.Parent)
	assert.Equal(t, n4, n1.FirstChild)
	assert.Equal(t, n7, n1.LastChild)
	assert.Nil(t, n4.Previous)
	assert.Equal(t, n5, n4.Next)
	assert.Equal(t, n1, n4.Parent)
	assert.Equal(t, n4, n5.Previous)
	assert.Equal(t, n7, n5.Next)
	assert.Equal(t, n1, n5.Parent)
	assert.Equal(t, n5, n7.Previous)
	assert.Nil(t, n7.Next)
	assert.Equal(t, n1, n7.Parent)
}

func Test_Node_Is(t *testing.T) {
	n1 := NewBlockNode('#', testBlockNode1)
	n2 := NewInlineNode('#', testInlineNode1, "")

	assert.True(t, n1.Is(testBlockNode1))
	assert.False(t, n1.Is(testBlockNode2))

	assert.True(t, n2.Is(testInlineNode1))
	assert.False(t, n2.Is(testInlineNode2))
}

func Test_Node_SetLineNumber(t *testing.T) {
	n := NewBlockNode('#', testBlockNode1)

	assert.Equal(t, 0, n.StartLineNumber)
	assert.Equal(t, 0, n.EndLineNumber)

	n.SetLineNumber(1)

	assert.Equal(t, 1, n.StartLineNumber)
	assert.Equal(t, 1, n.EndLineNumber)

	n.SetLineNumber(2)

	assert.Equal(t, 1, n.StartLineNumber)
	assert.Equal(t, 2, n.EndLineNumber)

	n.SetLineNumber(3)

	assert.Equal(t, 1, n.StartLineNumber)
	assert.Equal(t, 3, n.EndLineNumber)
}

func Test_Node_PlainText(t *testing.T) {
	// <em>foo <em>bar</em> <code>foobar</code></em>
	n1 := NewInlineNode('*', testBlockNode1, "")
	n2 := NewInlineNode(0, testBlockNode2, "foo ")
	n3 := NewInlineNode('*', testBlockNode1, "")
	n4 := NewInlineNode(0, testBlockNode2, "bar")
	n5 := NewInlineNode(0, testBlockNode2, " ")
	n6 := NewInlineNode('`', testBlockNode3, "foobar")

	n1.AddChild(n2)
	n1.AddChild(n3)
	n3.AddChild(n4)
	n1.AddChild(n5)
	n1.AddChild(n6)

	assert.Equal(t, "foo bar foobar", n1.PlainText())
}
