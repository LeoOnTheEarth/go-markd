package ast

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Dumper_DumpNode(t *testing.T) {
	var (
		codeBlockNodeParagraph  NodeCode = 1101
		codeBlockNodeBlockquote NodeCode = 1102
		codeBlockNodeHeading    NodeCode = 1103
		codeInlineNodeText      NodeCode = 1201
		codeInlineNodeCodeSpan  NodeCode = 1202
		codeInlineNodeLink      NodeCode = 1203

		nodeNames = map[NodeCode]string{
			codeBlockNodeParagraph:  "Paragraph",
			codeBlockNodeBlockquote: "Blockquote",
			codeBlockNodeHeading:    "Heading",
			codeInlineNodeText:      "Text",
			codeInlineNodeCodeSpan:  "CodePan",
			codeInlineNodeLink:      "Link",
		}
	)

	n1 := NewBlockNode('>', codeBlockNodeBlockquote)
	n2 := NewBlockNode('#', codeBlockNodeHeading)
	n21 := NewInlineNode(0, codeInlineNodeText, "n21")
	n3 := NewBlockNode(0, codeBlockNodeParagraph)
	n31 := NewInlineNode('`', codeInlineNodeCodeSpan, "n31")
	n32 := NewInlineNode('[', codeInlineNodeLink, "")

	// +- n1
	//    +- n2
	//       +- n21
	//    +- n3
	//       +- n31
	//       +- n32
	n1.AddChild(n2)
	n1.AddChild(n3)
	n2.AddChild(n21)
	n3.AddChild(n31)
	n3.AddChild(n32)

	nameProvider := NewNodeNameProvider()
	nameProvider.Add(nodeNames)
	dumper := NewDumper(nameProvider)

	dumper.Add(codeBlockNodeParagraph, func(node *Node) string {
		return fmt.Sprintf("<Paragraph block code=%d>", node.Code)
	})
	dumper.Add(codeBlockNodeHeading, func(node *Node) string {
		return fmt.Sprintf("<Heading block code=%d mark=%q>", node.Code, node.Mark)
	})
	dumper.Add(codeInlineNodeCodeSpan, func(node *Node) string {
		return fmt.Sprintf("<CodeSpan inline code=%d mark=%q>", node.Code, node.Mark)
	})
	dumper.Add(codeInlineNodeLink, func(node *Node) string {
		return fmt.Sprintf("<Link inline code=%d mark=%q>", node.Code, node.Mark)
	})

	assert.Equal(t, 4, len(dumper.dumpers))
	assert.Equal(t, `<Text inline mark="NULL" text="n21">`+"\n", dumper.DumpNode(n21))
	assert.Equal(t, "<CodeSpan inline code=1202 mark='`'>\n", dumper.DumpNode(n31))
	assert.Equal(t, "<Link inline code=1203 mark='['>\n", dumper.DumpNode(n32))
	assert.Equal(
		t,
		""+
			"<Heading block code=1103 mark='#'>\n"+
			`  <Text inline mark="NULL" text="n21">`+"\n",
		dumper.DumpNode(n2),
	)
	assert.Equal(
		t,
		""+
			"<Paragraph block code=1101>\n"+
			"  <CodeSpan inline code=1202 mark='`'>\n"+
			"  <Link inline code=1203 mark='['>\n",
		dumper.DumpNode(n3),
	)
	assert.Equal(
		t,
		""+
			`<Blockquote block mark=">" line="0:0">`+"\n"+
			"  <Heading block code=1103 mark='#'>\n"+
			`    <Text inline mark="NULL" text="n21">`+"\n"+
			"  <Paragraph block code=1101>\n"+
			"    <CodeSpan inline code=1202 mark='`'>\n"+
			"    <Link inline code=1203 mark='['>\n",
		dumper.DumpNode(n1),
	)
}

func Test_Dumper_DumpDelimiter(t *testing.T) {
	var (
		codeDelimiterNameEmphasis NodeCode = 1301
		codeDelimiterNameLink     NodeCode = 1302
		codeDelimiterNameImage    NodeCode = 1303

		nodeNames = map[NodeCode]string{
			codeDelimiterNameEmphasis: "Emphasis",
			codeDelimiterNameLink:     "Link",
			codeDelimiterNameImage:    "Image",
		}
	)

	// _foo[abc**def**xyz](/foobar)123__
	d1 := NewDelimiter(codeDelimiterNameEmphasis, '_', 1, true, false, true, false, 0, 'f', 0, nil)
	d2 := NewDelimiter(codeDelimiterNameLink, '[', 1, true, false, false, false, 'o', 'a', 4, nil)
	d3 := NewDelimiter(codeDelimiterNameEmphasis, '*', 2, true, true, true, true, 'c', 'd', 8, nil)
	d4 := NewDelimiter(codeDelimiterNameEmphasis, '_', 2, false, true, false, true, '3', 0, 31, nil)

	stack := NewDelimiterStack()
	stack.Push(d1)
	stack.Push(d2)
	stack.Push(d3)

	nameProvider := NewNodeNameProvider()
	nameProvider.Add(nodeNames)
	dumper := NewDumper(nameProvider)

	assert.Equal(t, `<Emphasis mark="_" length="1" can="open" flanking="left" prev="" next="f">`, dumper.DumpDelimiter(d1))
	assert.Equal(t, `<Link mark="[" length="1" can="open" flanking="" prev="o" next="a">`, dumper.DumpDelimiter(d2))
	assert.Equal(t, `<Emphasis mark="*" length="2" can="open close" flanking="left right" prev="c" next="d">`, dumper.DumpDelimiter(d3))
	assert.Equal(t, `<Emphasis mark="_" length="2" can="close" flanking="right" prev="3" next="">`, dumper.DumpDelimiter(d4))
	assert.Equal(
		t,
		""+
			"<DelimiterStack>\n"+
			`  <Emphasis mark="*" length="2" can="open close" flanking="left right" prev="c" next="d">`+"\n"+
			`  <Link mark="[" length="1" can="open" flanking="" prev="o" next="a">`+"\n"+
			`  <Emphasis mark="_" length="1" can="open" flanking="left" prev="" next="f">`+"\n",
		dumper.DumpDelimiterStack(stack),
	)
}
