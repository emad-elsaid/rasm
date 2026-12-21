// SPDX-License-Identifier: GPL-3.0-or-later

// Package objectfit maps object-fit names to drawing modes.
package objectfit

import (
	"github.com/emad-elsaid/rasm"
)

// shared: parsing and formatting must agree on media fit names.
var fitNames = map[string]int{
	"fill":       rasm.FitFill,
	"contain":    rasm.FitContain,
	"cover":      rasm.FitCover,
	"none":       rasm.FitNone,
	"scale-down": rasm.FitScaleDown,
}

// Index defaults unknown fit names to contain.
func Index(name string) int {
	if fit, ok := fitNames[name]; ok {
		return fit
	}

	return rasm.FitContain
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
