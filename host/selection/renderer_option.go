// SPDX-License-Identifier: GPL-3.0-or-later

package selection

// RendererOption is one renderer candidate and its availability.
type RendererOption struct {
	Name      string
	Available bool
	Detail    string
}
