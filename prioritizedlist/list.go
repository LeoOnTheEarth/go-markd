package prioritizedlist

import "iter"

type PrioritizedList[T comparable] struct {
	first *item[T]
	last  *item[T]
}

type item[T comparable] struct {
	value    T
	priority int

	prev *item[T]
	next *item[T]
}

func (l *PrioritizedList[T]) Add(value T, priority int) {
	v := &item[T]{value: value, priority: priority, prev: nil, next: nil}

	if l.first == nil {
		l.first = v
		l.last = v
	} else {
		p := l.first

		for p != nil {
			if p.priority >= priority {
				p = p.next
			} else {
				break
			}
		}

		if p != nil {
			v.prev = p.prev
			v.next = p
			if v.prev == nil {
				l.first = v
			}
			if p.prev != nil {
				p.prev.next = v
			}
			p.prev = v
		} else {
			v.prev = l.last
			l.last.next = v
			l.last = v
		}
	}
}

func (l *PrioritizedList[T]) Values() iter.Seq2[int, T] {
	return func(yield func(index int, parser T) bool) {
		index := 0

		for p := l.first; p != nil; p = p.next {
			if yield(index, p.value) == false {
				return
			}

			index++
		}
	}
}

func (l *PrioritizedList[T]) Replace(old T, new T, priority int) {
	l.Remove(old)
	l.Add(new, priority)
}

func (l *PrioritizedList[T]) Remove(value T) {
	for p := l.first; p != nil; p = p.next {
		if p.value == value {
			if p.prev == nil {
				l.first = p.next
			} else {
				p.prev.next = p.next
			}

			if p.next == nil {
				l.last = p.prev
			} else {
				p.next.prev = p.prev
			}

			break
		}
	}
}
