//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"errors"
	"runtime"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm"
)

type statusItem struct {
	tray                 *Tray
	item, button, target objc.ID
	menu                 objc.ID
	commands             map[objc.ID]rasm.MenuItem
}

func statusClass() (objc.Class, error) {
	const name = "RasmStatusTarget"

	if target := objc.GetClass(name); target != 0 {
		return target, nil
	}

	// Main-thread registration; each target retains its callback as representedObject.
	return objc.RegisterClass(name, objc.GetClass("NSMenuItem"), nil, nil, []objc.MethodDef{
		{Cmd: objc.RegisterName("rasmAction:"), Fn: func(target objc.ID, _ objc.SEL, sender objc.ID) {
			if action := objc.Block(send(target, "representedObject")); action != 0 {
				action.Invoke(sender)
			}
		}},
	})
}

func openTray(t *Tray) (trayDriver, error) {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if desktopFeatures()&ShellFeatureTray == 0 || !mainThread() {
		return nil, errors.New("shell: status items require AppKit on the main thread")
	}

	defer pool()()

	target, err := statusClass()
	if err != nil {
		return nil, err
	}

	send(class("NSApplication"), "sharedApplication")

	bar := send(class("NSStatusBar"), "systemStatusBar")
	item := send(bar, "statusItemWithLength:", -2.0)
	s := &statusItem{
		tray:   t,
		item:   send(item, "retain"),
		button: send(item, "button"),
		target: send(objc.ID(target), "new"),
	}

	if s.button == 0 || s.target == 0 || !s.updateIcon(t.icon) {
		s.close()

		return nil, errors.New("shell: cannot create status button or load its icon")
	}

	action := objc.NewBlock(s.action)
	send(s.target, "setRepresentedObject:", action)
	action.Release()
	s.updateTooltip(t.tooltip)
	send(s.button, "setTarget:", s.target)
	send(s.button, "setAction:", objc.RegisterName("rasmAction:"))

	const leftUp, rightDown = 2, 3

	send(s.button, "sendActionOn:", 1<<leftUp|1<<rightDown)

	return s, nil
}

func (s *statusItem) updateIcon(icon string) bool {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if !mainThread() {
		return false
	}

	defer pool()()

	image := send(send(class("NSApplication"), "sharedApplication"), "applicationIconImage")

	if icon != "" {
		url := fileURL(icon)
		if url == 0 {
			return false
		}

		image = send(send(class("NSImage"), "alloc"), "initWithContentsOfURL:", url)
		if image == 0 {
			image = send(class("NSImage"), "imageNamed:", str(icon))
		} else {
			defer send(image, "release")
		}
	}

	if image == 0 {
		return false
	}

	const scaleProportionally = 3

	send(s.button, "setImageScaling:", scaleProportionally)
	send(s.button, "setImage:", image)

	return true
}

func (s *statusItem) updateTooltip(tooltip string) bool {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if !mainThread() {
		return false
	}

	defer pool()()

	send(s.button, "setToolTip:", str(tooltip))

	return true
}

func (s *statusItem) updateMenu(items []rasm.MenuItem) bool {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	if !mainThread() {
		return false
	}

	defer pool()()

	send(s.menu, "release")

	s.menu = 0
	s.commands = make(map[objc.ID]rasm.MenuItem)

	if len(items) > 0 {
		s.menu = s.buildMenu(items)
	}

	return true
}

func (s *statusItem) buildMenu(items []rasm.MenuItem) objc.ID {
	menu := send(class("NSMenu"), "new")
	send(menu, "setAutoenablesItems:", false)

	for _, item := range items {
		if item.Text == "-" || item.Text == "" {
			send(menu, "addItem:", send(class("NSMenuItem"), "separatorItem"))

			continue
		}

		row := send(menu, "addItemWithTitle:action:keyEquivalent:", str(item.Text), 0, str(""))
		send(row, "setEnabled:", item.Enabled != 0)

		if item.Checked > 0 {
			send(row, "setState:", 1)
		}

		if len(item.Sub) > 0 {
			sub := s.buildMenu(item.Sub)
			send(row, "setSubmenu:", sub)
			send(sub, "release")

			continue
		}

		send(row, "setTarget:", s.target)
		send(row, "setAction:", objc.RegisterName("rasmAction:"))

		s.commands[row] = item
	}

	return menu
}

func (s *statusItem) close() {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()
	defer pool()()

	if !mainThread() {
		block := objc.NewBlock(func(objc.Block) { s.close() })
		defer block.Release()

		send(send(class("NSOperationQueue"), "mainQueue"), "addOperationWithBlock:", block)

		return
	}

	send(s.target, "setRepresentedObject:", 0)
	send(s.button, "setTarget:", 0)

	if s.item != 0 {
		send(send(class("NSStatusBar"), "systemStatusBar"), "removeStatusItem:", s.item)
		send(s.item, "release")
	}

	send(s.menu, "release")
	send(s.target, "release")
}

func (s *statusItem) action(_ objc.Block, sender objc.ID) {
	if sender != s.button {
		if item, ok := s.commands[sender]; ok && item.Enabled != 0 {
			s.tray.selectItem(item)
		}

		return
	}

	event := send(send(class("NSApplication"), "sharedApplication"), "currentEvent")

	const rightDown, control = 3, 1 << 18

	if s.menu != 0 && (send(event, "type") == rightDown || send(event, "modifierFlags")&control != 0) {
		send(class("NSMenu"), "popUpContextMenu:withEvent:forView:", s.menu, event, sender)

		return
	}

	type point struct{ X, Y float64 }

	p := objc.Send[point](class("NSEvent"), objc.RegisterName("mouseLocation"))
	t := s.tray
	t.enqueue(func() { t.emit(rasm.EvActivate, nil, p.X, p.Y) })
}
