// Typed setters for the ramp and curve class properties.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import "github.com/emad-elsaid/bui-go/kit"

// -- color ramp band ---------------------------------------------------

// RampSetActive selects the active stop.
func RampSetActive(n *kit.Node, i int) {
	kit.SetPropNum(n, "active", float64(i))
}

// RampSetActivePos moves the active stop.
func RampSetActivePos(n *kit.Node, pos float64) {
	kit.SetPropNum(n, "active_pos", pos)
}

// RampAddStopAt inserts a stop at pos.
func RampAddStopAt(n *kit.Node, pos float64) {
	kit.SetPropNum(n, "add", pos)
}

// RampRemoveActive deletes the active stop.
func RampRemoveActive(n *kit.Node) {
	kit.SetPropNum(n, "remove", 1)
}

// RampSetInterpolation selects the interpolation mode.
func RampSetInterpolation(n *kit.Node, mode int) {
	kit.SetPropNum(n, "interpolation", float64(mode))
}

// -- curve mapping -----------------------------------------------------

// CurveSetChannel selects the active channel.
func CurveSetChannel(n *kit.Node, channel int) {
	kit.SetPropNum(n, "channel", float64(channel))
}

// CurveSetChannelCount sets how many channels there are.
func CurveSetChannelCount(n *kit.Node, count int) {
	kit.SetPropNum(n, "channels", float64(count))
}

// CurveRemoveSelected deletes the selected point.
func CurveRemoveSelected(n *kit.Node) {
	kit.SetPropNum(n, "remove_selected", 1)
}

// RampInterpolation is the band's interpolation mode.
func RampInterpolation(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "interpolation"))
}

// CurveChannel is the curve editor's active channel.
func CurveChannel(n *kit.Node) int {
	if n == nil {
		return 0
	}

	return int(kit.GetPropNum(n, "channel"))
}
