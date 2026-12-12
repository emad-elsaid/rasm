// SPDX-License-Identifier: GPL-3.0-or-later

package lists

import "github.com/emad-elsaid/bui-go/kit"

// ListClass returns the List class.
func ListClass() *kit.Class { return listClass }

// NewList creates a List node.
func NewList() *kit.Node { return kit.NewNode(listClass) }

// TreeClass returns the Tree class.
func TreeClass() *kit.Class { return treeClass }

// NewTree creates a Tree node.
func NewTree() *kit.Node { return kit.NewNode(treeClass) }

// GridviewClass returns the Gridview class.
func GridviewClass() *kit.Class { return gridviewClass }

// NewGridview creates a Gridview node.
func NewGridview() *kit.Node { return kit.NewNode(gridviewClass) }
