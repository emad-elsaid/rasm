// Tests for standalone parts built through the public constructors.
// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestStandalonePartsAreSafe(t *testing.T) {
	t.Run("filelist keys", func(t *testing.T) {
		w := NewFilelist()
		n := w.BaseWidget()
		require.NotNil(t, w.state)
		require.Same(t, n, w.state.list)
		require.Equal(t, -1, int(kit.GetPropNum(w, "rename_row")))
		w.RenameRow = 3
		require.Equal(t, 3, int(kit.GetPropNum(w, "rename_row")))

		for _, k := range fbKeymapTable {
			require.NotPanics(t, func() {
				w.Key(&kit.InputEvent{Keysym: k.keysym, Mods: k.mods})
			}, k.keysym)
		}
	})
	t.Run("fsmenu keys", func(t *testing.T) {
		w := NewFsmenu()
		require.NotNil(t, w.view.f)

		for _, k := range []string{"Delete", "x", "Up"} {
			require.NotPanics(t, func() {
				w.Key(&kit.InputEvent{Keysym: k})
			}, k)
		}
	})
}

func TestFilebrowserSharesStateWithOwnedWidgets(t *testing.T) {
	w := NewFilebrowser()
	f := w.state
	require.NotNil(t, f)
	require.Same(t, w.BaseWidget(), f.self)
	require.Same(t, f, f.list.Widget.(*Filelist).state)

	for _, n := range f.lists {
		require.Same(t, f, n.Widget.(*Fsmenu).view.f)
	}
}
