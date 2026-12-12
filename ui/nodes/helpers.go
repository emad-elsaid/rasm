// Helpers the node editor constructors share.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package nodes

func onOff(v bool) float64 {
	if v {
		return 1
	}
	return 0
}
