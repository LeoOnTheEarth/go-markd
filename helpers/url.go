package helpers

import (
	"strings"
	"unicode"
)

const upperHex = "0123456789ABCDEF"

func EscapeUrlString(url string) string {
	for _, c := range url {
		if c > unicode.MaxASCII || ascii[c]&pU == 0 {
			sb := strings.Builder{}

			for i := 0; i < len(url); i++ {
				if url[i] == '%' && i+2 < len(url) {
					if ('0' <= url[i+1] && url[i+1] <= '9') || ('a' <= url[i+1] && url[i+1] <= 'f') || ('A' <= url[i+1] && url[i+1] <= 'F') {
						if ('0' <= url[i+2] && url[i+2] <= '9') || ('a' <= url[i+2] && url[i+2] <= 'f') || ('A' <= url[i+2] && url[i+2] <= 'F') {
							sb.WriteByte('%')
							sb.WriteByte(url[i+1])
							sb.WriteByte(url[i+2])
							i += 2
							continue
						}
					}
				}

				if url[i] <= unicode.MaxASCII {
					sb.WriteString(escapedUrlCharacters[url[i]])
				} else {
					sb.WriteByte('%')
					sb.WriteByte(upperHex[url[i]>>4])
					sb.WriteByte(upperHex[url[i]&15])
				}
			}

			return sb.String()
		}
	}

	return url
}
