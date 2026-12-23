// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"sync"

	"github.com/emad-elsaid/rasm"
)

// Tray holds the icon, tooltip and menu for one tray item.
type Tray struct {
	mu      sync.Mutex
	session *Session
	owner   rasm.Host
	driver  trayDriver
	closed  bool
	icon    string
	tooltip string
	menu    []rasm.MenuItem
}

// Close unregisters the tray and discards pending callbacks before its host closes.
func (t *Tray) Close() {
	if t == nil {
		return
	}

	t.mu.Lock()

	driver := t.driver

	t.driver, t.menu, t.closed = nil, nil, true
	t.mu.Unlock()

	if driver != nil {
		driver.close()
	}
}

func (t *Tray) emit(kind int, ref any, a, b float64) {
	t.session.mu.Lock()

	cb := t.session.cb
	t.session.mu.Unlock()

	if cb.Emit != nil {
		cb.Emit(cb.Data, t, kind, ref, a, b)
	}
}

func (t *Tray) enqueue(fn func()) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return
	}

	t.owner.After(0, func() {
		if !t.isClosed() {
			fn()
		}
	})
}

func (t *Tray) isClosed() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.closed
}

func (t *Tray) selectItem(item rasm.MenuItem) {
	if item.Enabled == 0 || item.Text == "-" || len(item.Sub) != 0 {
		return
	}

	t.enqueue(func() {
		if item.Fn != nil {
			item.Fn(item.Data)
		}

		if !t.isClosed() {
			t.emit(rasm.EvClick, item.Ref, 0, 0)
		}
	})
}
