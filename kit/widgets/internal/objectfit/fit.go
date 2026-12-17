// SPDX-License-Identifier: GPL-3.0-or-later

// Package objectfit maps object-fit names to drawing modes.
package objectfit

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// fitNames is the upstream object-fit strings to kit's BK_FIT_*.
var fitNames = map[string]int{
	"fill":       kit.FitFill,
	"contain":    kit.FitContain,
	"cover":      kit.FitCover,
	"none":       kit.FitNone,
	"scale-down": kit.FitScaleDown,
}

// Index defaults unknown fit names to contain.
func Index(name string) int {
	if fit, ok := fitNames[name]; ok {
		return fit
	}

	return kit.FitContain
}

// Name returns the fit name or contain for an unknown mode.
func Name(index int) string {
	for name, fit := range fitNames {
		if fit == index {
			return name
		}
	}

	return "contain"
}
