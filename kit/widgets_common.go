// Shared widget helpers used by the classes.
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// ItemText returns the item at index i or an empty string outside the list.
func (n *Node) ItemText(i int) string {
	if i >= 0 && i < len(n.Items.V) {
		return n.Items.V[i]
	}

	return ""
}

// ItemIcon asks the widget for an item's icon or returns zero without a provider.
func (n *Node) ItemIcon(i int) int {
	if n != nil {
		if w, ok := n.Widget.(ItemIconProvider); ok {
			return w.ItemIconAt(i)
		}
	}

	return 0
}
