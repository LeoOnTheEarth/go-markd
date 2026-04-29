package ast

type DelimiterStack struct {
	Top *Delimiter
}

func NewDelimiterStack() *DelimiterStack {
	return &DelimiterStack{
		Top: nil,
	}
}

func (s *DelimiterStack) Bottom() *Delimiter {
	if s.Top != nil {
		for bottom := s.Top; bottom != nil; bottom = bottom.Bottom {
			if bottom.Bottom == nil {
				return bottom
			}
		}
	}

	return nil
}

func (s *DelimiterStack) Push(delimiter *Delimiter) {
	if s.Top != nil {
		s.Top.Top = delimiter
		delimiter.Bottom = s.Top
	}

	s.Top = delimiter
}

func (s *DelimiterStack) Pop() *Delimiter {
	if s.Top == nil {
		return nil
	}

	delimiter := s.Top

	if delimiter.Bottom != nil {
		s.Top = delimiter.Bottom
		s.Top.Top = nil
	} else {
		s.Top = nil
	}

	delimiter.Top = nil
	delimiter.Bottom = nil

	return delimiter
}

// Find finds a delimiter that matches the given mark (from top to bottom).
func (s *DelimiterStack) Find(mark rune, after *Delimiter) *Delimiter {
	if s.Top == nil {
		return nil
	}

	if after == nil {
		if s.Top.Mark == mark {
			return s.Top
		}

		after = s.Top
	}

	for delimiter := after.Bottom; delimiter != nil; delimiter = delimiter.Bottom {
		if delimiter.Mark == mark {
			return delimiter
		}
	}

	return nil
}

// DetachUntil removes delimiter from top to bottom, until the given target is found and popped.
// DetachUntil will not remove any delimiter, when the given target is not found.
// DetachUntil returns the number of removed delimiter.
func (s *DelimiterStack) DetachUntil(target *Delimiter) (count int) {
	if s.Top == nil || target == nil {
		return 0
	}

	if s.Top == target {
		s.Pop()
		return 1
	}

	found := false

	if s.Top != nil {
		for d := s.Top.Bottom; d != nil; d = d.Bottom {
			if d == target {
				found = true
				break
			}
		}
	}

	if found {
		for {
			count++

			if target == s.Pop() {
				return count
			}
		}
	}

	return 0
}

func (s *DelimiterStack) Detach(target *Delimiter) {
	if s.Top == nil || target == nil {
		return
	}

	if s.Top == target {
		s.Top = target.Bottom
		target.Detach()
		return
	}

	for d := s.Top.Bottom; d != nil; d = d.Bottom {
		if d == target {
			target.Detach()
			return
		}
	}
}
