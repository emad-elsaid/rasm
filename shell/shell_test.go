// SPDX-License-Identifier: GPL-3.0-or-later
package shell

import (
	"fmt"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"

	"github.com/stretchr/testify/require"
)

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
	shellEmit(nil, rasm.EvActivate, "item", 3, 0.5)
	require.Nil(t, got.tray)
	require.Equal(t, rasm.EvActivate, got.kind)
	require.Equal(t, "item", got.ref)
	require.Equal(t, 3.0, got.a)
	require.Equal(t, 0.5, got.b)
	require.Equal(t, "ctx", got.data)

	ShellSetCallbacks(nil)
	require.Nil(t, shellState.cb.Emit)
	shellEmit(nil, rasm.EvClick, nil, 1, 0) // nil listener: no panic
}

func TestTraySetIcon(t *testing.T) {
	_, err := NewTray(rasm.NoHost{}, "icon.png", "tooltip")
	require.Error(t, err)

	require.False(t, TraySetIcon(nil, "icon.png"))
	require.False(t, TraySetTooltip(nil, "tooltip"))
	require.False(t, TraySetMenu(nil, []rasm.MenuItem{{Text: "Open"}}))

	tray := &Tray{}
	require.False(t, TraySetIcon(tray, "icon.png"))
	require.False(t, TraySetTooltip(tray, "tooltip"))
	require.False(t, TraySetMenu(tray, []rasm.MenuItem{{Text: "Open"}, {Text: "-"}}))

	require.Zero(t, ShellNotify("", "", ""))
}

func TestTray_Close(t *testing.T) {
	var next func()
	tray := &Tray{owner: rasm.HostFuncs{AfterFunc: func(_ time.Duration, f func()) rasm.Timer {
		next = f

		return nil
	}}}
	ShellSetCallbacks(
		&ShellCallbacks{Emit: func(any, *Tray, int, any, float64, float64) { t.Error("notification after close") }},
	)
	t.Cleanup(func() { ShellSetCallbacks(nil) })
	tray.selectItem(rasm.MenuItem{Enabled: 1, Text: "Quit", Fn: func(any) { tray.Close() }})
	require.NotNil(t, next)
	next()
	next = nil
	tray.enqueue(func() { t.Error("scheduled after close") })
	require.Nil(t, next)
}

func TestRecentFiles(t *testing.T) {
	ClearRecentFiles()
	t.Cleanup(ClearRecentFiles)

	require.Zero(t, ShellAddRecent(""))
	require.Empty(t, RecentFiles())

	remember("/tmp/a")
	require.Equal(t, []string{"/tmp/a"}, RecentFiles())

	remember("/tmp/b")
	require.Equal(t, []string{"/tmp/b", "/tmp/a"}, RecentFiles())

	// A duplicate moves to the front instead of appearing twice.
	remember("/tmp/a")
	require.Equal(t, []string{"/tmp/a", "/tmp/b"}, RecentFiles())
	count := 0

	for _, p := range RecentFiles() {
		if p == "/tmp/a" {
			count++
		}
	}
	require.Equal(t, 1, count)

	for i := range MaxRecentFiles + 3 {
		remember(fmt.Sprintf("/tmp/%d", i))
	}
	got := RecentFiles()
	require.Len(t, got, MaxRecentFiles)
	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), got[0])
	require.NotContains(t, got, "/tmp/0")

	got[0] = "mutated"
	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), RecentFiles()[0], "a copy is returned")

	SetRecentLimit(0)
	t.Cleanup(func() { SetRecentLimit(MaxRecentFiles) })
	remember("/tmp/unbounded")
	require.Len(t, RecentFiles(), MaxRecentFiles+1)
	SetRecentLimit(1)
	require.Equal(t, []string{"/tmp/unbounded"}, RecentFiles())

	ClearRecentFiles()
	require.Empty(t, RecentFiles())
}
