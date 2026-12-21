// SPDX-License-Identifier: GPL-3.0-or-later

package fsmenu

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestFsmenu_Key(t *testing.T) {
	w := New()
	require.NotNil(t, filemodel.Of(w.binding))

	for _, k := range []string{"Delete", "x", "Up"} {
		require.NotPanics(t, func() {
			w.Key(&rasm.InputEvent{Keysym: k})
		}, k)
	}
}

func TestFbPlacesHot(t *testing.T) {
	g := &filemodel.Browser{}
	filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, "/a", "", icons.Bookmarks(), false)
	filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, "/b", "", icons.Bookmarks(), false)

	n := New()
	n.BindPlaces(filemodel.PlacesLink(g, filemodel.FBCatBookmarks))

	n.Hot, n.Desc = 1, g.Places[filemodel.FBCatBookmarks][1].Path
	require.Equal(t, 1, fbPlacesHot(n))
	filemodel.PlaceRemove(g, filemodel.FBCatBookmarks, 0)
	require.Equal(t, -1, fbPlacesHot(n))
}
