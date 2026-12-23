// SPDX-License-Identifier: GPL-3.0-or-later

package theme

// Motion groups the interaction timings of a theme.
type Motion struct {
	Press, Hover, Color, Switch, Selection, Expansion, Reorder Transition
}
