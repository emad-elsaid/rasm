// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"fmt"
	"math"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/orderedjson"
)

// -- writing -----------------------------------------------------------

func (area *Area) regionRecordFind(typ int) *regionRecord {
	for i := range area.pendingRegions {
		if area.pendingRegions[i].typ == typ {
			return &area.pendingRegions[i]
		}
	}

	return nil
}

// regionWrite saves one region, omitting the side to retain its own alignment.
func regionWrite(b *strings.Builder, nth int, rec *regionRecord) {
	if nth != 0 {
		b.WriteString(", {\"region\": ")
	} else {
		b.WriteString("{\"region\": ")
	}

	writeJSONString(b, regionTypeInfo(rec.typ).Name)

	if rec.side != "" {
		b.WriteString(", \"side\": ")
		writeJSONString(b, rec.side)
	}

	fmt.Fprintf(b, ", \"size\": %d, \"hidden\": %d}", rec.size, rec.hidden)
}

func writeJSONString(b *strings.Builder, s string) {
	b.WriteByte('"')

	for i := range len(s) {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 0x20:
			fmt.Fprintf(b, "\\u%04x", c)
		default:
			b.WriteByte(c)
		}
	}

	b.WriteByte('"')
}

func (screen *Screen) serializeLayout() string {
	var b strings.Builder

	fmt.Fprintf(&b, "{\"rasm_screen\": 1, \"size\": [%d, %d], \"verts\": [",
		screen.W, screen.H)

	count := 0

	for _, v := range screen.verts {
		v.newv = nil
		if count != 0 {
			fmt.Fprintf(&b, ", [%d, %d]", v.x, v.y)
		} else {
			fmt.Fprintf(&b, "[%d, %d]", v.x, v.y)
		}

		count++
	}

	b.WriteString("], \"areas\": [")

	for areaIdx, area := range screen.areas {
		if areaIdx != 0 {
			b.WriteString(", ")
		}

		vs := [4]*scrVert{area.v1, area.v2, area.v3, area.v4}

		var idx [4]int

		for k := range 4 {
			idx[k] = -1
			for i, v := range screen.verts {
				if v == vs[k] {
					idx[k] = i

					break
				}
			}
		}

		fmt.Fprintf(&b, "{\"v\": [%d, %d, ", idx[0], idx[1])
		fmt.Fprintf(&b, "%d, %d], ", idx[2], idx[3])
		fmt.Fprintf(&b, "\"id\": %d, \"editor\": ", area.id)
		writeJSONString(&b, area.editor)
		fmt.Fprintf(&b, ", \"full\": %d, \"regions\": [", area.full)
		area.writeRegions(&b)

		b.WriteString("]}")
	}

	b.WriteString("]}")

	screen.layout = b.String()

	return screen.layout
}

// -- reading -----------------------------------------------------------

func jsonInt(v *orderedjson.Value, fallback int) int {
	// Use the fallback for values outside the int range.
	if v != nil && v.Kind == orderedjson.Number && v.Num >= math.MinInt32 && v.Num <= math.MaxInt32 {
		return int(v.Num)
	}

	return fallback
}

// jsonFlag accepts numeric flags and JSON booleans.
func jsonFlag(v *orderedjson.Value, fallback int) int {
	if v != nil && v.Kind == orderedjson.Bool {
		if v.B {
			return 1
		}

		return 0
	}

	return jsonInt(v, fallback)
}

// jsonCoordOK is a vertex coordinate: a whole number a scrVert holds.
func jsonCoordOK(v *orderedjson.Value) bool {
	return v != nil && v.Kind == orderedjson.Number && v.Num >= math.MinInt16 && v.Num <= math.MaxInt16 &&
		v.Num == math.Floor(v.Num)
}

func jsonAt(arr *orderedjson.Value, i int) *orderedjson.Value {
	if arr == nil || arr.Kind != orderedjson.Array {
		return nil
	}

	if i < 0 || i >= len(arr.Arr) {
		return nil
	}

	return &arr.Arr[i]
}

func jsonLen(arr *orderedjson.Value) int {
	if arr == nil || arr.Kind != orderedjson.Array {
		return 0
	}

	return len(arr.Arr)
}

// layoutValid checks that each area's saved vertices form a rectangle before modifying the screen.
func layoutValid(verts, areas *orderedjson.Value) bool {
	nverts, nareas := jsonLen(verts), jsonLen(areas)
	if nverts < 4 || nareas < 1 {
		return false
	}

	for i := range nverts {
		v := jsonAt(verts, i)
		if jsonLen(v) != 2 || !jsonCoordOK(jsonAt(v, 0)) || !jsonCoordOK(jsonAt(v, 1)) {
			return false
		}
	}

	for i := range nareas {
		a := jsonAt(areas, i)
		vs := a.Get("v")

		if jsonLen(vs) != 4 {
			return false
		}

		var x, y [4]int

		for k := range 4 {
			idx := jsonInt(jsonAt(vs, k), -1)
			if idx < 0 || idx >= nverts {
				return false
			}

			x[k] = jsonInt(jsonAt(jsonAt(verts, idx), 0), 0)
			y[k] = jsonInt(jsonAt(jsonAt(verts, idx), 1), 0)
		}

		// v1 bottom-left, v2 top-left, v3 top-right, v4 bottom-right
		vertical := x[0] == x[1] && x[2] == x[3]
		horizontal := y[0] == y[3] && y[1] == y[2]

		if !vertical || !horizontal || x[0] >= x[3] || y[0] >= y[1] {
			return false
		}
	}

	return true
}

func regionRecordApply(node *rasm.Base, rec *regionRecord) {
	if rec.side != "" {
		RegionSetSide(node, rec.side)
	}

	RegionSetSize(node, rec.size)
	RegionSetHidden(node, rec.hidden != 0)
}

// regionRecordApplyIn also applies the saved visibility to fullscreen state in focus mode.
func (area *Area) regionRecordApplyIn(node *rasm.Base, rec *regionRecord) {
	regionRecordApply(node, rec)

	if area.full == ScreenFull {
		rgnOf(node).FlagFullscreen = rgnOf(node).Flag
		if regionHiddenInFocus(rgnOf(node).Type) {
			rgnOf(node).Flag |= RgnFlagHidden
		}
	}
}

func (area *Area) freePendingRegions() {
	area.pendingRegions = nil
}

// restoreRegions applies and discards saved records for regions that now exist.
func (area *Area) restoreRegions() {
	kept := area.pendingRegions[:0]
	for i := range area.pendingRegions {
		rec := &area.pendingRegions[i]
		node := area.region(rec.typ)

		if node != nil && rgnOf(node) != nil {
			area.regionRecordApplyIn(node, rec)
		} else {
			kept = append(kept, *rec)
		}
	}

	area.pendingRegions = kept
}

func (area *Area) regionFromJSON(r *orderedjson.Value) {
	typ := r.Get("region")
	if typ == nil || typ.Kind != orderedjson.String {
		return
	}

	t := regionTypeFromName(typ.Str)
	if t < 0 {
		return
	}

	rec := regionRecord{
		typ:    t,
		size:   jsonInt(r.Get("size"), 0),
		hidden: jsonFlag(r.Get("hidden"), 0),
	}
	if side := r.Get("side"); side != nil && side.Kind == orderedjson.String {
		rec.side = side.Str
	}

	node := area.region(t)
	if node != nil && rgnOf(node) != nil {
		area.regionRecordApplyIn(node, &rec)

		return
	}

	// The host hasn't given this area that region yet: keep the record.
	found := false

	for i := range area.pendingRegions {
		if area.pendingRegions[i].typ == t {
			area.pendingRegions[i] = rec
			found = true

			break
		}
	}

	if !found {
		area.pendingRegions = append(area.pendingRegions, rec)
	}
}

// restoreLayout restores areas in child order, creating missing areas and closing extras.
func (screen *Screen) restoreLayout(text string) bool {
	root, err := orderedjson.Parse([]byte(text))
	if err != nil {
		return false
	}

	verts := root.Get("verts")
	areas := root.Get("areas")

	if jsonInt(root.Get("rasm_screen"), 0) != 1 || !layoutValid(verts, areas) {
		return false
	}

	nareas := jsonLen(areas)
	nverts := jsonLen(verts)

	// Exit maximize or focus mode to restore hidden areas and regions first.
	for _, other := range screen.areas {
		if other.full != 0 {
			screen.stateApply(other, other.full)

			break
		}
	}

	// Areas: children in order take the saved ones; the rest are made or closed.
	for i := len(screen.Kids) - 1; i >= nareas; i-- {
		screen.freeArea(screen.area(i))
	}

	screen.freeGeometry()

	vs := make([]*scrVert, nverts)
	for i := range nverts {
		v := jsonAt(verts, i)

		vs[i] = screen.addVertex(jsonInt(jsonAt(v, 0), 0), jsonInt(jsonAt(v, 1), 0))
	}

	for i := range nareas {
		screen.restoreLayoutArea(jsonAt(areas, i), vs, i)
	}

	screen.removeDuplicateEdges()

	screen.state = ScreenNormal

	for i := 0; i < nareas && i < len(screen.Kids); i++ {
		full := jsonInt(jsonAt(areas, i).Get("full"), 0)
		if full == ScreenMaximized || full == ScreenFull {
			screen.stateApply(screen.area(i), full)

			break
		}
	}

	// the saved size scales to the current one at the next layout
	screen.changed()

	return true
}

func (screen *Screen) restoreLayoutArea(a *orderedjson.Value, vs []*scrVert, i int) {
	av := a.Get("v")

	var area *Area

	made := false

	if i < len(screen.Kids) {
		area = screen.area(i)
	} else {
		area = screen.newArea("")
		made = true
	}

	if editor := a.Get("editor"); editor != nil && editor.Kind == orderedjson.String {
		area.editor = editor.Str
	}

	var c [4]*scrVert

	for k := range 4 {
		c[k] = vs[jsonInt(jsonAt(av, k), 0)]
	}

	area.full = 0
	area.freePendingRegions() // an older layout's records no longer apply
	screen.attachArea(area, c[0], c[1], c[2], c[3])

	loop := [5]*scrVert{c[0], c[1], c[2], c[3], c[0]}
	for k := range 4 {
		screen.addEdge(loop[k], loop[k+1])
	}

	if made {
		area.newPending = true // the host fills it, told once the layout is done
	}

	regions := a.Get("regions")
	for k := range jsonLen(regions) {
		area.regionFromJSON(jsonAt(regions, k))
	}
}

func (area *Area) writeRegions(b *strings.Builder) {
	nr := 0

	for _, c := range area.Kids {
		r := regionOf(c)
		if r == nil {
			continue
		}

		if rec := area.regionRecordFind(r.Type); rec != nil {
			// restored but not applied yet: the record is its state
			regionWrite(b, nr, rec)

			nr++

			continue
		}

		// Focus mode hides panels temporarily: save the state to come back to.
		flag := r.Flag
		if area.full == ScreenFull {
			flag = r.FlagFullscreen
		}

		cur := regionRecord{
			typ:    r.Type,
			hidden: 0,
		}
		if r.Alignment == RgnAlignTop || r.Alignment == RgnAlignBottom {
			cur.size = r.SizeY
		} else {
			cur.size = r.SizeX
		}

		if flag&RgnFlagHidden != 0 {
			cur.hidden = 1
		}

		cur.side = sideName(r.Alignment)
		regionWrite(b, nr, &cur)

		nr++
	}

	// Records for regions the host hasn't made yet.
	for i := range area.pendingRegions {
		rec := &area.pendingRegions[i]
		if area.region(rec.typ) == nil {
			regionWrite(b, nr, rec)

			nr++
		}
	}
}
