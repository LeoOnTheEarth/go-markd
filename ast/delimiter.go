package ast

// Delimiter
//
// An example of a Delimiter DelimiterStack as below:
//
// d1 is the most top Delimiter node
// d4 is the most bottom Delimiter node
//
//	  nil
//	   🡑
//	[ top | d1 | bottom ]
//	         🡑     🡓
//	      [ top | d2 | bottom ]
//	               🡑     🡓
//	            [ top | d3 | bottom ]
//	                     🡑     🡓
//	                  [ top | d4 | bottom ]
//	                                 🡓
//	                                nil
type Delimiter struct {
	Code            NodeCode
	Mark            rune
	Length          int
	OriginalLength  int
	CanOpen         bool
	CanClose        bool
	CanOpenAndClose bool
	IsLeftFlanking  bool
	IsRightFlanking bool
	PreviousChar    rune
	NextChar        rune
	CharIndex       int
	InlineNode      *Node

	Top    *Delimiter
	Bottom *Delimiter
}

func NewDelimiter(
	code NodeCode,
	mark rune,
	length int,
	canOpen bool,
	canClose bool,
	isLeftFlanking bool,
	isRightFlanking bool,
	previousChar rune,
	nextChar rune,
	charIndex int,
	inlineNode *Node,
) *Delimiter {
	return &Delimiter{
		Code:            code,
		Mark:            mark,
		Length:          length,
		OriginalLength:  length,
		CanOpen:         canOpen,
		CanClose:        canClose,
		CanOpenAndClose: canOpen && canClose,
		IsLeftFlanking:  isLeftFlanking,
		IsRightFlanking: isRightFlanking,
		PreviousChar:    previousChar,
		NextChar:        nextChar,
		CharIndex:       charIndex,
		InlineNode:      inlineNode,

		Top:    nil,
		Bottom: nil,
	}
}

func (d *Delimiter) DecreaseLength(length int) int {
	if d.Length <= length {
		d.Length = 0
	} else {
		d.Length -= length
	}

	return d.Length
}

func (d *Delimiter) Detach() {
	if d.Top != nil {
		d.Top.Bottom = d.Bottom
	}

	if d.Bottom != nil {
		d.Bottom.Top = d.Top
	}

	d.Top = nil
	d.Bottom = nil
}
