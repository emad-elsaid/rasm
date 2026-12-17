//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "github.com/emad-elsaid/bui-go/kit/anim"

type animatedFill interface {
	BackgroundColor() [4]float32
	SetBG([4]float32)
}

type animatedColor interface {
	ColorValue() Color
	SetColor([4]float32)
}

type animatedSelection interface {
	SelectedIndex() int
	SetCurrent(int)
}

type animatedValue interface {
	ScalarValue() float64
	SetValueInitial(float64)
}

type animatedFactor interface {
	FactorAmount() float64
	SetFactor(float64)
}

// AnimationTarget gives the concrete widget and its embedded base one motion identity.
func (n *Base) AnimationTarget() anim.Target {
	if owner, ok := n.owner().(anim.Target); ok {
		return owner
	}

	return n
}

// AnimationValue returns RGBA or a scalar in the first component, its unit and read status.
func (n *Base) AnimationValue(prop int) ([4]float32, int, bool) {
	if n == nil {
		return [4]float32{}, anim.UnitNone, false
	}

	var v float32

	switch prop {
	case anim.PropBackgroundColor:
		if b, ok := n.Widget.(animatedFill); ok {
			return b.BackgroundColor(), anim.UnitColor, true
		}

		return [4]float32{}, anim.UnitNone, false
	case anim.PropColor:
		if c, ok := n.Widget.(animatedColor); ok {
			return c.ColorValue(), anim.UnitColor, true
		}

		return [4]float32{}, anim.UnitNone, false
	case anim.PropValue:
		if s, ok := n.Widget.(animatedSelection); ok {
			v = float32(s.SelectedIndex())
		} else if s, ok := n.Widget.(animatedValue); ok {
			v = float32(s.ScalarValue())
		} else if c, ok := n.Widget.(animatedColor); ok {
			return c.ColorValue(), anim.UnitColor, true
		} else {
			return [4]float32{}, anim.UnitNone, false
		}
	case anim.PropHeight:
		v = n.HeightUnits
	case PropFactor:
		r, ok := n.Widget.(animatedFactor)
		if !ok {
			return [4]float32{}, anim.UnitNone, false
		}
		v = float32(r.FactorAmount())
	case PropWeight:
		v = n.Weight
	default:
		return [4]float32{}, anim.UnitNone, false
	}

	return [4]float32{v}, anim.UnitNone, true
}

// SetAnimationValue treats four components as RGBA and any other nonempty input as a scalar.
func (n *Base) SetAnimationValue(prop int, value []float32, _ int) {
	if n == nil || len(value) == 0 {
		return
	}
	if len(value) == 4 {
		switch prop {
		case anim.PropColor, anim.PropValue:
			if c, ok := n.Widget.(animatedColor); ok {
				c.SetColor([4]float32(value))
			}
		case anim.PropBackgroundColor:
			if b, ok := n.Widget.(animatedFill); ok {
				b.SetBG([4]float32(value))
			}
		}

		return
	}

	switch prop {
	case anim.PropValue:
		if s, ok := n.Widget.(animatedSelection); ok {
			s.SetCurrent(int(value[0]))
		} else if s, ok := n.Widget.(animatedValue); ok {
			s.SetValueInitial(float64(value[0]))
		}
	case anim.PropHeight:
		n.SetHeight(value[0])
	case PropFactor:
		if r, ok := n.Widget.(animatedFactor); ok {
			r.SetFactor(float64(value[0]))
		}
	case PropWeight:
		n.SetWeight(value[0])
	}
}

// AnimNodeHas reports whether the widget accepts the given animation track without writing to it.
func AnimNodeHas(widget Widget, prop, n int) bool {
	if BaseOf(widget) == nil || n <= 0 {
		return false
	}
	w := BaseOf(widget).Widget
	if n == 4 {
		_, bg := w.(animatedFill)
		_, color := w.(animatedColor)

		return prop == anim.PropBackgroundColor && bg || (prop == anim.PropColor || prop == anim.PropValue) && color
	}

	switch prop {
	case anim.PropValue:
		_, selection := w.(animatedSelection)
		_, value := w.(animatedValue)

		return selection || value
	case PropFactor:
		_, ok := w.(animatedFactor)

		return ok
	default:
		return prop == anim.PropHeight || prop == PropWeight
	}
}
