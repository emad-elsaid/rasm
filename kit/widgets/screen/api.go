// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import "github.com/emad-elsaid/bui-go/kit"

// ScreenClass returns the Screen class.
func ScreenClass() *kit.Class { return screenClass }

// AreaClass returns the Area class.
func AreaClass() *kit.Class { return areaClass }

// SidebarClass returns the Sidebar class.
func SidebarClass() *kit.Class { return sidebarClass }

// NewSidebar creates a Sidebar node.
func NewSidebar() *kit.Node { return kit.NewNode(sidebarClass) }

// AreaheaderClass returns the Areaheader class.
func AreaheaderClass() *kit.Class { return areaheaderClass }

// NewAreaheader creates a Areaheader node.
func NewAreaheader() *kit.Node { return kit.NewNode(areaheaderClass) }
