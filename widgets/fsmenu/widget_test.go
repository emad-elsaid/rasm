// SPDX-License-Identifier: GPL-3.0-or-later

package fsmenu

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/stretchr/testify/require"
)

func TestFsmenu_Key(t *testing.T) {
	w := rasm.Init(&Fsmenu{})
	f, _ := w.Places()
	require.NotNil(t, f)

	for _, k := range []string{"Delete", "x", "Up"} {
		require.NotPanics(t, func() {
			w.Key(&input.Event{Keysym: k})
		}, k)
	}
}

func TestFsmenu_Arrange(t *testing.T) {
	t.Run("Bulk clear removes mounted places", func(t *testing.T) {
		menu := rasm.Init(&Fsmenu{})
		f, cat := menu.Places()
		f.PlaceAdd(cat, "/tmp", "test", icons.Bookmarks(), false)

		s := coretest.New(menu, 300, 100)

		defer s.Close()

		s.Frame()
		s.Frame()
		require.Equal(t, 1, menu.ChildCount())
		f.PlacesFree()
		s.Frame()
		require.Zero(t, menu.ChildCount())
	})

	g := &filelist.Browser{}
	g.PlaceAdd(filelist.FBCatBookmarks, "/a", "", icons.Bookmarks(), false)

	menu := rasm.Init(&Fsmenu{})
	menu.BindPlaces(g, filelist.FBCatBookmarks)

	s := coretest.New(menu, 320, 300)
	defer s.Close()

	s.Frame()
	require.Equal(t, 1, menu.ChildCount())

	other := rasm.Init(&Fsmenu{})
	other.BindPlaces(menu.Places())
	other.Free()

	g.PlaceRemove(filelist.FBCatBookmarks, 0)
	s.Frame()
	require.Zero(t, menu.ChildCount())
}

func TestFbPlacesHot(t *testing.T) {
	g := &filelist.Browser{}
	g.PlaceAdd(filelist.FBCatBookmarks, "/a", "", icons.Bookmarks(), false)
	g.PlaceAdd(filelist.FBCatBookmarks, "/b", "", icons.Bookmarks(), false)

	n := rasm.Init(&Fsmenu{})
	n.BindPlaces(g, filelist.FBCatBookmarks)

	s := coretest.New(n, 320, 300)
	defer s.Close()

	s.Frame()

	u := s.Ctx.RD.Unit()
	pad := n.ChildBase(0).Y - n.Y
	s.Motion(n.X+u, n.Y+pad+u/2, 0)
	s.Advance(time.Second)
	s.Frame()
	require.True(t, tooltip.Visible(s.Ctx))
	require.Less(t, tooltip.Rect(s.Ctx).Min.Y, n.Y+pad+2*u)
	require.IsType(t, &button.Button{}, s.Ctx.Hover.Widget())

	s.Motion(n.X+u, n.Y+pad+u+u/2, 0)
	require.Equal(t, 1, fbPlacesHot(n))
	g.PlaceRemove(filelist.FBCatBookmarks, 0)
	require.Equal(t, -1, fbPlacesHot(n))
}
