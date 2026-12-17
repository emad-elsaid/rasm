// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestFileBrowserMappingAndCallbacks(t *testing.T) {
	dir := t.TempDir()
	root := column.New(column.Opt{})
	ctx := coretest.Bind(root)
	changedDir := ""
	var submitted []string
	submittedSet := false
	fb := New(dir, Opt{
		Mode:     kit.FBModeSave,
		File:     "out.png",
		Multiple: true,
		Filters:  []string{"Images\t*.png *.jpg"},
		OnChange: func(d string) { changedDir = d },
		OnSubmit: func(paths []string) { submitted, submittedSet = paths, true },
	})
	root.Add(fb)
	require.Equal(t, "filebrowser", fb.Type())
	require.Equal(t, dir, strings.TrimSuffix(fb.Dir(), "/"))
	require.Equal(t, "out.png", fb.File())
	require.Equal(t, kit.FBModeSave, fb.Mode())
	require.True(t, fb.Multiple())
	require.Equal(t, FBStateBrowsing, fb.State())
	require.False(t, fb.ShowHidden())

	ctx.Deliver(fb, kit.NewEvent(fb, kit.EvChange, nil, 0, 0))
	require.Equal(t, dir, strings.TrimSuffix(changedDir, "/"))
	ctx.Deliver(fb, kit.NewEvent(fb, kit.EvSubmit, nil, 0, 0))
	require.True(t, submittedSet)
	require.Empty(t, submitted)

	other := t.TempDir()
	fb.SetDir(other)
	require.Equal(t, other, strings.TrimSuffix(fb.Dir(), "/"))
	fb.SetFile("next.png")
	require.Equal(t, "next.png", fb.File())
	fb.SetShowHidden(true)
	require.True(t, fb.ShowHidden())
	fb.Refresh()
	fb.CancelDialog()
	require.Equal(t, FBStateCancelled, fb.State())
	require.Empty(t, fb.Result())

	exp := expandUser("~/renders")
	require.NotEqual(t, "~/renders", exp)
	require.Equal(t, "plain/path", expandUser("plain/path"))
}

func TestExpandUserLooksUpPasswd(t *testing.T) {
	if _, err := os.Stat("/etc/passwd"); err != nil {
		t.Skip("no /etc/passwd")
	}
	if got := expandUser("~root/renders"); got == "~root/renders" {
		t.Skip("no root entry")
	} else {
		require.True(t, strings.HasSuffix(got, "/renders"))
		require.NotContains(t, got, "~")
	}
}
