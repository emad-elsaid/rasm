// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

// PanelOpts is Panel.
type PanelOpts struct {
	kit.Opts
	Icon      string
	Collapsed bool
	Category  string       // in a Sidebar: the tab it shows under
	Pinned    bool         // in a Sidebar: shown under every tab
	Header    []kit.Widget // header widgets, before the title's body
	OnToggle  func(bool)   // opened or closed
	OnPin     func(bool)   // the pin toggled
	OnMove    func(from, to int)
}

// NewPanel is a collapsible panel. Children go into the panel body, as the
// upstream Panel does.
func NewPanel(title string, children ...kit.Widget) *Panel {
	return NewPanelWith(title, PanelOpts{}, children...)
}

// NewPanelWith creates a panel with options.
func NewPanelWith(title string, o PanelOpts, children ...kit.Widget) *Panel {
	w := emptyPanel()
	o.Apply(w)
	w.SetText(title)
	if o.Category != "" {
		w.SetCategory(o.Category)
	}
	if o.Pinned {
		w.SetPinned(true)
	}
	if o.Icon != "" {
		w.SetIconName(o.Icon)
	}
	if o.Collapsed {
		w.SetCollapsed(true)
	}

	for _, h := range o.Header {
		w.Add(h)
	}

	for _, c := range children {
		w.Body.Add(c)
	}
	if o.OnToggle != nil || o.OnPin != nil || o.OnMove != nil {
		kit.On(w, kit.Handlers{Toggle: o.OnToggle, Pin: o.OnPin, Move: o.OnMove})
	}

	return w
}

// Toggle flips the panel without sending an input event.
func (p *Panel) Toggle() {
	p.SetCollapsed(!p.Collapsed)
}

// Tab is one Tabs page.
type Tab struct {
	Title string
	Page  kit.Widget
}

// TabsOpts is Tabs and SideTabs.
type TabsOpts struct {
	kit.Opts
	Current  int
	OnChange func(index int)
}

// NewTabsWith is a tab strip over pages; the current page shows below it.
func NewTabsWith(pages []Tab, opts ...TabsOpts) *Tabs {
	o := kit.OneOption(opts)
	w := NewTabs()
	o.Apply(w)

	titles := make([]string, len(pages))
	for i, p := range pages {
		titles[i] = p.Title
	}
	w.SetItems(titles)

	for _, p := range pages {
		if kit.BaseOf(p.Page) != nil {
			w.Add(p.Page)
		} else {
			w.Add(kit.NewColumn()) // keep title/page indices aligned
		}
	}
	w.configure(o)

	return w
}

func (n *tabStrip) configure(o TabsOpts) {
	if o.Current != 0 {
		n.SetCurrent(o.Current)
	}
	if cb := o.OnChange; cb != nil {
		kit.On(n.Widget, kit.Handlers{Change: func(kit.Widget) { cb(n.Current) }})
	}
}

// Titles returns a copy of the page titles.
func (tabs *tabStrip) Titles() []string {
	return append([]string(nil), tabs.Items...)
}

// Page returns the active page or nil if there is none.
func (tabs *tabStrip) Page() kit.Widget {
	return tabs.Child(tabs.Current)
}

// Select shows a different valid page and notifies its change handler.
func (tabs *tabStrip) Select(i int) {
	if i == tabs.Current || i < 0 || i >= len(tabs.Kids) {
		return
	}
	tabs.SetCurrent(i)
	if h := kit.Callbacks(tabs.Widget); h.Change != nil {
		h.Change(tabs.Widget)
	}
}

// SideTab is one SideTabs page; an empty Group starts a new tab group.
type SideTab struct {
	Icon  string
	Title string
	Page  kit.Widget
	Group bool
}

// NewSideTabs is the properties editor's icon tab strip on the left.
func NewSideTabs(pages []SideTab, opts ...TabsOpts) *Sidetabs {
	o := kit.OneOption(opts)
	w := NewEmptySideTabs()
	o.Apply(w)
	items := make([]string, len(pages))
	icons := make([]string, len(pages))

	groups := make([]string, len(pages))
	for i, p := range pages {
		items[i] = p.Title
		icons[i] = p.Icon
		if p.Group {
			groups[i] = "1"
		} else {
			groups[i] = "0"
		}
	}
	w.SetItems(items)
	w.SetIconNames(icons)
	w.SetGroups(groups)

	for _, p := range pages {
		if kit.BaseOf(p.Page) != nil {
			w.Add(p.Page)
		} else {
			w.Add(kit.NewColumn())
		}
	}
	w.configure(o)

	return w
}

// SetPinned keeps the panel open during group changes.
func (p *Panel) SetPinned(on bool) {
	p.Stale()
	if p.Pinned == on {
		return
	}
	p.Pinned = on
	p.Relayout()
	kit.Invalidate(p)
}

// SetGroups assigns a group label to each page.
func (s *Sidetabs) SetGroups(groups []string) {
	s.Stale()
	s.Groups = append([]string(nil), groups...)
	s.Invalidate()
	s.Relayout()
}
