// SPDX-License-Identifier: GPL-3.0-or-later

package selection

// HostInfo is the resolved host plus the ordered candidates.
type HostInfo struct {
	Mode       string
	Name       string
	Candidates []HostOption
}
