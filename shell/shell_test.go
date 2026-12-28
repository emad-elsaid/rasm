// SPDX-License-Identifier: GPL-3.0-or-later
package shell

import (
	"fmt"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"

	"github.com/stretchr/testify/require"
)

type progressHost struct {
	rasm.NoHost

	state int
	value float32
}

func (h *progressHost) SetProgress(state int, value float32) bool {
	h.state, h.value = state, value

	return state != ProgressError
}

func TestWindowSetProgress(t *testing.T) {
	require.False(t, WindowSetProgress(nil, ProgressNormal, 1))
	require.False(t, WindowSetProgress(rasm.NoHost{}, ProgressNormal, 1))

	h := &progressHost{}
	require.True(t, WindowSetProgress(h, ProgressNormal, 2))
	require.Equal(t, ProgressNormal, h.state)
	require.InDelta(t, 1, h.value, 0)
	require.False(t, WindowSetProgress(h, ProgressError+1, 0))
	require.Equal(t, ProgressNormal, h.state)
	require.False(t, WindowSetProgress(h, ProgressError, -1))
	require.Equal(t, ProgressError, h.state)
	require.Zero(t, h.value)
}

func TestSession_AppID(t *testing.T) {
	var s, other Session

	require.Empty(t, s.AppID())
	s.SetAppID("org.example.App")
	s.SetAppID("")
	other.SetAppID("org.example.Other")

	require.Equal(t, "org.example.App", s.AppID())
	require.Equal(t, "org.example.Other", other.AppID())
}

func TestSession_SetCallbacks(t *testing.T) {
	var s, other Session

	var got struct {
		tray *Tray
		kind int
		ref  any
		a, b float64
		data any
	}

	tray := &Tray{session: &s}
	cb := Callbacks{
		Data: "ctx",
		Emit: func(data any, tray *Tray, kind int, ref any, a, b float64) {
			got.data, got.tray, got.kind, got.ref, got.a, got.b = data, tray, kind, ref, a, b
		},
	}
	s.SetCallbacks(&cb)

	cb.Data = "other"
	other.SetCallbacks(&cb)
	tray.emit(rasm.EvActivate, "item", 3, 0.5)

	require.Same(t, tray, got.tray)
	require.Equal(t, rasm.EvActivate, got.kind)
	require.Equal(t, "item", got.ref)
	require.InDelta(t, 3.0, got.a, 0)
	require.InDelta(t, 0.5, got.b, 0)
	require.Equal(t, "ctx", got.data)

	s.SetCallbacks(nil)
	tray.emit(rasm.EvClick, nil, 1, 0)
	require.Equal(t, rasm.EvActivate, got.kind)
	(&Tray{session: &other}).emit(rasm.EvClick, nil, 1, 0)
	require.Equal(t, "other", got.data)
}

func TestTraySetIcon(t *testing.T) {
	var s Session

	_, err := s.NewTray(rasm.NoHost{}, "icon.png", "tooltip")
	require.Error(t, err)

	require.False(t, TraySetIcon(nil, "icon.png"))
	require.False(t, TraySetTooltip(nil, "tooltip"))
	require.False(t, TraySetMenu(nil, []rasm.MenuItem{{Text: "Open"}}))

	tray := &Tray{icon: "old.png", tooltip: "old"}
	require.False(t, TraySetIcon(tray, "icon.png"))
	require.False(t, TraySetTooltip(tray, "tooltip"))
	require.Equal(t, "old.png", tray.icon)
	require.Equal(t, "old", tray.tooltip)
	require.False(t, TraySetMenu(tray, []rasm.MenuItem{{Text: "Open"}, {Text: "-"}}))

	require.Zero(t, s.Notify("", "", ""))
}

func TestTray_Close(t *testing.T) {
	var next func()

	tray := &Tray{session: &Session{}, owner: rasm.HostFuncs{AfterFunc: func(_ time.Duration, f func()) rasm.Timer {
		next = f

		return nil
	}}}

	tray.session.SetCallbacks(
		&Callbacks{Emit: func(any, *Tray, int, any, float64, float64) { t.Error("notification after close") }},
	)
	tray.selectItem(rasm.MenuItem{Enabled: 1, Text: "Quit", Fn: func(any) { tray.Close() }})
	require.NotNil(t, next)
	next()

	next = nil

	tray.enqueue(func() { t.Error("scheduled after close") })

	require.Nil(t, next)
}

func TestSession_RecentFiles(t *testing.T) {
	var s, other Session

	require.Zero(t, s.AddRecent(""))
	require.Empty(t, s.RecentFiles())

	other.SetRecentLimit(1)
	other.remember("/tmp/other")
	s.remember("/tmp/a")
	require.Equal(t, []string{"/tmp/a"}, s.RecentFiles())

	s.remember("/tmp/b")
	require.Equal(t, []string{"/tmp/b", "/tmp/a"}, s.RecentFiles())

	// A duplicate moves to the front instead of appearing twice.
	s.remember("/tmp/a")
	require.Equal(t, []string{"/tmp/a", "/tmp/b"}, s.RecentFiles())

	for i := range MaxRecentFiles + 3 {
		s.remember(fmt.Sprintf("/tmp/%d", i))
	}

	got := s.RecentFiles()
	require.Len(t, got, MaxRecentFiles)
	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), got[0])
	require.NotContains(t, got, "/tmp/0")

	got[0] = "mutated"

	require.Equal(t, fmt.Sprintf("/tmp/%d", MaxRecentFiles+2), s.RecentFiles()[0], "a copy is returned")

	s.SetRecentLimit(0)
	s.remember("/tmp/unbounded")
	require.Len(t, s.RecentFiles(), MaxRecentFiles+1)
	s.SetRecentLimit(1)
	require.Equal(t, []string{"/tmp/unbounded"}, s.RecentFiles())

	s.ClearRecentFiles()
	require.Empty(t, s.RecentFiles())
	require.Equal(t, []string{"/tmp/other"}, other.RecentFiles())
}
