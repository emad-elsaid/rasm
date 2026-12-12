// Tests for the blocking file dialog without a window host.
// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestFileDialogWithoutHost(t *testing.T) {
	paths, count, err := FileDialog(nil, "open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, kit.ErrNoHost)
	require.Nil(t, paths)
	require.Equal(t, -1, count)
}

type dialogWindow struct {
	kit.HostWindow
	open   bool
	shown  int
	pumped int
	closed int
	freed  int
}

func (w *dialogWindow) Show()        { w.open = true; w.shown++ }
func (w *dialogWindow) IsOpen() bool { return w.open }
func (w *dialogWindow) Pump() int    { w.pumped++; return 0 }
func (w *dialogWindow) Close()       { w.open = false; w.closed++ }
func (w *dialogWindow) Free()        { w.freed++ }

func TestFileDialogPumpStops(t *testing.T) {
	window := &dialogWindow{}
	paths, count, err := FileDialog(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
		require.Equal(t, "Open", title)
		require.NotNil(t, ctx)
		require.Positive(t, w)
		require.Positive(t, h)
		return window, nil
	}, "", kit.FBModeOpen, "", "", nil, false)
	require.NoError(t, err)
	require.Nil(t, paths)
	require.Zero(t, count)
	require.Equal(t, 1, window.shown)
	require.Equal(t, 1, window.pumped)
	require.Equal(t, 1, window.closed)
	require.Equal(t, 1, window.freed)
}
