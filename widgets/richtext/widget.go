// SPDX-License-Identifier: GPL-3.0-or-later

// Package richtext displays selectable, styled UTF-8 paragraphs with inline links.
package richtext

import (
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

// Run styles a contiguous piece of text; newlines are explicit paragraph breaks.
type Run struct {
	Text               string
	Bold, Italic, Code bool
	Link               string
	Scale              float32 // Font size multiplier; zero uses the surrounding size.
}

// Richtext wraps one read-only document and keeps a selection across its runs.
type Richtext struct {
	rasm.Base
	runs               []Run
	text               string
	onLink             func(string)
	pressed            int
	anchor, start, end int
	measured           float32
	page               layout
}

// New copies runs into a selectable document.
func New(runs []Run, o Opt) *Richtext {
	w := &Richtext{onLink: o.OnLink, start: -1}
	rasm.InitBase(w)
	o.Apply(w)
	w.SetRuns(runs)

	return w
}

// WidgetInfo identifies an interactive label with pointer selection.
func (*Richtext) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name: "richtext", A11yRole: a11y.RoleLabel,
		Flags: rasm.ClsInteractive | rasm.ClsDrags, Cursor: input.CursorText,
	}
}

// SetRuns copies the document and clears the selection and pending link.
func (w *Richtext) SetRuns(runs []Run) {
	if w.start >= 0 {
		w.clearSelection(false)
	}

	var plain strings.Builder

	for _, run := range runs {
		plain.WriteString(run.Text)
	}

	w.runs = slices.Clone(runs)
	w.text = plain.String()
	w.alignStyles()

	w.page = layout{}
	w.anchor, w.start, w.end, w.pressed = -1, -1, -1, -1
	w.Relayout()
	w.Invalidate()
}

// CancelInteraction clears a shared selection when a participating block is hidden or disabled.
func (w *Richtext) CancelInteraction() {
	if w.start >= 0 {
		w.clearSelection(false)
	}
}

// DisplayText returns the accessible plain text without soft line breaks.
func (w *Richtext) DisplayText() string {
	return w.text
}

// SelectedText joins selected adjacent rich text blocks with newlines.
func (w *Richtext) SelectedText() string {
	blocks, _ := w.blocks()

	var parts []string

	for _, b := range blocks {
		b.discardBlurred()

		if b.start >= 0 {
			parts = append(parts, b.text[b.start:b.end])
		}
	}

	return strings.Join(parts, "\n")
}

// Arrange clears stale selection before painting a visibility change.
func (w *Richtext) Arrange(*rasm.Renderer) {
	w.discardBlurred()
}

// Measure uses the last placed width or the window width before first placement.
func (w *Richtext) Measure(rd *rasm.Renderer) (width, height float32) {
	w.measured = w.LayoutRect.W()
	if ctx := w.Ctx(); w.measured <= 0 && ctx != nil {
		w.measured = float32(ctx.WinW)
	}

	p := w.wrap(rd, w.measured)

	return p.width, p.height
}

// Frame updates the parent's natural height when placement changes the wrap width.
func (w *Richtext) Frame() {
	if w.measured != w.LayoutRect.W() {
		w.measured = w.LayoutRect.W()
		w.Relayout()
	}
}

// HeightForWidth measures the document in pixels, without wrapping for nonpositive widths.
func (w *Richtext) HeightForWidth(rd *rasm.Renderer, width float32) float32 {
	return w.wrap(rd, width).height
}

// Draw paints visible lines with aligned baselines and selection under the glyphs.
func (w *Richtext) Draw(rd *rasm.Renderer) {
	p := w.wrap(rd, w.LayoutRect.W())
	rd.ClipPush(w.X, w.Y, w.W, w.H)

	defer rd.ClipPop()

	start, end := w.start, w.end
	if start >= 0 && !w.hasSelectionFocus() {
		start, end = -1, -1
	}

	for _, row := range p.lines[p.lineAt(rd.Clip.Min.Y-w.Y):] {
		y := w.LayoutRect.Ymin + row.top
		if y >= float32(rd.Clip.Max.Y) {
			break
		}

		for _, f := range row.parts {
			w.drawPart(rd, row, f, start, end)
		}

		if row.end >= start && row.end < end && w.text[row.end] == '\n' {
			rd.R.FillRect(
				float32(w.X)+row.width,
				y,
				p.size*.4,
				row.height,
				colors.RGBA(rd.Theme.Selection),
			)
		}
	}
}

// Press starts a selection or extends it from the anchor with Shift.
func (w *Richtext) Press(e *input.Event) int {
	if ctx := w.Ctx(); ctx != nil && ctx.PreservesFocus(&w.Base) {
		_, w.pressed = w.hit(e)
		if e.Shift() {
			w.pressed = -1
		}

		return 1
	}

	blocks, i := w.blocks()
	for _, b := range blocks {
		b.discardBlurred()
	}

	if ctx := w.Ctx(); ctx != nil && !ctx.TakeFocus(w) {
		return 0
	}

	pos, run := w.hit(e)

	w.pressed = run

	if e.Shift() {
		w.pressed = -1
	} else {
		setAnchor(blocks, i, pos)
	}

	extend(blocks, i, pos)

	return 1
}

// Drag extends the selection and cancels link activation.
func (w *Richtext) Drag(e *input.Event) int {
	w.pressed = -1

	if ctx := w.Ctx(); ctx != nil && ctx.Focus != &w.Base {
		return 0
	}

	blocks, _ := w.blocks()
	j := nearest(blocks, e.X, e.Y)
	local := *e

	local.Lx, local.Ly = e.X-blocks[j].X, e.Y-blocks[j].Y

	pos, _ := blocks[j].hit(&local)
	extend(blocks, j, pos)

	return 1
}

// Release finishes the drag or activates the same link run that was pressed.
func (w *Richtext) Release(e *input.Event) int {
	if e.Dragged {
		return w.Drag(e)
	}

	pressed := w.pressed

	w.pressed = -1

	if pressed >= 0 && e.Inside && w.onLink != nil {
		if _, run := w.hit(e); run == pressed {
			w.onLink(w.runs[run].Link)
		}
	}

	return 1
}

// FinishEdit clears highlights on blur while allowing Shift to transfer focus between blocks.
func (w *Richtext) FinishEdit(bool) {
	blocks, _ := w.blocks()
	ctx := w.Ctx()
	transfer := false

	for _, b := range blocks {
		if b != w && ctx != nil && b.Contains(ctx.PressX, ctx.PressY) {
			transfer = true

			break
		}
	}

	w.clearSelection(transfer)
}

// Key handles select-all, copy and Escape without enabling text editing.
func (w *Richtext) Key(e *input.Event) int {
	if ctx := w.Ctx(); ctx == nil || ctx.Focus != &w.Base || !w.Enabled() {
		return 0
	}

	switch {
	case e.Ctrl() && input.KeysymIs(e.Keysym, "a"):
		blocks, _ := w.blocks()
		last := len(blocks) - 1
		setAnchor(blocks, 0, 0)
		selectRange(blocks, 0, 0, last, len(blocks[last].text))
	case e.Ctrl() && input.KeysymIs(e.Keysym, "c"):
		if s := w.SelectedText(); s != "" {
			w.Ctx().Clipboard.Set(s)
		}
	case input.KeysymIs(e.Keysym, "Escape"):
		w.Ctx().EndEdit(true)
	default:
		return 0
	}

	return 1
}

func (w *Richtext) drawPart(rd *rasm.Renderer, row line, f fragment, start, end int) {
	run := w.runs[f.run]
	x, y := float32(w.X)+f.x, w.LayoutRect.Ymin+row.top
	h := row.height
	base := y + h*.5 + row.size*.36
	color := colors.RGBA(rd.Theme.Text)

	if !w.Enabled() {
		color[3] *= .5
	}

	if run.Code {
		bg := color

		bg[3] *= .12
		rd.R.FillRect(x, y, f.width, h, bg)
	}

	if start < end && start < f.end && end > f.start {
		if w.text[f.start:f.end] == "\t" {
			rd.R.FillRect(x, y, f.width, h, colors.RGBA(rd.Theme.Selection))
		} else {
			for a, b := range f.layout(rd, w.text).Selection(start-f.start, end-f.start) {
				rd.R.FillRect(x+a, y, b-a, h, colors.RGBA(rd.Theme.Selection))
			}
		}
	}

	if len(row.links) > 0 {
		for _, link := range row.links {
			rd.R.FillRect(x+link.left, base+rd.Px(), link.right-link.left, rd.Px(), color)
		}
	} else if run.Link != "" && !w.page.shared {
		rd.R.FillRect(x, base+rd.Px(), f.width, rd.Px(), color)
	}

	rd.R.SetFont(f.family, f.flags)

	if f.prepared != nil {
		rd.R.DrawTextRun(x, base, f.prepared, color)
	} else {
		rd.R.DrawText(x, base, f.display(w.text, f.end), f.size, color)
	}
}

func (w *Richtext) hit(e *input.Event) (offset, runIndex int) {
	rd := rasm.RendererOf(w)
	p := w.wrap(rd, w.LayoutRect.W())

	if e.Ly < 0 {
		return 0, -1
	}

	i := p.lineAt(e.Ly)
	if i == len(p.lines) {
		return len(w.text), -1
	}

	row := p.lines[i]
	for _, f := range row.parts {
		x := float32(e.Lx) - f.x
		if x >= f.width {
			continue
		}

		pos := f.start + f.layout(rd, w.text).HitTest(x)
		if w.text[f.start:f.end] == "\t" {
			pos = f.start + scalar.Btoi(2*x >= f.width)
		}

		if x < 0 {
			return pos, -1
		}

		for _, link := range row.links {
			if x >= link.left && x < link.right {
				return pos, link.run
			}
		}

		if !p.shared && w.runs[f.run].Link != "" {
			return pos, f.run
		}

		return pos, -1
	}

	if len(row.parts) > 0 {
		f := row.parts[len(row.parts)-1]
		if w.text[f.start:f.end] != "\t" {
			return f.start + f.layout(rd, w.text).HitTest(float32(e.Lx)-f.x), -1
		}
	}

	return row.end, -1
}

type layout struct {
	shared               bool
	limit, width, height float32
	family               string
	size                 float32
	mode                 text.Mode
	generation           *text.Generation
	lines                []line
}

type line struct {
	links       []linkRange
	start, end  int
	top, height float32
	width, size float32
	parts       []fragment
}

type linkRange struct {
	left, right float32
	run         int
}

type fragment struct {
	prepared       *text.Run
	start, end     int
	run            int
	family         string
	flags          int
	size, x, width float32
}

func (w *Richtext) wrap(rd *rasm.Renderer, limit float32) *layout {
	p := &w.page
	size, family := rd.FontSize(), rd.FontFamily()
	mode, gen := rd.TextMode(), rd.TextResources().TextGeneration()
	sameFont := p.size == size && p.family == family && p.mode == mode && p.generation == gen

	if sameFont && p.limit == limit && len(p.lines) > 0 {
		return p
	}

	*p = layout{limit: limit, size: size, family: family, mode: mode, generation: gen}
	if w.uniformText(p) {
		p.shared = true
		p.paragraphs(rd, w.runs[0], w.text)
		w.placeLinks(rd, p)

		return p
	}

	row := line{size: size}
	run, end := 0, 0

	var word []fragment

	for start := 0; start < len(w.text); {
		if w.text[start] == '\n' {
			p.finish(&row, start+1)

			start++

			continue
		}

		stop := wordEnd(w.text, start)

		word = word[:0]

		for start < stop {
			for start >= end {
				end += len(w.runs[run].Text)
				run++
			}

			f := p.style(w.runs[run-1])

			f.start, f.end, f.run = start, min(stop, end), run-1
			f.width = f.measure(rd, w.text, f.end)
			word = append(word, f)
			start = f.end
		}

		p.place(rd, &row, w.text, word)
	}

	p.finish(&row, len(w.text))
	p.orderFragments(rd, w.text)

	return p
}

func (p *layout) lineAt(y int) int {
	return sort.Search(len(p.lines), func(i int) bool {
		row := p.lines[i]

		return row.top+row.height > float32(y)
	})
}

func (p *layout) orderFragments(rd *rasm.Renderer, source string) {
	if strings.IndexFunc(source, func(r rune) bool { return r >= 128 }) < 0 {
		return
	}

	var (
		paragraph *text.Run
		start     int
	)

	p.width = 0

	for i := range p.lines {
		row := &p.lines[i]
		if row.start == 0 || source[row.start-1] == '\n' {
			start = row.start

			content, _, _ := strings.Cut(source[start:], "\n")

			paragraph = nil

			if strings.IndexFunc(content, func(r rune) bool { return r >= 128 }) >= 0 {
				paragraph = rd.TextResources().Layout(p.family, int(p.mode), p.size, content)
			}
		}

		if paragraph != nil {
			row.order(rd, source, paragraph, start)
		}

		p.width = max(p.width, row.width)
	}
}

func (row *line) order(rd *rasm.Renderer, source string, paragraph *text.Run, start int) {
	parts := row.parts

	row.parts = nil
	row.width = 0

	for a, b := range paragraph.VisualRanges(row.start-start, row.end-start) {
		left, right := start+min(a, b), start+max(a, b)
		first := sort.Search(len(parts), func(j int) bool { return parts[j].end > left })
		base := len(row.parts)

		for j := first; j < len(parts) && parts[j].start < right; j++ {
			f := parts[j]

			f.start, f.end = max(f.start, left), min(f.end, right)

			f.flags &^= gpu.FontRTL | gpu.FontLTR

			if a > b {
				f.flags |= gpu.FontRTL
			}

			f.prepared = nil

			content := source[f.start:f.end]

			if content != "\t" && (a > b || utf8.RuneCountInString(content) != len(content)) {
				f.prepared = rd.TextResources().
					LayoutFragment(f.family, f.flags, f.size, source[row.start:row.end], f.start-row.start, f.end-row.start)
			}

			f.width = f.measure(rd, source, f.end)
			row.parts = append(row.parts, f)
		}

		if a > b {
			slices.Reverse(row.parts[base:])
		}
	}

	for j := range row.parts {
		row.parts[j].x = row.width

		row.width += row.parts[j].width
	}
}

func (w *Richtext) uniformText(p *layout) bool {
	if len(w.runs) == 0 || strings.Contains(w.text, "\t") ||
		strings.IndexFunc(w.text, func(r rune) bool { return r >= 128 }) < 0 {
		return false
	}

	style := p.style(w.runs[0])
	for _, run := range w.runs[1:] {
		if run.Code != w.runs[0].Code || p.style(run) != style {
			return false
		}
	}

	return true
}

func (w *Richtext) placeLinks(rd *rasm.Renderer, p *layout) {
	start, i := 0, 0
	for index, run := range w.runs {
		end := start + len(run.Text)
		if run.Link != "" {
			for i < len(p.lines) && p.lines[i].end <= start {
				i++
			}

			for j := i; j < len(p.lines) && p.lines[j].start < end; j++ {
				row := &p.lines[j]
				if len(row.parts) == 0 {
					continue
				}

				layout := row.parts[0].layout(rd, w.text)
				for l, r := range layout.Selection(start-row.start, end-row.start) {
					row.links = append(row.links, linkRange{l, r, index})
				}
			}
		}

		start = end
	}
}

func (p *layout) paragraphs(rd *rasm.Renderer, r Run, content string) {
	row := line{size: p.size}

	for part := range strings.SplitSeq(content, "\n") {
		f := p.style(r)

		f.start, f.end = row.start, row.start+len(part)

		if p.limit > 0 {
			f = p.wrapFragment(rd, &row, f, content)
		}

		p.appendLine(rd, &row, f, content, f.end+1)
	}
}

func (p *layout) wrapFragment(rd *rasm.Renderer, row *line, f fragment, content string) fragment {
	start, end := f.start, f.end
	paragraph := f.layout(rd, content)

	for offset := range paragraph.Wrap(p.limit) {
		f.flags |= paragraph.Direction()

		f.end = start + offset
		f.prepared = contextualLine(paragraph, f.start-start, offset)
		p.appendLine(rd, row, f, content, f.end)

		f.start = f.end
	}

	f.end = end
	if f.start > start {
		f.prepared = contextualLine(paragraph, f.start-start, end-start)
	}

	return f
}

func contextualLine(paragraph *text.Run, start, end int) *text.Run {
	if run := paragraph.Line(start, end); run.Contextual() {
		return run
	}

	return nil
}

func (p *layout) appendLine(rd *rasm.Renderer, row *line, f fragment, content string, next int) {
	if f.start < f.end {
		f.width = f.measure(rd, content, f.end)
		row.parts = []fragment{f}
		row.size = max(row.size, f.size)
		row.width = f.width
		row.end = f.end
	}

	p.finish(row, next)
}

func (f fragment) layout(rd *rasm.Renderer, content string) *text.Run {
	if f.prepared != nil {
		return f.prepared
	}

	return rd.TextResources().Layout(f.family, f.flags, f.size, f.display(content, f.end))
}

func (w *Richtext) alignStyles() {
	start, end := 0, 0
	for i, r := range w.runs {
		end += len(r.Text)

		stop := max(start, end)

		if stop > start && stop < len(w.text) {
			prev, _ := text.StrCursorStepPrevUTF8(w.text, stop)

			stop, _ = text.StrCursorStepNextUTF8(w.text, prev)
		}

		w.runs[i].Text = w.text[start:stop]
		start = stop
	}
}

func wordEnd(content string, start int) int {
	if content[start] == ' ' || content[start] == '\t' {
		next, _ := text.StrCursorStepNextUTF8(content, start)

		return next
	}

	if n := strings.IndexAny(content[start:], " \t\n"); n >= 0 {
		return start + n
	}

	return len(content)
}

func (p *layout) style(r Run) fragment {
	f := fragment{family: p.family, flags: int(p.mode), size: p.size}
	if r.Bold {
		f.flags |= gpu.FontBold
	}

	if r.Italic {
		f.flags |= gpu.FontItalic
	}

	if r.Code {
		f.family = "monospace"
	}

	if r.Scale > 0 {
		f.size = max(1, p.size*r.Scale)
	}

	return f
}

func (p *layout) finish(row *line, next int) {
	row.top = p.height
	row.height = max(1, row.size*1.45)

	p.height += row.height

	p.width = max(p.width, row.width)
	p.lines = append(p.lines, *row)
	*row = line{start: next, end: next, size: p.size}
}

func (p *layout) place(rd *rasm.Renderer, row *line, content string, word []fragment) {
	var width float32

	for _, f := range word {
		width += f.width
	}

	limit := p.limit
	if limit > 0 && row.width > 0 && row.width+width > limit {
		p.finish(row, word[0].start)
	}

	for _, f := range word {
		if limit > 0 && row.width == 0 && f.width > limit &&
			strings.IndexFunc(content[f.start:f.end], func(r rune) bool { return r >= 128 }) >= 0 {
			f = p.wrapFragment(rd, row, f, content)
			f.width = f.measure(rd, content, f.end)
		}

		for f.start < f.end {
			part := f
			if limit > 0 && row.width+f.width > limit {
				part.end = f.fit(rd, content, limit-row.width)
				if part.end == part.start && row.width > 0 {
					p.finish(row, part.start)

					continue
				}

				if part.end == part.start {
					part.end, _ = text.StrCursorStepNextUTF8(content[:f.end], f.start)
				}

				part.width = part.measure(rd, content, part.end)
			}

			part.x = row.width
			row.parts = append(row.parts, part)

			row.width += part.width

			row.size = max(row.size, part.size)
			row.end = part.end
			f.start = part.end

			if f.start < f.end {
				p.finish(row, f.start)
			}
		}
	}
}

func (f fragment) display(content string, end int) string {
	s := content[f.start:end]
	if s == "\t" {
		return "    "
	}

	return s
}

func (f fragment) measure(rd *rasm.Renderer, content string, end int) float32 {
	if f.prepared != nil && end == f.end {
		return f.prepared.Width()
	}

	width, _ := rd.MeasureText(f.family, f.flags, f.size, f.display(content, end))

	return width
}

// fit searches successively larger prefixes to bound work on long unbroken words.
func (f fragment) fit(rd *rasm.Renderer, content string, available float32) int {
	var stops []int

	for pos := f.start; pos < f.end; {
		pos, _ = text.StrCursorStepNextUTF8(content[:f.end], pos)
		stops = append(stops, pos)

		n := len(stops)

		if n&(n-1) == 0 && f.measure(rd, content, pos) > available {
			break
		}
	}

	i := sort.Search(len(stops), func(i int) bool {
		return f.measure(rd, content, stops[i]) > available
	})
	if i == 0 {
		return f.start
	}

	return stops[i-1]
}

func (w *Richtext) blocks() ([]*Richtext, int) {
	return w.siblings(false)
}

func (w *Richtext) siblings(includeInactive bool) ([]*Richtext, int) {
	if w.Parent() == nil {
		return []*Richtext{w}, 0
	}

	var blocks []*Richtext

	index := -1

	for kid := range w.Parent().Children() {
		b, ok := kid.(*Richtext)
		if !ok || !includeInactive && (!b.Visible() || !b.Enabled()) {
			if index >= 0 {
				break
			}

			blocks = blocks[:0]

			continue
		}

		if b == w {
			index = len(blocks)
		}

		blocks = append(blocks, b)
	}

	if index < 0 {
		return []*Richtext{w}, 0
	}

	return blocks, index
}

func nearest(blocks []*Richtext, x, y int) int {
	best, distance := 0, 0

	for i, b := range blocks {
		dx := x - scalar.Clamp(x, b.X, b.X+b.W)
		dy := y - scalar.Clamp(y, b.Y, b.Y+b.H)
		d := dx*dx + dy*dy

		if i == 0 || d < distance {
			best, distance = i, d
		}
	}

	return best
}

// Cleanup must reach the original selection even if a block is now hidden.
func (w *Richtext) clearSelection(keepAnchor bool) {
	blocks, _ := w.siblings(true)

	for _, b := range blocks {
		b.pressed = -1
		if !keepAnchor {
			b.anchor = -1
		}

		if b.start >= 0 {
			b.start, b.end = -1, -1
			b.Invalidate()
		}
	}
}

// Base setters can drop focus without calling FinishEdit.
func (w *Richtext) discardBlurred() {
	if w.start >= 0 && !w.hasSelectionFocus() {
		w.clearSelection(false)
	}
}

func (w *Richtext) hasSelectionFocus() bool {
	ctx := w.Ctx()
	if ctx == nil {
		return true
	}

	if ctx.Focus == nil || ctx.Focus.Parent() != w.Parent() {
		return false
	}

	_, ok := ctx.Focus.Widget().(*Richtext)

	return ok
}

func setAnchor(blocks []*Richtext, index, pos int) {
	for _, b := range blocks {
		b.anchor = -1
	}

	blocks[index].anchor = pos
}

func extend(blocks []*Richtext, index, pos int) {
	for i, b := range blocks {
		if b.anchor >= 0 {
			selectRange(blocks, i, b.anchor, index, pos)

			return
		}
	}

	blocks[index].anchor = 0
	selectRange(blocks, index, 0, index, pos)
}

func selectRange(blocks []*Richtext, first, start, last, end int) {
	if first > last || (first == last && start > end) {
		first, last = last, first
		start, end = end, start
	}

	for i, b := range blocks {
		a, z := -1, -1
		if i >= first && i <= last {
			a, z = 0, len(b.text)
			if i == first {
				a = start
			}

			if i == last {
				z = end
			}
		}

		if b.start != a || b.end != z {
			b.start, b.end = a, z
			b.Invalidate()
		}
	}
}
