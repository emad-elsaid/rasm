// Tests for widget accessors: panels, tabs, kit.Replace and motion metadata.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package app_test

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/stretchr/testify/require"
)

func TestPanelAccessors(t *testing.T) {
	p := panel.New("Title", panel.Opt{Collapsed: true, Pinned: true},
		label.New("body", label.Opt{}))
	require.Equal(t, "Title", p.Text)
	require.True(t, p.Collapsed)
	require.True(t, p.Pinned)

	p.Toggle()
	require.False(t, p.Collapsed)
	p.SetCollapsed(true)
	require.True(t, p.Collapsed)
	p.SetPinned(false)
	require.False(t, p.Pinned)
}

func TestTabsAccessors(t *testing.T) {
	current := -1
	a, b := column.New(column.Opt{}), column.New(column.Opt{})
	tabs := tabsw.New([]tabsw.Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
		tabsw.Opt{Current: 0, OnChange: func(i int) { current = i }})
	require.Equal(t, 0, tabs.Current)
	require.Equal(t, []string{"One", "Two"}, tabs.Titles())

	tabs.Select(1)
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, current)
	tabs.Select(1) // unchanged: no callback
	require.Equal(t, 1, current)
	tabs.Select(5) // out of range
	require.Equal(t, 1, tabs.Current)
	require.Equal(t, 1, current)
}

func TestTabPageIdentity(t *testing.T) {
	var missing *label.Label

	for _, side := range []bool{false, true} {
		page := label.New("second", label.Opt{})
		var tabs interface {
			kit.Widget
			Select(int)
			Page() kit.Widget
		}
		if side {
			tabs = sidetabs.New([]sidetabs.SideTab{{Page: missing}, {Page: page}}, sidetabs.Opt{})
		} else {
			tabs = tabsw.New([]tabsw.Tab{{Page: missing}, {Page: page}}, tabsw.Opt{})
		}
		var source kit.Widget
		kit.On(tabs, kit.Handlers{Change: func(w kit.Widget) { source = w }})
		tabs.Select(1)
		require.Same(t, tabs, source)
		require.Same(t, page, tabs.Page())
	}
}

func TestReplace(t *testing.T) {
	parent := column.New(column.Opt{})
	a, b, c := label.New(
		"a",
		label.Opt{},
	), label.New(
		"b",
		label.Opt{},
	), label.New(
		"c",
		label.Opt{},
	)
	d := label.New("d", label.Opt{})
	parent.Add(a)
	parent.Add(b)
	parent.Add(c)

	require.Nil(t, kit.Replace(parent, d, label.New("x", label.Opt{})), "old is not a child")
	require.Nil(t, kit.Replace(nil, a, d))

	require.Same(t, d, kit.Replace(parent, b, d))
	require.Equal(t, []kit.Widget{a, d, c}, slices.Collect(parent.Children()))

	// a node already in the tree moves here; the index is counted without it
	require.Same(t, c, kit.Replace(parent, a, c))
	require.Equal(t, []kit.Widget{c, d}, slices.Collect(parent.Children()))
	require.Same(t, parent, c.ParentWidget())
}

func TestMotionMetadata(t *testing.T) {
	initial := map[int]any{anim.PropValue: 0.0}
	animate := map[int]any{anim.PropValue: 0.8}
	transition := map[string]any{"duration": "0.3s"}
	n := slider.New("Volume", 0.4, slider.Opt{
		Initial: initial, Animate: animate, Transition: transition,
	})
	m := kit.MotionOf(n)
	require.NotNil(t, m)
	require.Equal(t, 0.0, m.Initial[anim.PropValue])
	require.Equal(t, 0.8, m.Animate[anim.PropValue])
	require.Equal(t, "0.3s", m.Transition["duration"])

	// a component with callbacks keeps its motion metadata
	clicks := 0
	btn := button.New("Go", button.Opt{
		Initial: map[int]any{kit.PropWeight: 0},
		OnClick: func() { clicks++ },
	})
	require.NotNil(t, kit.MotionOf(btn))
	kit.Click(btn)
	require.Equal(t, 1, clicks)
	require.NotNil(t, kit.MotionOf(btn))

	require.Nil(t, kit.MotionOf(label.New("plain", label.Opt{})))
}
