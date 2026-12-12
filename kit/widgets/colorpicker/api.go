// SPDX-License-Identifier: GPL-3.0-or-later

package colorpicker

import "github.com/emad-elsaid/bui-go/kit"

// SwatchClass returns the Swatch class.
func SwatchClass() *kit.Class { return pickerSwatchClass }

// NewSwatch creates a Swatch node.
func NewSwatch() *kit.Node { return kit.NewNode(pickerSwatchClass) }

// ColorpickerClass returns the Colorpicker class.
func ColorpickerClass() *kit.Class { return colorPickerClass }

// EyedropperClass returns the Eyedropper class.
func EyedropperClass() *kit.Class { return eyedropperClass }

// NewEyedropper creates a Eyedropper node.
func NewEyedropper() *kit.Node { return kit.NewNode(eyedropperClass) }
