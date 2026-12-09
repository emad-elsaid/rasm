// Icons: Blender's SVG icons rasterized on demand and BUI's vector
// icons, plus the text placement of an icon beside a label and the
// small glyphs (tria, chevron, shade helpers).
// Faithful port of kit/intern/kit_draw.c's text/icon section; nanosvg
// is replaced by oksvg+rasterx per the substitution policy (the parsed
// bitmaps are cached exactly like svg_bitmap's SVG_CACHE).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"bytes"
	"image"
	"math"
	"regexp"
	"sort"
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

var svgOrder []int // indices sorted by name
var svgOrderOnce sync.Once

func svgSortOrder() {
	svgOrderOnce.Do(func() {
		svgOrder = make([]int, len(svgIcons))
		for i := range svgOrder {
			svgOrder[i] = i
		}
		sort.Slice(svgOrder, func(a, b int) bool {
			return svgIcons[svgOrder[a]].name < svgIcons[svgOrder[b]].name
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
		for k, ch := range name {
			if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '/' {
				name = name[:k]
				break
			}
		}
		if !strings.HasSuffix(tag, "/>") {
			stack = append(stack, name)
		}
		out.WriteString(tag)
	}
	for k := len(stack) - 1; k >= 0; k-- {
		out.WriteString("</" + stack[k] + ">")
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

// svgBitmap is svg_bitmap: rasterize at `size`, mono icons tinted
// (premultiplied), colored icons kept.
func svgBitmap(idx, size int, c [4]float32) *gpu.Pixmap {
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
	for i := 0; i < w*h; i++ {
		r, g, b, a := img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3]
		if colored {
			pix[i] = uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
			continue
		}
		// coverage: srgb_to_grayscale_byte(rgb) * alpha, tinted
		var sr, sg, sb int
		if a != 0 {
			sr = mini(255, (int(r)*255+int(a)/2)/int(a))
			sg = mini(255, (int(g)*255+int(a)/2)/int(a))
			sb = mini(255, (int(b)*255+int(a)/2)/int(a))
		}
		gray := 0.2126*float32(sr) + 0.7152*float32(sg) + 0.0722*float32(sb)
		aa := uint32(gray*float32(a)/255 + 0.5)
		if aa > 255 {
			aa = 255
		}
		pix[i] = aa<<24 | ((cr*aa+127)/255)<<16 | ((cg*aa+127)/255)<<8 | ((cb*aa)+127)/255
	}
	p := &gpu.Pixmap{PX: pix, W: w, H: h, Format: gpu.PixmapARGB}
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

// IconImage is bk_icon_image: the icon's bitmap by name (nil unknown).
func IconImage(name string, size int, color [4]float32) *gpu.Pixmap {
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
	return svgBitmap(idx, size, color)
}

func (rd *Renderer) svgIconDraw(idx int, cx, cy float32, c [4]float32, s float32) {
	size := int(s + 0.5)
	if size < 1 {
		size = 1
	}
	ib := svgBitmap(idx, size, c)
	if ib == nil {
		return
	}
	x := floorf(cx - float32(ib.W)*0.5 + 0.5)
	y := floorf(cy - float32(ib.H)*0.5 + 0.5)
	rd.R.DrawImage(x, y, float32(ib.W), float32(ib.H), ib, nil, c[3], 0)
}

// IconTint is bk_icon_tint: the theme color an icon kind wants.
func IconTint(icon int) *[4]float32 {
	if icon >= SVGBase && icon < SVGBase+len(svgIcons) {
		kind := svgIcons[icon-SVGBase].kind
		if kind > 0 {
			return &svgTints[kind]
		}
		return nil
	}
	if icon <= 0 || icon >= len(iconDefs) || !iconDefs[icon].hasTint {
		return nil
	}
	return &iconDefs[icon].tint
}

// Icon is bk_icon: draw an icon centered at cx, cy.
func (rd *Renderer) Icon(icon int, cx, cy float32, color *[4]uint8, alpha, size float32) {
	if icon >= SVGBase && icon < SVGBase+len(svgIcons) {
		s := size
		if s <= 0 {
			s = float32(IconSize())
		}
		var c [4]float32
		tint := IconTint(icon)
		if color != nil {
			c = RGBA(*color)
		} else if tint != nil {
			c = *tint
		} else {
			c = RGBA(activeTheme.Text) // icon_draw_size: TH_TEXT
		}
		c[3] *= alpha
		if c[3] > 0 {
			rd.svgIconDraw(icon-SVGBase, cx, cy, c, s)
		}
		return
	}
	if icon <= 0 || icon >= len(iconDefs) {
		return
	}
	s := size
	if s <= 0 {
		s = float32(IconSize())
	}
	var c [4]float32
	if color != nil {
		c = RGBA(*color)
	} else if tint := IconTint(icon); tint != nil {
		c = *tint
	} else {
		c = RGBA(activeTheme.Text)
		c[3] *= 0.9
	}
	c[3] *= alpha
	rd.iconsDraw(icon, floorf(cx-s*0.5+0.5), floorf(cy-s*0.5+0.5), s, c)
}

// Tria is bk_tria: 'h' right, 'v' down, 'l' left, 't' up.
func (rd *Renderer) Tria(cx, cy float32, dir byte, c [4]float32, size float32) {
	s := size
	if s <= 0 {
		s = 0.18 * float32(Unit())
	}
	a, b := s*0.5, s*0.7
	p := [3][2]float32{}
	switch dir {
	case 'v':
		p[0] = [2]float32{cx - s, cy - a}
		p[1] = [2]float32{cx + s, cy - a}
		p[2] = [2]float32{cx, cy + b}
	case 'l':
		p[0] = [2]float32{cx + a, cy - s}
		p[1] = [2]float32{cx + a, cy + s}
		p[2] = [2]float32{cx - b, cy}
	case 't':
		p[0] = [2]float32{cx - s, cy + a}
		p[1] = [2]float32{cx + s, cy + a}
		p[2] = [2]float32{cx, cy - b}
	default: // 'h'
		p[0] = [2]float32{cx - a, cy - s}
		p[1] = [2]float32{cx - a, cy + s}
		p[2] = [2]float32{cx + b, cy}
	}
	rd.R.Polygon(p[:], c)
}

// ColorOver is bk_color_over: c over back.
func ColorOver(c, back [4]uint8) (out [4]uint8) {
	for k := 0; k < 3; k++ {
		out[k] = uint8(float32(back[k]) + float32(int(c[k])-int(back[k]))*float32(c[3])/255 + 0.5)
	}
	out[3] = 255
	return
}

// ColorShade is bk_color_shade.
func ColorShade(c [4]uint8, shade int) (out [4]uint8) {
	for k := 0; k < 3; k++ {
		out[k] = uint8(clampi(int(c[k])+shade, 0, 255))
	}
	out[3] = c[3]
	return
}

// ChevronDown is bk_chevron_down.
func (rd *Renderer) ChevronDown(cx, cy float32, col [4]uint8) {
	c := RGBA(col)
	s := 0.16 * float32(Unit())
	lw := fmaxf(1.2, 0.08*float32(Unit()))
	rd.R.Line(cx-s, cy-s*0.45, cx, cy+s*0.55, lw, c)
	rd.R.Line(cx, cy+s*0.55, cx+s, cy-s*0.45, lw, c)
}

// IconsLookup is bk_icons_lookup: Blender's SVG icon first, then BUI's.
func IconsLookup(name string) int {
	if name == "" {
		return 0
	}
	if svg := svgLookup(name); svg >= 0 {
		return SVGBase + svg
	}
	for i := 1; i < len(iconDefs); i++ {
		if iconDefs[i].name == name {
			return i
		}
	}
	return 0
}

// IconID is BK_icon_id.
func IconID(name string) int { return IconsLookup(name) }

// IconCount is BK_icon_count: BUI's vector icons (Blender's SVGs excluded).
func IconCount() int { return len(iconDefs) - 1 }

// IconListCount is BK_icon_list_count: both sets.
func IconListCount() int {
	n := len(svgIcons)
	for i := 1; i < len(iconDefs); i++ {
		if svgLookup(iconDefs[i].name) < 0 {
			n++
		}
	}
	return n
}

// IconListName is BK_icon_list_name.
func IconListName(i int) string {
	if i < len(svgIcons) {
		if i >= 0 {
			return svgIcons[i].name
		}
		return ""
	}
	i -= len(svgIcons)
	for k := 1; k < len(iconDefs); k++ {
		if svgLookup(iconDefs[k].name) < 0 {
			if i == 0 {
				return iconDefs[k].name
			}
			i--
		}
	}
	return ""
}

// IconName is BK_icon_name.
func IconName(id int) string {
	if id >= SVGBase && id < SVGBase+len(svgIcons) {
		return svgIcons[id-SVGBase].name
	}
	if id > 0 && id < len(iconDefs) {
		return iconDefs[id].name
	}
	return ""
}

func (rd *Renderer) iconsDraw(id int, x, y, s float32, color [4]float32) {
	def := &iconDefs[id]
	lw := fmaxf(1, s*0.085)
	px := func(v float32) float32 { return x + v*s }
	py := func(v float32) float32 { return y + v*s }
	for i := 0; i < def.count; i++ {
		op := &iconOps[def.first+i]
		var c [4]float32
		if op.colorMode == 2 {
			c = op.rgba
			c[3] *= color[3]
		} else {
			c = color
			if op.colorMode == 1 {
				c[3] *= op.k
			}
		}
		a := op.a
		switch op.op {
		case IconLine:
			rd.R.Line(px(a[0]), py(a[1]), px(a[2]), py(a[3]), lw*a[4], c)
		case IconPoly:
			n := op.npts
			if n > 32 {
				n = 32
			}
			pts := make([][2]float32, n)
			for k := 0; k < n; k++ {
				pts[k] = [2]float32{px(iconPts[op.ptsOffset+k][0]), py(iconPts[op.ptsOffset+k][1])}
			}
			rd.R.Polygon(pts, c)
		case IconDisc:
			rd.R.Circle(px(a[0]), py(a[1]), a[2]*s, 0, c)
		case IconRing:
			rd.R.Ellipse(px(a[0]), py(a[1]), a[2]*s, a[3]*s, lw*a[4], c)
		case IconRect:
			rd.R.FillRect(px(a[0]), py(a[1]), a[2]*s, a[3]*s, c)
		case IconFrame:
			rd.R.Widget(px(a[0]), py(a[1]), a[2]*s, a[3]*s, a[4]*s, CnrAll, nil, nil, &c, lw*a[5], nil)
		case IconBox:
			rd.R.RoundRect(px(a[0]), py(a[1]), a[2]*s, a[3]*s, a[4]*s, c)
		}
	}
}

// IconsDraw is bk_icons_draw: one of BUI's vector icons at x, y.
func (rd *Renderer) IconsDraw(id int, x, y, s float32, color [4]float32) {
	if id <= 0 || id >= len(iconDefs) {
		return
	}
	rd.iconsDraw(id, x, y, s, color)
}

// -- text with icons --------------------------------------------------

func textIconLeftCX(r Rect) float32 {
	return float32(r.Xmin) + 0.2*float32(Unit()) + float32(IconSize())*0.5
}

// TextIcon is bk_text_icon: an icon and its label, or the text alone.
func (rd *Renderer) TextIcon(r Rect, s string, icon int, color [4]uint8, align int, enabled bool) {
	if icon == 0 {
		rd.TextIn(r, s, color, align, false)
		return
	}
	u := float32(Unit())
	is := float32(IconSize())
	alpha := float32(1)
	if !enabled {
		alpha = 0.5
	}
	if s == "" {
		rd.Icon(icon, TextIconCX(r, s), float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
		return
	}
	tw := rd.TextWidth(s, false)
	if maxw := float32(r.W()) - is - 2*float32(Pad()); tw > maxw {
		tw = maxw
	}
	var ix float32
	if align == AlignCenter {
		ix = float32(r.Xmin) + (float32(r.W())-(is+0.25*u+tw))*0.5
	} else {
		ix = textIconLeftCX(r) - is*0.5
	}
	rd.Icon(icon, ix+is*0.5, float32(r.Ymin)+float32(r.H())*0.5, nil, alpha, 0)
	tr := r
	// The label follows the icon it belongs to.
	tr.Xmin = int(ix+is+0.25*u) - Pad()
	rd.TextIn(tr, s, color, AlignLeft, false)
}

// TextIconCX is bk_text_icon_cx.
func TextIconCX(r Rect, label string) float32 {
	if label != "" {
		return textIconLeftCX(r)
	}
	return float32(r.Xmin) + float32(r.W())*0.5
}

// TextLabelX is bk_text_label_x.
func TextLabelX(r Rect) int {
	u := float32(Unit())
	return int(textIconLeftCX(r)+float32(IconSize())*0.5+0.25*u) - Pad()
}

// TextWidthN is BK_text_width with an explicit length (bytes).
func (rd *Renderer) TextWidthN(s string, n int) float32 {
	if n < 0 || n > len(s) {
		n = len(s)
	}
	return rd.TextWidth(s[:n], false)
}

// TextUnderline is bk_text_underline: the menu key's underline.
func (rd *Renderer) TextUnderline(index int) { rd.Underline = index }
