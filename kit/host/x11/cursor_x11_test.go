//go:build linux

// Cursor cache races with Free.
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func newCursorWindow(t *testing.T) *Window {
	t.Helper()
	if os.Getenv("DISPLAY") == "" || !Supported() {
		t.Skip("no X11 display")
	}
	win, err := NewWindow("cursor test", kit.NewContext(column.New(column.Opt{})), 32, 32)
	require.NoError(t, err)

	return win
}
