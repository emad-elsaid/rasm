// SPDX-License-Identifier: GPL-3.0-or-later

package fsmenu

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/stretchr/testify/require"
)

func TestFsmenu_Key(t *testing.T) {
	t.Run("Failed save keeps the bookmark in both menus", func(t *testing.T) {
		menu, other := rasm.Init(&Fsmenu{}), rasm.Init(&Fsmenu{})
		f, cat := menu.Places()
		other.BindPlaces(f, cat)

		dir := t.TempDir()

		f.BookmarksPath = dir
		f.Add(cat, dir, "First", icons.Bookmarks(), false)
		f.Add(cat, t.TempDir(), "Second", icons.Bookmarks(), false)

		first := f.At(cat, 0)
		s := coretest.New(menu, 320, 300)

		defer s.Close()

		second := coretest.New(other, 320, 300)
		defer second.Close()

		s.Frame()
		second.Frame()

		row := menu.Child(0).BaseWidget()
		s.Motion(row.Box().X+row.Box().W/2, row.Box().Y+row.Box().H/2, 0)
		s.Key("", "Delete", 0)
		s.Frame()
		second.Frame()
		require.Equal(t, 2, menu.ChildCount())
		require.Equal(t, 2, other.ChildCount())
		require.Equal(t, first, f.At(cat, 0))

		f.BookmarksPath = filepath.Join(dir, "bookmarks.txt")

		s.Key("", "Delete", 0)
		s.Frame()
		second.Frame()
		require.Equal(t, 1, menu.ChildCount())
		require.Equal(t, 1, other.ChildCount())
		require.Equal(t, "Second", f.At(cat, 0).Label)
		require.FileExists(t, f.BookmarksPath)
	})

	w := rasm.Init(&Fsmenu{})
	f, _ := w.Places()
	require.NotNil(t, f)

	for _, k := range []string{"Delete", "x", "Up"} {
		require.NotPanics(t, func() {
			w.Key(&input.Event{Keysym: k})
		}, k)
	}
}

func TestFsmenu_Layout(t *testing.T) {
	t.Run("Bulk clear removes mounted places", func(t *testing.T) {
		menu := rasm.Init(&Fsmenu{})
		f, cat := menu.Places()
		f.Add(cat, "/tmp", "test", icons.Bookmarks(), false)

		s := coretest.New(menu, 300, 100)

		defer s.Close()

		s.Frame()
		s.Frame()
		require.Equal(t, 1, menu.ChildCount())
		require.False(t, rasm.Init(&column.Column{}).Add(menu.Child(0)))
		f.Clear()
		s.Frame()
		require.Zero(t, menu.ChildCount())
	})

	g := &filelist.FBPlaces{}
	g.Add(filelist.FBCatBookmarks, "/a", "", icons.Bookmarks(), false)

	menu := rasm.Init(&Fsmenu{})
	menu.BindPlaces(g, filelist.FBCatBookmarks)

	s := coretest.New(menu, 320, 300)
	defer s.Close()

	s.Frame()
	require.Equal(t, 1, menu.ChildCount())

	other := rasm.Init(&Fsmenu{})
	other.BindPlaces(menu.Places())

	second := coretest.New(other, 320, 300)

	defer second.Close()

	second.Frame()
	require.Equal(t, 1, other.ChildCount())

	detached := rasm.Init(&Fsmenu{})
	detached.BindPlaces(menu.Places())
	detached.Free()

	g.Remove(filelist.FBCatBookmarks, 0)
	second.Frame()
	require.Zero(t, other.ChildCount())
	s.Frame()
	require.Zero(t, menu.ChildCount())
}

func TestFbPlacesHot(t *testing.T) {
	g := &filelist.FBPlaces{}
	g.Add(filelist.FBCatBookmarks, "/a", "", icons.Bookmarks(), false)
	g.Add(filelist.FBCatBookmarks, "/b", "", icons.Bookmarks(), false)

	n := rasm.Init(&Fsmenu{})
	n.BindPlaces(g, filelist.FBCatBookmarks)

	s := coretest.New(n, 320, 300)
	defer s.Close()

	s.Frame()

	u := s.Ctx.RD.Unit()
	pad := n.ChildBase(0).Box().Y - n.Box().Y
	s.Motion(n.Box().X+u, n.Box().Y+pad+u/2, 0)
	s.Advance(time.Second)
	s.Frame()
	require.True(t, tooltip.Visible(s.Ctx))
	require.Less(t, tooltip.Rect(s.Ctx).Min.Y, n.Box().Y+pad+2*u)
	require.IsType(t, &button.Button{}, s.Ctx.Hover.Widget())

	s.Motion(n.Box().X+u, n.Box().Y+pad+u+u/2, 0)
	require.Equal(t, 1, fbPlacesHot(n))
	g.Remove(filelist.FBCatBookmarks, 0)
	require.Equal(t, -1, fbPlacesHot(n))
}
