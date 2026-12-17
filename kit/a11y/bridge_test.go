// Bridge publishing through the render hook and Publish.
// SPDX-License-Identifier: GPL-3.0-or-later
package a11y

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestA11yBridgePublishesOnRender(t *testing.T) {
	root := column.New(column.Opt{}).BaseWidget()
	root.Add(label.New("live", label.Opt{}))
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
	root := column.New(column.Opt{}).BaseWidget()
	root.Add(label.New("hello", label.Opt{}))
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

func TestInstallIsIdempotent(t *testing.T) {
	Install()
	Install()
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	calls := 0
	ctx.A11y = kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) { calls++ })
	ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	require.Equal(t, 1, calls)
}
