//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"bufio"
	"os/exec"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"github.com/godbus/dbus/v5"
	"github.com/stretchr/testify/require"
)

func privateBus(t *testing.T) *dbus.Conn {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "dbus-daemon", "--session", "--nofork", "--print-address=1")
	out, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	scanner := bufio.NewScanner(out)
	require.True(t, scanner.Scan())
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", scanner.Text())

	bus, err := dbus.ConnectSessionBus()
	require.NoError(t, err)
	t.Cleanup(func() { _ = bus.Close() })

	return bus
}

func TestDesktopFeatures(t *testing.T) {
	var s Session

	s.SetAppID("org.example.Editor")

	bus := privateBus(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	require.Equal(t, ShellFeatureRecent, Features())
	require.Zero(t, s.Notify("missing", "", ""))

	for _, name := range []string{watcher, notifications, "org.kde.JobViewServer"} {
		result, err := bus.RequestName(name, dbus.NameFlagDoNotQueue)
		require.NoError(t, err)
		require.Equal(t, dbus.RequestNameReplyPrimaryOwner, result)
	}

	require.Equal(t, ShellFeatureRecent|ShellFeatureTray|ShellFeatureNotify|ShellFeatureProgress, Features())

	t.Run("notification", func(t *testing.T) {
		received := make(chan string, 1)
		send := func(app string, id uint32, icon, title, body string, actions []string,
			hints map[string]dbus.Variant, timeout int32,
		) (uint32, *dbus.Error) {
			received <- app + " " + icon + " " + title + " " + body

			return 42, nil
		}
		require.NoError(
			t,
			bus.ExportMethodTable(map[string]any{"Notify": send}, "/org/freedesktop/Notifications", notifications),
		)
		require.Equal(t, 42, s.Notify("Ready", "A < B", "info"))
		require.Equal(t, "org.example.Editor info Ready A &lt; B", <-received)
	})

	t.Run("job", func(t *testing.T) {
		const (
			server = "org.kde.JobViewServer"
			path   = dbus.ObjectPath("/JobViewServer/1")
		)

		request := func(string, string, int32) (dbus.ObjectPath, *dbus.Error) { return path, nil }
		require.NoError(t, bus.ExportMethodTable(map[string]any{"requestView": request}, "/JobViewServer", server))

		percent := make(chan uint32, 1)
		end := make(chan string, 1)

		require.NoError(t, bus.ExportMethodTable(map[string]any{
			"setSuspended": func(bool) *dbus.Error { return nil },
			"setPercent": func(n uint32) *dbus.Error {
				percent <- n

				return nil
			},
			"terminate": func(message string) *dbus.Error {
				end <- message

				return nil
			},
		}, path, "org.kde.JobViewV2"))

		var job desktop.Job

		require.True(t, job.Set(ProgressNormal, 0.37))
		require.True(t, job.Set(ProgressNone, 0))
		require.Equal(t, uint32(37), receive(t, percent))
		require.Empty(t, receive(t, end))
		require.True(t, job.Set(ProgressIndeterminate, 0))

		_, err := bus.ReleaseName(server)
		require.NoError(t, err)
		require.False(t, job.Set(ProgressNormal, 0.5))

		_, err = bus.RequestName(server, dbus.NameFlagDoNotQueue)

		require.NoError(t, err)
		require.True(t, job.Set(ProgressNormal, 0.75))
		require.Equal(t, uint32(75), receive(t, percent))
		job.Close()
		require.Empty(t, receive(t, end))
	})

	t.Run("tray", func(t *testing.T) {
		names := make(chan string, 1)
		register := func(sender dbus.Sender, path string) *dbus.Error {
			names <- string(sender)

			return nil
		}
		require.NoError(t, bus.ExportMethodTable(map[string]any{"RegisterStatusNotifierItem": register},
			"/StatusNotifierWatcher", watcher))

		queue := make(chan func(), 4)
		host := rasm.HostFuncs{CanSchedule_: true, AfterFunc: func(_ time.Duration, fn func()) rasm.Timer {
			queue <- fn

			return nil
		}}
		tray, err := s.NewTray(host, "folder", "Test")
		require.NoError(t, err)

		defer tray.Close()

		name := receive(t, names)

		_, err = bus.ReleaseName(watcher)
		require.NoError(t, err)

		_, err = bus.RequestName(watcher, dbus.NameFlagDoNotQueue)
		require.NoError(t, err)
		require.Equal(t, name, receive(t, names))

		item := bus.Object(name, itemPath)
		id, err := item.GetProperty(itemInterface + ".Id")
		require.NoError(t, err)
		require.Equal(t, s.AppID(), id.Value())

		require.True(t, TraySetTooltip(tray, "changed"))
		require.True(t, TraySetIcon(tray, "edit"))

		icon, err := item.GetProperty(itemInterface + ".IconName")
		require.NoError(t, err)
		require.Equal(t, "edit", icon.Value())

		var clicks int

		items := []rasm.MenuItem{{Text: "Open", Enabled: 1, Fn: func(any) { clicks++ }}}
		require.True(t, TraySetMenu(tray, items))

		items[0].Text = "mutated"

		menu := bus.Object(name, menuPath)

		var (
			rev  uint32
			tree menuLayout
		)

		require.NoError(
			t,
			desktop.Call(menu, menuInterface+".GetLayout", int32(0), int32(-1), []string{}).Store(&rev, &tree),
		)
		require.Len(t, tree.Children, 1)

		var leaf menuLayout

		require.NoError(t, tree.Children[0].Store(&leaf))
		require.Equal(t, "Open", leaf.Props["label"].Value())
		require.NoError(
			t,
			desktop.Call(menu, menuInterface+".Event", leaf.ID, "clicked", dbus.MakeVariant(""), uint32(0)).Err,
		)
		require.Zero(t, clicks)
		receive(t, queue)()

		require.Equal(t, 1, clicks)
		require.True(t, TraySetMenu(tray, nil))
		require.NoError(
			t,
			desktop.Call(menu, menuInterface+".Event", leaf.ID, "clicked", dbus.MakeVariant(""), uint32(0)).Err,
		)
		require.Empty(t, queue)
		require.NoError(t, desktop.Call(item, itemInterface+".Activate", int32(1), int32(2)).Err)
		s.SetCallbacks(
			&Callbacks{
				Emit: func(any, *Tray, int, any, float64, float64) { t.Error("closed tray delivered event") },
			},
		)

		tray.Close()
		receive(t, queue)()
		require.False(t, TraySetIcon(tray, "closed"))
	})
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()

	select {
	case v := <-ch:
		return v
	case <-time.After(3 * time.Second):
		t.Fatal("desktop event timed out")
	}

	var zero T

	return zero
}
