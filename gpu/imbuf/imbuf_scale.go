// Box scaling, fit planning, crop and orient.
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import "math"

type boxTaps struct {
	first []int
	count []int
	w     []uint32
}

func newBoxTaps(src, dst int) *boxTaps {
	scale := float64(src) / float64(dst)
	maxTaps := int(math.Ceil(scale)) + 1
	t := &boxTaps{first: make([]int, dst), count: make([]int, dst), w: make([]uint32, dst*maxTaps)}
	w := t.w
	for i := 0; i < dst; i++ {
		a := float64(i) * scale
		b := float64(i+1) * scale
		i0 := int(a)
		i1 := int(math.Ceil(b))
		if i1 > src {
			i1 = src
		}
		prev := uint32(0)
		n := 0
		cum := 0.0
		for k := i0; k < i1; k, n = k+1, n+1 {
			cum += math.Min(b, float64(k)+1) - math.Max(a, float64(k))
			target := uint32(math.Min(cum/scale, 1)*65536 + 0.5)
			if k == i1-1 {
				target = 65536 // the taps always total exactly 1.0
			}
			w[n] = target - prev // cumulative rounding keeps every tap non-negative
			prev = target
		}
		t.first[i] = i0
		t.count[i] = n
		w = w[n:]
	}
	return t
}

func boxSum(p []uint32, step int, w []uint32, n int) uint32 {
	a, r, g, b := uint32(32768), uint32(32768), uint32(32768), uint32(32768)
	for k := 0; k < n; k++ {
		c := p[k*step]
		wk := w[k]
		a += (c >> 24) * wk
		r += ((c >> 16) & 0xFF) * wk
		g += ((c >> 8) & 0xFF) * wk
		b += (c & 0xFF) * wk
	}
	return ((a >> 16) << 24) | ((r >> 16) << 16) | ((g >> 16) << 8) | (b >> 16)
}

func boxFrame(src []uint32, sw, sh int, dst []uint32, dw, dh int, tmp []uint32, tx, ty *boxTaps) {
	rows := src
	if tx != nil {
		for y := 0; y < sh; y++ {
			s := src[y*sw:]
			d := tmp[y*dw:]
			wi := 0
			for x := 0; x < dw; x++ {
				n := tx.count[x]
				d[x] = boxSum(s[tx.first[x]:], 1, tx.w[wi:wi+n], n)
				wi += n
			}
		}
		rows = tmp
	}
	if ty != nil {
		wi := 0
		for y := 0; y < dh; y++ {
			s := rows[ty.first[y]*dw:]
			d := dst[y*dw:]
			n := ty.count[y]
			w := ty.w[wi : wi+n]
			for x := 0; x < dw; x++ {
				d[x] = boxSum(s[x:], dw, w, n)
			}
			wi += n
		}
	} else {
		copy(dst, rows[:dw*dh])
	}
}

func imbScale(ib *ImBuf, w, h int) *ImBuf {
	if ib == nil || w <= 0 || h <= 0 || (w >= ib.X && h >= ib.Y) {
		return ib
	}
	w = min(w, ib.X)
	h = min(h, ib.Y)
	out := allocLike(ib, w, h)
	if out == nil {
		return ib
	}
	sx, sy := w != ib.X, h != ib.Y
	var tx, ty *boxTaps
	if sx {
		tx = newBoxTaps(ib.X, w)
	}
	if sy {
		ty = newBoxTaps(ib.Y, h)
	}
	var tmp []uint32
	if sx && sy {
		tmp = make([]uint32, w*ib.Y)
	}
	for f := 0; f < ib.Frames; f++ {
		pass := out.frameSlice(f)
		if sx && sy {
			pass = tmp
		}
		boxFrame(ib.frameSlice(f), ib.X, ib.Y, out.frameSlice(f), w, h, pass, tx, ty)
	}
	return out
}

func imbCrop(ib *ImBuf, x, y, w, h int) *ImBuf {
	x = clampi(x, 0, ib.X-1)
	y = clampi(y, 0, ib.Y-1)
	w = clampi(w, 1, ib.X-x)
	h = clampi(h, 1, ib.Y-y)
	if w == ib.X && h == ib.Y {
		return ib
	}
	out := allocLike(ib, w, h)
	if out == nil {
		return ib
	}
	for f := 0; f < ib.Frames; f++ {
		src := ib.frameSlice(f)
		dst := out.frameSlice(f)
		for r := 0; r < h; r++ {
			copy(dst[r*w:(r+1)*w], src[(y+r)*ib.X+x:(y+r)*ib.X+x+w])
		}
	}
	return out
}

func imbOrient(ib *ImBuf, o int) *ImBuf {
	if o < 2 || o > 8 {
		return ib
	}
	w, h := ib.X, ib.Y
	swap := o >= 5
	out := allocLike(ib, w, h)
	if swap {
		out.X, out.Y = h, w
		out.Rect = make([]uint32, out.X*out.Y*out.Frames)
		out.Size = imbAllocationSize(out.Frames, out.X, out.Y)
		out.Crop[2], out.Crop[3] = float32(out.X), float32(out.Y)
		out.SrcX, out.SrcY = ib.SrcY, ib.SrcX
	}
	ow, oh := out.X, out.Y
	for f := 0; f < ib.Frames; f++ {
		s := ib.frameSlice(f)
		d := out.frameSlice(f)
		for dy := 0; dy < oh; dy++ {
			for dx := 0; dx < ow; dx++ {
				var sx, sy int
				switch o {
				case 2:
					sx, sy = w-1-dx, dy
				case 3:
					sx, sy = w-1-dx, h-1-dy
				case 4:
					sx, sy = dx, h-1-dy
				case 5:
					sx, sy = dy, dx
				case 6:
					sx, sy = dy, h-1-dx
				case 7:
					sx, sy = w-1-dy, h-1-dx
				default:
					sx, sy = w-1-dy, dx
				}
				d[dy*ow+dx] = s[sy*w+sx]
			}
		}
	}
	return out
}

// ImageFitApply is bk_image_fit: the visible rect in the box and in the image.
func ImageFitApply(f ImageFit, iw, ih int, dst, src *[4]float32) {
	bw := float32(iw)
	if f.BoxW > 0 {
		bw = float32(f.BoxW)
	}
	bh := float32(ih)
	if f.BoxH > 0 {
		bh = float32(f.BoxH)
	}
	kx := bw / float32(iw)
	ky := bh / float32(ih)
	var sx, sy float32
	switch f.Fit {
	case FitFill:
		sx, sy = kx, ky
	case FitCover:
		sx = fmaxf(kx, ky)
		sy = sx
	case FitNone:
		sx, sy = 1, 1
	case FitScaleDown:
		sx = fminf(1, fminf(kx, ky))
		sy = sx
	default:
		sx = fminf(kx, ky)
		sy = sx
	}
	w, h := float32(iw)*sx, float32(ih)*sy
	x := (bw - w) * f.PosX
	y := (bh - h) * f.PosY
	x0, y0 := fmaxf(0, x), fmaxf(0, y)
	x1, y1 := fminf(bw, x+w), fminf(bh, y+h)
	dst[0], dst[1] = x0, y0
	dst[2] = fmaxf(0, x1-x0)
	dst[3] = fmaxf(0, y1-y0)
	src[0] = (x0 - x) / sx
	src[1] = (y0 - y) / sy
	src[2] = dst[2] / sx
	src[3] = dst[3] / sy
}

// FitWithin is imb_fit_within: contain in max_w x max_h (0: free).
func FitWithin(maxW, maxH int) ImageFit {
	f := ImageFit{Fit: FitContain, BoxW: maxW, BoxH: maxH, PosX: 0.5, PosY: 0.5}
	if maxW > 0 || maxH > 0 {
		if maxW <= 0 {
			f.BoxW = ImBufMaxSide
		}
		if maxH <= 0 {
			f.BoxH = ImBufMaxSide
		}
	}
	return f
}

// ImagePlanFor is imb_plan.
func ImagePlanFor(t ImageFit, iw, ih, orient int, vector bool) (ImagePlan, bool) {
	var p ImagePlan
	var dst [4]float32
	ImageFitApply(t, iw, ih, &dst, &p.Src)
	if dst[2] < 0.5 || dst[3] < 0.5 {
		return p, false
	}
	capW := ImBufMaxSide
	if !vector {
		capW = max(1, int(math.Ceil(float64(p.Src[2]))))
	}
	capH := ImBufMaxSide
	if !vector {
		capH = max(1, int(math.Ceil(float64(p.Src[3]))))
	}
	ow := clampi(int(math.Round(float64(dst[2]))), 1, capW)
	oh := clampi(int(math.Round(float64(dst[3]))), 1, capH)
	fx := float64(ow) / float64(p.Src[2])
	fy := float64(oh) / float64(p.Src[3])
	kx, ky := fx, fy
	if !vector {
		kx = math.Min(1, fx)
		ky = math.Min(1, fy)
	}
	p.IW, p.IH, p.Orient = iw, ih, orient
	p.FW = clampi(int(math.Round(float64(iw)*kx)), 1, ImBufMaxSide)
	p.FH = clampi(int(math.Round(float64(ih)*ky)), 1, ImBufMaxSide)
	return p, true
}

// WholeFit is imb_whole_fit: the whole-image decode for a box.
func WholeFit(info ImageInfo, want ImageFit) (ImageFit, bool) {
	var dst, src [4]float32
	ImageFitApply(want, info.Width, info.Height, &dst, &src)
	if dst[2] < 0.5 || dst[3] < 0.5 {
		return ImageFit{}, false
	}
	step := func(s float64) float64 {
		return math.Exp2(math.Ceil(math.Log2(s)*4-1e-6) / 4)
	}
	if info.Flags&ImageInfoVector != 0 {
		sx := float64(dst[2]) / float64(src[2])
		sy := float64(dst[3]) / float64(src[3])
		return ImageFit{
			Fit: FitFill, BoxW: clampi(int(math.Round(float64(info.Width)*sx)), 1, ImBufMaxSide),
			BoxH: clampi(int(math.Round(float64(info.Height)*sy)), 1, ImBufMaxSide),
			PosX: 0.5, PosY: 0.5, Frame: want.Frame,
		}, true
	}
	scale := math.Max(float64(dst[2])/float64(src[2]), float64(dst[3])/float64(src[3]))
	cap := math.Min(1, step(scale))
	return ImageFit{
		Fit: FitFill, BoxW: max(1, int(math.Round(float64(info.Width)*cap))),
		BoxH: max(1, int(math.Round(float64(info.Height)*cap))),
		PosX: 0.5, PosY: 0.5, Frame: want.Frame,
	}, true
}

// Finish is imb_finish: scale, orient and crop a decode to the plan.
func Finish(ib *ImBuf, p *ImagePlan) *ImBuf {
	swap := p.Orient >= 5
	if swap {
		ib = imbScale(ib, p.FH, p.FW)
	} else {
		ib = imbScale(ib, p.FW, p.FH)
	}
	ib = imbOrient(ib, p.Orient)
	kx := float64(ib.X) / float64(p.IW)
	ky := float64(ib.Y) / float64(p.IH)
	cx, cy := float64(p.Src[0])*kx, float64(p.Src[1])*ky
	cw, ch := float64(p.Src[2])*kx, float64(p.Src[3])*ky
	px := int(math.Floor(cx + 1e-6))
	py := int(math.Floor(cy + 1e-6))
	pw := max(1, min(ib.X, int(math.Ceil(cx+cw-1e-6)))-px)
	ph := max(1, min(ib.Y, int(math.Ceil(cy+ch-1e-6)))-py)
	ib = imbCrop(ib, px, py, pw, ph)
	ib.SrcX, ib.SrcY = p.IW, p.IH
	ib.Crop[0] = float32(cx - float64(px))
	ib.Crop[1] = float32(cy - float64(py))
	ib.Crop[2] = float32(math.Min(cw, float64(ib.X)-float64(ib.Crop[0])))
	ib.Crop[3] = float32(math.Min(ch, float64(ib.Y)-float64(ib.Crop[1])))
	return ib
}

func clampi(v, lo, hi int) int { return min(max(v, lo), hi) }

// fminf returns the smaller of a and b; when one is NaN, the other (C libm fminf).
func fminf(a, b float32) float32 {
	if a < b {
		return a
	}
	if b < a {
		return b
	}
	if a == a { // a is not NaN
		return a
	}
	return b
}

// fmaxf returns the larger of a and b; when one is NaN, the other (C libm fmaxf).
func fmaxf(a, b float32) float32 {
	if a > b {
		return a
	}
	if b > a {
		return b
	}
	if a == a { // a is not NaN
		return a
	}
	return b
}
