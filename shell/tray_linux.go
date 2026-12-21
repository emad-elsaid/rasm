//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/desktop"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	itemPath      dbus.ObjectPath = "/StatusNotifierItem"
	itemInterface                 = "org.kde.StatusNotifierItem"
	menuPath      dbus.ObjectPath = "/Menu"
	menuInterface                 = "com.canonical.dbusmenu"
)

type statusItem struct {
	bus   *dbus.Conn
	props *prop.Properties
	menu  busMenu
}

type pixmap struct {
	Width, Height int32
	Data          []byte
}

type tooltip struct {
	Icon        string
	Images      []pixmap
	Title, Body string
}

func openTray(t *Tray) (trayDriver, error) {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}

	item := &statusItem{bus: bus, menu: busMenu{tray: t}}
	if err := item.register(t); err != nil {
		item.close()

		return nil, err
	}

	return item, nil
}

func (s *statusItem) register(t *Tray) error {
	activate := func(x, y int32) *dbus.Error {
		t.enqueue(func() { t.emit(rasm.EvActivate, nil, float64(x), float64(y)) })

		return nil
	}
	methods := map[string]any{"Activate": activate, "SecondaryActivate": activate}

	if err := s.bus.ExportMethodTable(methods, itemPath, itemInterface); err != nil {
		return err
	}

	if err := s.bus.Export(&s.menu, menuPath, menuInterface); err != nil {
		return err
	}

	_, err := prop.Export(s.bus, menuPath, prop.Map{menuInterface: {
		"Version": {Value: uint32(3)}, "TextDirection": {Value: "ltr"}, "Status": {Value: "normal"},
		"IconThemePath": {Value: []string{}},
	}})
	if err != nil {
		return err
	}

	name := appName(t.session.AppID())

	s.props, err = prop.Export(s.bus, itemPath, prop.Map{itemInterface: {
		"Category": {Value: "ApplicationStatus"}, "Id": {Value: name}, "Title": {Value: name},
		"Status": {Value: "Active"}, "WindowId": {Value: int32(0)}, "ItemIsMenu": {Value: false},
		"Menu": {Value: menuPath}, "IconName": {Value: t.icon}, "IconPixmap": {Value: []pixmap{}},
		"ToolTip": {Value: tooltip{Title: t.tooltip}},
	}})
	if err != nil {
		return err
	}

	signals := make(chan *dbus.Signal, 8)
	s.bus.Signal(signals)

	err = s.bus.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, watcher))
	if err != nil {
		return err
	}

	if err := s.announce(); err != nil {
		return err
	}

	go s.watch(signals)

	return nil
}

func (s *statusItem) announce() error {
	service := s.bus.Object(watcher, "/StatusNotifierWatcher")

	return desktop.Call(service, watcher+".RegisterStatusNotifierItem", string(itemPath)).Err
}

func (s *statusItem) watch(signals <-chan *dbus.Signal) {
	for signal := range signals {
		if signal.Sender != "org.freedesktop.DBus" || signal.Name != "org.freedesktop.DBus.NameOwnerChanged" {
			continue
		}

		if len(signal.Body) == 3 && signal.Body[0] == watcher && signal.Body[2] != "" {
			_ = s.announce()
		}
	}
}

func (s *statusItem) updateIcon(icon string) bool {
	s.props.SetMust(itemInterface, "IconName", icon)

	return s.bus.Emit(itemPath, itemInterface+".NewIcon") == nil
}

func (s *statusItem) updateTooltip(text string) bool {
	s.props.SetMust(itemInterface, "ToolTip", tooltip{Title: text})

	return s.bus.Emit(itemPath, itemInterface+".NewToolTip") == nil
}

func (s *statusItem) updateMenu(items []rasm.MenuItem) bool {
	revision := s.menu.replace(items)

	return s.bus.Emit(menuPath, menuInterface+".LayoutUpdated", revision, int32(0)) == nil
}

func (s *statusItem) close() {
	_ = s.bus.Close()
}
