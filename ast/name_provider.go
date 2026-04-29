package ast

import (
	"strconv"
)

type NodeNameProvider struct {
	names map[NodeCode]string
}

func NewNodeNameProvider() *NodeNameProvider {
	return &NodeNameProvider{
		names: map[NodeCode]string{},
	}
}

func (p *NodeNameProvider) Name(code NodeCode) string {
	if name, ok := p.names[code]; ok {
		return name
	}

	return strconv.Itoa(int(code))
}

func (p *NodeNameProvider) Add(names map[NodeCode]string) {
	for code, name := range names {
		p.names[code] = name
	}
}
