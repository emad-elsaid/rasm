// Bridge publishing through the render hook and Publish.
// SPDX-License-Identifier: GPL-3.0-or-later
package a11y

import (
	"testing"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestA11yBridgePublishesOnRender(t *testing.T) {
	root := kit.NewNode("column")
	label := kit.NewNode("label")
	label.SetText("live")
	root.Add(label)
	ctx := kit.NewContext(root)
	defer ctx.Free()
	calls := 0
	ctx.A11y = kit.A11yBridgeFunc(func(nodes []kit.A11yNode, focus uint64) {
		calls++
		require.NotEmpty(t, nodes)
		require.Equal(t, "My Window", nodes[0].Name)
	})
	SetTitle(ctx, "My Window")
	r := gpu.NewRaster(80, 40)
	ctx.Render(r, 80, 40, true)
	ctx.Render(r, 80, 40, true)
	require.GreaterOrEqual(t, calls, 2)
	require.Empty(t, ctx.Dirty, "publishing does not damage")
	SetWanted(ctx, false)
	before := calls
	ctx.Render(r, 80, 40, true)
	require.Equal(t, before, calls, "a disabled reader does not publish")
}

func TestA11yBridgeSeam(t *testing.T) {
	root := kit.NewNode("column")
	label := kit.NewNode("label")
	label.SetText("hello")
	root.Add(label)
	ctx := kit.NewContext(root)
	defer ctx.Free()

	var got []kit.A11yNode
	ctx.A11y = kit.A11yBridgeFunc(func(nodes []kit.A11yNode, focus uint64) {
		got = nodes
		require.NotZero(t, focus)
	})
	Publish(ctx, "Window")
	require.NotEmpty(t, got)
}
