// SPDX-License-Identifier: GPL-3.0-or-later

package gizmo

import (
	"math"
	"math/cmplx"

	"github.com/emad-elsaid/rasm"
)

func point(x, y int) complex128 {
	return complex(float64(x), float64(y))
}

func component(p, u, v complex128) float64 {
	return imag(p*cmplx.Conj(v)) / imag(u*cmplx.Conj(v))
}

func (g *Gizmo) phase(p complex128) float64 {
	i := g.active.axis - 1
	u, v := g.axes[(i+1)%3], g.axes[(i+2)%3]

	return math.Atan2(component(p, v, u), component(p, u, v))
}

func (g *Gizmo) center() complex128 {
	p := point(g.X+g.W/2, g.Y+g.H/2)

	for i, a := range g.axes {
		p += a * complex(g.value.Translation[i], 0)
	}

	return p
}

func (g *Gizmo) radius() float64 {
	pixels := min(76*float64(rasm.RendererOf(g).Scale()), float64(min(g.W, g.H))*.38)
	longest := max(cmplx.Abs(g.axes[0]), cmplx.Abs(g.axes[1]), cmplx.Abs(g.axes[2]))

	return max(1, pixels) / longest
}

func (g *Gizmo) pick(p complex128) handle {
	var best handle

	distance := 7 * float64(rasm.RendererOf(g).Scale())

	if (g.mode == Translate || g.mode == Bounds) && cmplx.Abs(p-g.center()) <= distance {
		return handle{axis: 4}
	}

	g.geometry(func(h handle, a, b complex128) {
		if h.axis == 0 {
			return
		}

		if a != b {
			t := min(1, max(0, real((p-a)/(b-a))))

			a += complex(t, 0) * (b - a)
		}

		if d := cmplx.Abs(p - a); d <= distance {
			best, distance = h, d
		}
	})

	return best
}

func (g *Gizmo) geometry(visit func(handle, complex128, complex128)) {
	c, r := g.center(), g.radius()
	if g.mode == Bounds {
		g.box(c, visit)
		visit(handle{axis: 4}, c, c)

		return
	}

	for i, a := range g.axes {
		h := handle{axis: i + 1}
		if g.mode == Rotate {
			u, v := g.axes[(i+1)%3], g.axes[(i+2)%3]
			if math.Abs(imag(u*cmplx.Conj(v)))*r*r < 1 {
				continue
			}

			previous := c + complex(r, 0)*u

			for j := 1; j <= 96; j++ {
				sn, cs := math.Sincos(float64(j) * math.Pi / 48)
				p := c + complex(r*cs, 0)*u + complex(r*sn, 0)*v
				visit(h, previous, p)

				previous = p
			}

			sn, cs := math.Sincos(g.value.Rotation[i])
			mark := complex(r*cs, 0)*u + complex(r*sn, 0)*v
			visit(h, c+.91*mark, c+1.06*mark)
		} else if cmplx.Abs(a)*r > 12 {
			length := r
			if g.mode == Scale {
				length *= min(1.18, max(.22, g.value.Scale[i]))
			}

			visit(h, c, c+a*complex(length, 0))
		}
	}

	if g.mode == Translate {
		visit(handle{axis: 4}, c, c)
	}
}

func (g *Gizmo) box(c complex128, visit func(handle, complex128, complex128)) {
	n := 3
	if g.axes[2] == 0 {
		n = 2
	}

	var half [3]complex128

	for i := range n {
		half[i] = g.axes[i] * complex(g.size[i]*g.value.Scale[i]/2, 0)
	}

	for mask := range 1 << n {
		p := c
		h := handle{axis: 5}

		for i := range n {
			h.side[i] = float64(2*((mask>>i)&1) - 1)

			p += complex(h.side[i], 0) * half[i]
		}

		for i := range n {
			if h.side[i] < 0 {
				visit(handle{}, p, p+2*half[i])
			}
		}

		if cmplx.Abs(p-c) > 8 && (n == 3 || math.Abs(imag(half[0]*cmplx.Conj(half[1]))) > 1e-6) {
			visit(h, p, p)
		}
	}

	for i := range n {
		if cmplx.Abs(half[i]) < 8 {
			continue
		}

		for _, s := range []float64{-1, 1} {
			h := handle{axis: i + 1}

			h.side[i] = s

			p := c + complex(s, 0)*half[i]
			visit(h, p, p)
		}
	}
}

// Draw paints handles with a dark keyline for contrast on light scenes.
func (g *Gizmo) Draw(rd *rasm.Renderer) {
	rd.ClipPush(g.X, g.Y, g.W, g.H)
	defer rd.ClipPop()

	scale := rd.Scale()
	ink := [4]float32{.06, .07, .1, .86}
	colors := [...][4]float32{
		{.67, .78, .9, .85},
		{1, .32, .33, 1},
		{.42, .87, .32, 1},
		{.26, .61, 1, 1},
		{1, 1, 1, 1},
		{.84, .91, 1, 1},
	}
	hot := g.hot

	if g.active.axis != 0 {
		hot = g.active
	}

	g.geometry(func(h handle, a, b complex128) {
		color := colors[h.axis]
		if h.axis != 0 && h == hot {
			color = [4]float32{1, .78, .15, 1}
		}

		x, y := float32(real(b)), float32(imag(b))
		if a != b {
			rd.R.Line(float32(real(a)), float32(imag(a)), x, y, 4*scale, ink)
			rd.R.Line(float32(real(a)), float32(imag(a)), x, y, 2*scale, color)
		}

		switch {
		case h.axis == 0 || g.mode == Rotate:
			return
		case h.axis == 4:
			rd.R.Circle(x, y, 7*scale, 0, ink)
			rd.R.Circle(x, y, 5*scale, 0, color)
		case g.mode == Translate:
			u := (b - a) / complex(cmplx.Abs(b-a), 0) * complex(float64(scale), 0)
			left, right := b+(-12+5i)*u, b+(-12-5i)*u
			rd.R.Polygon(
				[][2]float32{
					{x, y},
					{float32(real(left)), float32(imag(left))},
					{float32(real(right)), float32(imag(right))},
				},
				color,
			)
		default:
			rd.FillF(x-5*scale, y-5*scale, 10*scale, 10*scale, ink)
			rd.FillF(x-4*scale, y-4*scale, 8*scale, 8*scale, color)
		}
	})
}
