// Shared widget helpers used by the classes.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

func (n *Node) ItemText(i int) string {
	if i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i]
	}
	return ""
}

func (n *Node) ItemIcon(i int) int {
	if i >= 0 && i < len(n.ItemIcons) {
		return n.ItemIcons[i]
	}
	return 0
}
