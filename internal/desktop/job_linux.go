// SPDX-License-Identifier: GPL-3.0-or-later

package desktop

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/godbus/dbus/v5"
)

// Call bounds synchronous desktop service calls on the UI thread.
func Call(obj dbus.BusObject, method string, args ...any) *dbus.Call {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return obj.CallWithContext(ctx, method, 0, args...)
}

// Owned reports whether a service currently has a session bus owner.
func Owned(bus *dbus.Conn, name string) bool {
	var owned bool

	return Call(bus.BusObject(), "org.freedesktop.DBus.NameHasOwner", name).Store(&owned) == nil && owned
}

// JobServer returns the unique owner of the KDE progress service, or an empty name.
func JobServer(bus *dbus.Conn) string {
	for _, name := range []string{"org.kde.JobViewServer", "org.kde.kuiserver"} {
		var owner string

		if Call(bus.BusObject(), "org.freedesktop.DBus.GetNameOwner", name).Store(&owner) == nil {
			return owner
		}
	}

	return ""
}

// Job owns a window's current job view on the UI loop.
type Job struct {
	view dbus.BusObject
	busy bool
}

// Set updates progress, recreating the view when switching to indeterminate mode.
func (j *Job) Set(state int, value float32) bool {
	if state < None || state > Error {
		return false
	}

	bus, err := dbus.SessionBus()
	if err != nil {
		j.view = nil

		return false
	}

	name := JobServer(bus)
	if j.view != nil && j.view.Destination() != name {
		j.view = nil
	}

	if name == "" {
		return false
	}

	if state == None {
		return j.finish("")
	}

	if j.view != nil && state == Indeterminate && !j.busy {
		j.finish("")
	}

	if j.view == nil && !j.start(bus, name) {
		return false
	}

	if state == Error {
		return j.finish("Operation failed")
	}

	j.busy = state == Indeterminate
	if !j.send("setSuspended", state == Paused) {
		return false
	}

	return j.busy || j.send("setPercent", uint32(max(0, min(1, value))*100+0.5))
}

// Close releases the active view when a window closes.
func (j *Job) Close() {
	j.finish("")
}

func (j *Job) start(bus *dbus.Conn, name string) bool {
	app := filepath.Base(os.Args[0])

	var path dbus.ObjectPath

	server := bus.Object(name, "/JobViewServer")

	if Call(server, "org.kde.JobViewServer.requestView", app, app, int32(0)).Store(&path) != nil || !path.IsValid() {
		return false
	}

	j.view = bus.Object(name, path)

	return true
}

func (j *Job) send(method string, arg any) bool {
	return j.view.Call("org.kde.JobViewV2."+method, dbus.FlagNoReplyExpected, arg).Err == nil
}

func (j *Job) finish(message string) bool {
	if j.view == nil {
		return false
	}

	ok := j.send("terminate", message)

	j.view = nil

	return ok
}
