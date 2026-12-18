// Shell bookkeeping and its unsupported tray/notify/progress boundary.
// SPDX-License-Identifier: GPL-3.0-or-later
package shell

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestShellFeatures(t *testing.T) {
	require.Zero(t, ShellFeatures())
	require.Zero(t, ShellFeatures()&ShellFeatureTray)
	require.Zero(t, ShellFeatures()&ShellFeatureNotify)
	require.Zero(t, ShellFeatures()&ShellFeatureProgress)
	require.Zero(t, ShellFeatures()&ShellFeatureRecent)
}

func TestShellAppID(t *testing.T) {
	t.Cleanup(func() { shellState.appID = "" })
	require.Empty(t, ShellAppID())

	ShellSetAppID("")
	require.Empty(t, ShellAppID(), "an empty id is ignored")

	ShellSetAppID("org.example.App")
	require.Equal(t, "org.example.App", ShellAppID())
}

func TestShellSetCallbacks(t *testing.T) {
	t.Cleanup(func() { ShellSetCallbacks(nil) })
	require.Nil(t, shellState.cb.Emit)

	var got struct {
		tray *Tray
		kind int
		ref  any
		a, b float64
		data any
	}
	ShellSetCallbacks(&ShellCallbacks{
		Data: "ctx",
		Emit: func(data any, tray *Tray, kind int, ref any, a, b float64) {
			got.data, got.tray, got.kind, got.ref, got.a, got.b = data, tray, kind, ref, a, b
		},
	})
	require.NotNil(t, shellState.cb.Emit)
	shellEmit(nil, kit.EvActivate, "item", 3, 0.5)
	require.Nil(t, got.tray)
	require.Equal(t, kit.EvActivate, got.kind)
	require.Equal(t, "item", got.ref)
	require.Equal(t, 3.0, got.a)
	require.Equal(t, 0.5, got.b)
	require.Equal(t, "ctx", got.data)

	ShellSetCallbacks(nil)
	require.Nil(t, shellState.cb.Emit)
	shellEmit(nil, kit.EvClick, nil, 1, 0) // nil listener: no panic
}

func TestTraySetIcon(t *testing.T) {
	require.Nil(t, NewTray("icon.png", "tooltip"))

	require.False(t, TraySetIcon(nil, "icon.png"))
	require.False(t, TraySetTooltip(nil, "tooltip"))
	require.False(t, TraySetMenu(nil, []kit.MenuItem{{Text: "Open"}}))

	// The method bookkeeping exists for a host that grows a transport later.
	tray := &Tray{}
	require.False(t, TraySetIcon(tray, "icon.png"))
	require.Equal(t, "icon.png", tray.icon)
	require.False(t, TraySetTooltip(tray, "tooltip"))
	require.Equal(t, "tooltip", tray.tooltip)
	require.False(t, TraySetMenu(tray, []kit.MenuItem{{Text: "Open"}, {Text: "-"}}))
	require.Len(t, tray.menu, 2)
	kit.MenuSpecFree(tray.menu)

	require.Zero(t, ShellNotify("title", "body", ""))
	require.Zero(t, ShellNotify("", "", ""))
}

func TestRecentFiles(t *testing.T) {
	ClearRecentFiles()
	t.Cleanup(ClearRecentFiles)

	require.Zero(t, ShellAddRecent(""))
	require.Empty(t, RecentFiles())

	require.Zero(t, ShellAddRecent("/tmp/a"), "the system list is unsupported")
	require.Equal(t, []string{"/tmp/a"}, RecentFiles())

	require.Zero(t, ShellAddRecent("/tmp/b"))
	require.Equal(t, []string{"/tmp/b", "/tmp/a"}, RecentFiles())

	// A duplicate moves to the front instead of appearing twice.
	ShellAddRecent("/tmp/a")
	require.Equal(t, []string{"/tmp/a", "/tmp/b"}, RecentFiles())
	count := 0

	for _, p := range RecentFiles() {
		if p == "/tmp/a" {
			count++
		}
	}
	require.Equal(t, 1, count)

	for i := range MaxRecentFiles + 3 {
		ShellAddRecent(fmt.Sprintf("/tmp/%d", i))
	}
	got := RecentFiles()
	require.Len(t, got, MaxRecentFiles)
	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), got[0])
	require.NotContains(t, got, "/tmp/0")

	got[0] = "mutated"
	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), RecentFiles()[0], "a copy is returned")

	SetRecentLimit(0)
	t.Cleanup(func() { SetRecentLimit(MaxRecentFiles) })
	ShellAddRecent("/tmp/unbounded")
	require.Len(t, RecentFiles(), MaxRecentFiles+1)
	SetRecentLimit(1)
	require.Equal(t, []string{"/tmp/unbounded"}, RecentFiles())

	ClearRecentFiles()
	require.Empty(t, RecentFiles())
}
