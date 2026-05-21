package inlineparsers

import (
	"iter"

	"github.com/LeoOnTheEarth/go-markd/prioritizedlist"
)

type InlineParserProvider struct {
	inlineParsers map[rune]*prioritizedlist.PrioritizedList[InlineParser]
}

func NewInlineParserProvider() *InlineParserProvider {
	return &InlineParserProvider{
		inlineParsers: map[rune]*prioritizedlist.PrioritizedList[InlineParser]{},
	}
}

func (p *InlineParserProvider) Find(mark rune) iter.Seq2[int, InlineParser] {
	return func(yield func(index int, parser InlineParser) bool) {
		index := 0

		if _, exist := p.inlineParsers[mark]; exist == true {
			for _, parser := range p.inlineParsers[mark].Values() {
				if yield(index, parser) == false {
					return
				}

				index++
			}
		}
	}
}

func (p *InlineParserProvider) Add(marks string, parser InlineParser, priority int) {
	if parser != nil {
		for _, mark := range marks {
			if _, exist := p.inlineParsers[mark]; exist == false {
				p.inlineParsers[mark] = &prioritizedlist.PrioritizedList[InlineParser]{}
			}
			p.inlineParsers[mark].Add(parser, priority)
		}
	}
}
