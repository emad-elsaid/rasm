// Shared widget helpers used by the classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

func itemText(n *Node, i int) string {
	if i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i]
	}
	return ""
}

func itemIcon(n *Node, i int) int {
	if i >= 0 && i < len(n.ItemIcons) {
		return n.ItemIcons[i]
	}
	return 0
}
