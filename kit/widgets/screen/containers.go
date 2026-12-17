// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import "github.com/emad-elsaid/bui-go/kit"

// SidebarOpts is Sidebar.
type SidebarOpts struct {
	kit.Opts
	Current  int // active category index
	OnChange func(index int)
}

// NewSidebarWith is an editor's N-panel: panels with a Category show under a
// tab per category.
func NewSidebarWith(panels []kit.Widget, opts ...SidebarOpts) *Sidebar {
	o := kit.OneOption(opts)
	w := NewSidebar()
	o.Apply(w)

	for _, p := range panels {
		w.Add(p)
	}
	if o.Current != 0 {
		// upstream's Sidebar writes "value"; the kit aliases it to
		// current for tabs/sidetabs/sidebar, so "current" also works.
		w.SetCurrent(o.Current)
	}
	if o.OnChange != nil {
		cb := o.OnChange
		kit.On(w, kit.Handlers{Change: func(source kit.Widget) { cb(kit.As[*Sidebar](source).Current) }})
	}

	return w
}
