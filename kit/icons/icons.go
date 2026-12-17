// Icon registry: Blender's SVG icons rasterized on demand (nanosvg is
// replaced by oksvg+rasterx, cached like svg_bitmap's SVG_CACHE) and
// BUI's vector icon tables, with name lookups.
//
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

// SVGBase is BK_SVG_BASE: ids from here on are Blender's SVG icons.
const SVGBase = 4096

// svgTints are the theme icon colors by kind (userdef_default_theme.c).
var svgTints = [9][4]float32{
	{0, 0, 0, 0},
	{0xcc / 255.0, 0xcc / 255.0, 0xcc / 255.0, 1}, // icon_scene
	{1, 1, 1, 1}, // icon_collection
	{0xe1 / 255.0, 0x96 / 255.0, 0x58 / 255.0, 1}, // icon_object
	{0x00 / 255.0, 0xd4 / 255.0, 0xa3 / 255.0, 1}, // icon_object_data
	{0x74 / 255.0, 0xa2 / 255.0, 0xff / 255.0, 1}, // icon_modifier
	{0xcc / 255.0, 0x66 / 255.0, 0x70 / 255.0, 1}, // icon_shading
	{0xcc / 255.0, 0xad / 255.0, 0x63 / 255.0, 1}, // icon_folder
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

// svgLookup is svg_lookup: a binary search over the name-sorted table.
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

const svgCacheMax = 1024 // SVG_CACHE

var (
	svgCache  = make(map[[3]uint32]*gpu.Pixmap)
	svgCached int
	svgMu     sync.Mutex
)

// sanitizeSVG drops orphan closing tags and closes what is left open:
// Blender's generated icons carry stray sodipodi end tags that nanosvg
// tolerates and encoding/xml does not.
var svgColorAttr = regexp.MustCompile(`(fill|stroke)="([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})"`)

func sanitizeSVG(s string) string {
	s = svgColorAttr.ReplaceAllString(s, `$1="#$2"`) // "fff" -> "#fff", as nanosvg reads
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

// rasterizeSVG draws an SVG icon at size pixels, as imb_svg_rasterize.
func rasterizeSVG(svg string, size int) *image.RGBA {
	icon, err := oksvg.ReadIconStream(bytes.NewReader([]byte(sanitizeSVG(svg))), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil
	}
	// imb_svg_rasterize: one float32 uniform scale that fits both sides
	// (the ceil'd buffer clips the fraction the scale overflows)
	w, h := size, size
	fw, fh := float64(size), float64(size)
	if vb := icon.ViewBox; vb.W > 0 && vb.H > 0 {
		vbW, vbH := float32(vb.W), float32(vb.H)
		sc := float32(size) / vbW
		if s2 := float32(size) / vbH; s2 < sc {
			sc = s2
		}
		fw = float64(vbW * sc)
		fh = float64(vbH * sc)
		w = int(math.Ceil(fw))
		h = int(math.Ceil(fh))
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	icon.SetTarget(0, 0, fw, fh)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1)

	return img
}

// SVGBitmap is svg_bitmap: rasterize at `size`, mono icons tinted
// (premultiplied), colored icons kept.
func SVGBitmap(idx, size int, c [4]float32) *gpu.Pixmap {
	colored := svgIcons[idx].kind < 0
	var rgb uint32
	if !colored {
		rgb = uint32(c[0]*255+0.5)<<16 | uint32(c[1]*255+0.5)<<8 | uint32(c[2]*255+0.5)
	}
	key := [3]uint32{uint32(idx) + 1, uint32(size), rgb}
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
		// coverage: srgb_to_grayscale_byte(rgb) * alpha, tinted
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

	return cacheSVG(key, &gpu.Pixmap{PX: pix, W: w, H: h, Format: gpu.PixmapARGB})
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

// Image is bk_icon_image: the icon's bitmap by name (nil unknown).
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

// Lookup is bk_icons_lookup: Blender's SVG icon first, then BUI's.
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

// ID is BK_icon_id.
func ID(name string) int {
	return Lookup(name)
}

// Count is BK_icon_count: BUI's vector icons (Blender's SVGs excluded).
func Count() int {
	return len(defs) - 1
}

// ListCount is BK_icon_list_count: both sets.
func ListCount() int {
	n := len(svgIcons)
	for i := 1; i < len(defs); i++ {
		if svgLookup(defs[i].name) < 0 {
			n++
		}
	}

	return n
}

// ListName is BK_icon_list_name.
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

// Name is BK_icon_name.
func Name(id int) string {
	if id >= SVGBase && id < SVGBase+len(svgIcons) {
		return svgIcons[id-SVGBase].name
	}
	if id > 0 && id < len(defs) {
		return defs[id].name
	}

	return ""
}

// Tint is bk_icon_tint: the theme color an icon kind wants.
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

// SVGCount is the number of Blender SVG icons.
func SVGCount() int {
	return len(svgIcons)
}

// VectorOps is the draw program of BUI's vector icon id (nil if none).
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

// HasVector reports whether id is one of BUI's vector icons.
func HasVector(id int) bool {
	return id > 0 && id < len(defs)
}
