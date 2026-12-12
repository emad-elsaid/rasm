// SPDX-License-Identifier: GPL-3.0-or-later

package number

import "github.com/emad-elsaid/bui-go/kit"

// NumberClass returns the Number class.
func NumberClass() *kit.Class { return numberClass }

// NewNumber creates a Number node.
func NewNumber() *kit.Node { return kit.NewNode(numberClass) }

// SliderClass returns the Slider class.
func SliderClass() *kit.Class { return sliderClass }

// NewSlider creates a Slider node.
func NewSlider() *kit.Node { return kit.NewNode(sliderClass) }
