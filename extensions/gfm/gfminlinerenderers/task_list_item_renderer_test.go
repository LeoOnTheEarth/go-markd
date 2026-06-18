package gfminlinerenderers

import (
	"testing"

	"github.com/LeoOnTheEarth/go-markd/extensions/gfm/gfminlinenodes"

	"github.com/stretchr/testify/assert"
)

func Test_TaskListItemRenderer_Render(t *testing.T) {
	renderer := NewTaskListItemRenderer()

	node1 := gfminlinenodes.NewTaskListItemNode(false)
	assert.Equal(t, `<input disabled="" type="checkbox"> `, renderer.Render(node1))

	node2 := gfminlinenodes.NewTaskListItemNode(true)
	assert.Equal(t, `<input checked="" disabled="" type="checkbox"> `, renderer.Render(node2))
}
