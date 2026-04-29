package ast

import (
	"iter"
	"strings"
)

type NodeType uint8
type NodeCode uint16

const (
	NodeTypeBlock  NodeType = 1
	NodeTypeInline NodeType = 2
)

type Node struct {
	Type NodeType
	// An identify number, e.g. 1101 (Document), 1102 (Paragraph)
	Code NodeCode
	// The start signature (a rune character) of a Node
	Mark rune

	// The node contents
	Text string

	StartLineNumber int
	EndLineNumber   int

	Previous   *Node
	Next       *Node
	Parent     *Node
	FirstChild *Node
	LastChild  *Node

	// Extra node properties
	Data any
}

func NewBlockNode(mark rune, code NodeCode) *Node {
	return NewNode(NodeTypeBlock, mark, code)
}

func NewInlineNode(mark rune, code NodeCode, text string) *Node {
	n := NewNode(NodeTypeInline, mark, code)
	n.Text = text
	return n
}

func NewNode(nodeType NodeType, mark rune, code NodeCode) *Node {
	return &Node{
		Type: nodeType,
		Code: code,
		Mark: mark,

		Previous:   nil,
		Next:       nil,
		Parent:     nil,
		FirstChild: nil,
		LastChild:  nil,

		Data: nil,
	}
}

func (n *Node) HasChildren() bool {
	return n.FirstChild != nil
}

func (n *Node) Children() iter.Seq2[int, *Node] {
	return func(yield func(index int, node *Node) bool) {
		index := 0
		child := n.FirstChild

		for child != nil {
			next := child.Next

			if yield(index, child) == false {
				return
			}

			child = next
			index++
		}
	}
}

func (n *Node) ChildCount() int {
	count := 0
	child := n.FirstChild

	for child != nil {
		child = child.Next
		count++
	}

	return count
}

func (n *Node) NextSiblings() iter.Seq2[int, *Node] {
	return func(yield func(index int, node *Node) bool) {
		index := 0
		node := n.Next

		for node != nil {
			next := node.Next

			if yield(index, node) == false {
				return
			}

			node = next
			index++
		}
	}
}

func (n *Node) AddChild(child *Node) {
	if child == nil {
		return
	}

	if n.LastChild == nil {
		child.Detach()
		child.Parent = n

		n.FirstChild = child
		n.LastChild = child
	} else {
		n.LastChild.AddNext(child)
	}
}

func (n *Node) AddNext(next *Node) {
	next.Detach()

	if n.Parent != nil {
		next.Parent = n.Parent
	}

	next.Previous = n

	if n.Next != nil {
		next.Next = n.Next
		n.Next.Previous = next
	} else if n.Parent != nil {
		n.Parent.LastChild = next
	}

	n.Next = next
}

func (n *Node) ReplaceWith(replacement *Node) {
	n.AddNext(replacement)
	n.Detach()
}

func (n *Node) Detach() {
	if n.Parent != nil {
		if n.Parent.FirstChild == n {
			n.Parent.FirstChild = n.Next
		}
		if n.Parent.LastChild == n {
			n.Parent.LastChild = n.Previous
		}
	}

	if n.Previous != nil {
		n.Previous.Next = n.Next
	}

	if n.Next != nil {
		n.Next.Previous = n.Previous
	}

	n.Next = nil
	n.Parent = nil
	n.Previous = nil
}

func (n *Node) Is(code NodeCode) bool {
	return n.Code == code
}

func (n *Node) SetLineNumber(lineNumber int) {
	if n.StartLineNumber == 0 {
		n.StartLineNumber = lineNumber
	}
	n.EndLineNumber = lineNumber
}

func (n *Node) PlainText() string {
	if !n.HasChildren() {
		return n.Text
	}

	sb := strings.Builder{}

	for _, child := range n.Children() {
		sb.WriteString(child.PlainText())
	}

	return sb.String()
}
