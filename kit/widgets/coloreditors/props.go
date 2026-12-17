// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

// RampSetActive selects the active stop.
func RampSetActive(ramp *Ramp, i int) {
	if ramp != nil {
		ramp.SetActive(i)
	}
}

// RampSetActivePos moves the active stop.
func RampSetActivePos(ramp *Ramp, pos float64) {
	if ramp != nil {
		ramp.SetActivePos(pos)
	}
}

// RampAddStopAt inserts a stop at pos.
func RampAddStopAt(ramp *Ramp, pos float64) {
	if ramp != nil {
		ramp.AddStopAt(pos)
	}
}

// RampRemoveActive deletes the active stop.
func RampRemoveActive(ramp *Ramp) {
	if ramp != nil {
		ramp.RemoveActive()
	}
}

// RampSetInterpolation selects the interpolation mode.
func RampSetInterpolation(ramp *Ramp, mode int) {
	if ramp != nil {
		ramp.SetInterpolation(mode)
	}
}

// CurveSetChannel selects the active channel.
func CurveSetChannel(curve *Curve, channel int) {
	if curve != nil {
		curve.SetChannel(channel)
	}
}

// CurveSetChannelCount sets how many channels there are.
func CurveSetChannelCount(curve *Curve, count int) {
	if curve != nil {
		curve.SetChannelCount(count)
	}
}

// CurveRemoveSelected deletes the selected point.
func CurveRemoveSelected(curve *Curve) {
	if curve != nil {
		curve.RemoveSelected()
	}
}

// RampInterpolation is the band's interpolation mode.
func RampInterpolation(ramp *Ramp) int {
	if ramp != nil {
		return ramp.Interpolation()
	}

	return 0
}

// CurveChannel is the curve editor's active channel.
func CurveChannel(curve *Curve) int {
	if curve != nil {
		return curve.Channel()
	}

	return 0
}
