// The window factory seam: unset means no host, registered means Supported.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewWindowWithoutFactory(t *testing.T) {
	require.False(t, Supported())
	win, err := NewWindow("test", NewContext(NewNode("column")), 32, 32)
	require.ErrorIs(t, err, ErrNoHost)
	require.Nil(t, win)

	paths, count, err := FileDialog("open", FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, ErrNoHost)
	require.Nil(t, paths)
	require.Equal(t, -1, count)
}

func TestSetWindowFactory(t *testing.T) {
	t.Cleanup(func() {
		SetWindowFactory(nil)
		SetWindowSupported(nil)
	})
	SetWindowFactory(func(title string, ctx *Context, w, h int) (HostWindow, error) {
		require.Equal(t, "title", title)
		require.NotNil(t, ctx)
		require.Equal(t, 20, w)
		require.Equal(t, 10, h)
		return nil, ErrNoHost
	})
	require.True(t, Supported())
	win, err := NewWindow("title", NewContext(NewNode("column")), 20, 10)
	require.ErrorIs(t, err, ErrNoHost)
	require.Nil(t, win)

	SetWindowSupported(func() bool { return false })
	require.False(t, Supported(), "the probe gates availability")

	SetWindowFactory(func(string, *Context, int, int) (HostWindow, error) {
		return nil, errors.New("boom")
	})
	_, err = NewWindow("title", NewContext(NewNode("column")), 20, 10)
	require.ErrorContains(t, err, "boom")
}
