// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"

	"github.com/stretchr/testify/require"
)

func TestFilePickerSeam(t *testing.T) {
	old := Picker
	defer func() { Picker = old }()
	Picker = FilePickerFunc(func(title string, mode FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
		require.Equal(t, "pick", title)
		require.Equal(t, FBModeOpen, mode)
		return []string{"/tmp/a", "/tmp/b"}, 2, nil
	})
	paths, count, err := Picker.Pick("pick", FBModeOpen, "", "", nil, true)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, []string{"/tmp/a", "/tmp/b"}, paths)
}

func TestA11yBridgePublishesOnRender(t *testing.T) {
	root := NewNode("column")
	label := NewNode("label")
	label.SetText("live")
	root.Add(label)
	ctx := NewContext(root)
	defer ctx.Free()
	calls := 0
	ctx.A11y = A11yBridgeFunc(func(nodes []A11yNode, focus uint64) {
		calls++
		require.NotEmpty(t, nodes)
		require.Equal(t, "My Window", nodes[0].Name)
	})
	A11ySetTitle(ctx, "My Window")
	r := gpu.NewRaster(80, 40)
	ctx.Render(r, 80, 40, true)
	ctx.Render(r, 80, 40, true)
	require.GreaterOrEqual(t, calls, 2)
	require.Empty(t, ctx.Dirty, "publishing does not damage")
	A11ySetWanted(ctx, false)
	before := calls
	ctx.Render(r, 80, 40, true)
	require.Equal(t, before, calls, "a disabled reader does not publish")
}

func TestA11yBridgeSeam(t *testing.T) {
	root := NewNode("column")
	label := NewNode("label")
	label.SetText("hello")
	root.Add(label)
	ctx := NewContext(root)
	defer ctx.Free()

	var got []A11yNode
	ctx.A11y = A11yBridgeFunc(func(nodes []A11yNode, focus uint64) {
		got = nodes
		require.NotZero(t, focus)
	})
	ctx.PublishA11y("Window")
	require.NotEmpty(t, got)
}

func TestNewEventKindUnique(t *testing.T) {
	a, b := NewEventKind(), NewEventKind()
	require.NotEqual(t, a, b)
	require.Greater(t, int(a), int(EvGesture))
}
