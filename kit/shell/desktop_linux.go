//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/emad-elsaid/bui-go/kit/internal/desktop"
	"github.com/godbus/dbus/v5"
)

const (
	watcher       = "org.kde.StatusNotifierWatcher"
	notifications = "org.freedesktop.Notifications"
)

func appName() string {
	if id := ShellAppID(); id != "" {
		return id
	}

	return filepath.Base(os.Args[0])
}

func desktopFeatures() int {
	flags := 0
	if recentPath() != "" {
		flags |= ShellFeatureRecent
	}
	bus, err := dbus.SessionBus()
	if err != nil {
		return flags
	}
	if desktop.Owned(bus, watcher) {
		flags |= ShellFeatureTray
	}
	if desktop.Owned(bus, notifications) {
		flags |= ShellFeatureNotify
	}
	if desktop.JobServer(bus) != "" {
		flags |= ShellFeatureProgress
	}

	return flags
}

func notify(title, body, icon string) int {
	bus, err := dbus.SessionBus()
	if err != nil || !desktop.Owned(bus, notifications) {
		return 0
	}
	hints := map[string]dbus.Variant{}
	if app := ShellAppID(); app != "" {
		hints["desktop-entry"] = dbus.MakeVariant(strings.TrimSuffix(app, ".desktop"))
	}
	service := bus.Object(notifications, "/org/freedesktop/Notifications")
	var id uint32
	call := desktop.Call(service, notifications+".Notify", appName(), uint32(0), icon,
		title, html.EscapeString(body), []string{}, hints, int32(-1))
	if call.Store(&id) != nil {
		return 0
	}

	return int(id)
}
