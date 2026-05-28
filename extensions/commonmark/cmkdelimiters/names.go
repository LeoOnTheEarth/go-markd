package cmkdelimiters

import "github.com/LeoOnTheEarth/go-markd/ast"

const (
	Emphasis    ast.NodeCode = 2301
	LinkOpener  ast.NodeCode = 2302
	ImageOpener ast.NodeCode = 2303
)

func Names() map[ast.NodeCode]string {
	return map[ast.NodeCode]string{
		Emphasis:    "Emphasis",
		LinkOpener:  "LinkOpener",
		ImageOpener: "ImageOpener",
	}
}
