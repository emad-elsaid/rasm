// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import "github.com/emad-elsaid/bui-go/kit"

// TabsClass returns the Tabs class.
func TabsClass() *kit.Class { return tabsClass }

// NewTabs creates a Tabs node.
func NewTabs() *kit.Node { return kit.NewNode(tabsClass) }

// SidetabsClass returns the Sidetabs class.
func SidetabsClass() *kit.Class { return sidetabsClass }

// NewSidetabs creates a Sidetabs node.
func NewSidetabs() *kit.Node { return kit.NewNode(sidetabsClass) }

// NewPanel creates a Panel node.
// PanelClass returns the panel class.
func PanelClass() *kit.Class { return panelClass }

func NewPanel() *kit.Node { return kit.NewNode(panelClass) }
