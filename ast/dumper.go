package ast

import (
	"fmt"
	"strings"
)

const dumperDefaultIndentSize = uint8(2)

type NodeDumper func(node *Node) string

type Dumper struct {
	dumpers      map[NodeCode]NodeDumper
	nameProvider *NodeNameProvider
}

func NewDumper(nameProvider *NodeNameProvider) *Dumper {
	return &Dumper{
		dumpers:      map[NodeCode]NodeDumper{},
		nameProvider: nameProvider,
	}
}

func (d *Dumper) Add(nodeCode NodeCode, dumper NodeDumper) {
	d.dumpers[nodeCode] = dumper
}

// DumpNode returns a string with node tree structure
func (d *Dumper) DumpNode(node *Node) string {
	return d.doDumpNode(node, 0, dumperDefaultIndentSize)
}

func (d *Dumper) doDumpNode(node *Node, indent uint8, indentSize uint8) string {
	sb := strings.Builder{}
	nodeDumper := d.defaultNodeDumper

	if _, ok := d.dumpers[node.Code]; ok {
		nodeDumper = d.dumpers[node.Code]
	}

	for i := uint8(0); i < indent; i++ {
		sb.WriteByte(' ')
	}
	sb.WriteString(nodeDumper(node))
	sb.WriteByte('\n')

	for _, child := range node.Children() {
		sb.WriteString(d.doDumpNode(child, indent+indentSize, indentSize))
	}

	return sb.String()
}

func (d *Dumper) DumpDelimiterStack(stack *DelimiterStack) string {
	sb := &strings.Builder{}
	delimiter := stack.Top

	sb.WriteString("<DelimiterStack>\n")

	for nil != delimiter {
		sb.WriteString("  ")
		sb.WriteString(d.DumpDelimiter(delimiter))
		sb.WriteString("\n")

		delimiter = delimiter.Bottom
	}

	return sb.String()
}

func (d *Dumper) DumpDelimiter(delimiter *Delimiter) string {
	can := ""
	if delimiter.CanOpen {
		can = "open"
	}
	if delimiter.CanClose {
		if can == "" {
			can = "close"
		} else {
			can += " close"
		}
	}

	flanking := ""
	if delimiter.IsLeftFlanking {
		flanking = "left"
	}
	if delimiter.IsRightFlanking {
		if flanking == "" {
			flanking = "right"
		} else {
			flanking += " right"
		}
	}

	previousChar := string(delimiter.PreviousChar)
	if delimiter.PreviousChar == 0 {
		previousChar = ""
	}

	nextChar := string(delimiter.NextChar)
	if delimiter.NextChar == 0 {
		nextChar = ""
	}

	return fmt.Sprintf(
		`<%s mark="%c" length="%d" can=%q flanking=%q prev=%q next=%q>`,
		d.nameProvider.Name(delimiter.Code),
		delimiter.Mark,
		delimiter.OriginalLength,
		can,
		flanking,
		previousChar,
		nextChar,
	)
}

func (d *Dumper) defaultNodeDumper(node *Node) string {
	typeName := "block"
	if node.Type == NodeTypeInline {
		typeName = "inline"
	}

	mark := "NULL"
	if node.Mark != 0 {
		mark = string(node.Mark)
	}

	lineNumbers := ""
	text := ""
	if node.Type == NodeTypeBlock {
		lineNumbers = fmt.Sprintf(` line="%d:%d"`, node.StartLineNumber, node.EndLineNumber)
	} else if node.Type == NodeTypeInline && len(node.Text) > 0 {
		text = fmt.Sprintf(" text=%q", node.Text)
	}

	return fmt.Sprintf(`<%s %s mark=%q%s%s>`, d.nameProvider.Name(node.Code), typeName, mark, lineNumbers, text)
}
