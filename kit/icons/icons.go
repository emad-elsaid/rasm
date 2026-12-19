// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"bytes"
	"image"
	"math"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// SVGBase is the first ID reserved for SVG icons.
const SVGBase = 4096

// svgTints maps icon kinds to theme colors.
var svgTints = [9][4]float32{
	{0, 0, 0, 0},
	{0xcc / 255.0, 0xcc / 255.0, 0xcc / 255.0, 1}, // scene
	{1, 1, 1, 1}, // collection
	{0xe1 / 255.0, 0x96 / 255.0, 0x58 / 255.0, 1}, // object
	{0x00 / 255.0, 0xd4 / 255.0, 0xa3 / 255.0, 1}, // object data
	{0x74 / 255.0, 0xa2 / 255.0, 0xff / 255.0, 1}, // modifier
	{0xcc / 255.0, 0x66 / 255.0, 0x70 / 255.0, 1}, // shading
	{0xcc / 255.0, 0xad / 255.0, 0x63 / 255.0, 1}, // folder
	{204 / 255.0, 48 / 255.0, 72 / 255.0, 1},      // fund
}

var (
	svgOrder     []int // indices sorted by name
	svgOrderOnce sync.Once
)

func svgSortOrder() {
	svgOrderOnce.Do(func() {
		svgOrder = make([]int, len(svgIcons))
		for i := range svgOrder {
			svgOrder[i] = i
		}
		slices.SortFunc(svgOrder, func(a, b int) int {
			return strings.Compare(svgIcons[a].name, svgIcons[b].name)
		})
	})
}

// svgLookup searches the name-sorted index.
func svgLookup(name string) int {
	svgSortOrder()

	lo, hi := 0, len(svgIcons)-1
	for lo <= hi {
		mid := (lo + hi) / 2

		idx := svgOrder[mid]
		switch {
		case svgIcons[idx].name == name:
			return idx
		case svgIcons[idx].name < name:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}

	return -1
}

const svgCacheMax = 1024

var (
	svgCache  = make(map[[3]uint32]*gpu.Pixmap)
	svgCached int
	svgMu     sync.Mutex
)

// sanitizeSVG drops orphan closing tags and closes open elements before XML parsing.
var svgColorAttr = regexp.MustCompile(`(fill|stroke)="([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})"`)

func sanitizeSVG(s string) string {
	s = svgColorAttr.ReplaceAllString(s, `$1="#$2"`) // "fff" -> "#fff"
	var out strings.Builder
	var stack []string

	i := 0
	for i < len(s) {
		if s[i] != '<' {
			out.WriteByte(s[i])
			i++
			continue
		}
		j := strings.IndexByte(s[i:], '>')
		if j < 0 {
			break
		}
		tag := s[i : i+j+1]
		i += j + 1
		if strings.HasPrefix(tag, "<?") || strings.HasPrefix(tag, "<!") {
			out.WriteString(tag)
			continue
		}
		if strings.HasPrefix(tag, "</") {
			name := strings.TrimSpace(strings.TrimSuffix(tag[2:], ">"))
			if len(stack) > 0 && stack[len(stack)-1] == name {
				stack = stack[:len(stack)-1]
				out.WriteString(tag)
			}
			continue // an orphan end tag is dropped
		}

		name := tag[1:]
		if k := strings.IndexAny(name, " \t\n\r/"); k >= 0 {
			name = name[:k]
		}
		if !strings.HasSuffix(tag, "/>") {
			stack = append(stack, name)
		}
		out.WriteString(tag)
	}

	for _, s := range slices.Backward(stack) {
		out.WriteString("</" + s + ">")
	}

	return out.String()
}

func rasterizeSVG(svg string, size int) *image.RGBA {
	icon, err := oksvg.ReadIconStream(bytes.NewReader([]byte(sanitizeSVG(svg))), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil
	}
	vbW, vbH := float32(icon.ViewBox.W), float32(icon.ViewBox.H)
	if vbW <= 0 || vbH <= 0 {
		return nil
	}

	// Fit wide keycaps and off-grid artwork into the 1600-unit grid.
	grid := float32(1600)
	if longest := max(vbW, vbH); longest > 1800 || longest < 100 {
		grid = longest
	}
	sc := float32(size) / grid
	w := max(1, int(math.Ceil(float64(vbW*sc))))
	h := max(1, int(math.Ceil(float64(vbH*sc))))
	sc = float32(w) / vbW
	icon.SetTarget(0, 0, float64(w), float64(vbH*sc))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1)

	return img
}

// SVGBitmap caches rasterized icons by size and tint, preserving full-color artwork.
func SVGBitmap(idx, size int, c [4]float32) *gpu.Pixmap {
	return SVGBitmapWithBorder(idx, size, c, 0)
}

// SVGBitmapWithBorder adds a one-pixel black outline behind tinted artwork.
func SVGBitmapWithBorder(idx, size int, c [4]float32, border uint8) *gpu.Pixmap {
	colored := svgIcons[idx].kind < 0
	var rgb uint32
	if !colored {
		rgb = uint32(c[0]*255+0.5)<<16 | uint32(c[1]*255+0.5)<<8 | uint32(c[2]*255+0.5)
	}
	key := [3]uint32{uint32(idx) + 1, uint32(size), rgb | uint32(border)<<24}
	svgMu.Lock()
	if p, ok := svgCache[key]; ok {
		svgMu.Unlock()

		return p
	}
	svgMu.Unlock()
	img := rasterizeSVG(svgIcons[idx].svg, size)
	if img == nil {
		return nil
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	pix := make([]uint32, w*h)
	cr, cg, cb := rgb>>16, (rgb>>8)&0xFF, rgb&0xFF

	for i := range w * h {
		r, g, b, a := img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3]
		if colored {
			pix[i] = uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
			continue
		}
		// Multiply grayscale coverage by alpha before applying the tint.
		var sr, sg, sb int
		if a != 0 {
			sr = min(255, (int(r)*255+int(a)/2)/int(a))
			sg = min(255, (int(g)*255+int(a)/2)/int(a))
			sb = min(255, (int(b)*255+int(a)/2)/int(a))
		}
		gray := 0.2126*float32(sr) + 0.7152*float32(sg) + 0.0722*float32(sb)
		aa := min(uint32(gray*float32(a)/255+0.5), 255)
		pix[i] = aa<<24 | ((cr*aa+127)/255)<<16 | ((cg*aa+127)/255)<<8 | ((cb*aa)+127)/255
	}

	if border != 0 && !colored {
		pix = outlineSVG(pix, w, h, border)
		w += 2
		h += 2
	}

	return cacheSVG(key, &gpu.Pixmap{PX: pix, W: w, H: h, Format: gpu.PixmapARGB})
}

func outlineSVG(src []uint32, w, h int, opacity uint8) []uint32 {
	stride := w + 2
	dst := make([]uint32, stride*(h+2))

	for i, pixel := range src {
		center := (i/w+1)*stride + i%w + 1
		alpha := (pixel >> 24) * uint32(opacity) / 255

		for _, j := range [...]int{center - 1, center + 1, center - stride, center + stride} {
			dst[j] = max(dst[j], alpha<<24)
		}
	}

	for i, pixel := range src {
		center := (i/w+1)*stride + i%w + 1
		behind := (dst[center] >> 24) * (255 - pixel>>24) / 255
		dst[center] = pixel + behind<<24
	}

	return dst
}

func cacheSVG(key [3]uint32, p *gpu.Pixmap) *gpu.Pixmap {
	svgMu.Lock()
	if old, ok := svgCache[key]; ok {
		svgMu.Unlock()

		return old
	}
	if svgCached >= svgCacheMax*3/4 {
		svgCache = make(map[[3]uint32]*gpu.Pixmap)
		svgCached = 0
	}
	svgCache[key] = p
	svgCached++
	svgMu.Unlock()

	return p
}

// Image rasterizes a named SVG icon or returns nil for an unknown name.
func Image(name string, size int, color [4]float32) *gpu.Pixmap {
	idx := -1
	if name != "" {
		idx = svgLookup(name)
	}
	if idx < 0 {
		return nil
	}
	if size < 1 {
		size = 1
	}

	return SVGBitmap(idx, size, color)
}

// Lookup prefers SVG icons over vector icons with the same name and returns zero for unknown names.
func Lookup(name string) int {
	if name == "" {
		return 0
	}
	if svg := svgLookup(name); svg >= 0 {
		return SVGBase + svg
	}

	for i := 1; i < len(defs); i++ {
		if defs[i].name == name {
			return i
		}
	}

	return 0
}

// ID returns the icon ID for name or zero if unknown.
func ID(name string) int {
	return Lookup(name)
}

// Count returns the number of vector icons, excluding SVGs.
func Count() int {
	return len(defs) - 1
}

// ListCount returns the number of distinct names across both icon sets.
func ListCount() int {
	n := len(svgIcons)
	for i := 1; i < len(defs); i++ {
		if svgLookup(defs[i].name) < 0 {
			n++
		}
	}

	return n
}

// ListName returns the name at catalog index i or an empty string if out of range.
func ListName(i int) string {
	if i < len(svgIcons) {
		if i >= 0 {
			return svgIcons[i].name
		}

		return ""
	}

	i -= len(svgIcons)
	for k := 1; k < len(defs); k++ {
		if svgLookup(defs[k].name) < 0 {
			if i == 0 {
				return defs[k].name
			}
			i--
		}
	}

	return ""
}

// Name returns the icon name for id or an empty string if unknown.
func Name(id int) string {
	if id >= SVGBase && id < SVGBase+len(svgIcons) {
		return svgIcons[id-SVGBase].name
	}
	if id > 0 && id < len(defs) {
		return defs[id].name
	}

	return ""
}

// Tint returns the default theme color or nil for an untinted icon.
func Tint(icon int) *[4]float32 {
	if icon >= SVGBase && icon < SVGBase+len(svgIcons) {
		kind := svgIcons[icon-SVGBase].kind
		if kind > 0 {
			return &svgTints[kind]
		}

		return nil
	}
	if icon <= 0 || icon >= len(defs) || !defs[icon].hasTint {
		return nil
	}

	return &defs[icon].tint
}

// SVGCount returns the number of SVG icons.
func SVGCount() int {
	return len(svgIcons)
}

// VectorOps returns the drawing operations for a vector icon or nil for an invalid ID.
func VectorOps(id int) []Op {
	if id <= 0 || id >= len(defs) {
		return nil
	}
	d := &defs[id]

	return ops[d.first : d.first+d.count]
}

// Point is the i-th polygon point of op.
func Point(op *Op, i int) [2]float32 {
	return pts[op.PtsOffset+i]
}

// HasVector reports whether id identifies a vector icon.
func HasVector(id int) bool {
	return id > 0 && id < len(defs)
}
