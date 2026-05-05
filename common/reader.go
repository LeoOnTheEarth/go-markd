package common

import (
	"io"
	"iter"
	"strings"
)

func ReadLines(reader io.Reader) iter.Seq2[int, string] {
	return func(yield func(index int, line string) bool) {
		buff := make([]byte, 256)
		str := strings.Builder{}
		index := 0

		for {
			n, err := reader.Read(buff)

			if err == io.EOF {
				if str.Len() > 0 {
					yield(index, str.String())
				}
				return
			}

			for _, c := range buff[:n] {
				if c == '\n' {
					line := str.String()

					if len(line) > 0 && line[len(line)-1] == '\r' {
						line = line[:len(line)-1]
					}

					if yield(index, line) == false {
						return
					}

					index++

					str.Reset()
				} else {
					str.WriteByte(c)
				}
			}
		}
	}
}
