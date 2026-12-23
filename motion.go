// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Motion stores a widget's initial values, animation targets and transition settings.
type Motion struct {
	Initial    map[int]any
	Animate    map[int]any
	Transition map[string]any // Use time.Duration for delays and durations.
}
