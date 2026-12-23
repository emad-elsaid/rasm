// SPDX-License-Identifier: GPL-3.0-or-later

package selection

// RendererInfo is the resolved renderer plus the ordered candidates.
type RendererInfo struct {
	Mode       string
	Host       string
	Name       string
	Candidates []RendererOption
}
