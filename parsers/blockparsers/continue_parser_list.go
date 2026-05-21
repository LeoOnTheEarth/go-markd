package blockparsers

type ContinueParserList struct {
	first *continueParserListItem
	last  *continueParserListItem

	currentContinuable *continueParserListItem

	documentContinueParser ContinueParser

	closed []ContinueParser
}

type continueParserListItem struct {
	parser ContinueParser
	prev   *continueParserListItem
	next   *continueParserListItem
}

func NewContinueParserList(documentContinueParser ContinueParser) *ContinueParserList {
	return &ContinueParserList{
		documentContinueParser: documentContinueParser,
	}
}

// Add adds new ContinueParser to the list.
func (l *ContinueParserList) Add(parser ContinueParser, ctx *Context) {
	if l.last != nil && l.last != l.currentContinuable {
		panic("cannot add new parser if the last parser is not continuable")
	}

	parser.Node().SetLineNumber(ctx.Cursor().LineNumber())

	for !l.Last().CanAddNode(parser.Node()) {
		l.CloseLast(ctx)
	}

	for item := l.last; item != nil; item = item.prev {
		item.parser.Node().SetLineNumber(ctx.Cursor().LineNumber())
	}

	l.Last().Node().AddChild(parser.Node())

	item := &continueParserListItem{parser: parser, prev: nil, next: nil}

	if l.first == nil {
		l.first = item
		l.last = item
	} else {
		item.prev = l.last
		l.last.next = item
		l.last = item
	}

	// The new ContinueParser is always continuable.
	l.currentContinuable = item
}

// TryContinue runs a loop for each ContinueParser and call ContinueParser.Continue() method.
// Returns true when ContinueParser.Continue() returns Close, otherwise returns false.
func (l *ContinueParserList) TryContinue(ctx *Context) (skip bool) {
	cursor := ctx.Cursor()
	l.currentContinuable = nil

	for item := l.first; item != nil; item = item.next {
		cursor.Cut()
		clonedCursor := cursor.Clone()

		if result := item.parser.Continue(clonedCursor, ctx); result != Continue {
			if result == Close {
				l.CloseDiscontinuable(ctx)
				item.parser.Node().SetLineNumber(cursor.LineNumber())
				return true
			}
			item.parser.Node().SetLineNumber(cursor.LineNumber() - 1)
			break
		}

		l.currentContinuable = item
		cursor.Sync(clonedCursor)
	}

	return false
}

// CloseAll execute ContinueParser.Close() method for each ContinueParser (include DocumentContinueParser).
func (l *ContinueParserList) CloseAll(ctx *Context) {
	l.currentContinuable = nil
	l.CloseDiscontinuable(ctx)
	l.documentContinueParser.Close(ctx)
}

// CloseDiscontinuable execute ContinueParser.Close() method for each continuable ContinueParser.
func (l *ContinueParserList) CloseDiscontinuable(ctx *Context) {
	for item := l.last; item != nil && item != l.currentContinuable; item = l.last {
		l.close(ctx)
	}
}

// CloseLast execute ContinueParser.Close() method for the last ContinueParser.
func (l *ContinueParserList) CloseLast(ctx *Context) {
	l.close(ctx)
}

// CurrentContinuable returns current continuable ContinueParser,
// which is the last continuable continueParserListItem in the list.
func (l *ContinueParserList) CurrentContinuable() ContinueParser {
	if l.currentContinuable != nil {
		return l.currentContinuable.parser
	}

	return l.documentContinueParser
}

// Last returns the last ContinueParser.
func (l *ContinueParserList) Last() ContinueParser {
	if l.last != nil {
		return l.last.parser
	}

	return l.documentContinueParser
}

func (l *ContinueParserList) Closed() []ContinueParser {
	return l.closed
}

func (l *ContinueParserList) close(ctx *Context) {
	item := l.last

	if item == nil {
		return
	}

	item.parser.Close(ctx)

	if item.parser.ShouldParseInlineNodes() {
		l.closed = append(l.closed, item.parser)
	}

	if l.currentContinuable == item {
		l.currentContinuable = item.prev
	}

	l.pop()
}

func (l *ContinueParserList) pop() {
	if l.last == nil {
		return
	}

	item := l.last

	if item.prev == nil {
		l.first = nil
		l.last = nil
	} else {
		l.last = item.prev
		l.last.next = nil
		item.prev = nil
	}
}
