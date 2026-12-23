// SPDX-License-Identifier: GPL-3.0-or-later

package scalar

// Btoi is b ? 1 : 0.
func Btoi(b bool) int {
	if b {
		return 1
	}

	return 0
}

// Btof is b ? 1 : 0 as a float.
func Btof(b bool) float64 {
	return float64(Btoi(b))
}
