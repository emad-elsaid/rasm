// Tests for the facade accessors: panels, tabs, Replace and motion metadata.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"testing"

	"github.com/emad-elsaid/bui-go/ui/widgets"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestPanelAccessors(t *testing.T) {
	p := PanelWith("Title", PanelOpts{Collapsed: true, Pinned: true},
		widgets.Label("body", widgets.LabelOpts{}))
	require.Equal(t, "Title", PanelTitle(p))
	require.True(t, PanelCollapsed(p))
	require.True(t, PanelPinned(p))

	TogglePanel(p)
	require.False(t, PanelCollapsed(p))
	SetPanelCollapsed(p, true)
	require.True(t, PanelCollapsed(p))
	SetPanelPinned(p, false)
	require.False(t, PanelPinned(p))

	require.Empty(t, PanelTitle(widgets.Label("x", widgets.LabelOpts{})))
	require.False(t, PanelCollapsed(nil))
	require.False(t, PanelPinned(nil))
}

func TestTabsAccessors(t *testing.T) {
	current := -1
	a, b := Column(), Column()
	tabs := Tabs([]Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
		TabsOpts{Current: 0, OnChange: func(i int) { current = i }})
	require.Equal(t, 0, TabsCurrent(tabs))
	require.Equal(t, []string{"One", "Two"}, TabsTitles(tabs))

	TabsSelect(tabs, 1)
	require.Equal(t, 1, TabsCurrent(tabs))
	require.Equal(t, 1, current)
	TabsSelect(tabs, 1) // unchanged: no callback
	require.Equal(t, 1, current)
	TabsSelect(tabs, 5) // out of range
	require.Equal(t, 1, TabsCurrent(tabs))
	require.Equal(t, 1, current)
	require.Nil(t, TabsTitles(nil))
}

func TestReplace(t *testing.T) {
	parent := Column()
	a, b, c := widgets.Label("a", widgets.LabelOpts{}), widgets.Label("b", widgets.LabelOpts{}), widgets.Label("c", widgets.LabelOpts{})
	d := widgets.Label("d", widgets.LabelOpts{})
	parent.Add(a)
	parent.Add(b)
	parent.Add(c)

	require.Nil(t, Replace(parent, d, widgets.Label("x", widgets.LabelOpts{})), "old is not a child")
	require.Nil(t, Replace(nil, a, d))

	require.Same(t, d, Replace(parent, b, d))
	require.Equal(t, []*kit.Node{a, d, c}, parent.Kids)

	// a node already in the tree moves here; the index is counted without it
	require.Same(t, c, Replace(parent, a, c))
	require.Equal(t, []*kit.Node{c, d}, parent.Kids)
	require.Same(t, parent, c.Parent)
}

func TestMotionMetadata(t *testing.T) {
	initial := map[string]any{"value": 0.0}
	animate := map[string]any{"value": 0.8}
	transition := map[string]any{"duration": "0.3s"}
	n := widgets.NumberSlider("Volume", 0.4, widgets.NumberOpts{Opts: Opts{
		Initial: initial, Animate: animate, Transition: transition,
	}})
	m := MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 0.0, m.Initial["value"])
	require.Equal(t, 0.8, m.Animate["value"])
	require.Equal(t, "0.3s", m.Transition["duration"])

	// a component with callbacks keeps its motion metadata
	clicks := 0
	btn := widgets.Button("Go", widgets.ButtonOpts{
		Opts:    Opts{Initial: map[string]any{"weight": 0}},
		OnClick: func() { clicks++ },
	})
	require.NotNil(t, MotionOf(btn))
	Click(btn)
	require.Equal(t, 1, clicks)
	require.NotNil(t, MotionOf(btn))

	require.Nil(t, MotionOf(widgets.Label("plain", widgets.LabelOpts{})))
}
