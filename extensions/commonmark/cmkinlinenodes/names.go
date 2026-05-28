package cmkinlinenodes

import "github.com/LeoOnTheEarth/go-markd/ast"

const (
	CodeSpan      ast.NodeCode = 2201
	Emphasis      ast.NodeCode = 2202
	Strong        ast.NodeCode = 2203
	Link          ast.NodeCode = 2204
	Image         ast.NodeCode = 2205
	RawHTML       ast.NodeCode = 2206
	HardLineBreak ast.NodeCode = 2207
	SoftLineBreak ast.NodeCode = 2208
)

func Names() map[ast.NodeCode]string {
	return map[ast.NodeCode]string{
		CodeSpan:      "CodeSpan",
		Emphasis:      "Emphasis",
		Strong:        "Strong",
		Link:          "Link",
		Image:         "Image",
		RawHTML:       "RawHTML",
		HardLineBreak: "HardLineBreak",
		SoftLineBreak: "SoftLineBreak",
	}
}
