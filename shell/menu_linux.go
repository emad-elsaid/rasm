//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package shell

import (
	"sync"

	"github.com/emad-elsaid/rasm"
	"github.com/godbus/dbus/v5"
)

type busMenu struct {
	mu       sync.Mutex
	tray     *Tray
	revision uint32
	lastID   int32
	nodes    map[int32]menuNode
}

type menuNode struct {
	item     rasm.MenuItem
	children []int32
}

type menuLayout struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

// GetLayout returns the requested subtree with stable IDs until the next menu update.
func (m *busMenu) GetLayout(parent, depth int32, _ []string) (uint32, menuLayout, *dbus.Error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.nodes[parent]; !ok && parent != 0 {
		return 0, menuLayout{}, dbus.NewError(menuInterface+".InvalidMenuitem", nil)
	}

	return m.revision, m.layout(parent, depth), nil
}

// AboutToShow reports that layout changes are already pushed by LayoutUpdated.
func (*busMenu) AboutToShow(int32) (bool, *dbus.Error) {
	return false, nil
}

// Event routes clicks to the host and ignores obsolete item IDs.
func (m *busMenu) Event(id int32, event string, _ dbus.Variant, _ uint32) *dbus.Error {
	if event == "clicked" {
		m.mu.Lock()

		item := m.nodes[id].item
		m.mu.Unlock()
		m.tray.selectItem(item)
	}

	return nil
}

func (m *busMenu) replace(items []rasm.MenuItem) uint32 {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.revision++

	m.nodes = make(map[int32]menuNode)
	m.nodes[0] = menuNode{children: m.add(items, true)}

	return m.revision
}

func (m *busMenu) add(items []rasm.MenuItem, enabled bool) []int32 {
	ids := make([]int32, len(items))
	for i, item := range items {
		if !enabled {
			item.Enabled = 0
		}

		m.lastID++

		ids[i] = m.lastID
		m.nodes[ids[i]] = menuNode{item: item, children: m.add(item.Sub, item.Enabled != 0)}
	}

	return ids
}

func (m *busMenu) layout(id, depth int32) menuLayout {
	n := m.nodes[id]
	props := make(map[string]dbus.Variant)

	if id == 0 || len(n.children) > 0 {
		props["children-display"] = dbus.MakeVariant("submenu")
	}

	if n.item.Text == "-" {
		props["type"] = dbus.MakeVariant("separator")
	} else if id != 0 {
		props["label"] = dbus.MakeVariant(n.item.Text)
		props["enabled"] = dbus.MakeVariant(n.item.Enabled != 0)

		if n.item.Checked >= 0 {
			props["toggle-type"] = dbus.MakeVariant("checkmark")
			props["toggle-state"] = dbus.MakeVariant(int32(min(n.item.Checked, 1)))
		}
	}

	result := menuLayout{ID: id, Props: props}

	if depth != 0 {
		for _, childID := range n.children {
			result.Children = append(result.Children, dbus.MakeVariant(m.layout(childID, depth-1)))
		}
	}

	return result
}
