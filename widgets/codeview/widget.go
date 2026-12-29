// SPDX-License-Identifier: GPL-3.0-or-later

// Package codeview displays scrollable, syntax-highlighted source with a copy button.
package codeview

import (
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/button"
	static "github.com/emad-elsaid/rasm/widgets/text"
)

// Codeview keeps the toolbar and optional line numbers fixed during horizontal scrolling.
type Codeview struct {
	rasm.Base

	caption          static.Text
	copyButton       button.Button
	Scroll, ScrollX  int
	Source, Language string
	LineNumbers      bool
	MaxLines         int // Nonpositive values use twelve rows.

	tokenSource   string
	tokenLanguage string
	lines         [][]chroma.Token
	widths        [][]float32
	shaped        map[int]string
	size          float32
	mode          text.Mode
	generation    *text.Generation
	width, gutter float32
}

// Init binds the codeview at its final address.
func (w *Codeview) Init() {
	if w.Widget() != nil {
		return
	}

	w.copyButton.String = "Copy"
	w.copyButton.Flat = true
	w.copyButton.OnClick = w.Copy
	rasm.InitBase(w)

	w.caption.Decorate()
	w.syncSource()
}

// ChildCount includes the copy button and the code caption.
func (*Codeview) ChildCount() int {
	return 2
}

// Child returns the copy button or the reusable caption.
func (w *Codeview) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.copyButton
	case 1:
		return &w.caption
	}

	return nil
}

// WidgetInfo enables wheel input over the listing.
func (*Codeview) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "codeview", Flags: rasm.ClsInteractive}
}

// SetScroll sets the vertical offset in pixels.
func (w *Codeview) SetScroll(px int) {
	w.Scroll = px
	w.Relayout()
	w.Invalidate()
}

// SetScrollX sets the horizontal offset in pixels.
func (w *Codeview) SetScrollX(px int) {
	w.ScrollX = px
	w.Relayout()
	w.Invalidate()
}

// Copy writes the original source, including tabs and line endings, to the attached clipboard.
func (w *Codeview) Copy() {
	if ctx := w.Ctx(); ctx != nil {
		ctx.Clipboard.Set(w.Source)
	}
}

// SetSource resets both scroll offsets when the source changes.
func (w *Codeview) SetSource(source string) {
	w.Source = source
	if source != w.tokenSource {
		w.Scroll, w.ScrollX = 0, 0
	}

	if w.syncSource() {
		w.Relayout()
		w.Invalidate()
	}
}

// LayoutWidget reserves a toolbar and up to MaxLines rows.
func (w *Codeview) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		w.arrange(rd)

		return 0, 0
	}

	w.measureLines(rd)

	limit := w.MaxLines
	if limit <= 0 {
		limit = 12
	}

	rows := max(1, min(limit, len(w.lines)))

	return max(6*rd.LayoutUnit(), w.width+w.gutter+rd.LayoutPad()), rd.LayoutUnit() + float32(rows)*rd.LineHeight()
}

// Wheel scrolls vertically, or horizontally with Shift, passing edge events to the parent.
func (w *Codeview) Wheel(e *input.Event) int {
	rd := rasm.RendererOf(w)
	w.measureLines(rd)
	w.clamp(rd)

	delta := 3 * e.Delta * int(rd.LineHeight())

	if e.WheelY != 0 {
		delta = scalar.IRound(e.WheelY)
	}

	x, y := w.ScrollX, w.Scroll
	if e.Shift() {
		w.ScrollX -= delta
	} else {
		w.Scroll -= delta
	}

	w.clamp(rd)

	if x == w.ScrollX && y == w.Scroll {
		return 0
	}

	w.Invalidate()

	return 1
}

// DrawTree clips the visible source rows independently of the toolbar and gutter.
func (w *Codeview) DrawTree(rd *rasm.Renderer) {
	width := w.W
	if child := w.ChildBase(0); child != nil && child.Parent() == &w.Base {
		width -= child.W
		defer rasm.DrawTree(child, rd)
	}

	w.measureLines(rd)
	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), rd.Theme.HeaderBg)

	w.caption.Bold = true
	w.caption.Paint(
		rd,
		rasm.Pixels(w.X, w.Y, width, rd.Unit()),
		w.Language,
		rd.Theme.Text,
		rasm.AlignLeft,
		rd.Pad(),
	)

	w.caption.Bold = false

	y := w.Y + rd.Unit()
	if w.H <= rd.Unit() || w.W <= 0 {
		return
	}

	style := styles.Get("dracula")
	bg := style.Get(chroma.Background).Background
	rd.Fill(float32(w.X), float32(y), float32(w.W), float32(w.H-rd.Unit()), rgb(bg))
	rd.ClipPush(w.X, y, w.W, w.H-rd.Unit())

	lh := int(rd.LineHeight())
	first := max(0, (rd.Clip.Min.Y-y+w.Scroll)/lh)
	end := min(len(w.lines), (rd.Clip.Max.Y-y+w.Scroll+lh-1)/lh)

	if w.LineNumbers {
		color := rgb(style.Get(chroma.Comment).Colour)

		for i := first; i < end; i++ {
			base := rd.TextBaseline(rasm.Pixels(w.X, y+i*lh-w.Scroll, w.W, lh))
			s := strconv.Itoa(i + 1)
			x := w.LayoutRect.Xmin + w.gutter - rd.LayoutPad() - monoWidth(rd, s)
			w.caption.PaintAt(rd, x, base, s, color, true)
		}
	}

	gutter := scalar.IRound(w.LayoutRect.Xmin+w.gutter) - w.X
	if w.W > gutter {
		rd.ClipPush(w.X+gutter, y, w.W-gutter, w.H-rd.Unit())

		for i := first; i < end; i++ {
			w.drawLine(rd, style, i, rd.TextBaseline(rasm.Pixels(w.X, y+i*lh-w.Scroll, w.W, lh)))
		}

		rd.ClipPop()
	}

	rd.ClipPop()
}

// arrange anchors the copy button and clamps offsets after resizing.
func (w *Codeview) arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.measureLines(rd)

	if child := w.ChildBase(0); child != nil && child.Parent() == &w.Base {
		r := w.LayoutRect
		width := min(rasm.NaturalW(child, rd), max(0, r.W()))
		rasm.Arrange(child, r.Xmax-width, r.Ymin, width, min(r.H(), rd.LayoutUnit()), rd)
	}

	w.clamp(rd)
}

func (w *Codeview) drawLine(rd *rasm.Renderer, style *chroma.Style, i int, base float32) {
	x := w.LayoutRect.Xmin + w.gutter - float32(w.ScrollX)
	if run, ok := w.shaped[i]; ok {
		layout := rd.TextResources().Layout("monospace", int(rd.TextMode()), rd.FontSize(), run)
		start := 0

		for _, tok := range w.lines[i] {
			end := start + len(tok.Value)
			for l, r := range layout.Selection(start, end) {
				left, right := scalar.IRound(x+l), scalar.IRound(x+r)
				if right <= rd.Clip.Min.X || left >= rd.Clip.Max.X {
					continue
				}

				rd.ClipPush(left, rd.Clip.Min.Y, right-left, rd.Clip.Dy())
				w.caption.PaintAt(rd, x, base, run, rgb(style.Get(tok.Type).Colour), true)
				rd.ClipPop()
			}

			start = end
		}

		return
	}

	for j, tok := range w.lines[i] {
		if x >= float32(rd.Clip.Max.X) {
			break
		}

		next := x + w.widths[i][j]
		if next > float32(rd.Clip.Min.X) {
			color := rgb(style.Get(tok.Type).Colour)
			w.caption.PaintAt(rd, x, base, tok.Value, color, true)
		}

		x = next
	}
}

func (w *Codeview) clamp(rd *rasm.Renderer) {
	height := len(w.lines)*int(rd.LineHeight()) + rd.Unit()

	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, height-w.H))
	w.ScrollX = scalar.Clamp(w.ScrollX, 0, max(0, scalar.IRound(w.width+w.gutter+rd.LayoutPad()-w.LayoutRect.W())))
}

func (w *Codeview) syncSource() bool {
	if w.lines != nil && w.tokenSource == w.Source && w.tokenLanguage == w.Language {
		return false
	}

	w.tokenSource, w.tokenLanguage = w.Source, w.Language
	w.size = 0

	normalized := strings.ReplaceAll(strings.ReplaceAll(w.Source, "\r\n", "\n"), "\t", "    ")
	tokens := highlight(w.Language, normalized)

	if len(tokens) == 0 {
		tokens = []chroma.Token{{Type: chroma.Text, Value: normalized}}
	}

	w.lines = chroma.SplitTokensIntoLines(tokens)
	w.shaped = nil

	for i, line := range w.lines {
		last := &line[len(line)-1]

		last.Value = strings.TrimSuffix(last.Value, "\n")

		if len(line) > 1 && needsContext(line) {
			if w.shaped == nil {
				w.shaped = make(map[int]string)
			}

			var b strings.Builder

			for _, tok := range line {
				b.WriteString(tok.Value)
			}

			w.shaped[i] = b.String()
		}
	}

	return true
}

func (w *Codeview) measureLines(rd *rasm.Renderer) {
	w.syncSource()

	w.gutter = rd.LayoutPad()
	if w.LineNumbers {
		w.gutter += rd.LayoutPad() + monoWidth(rd, strconv.Itoa(len(w.lines)))
	}

	mode, gen := rd.TextMode(), rd.TextResources().TextGeneration()
	if w.size == rd.FontSize() && w.mode == mode && w.generation == gen {
		return
	}

	w.mode, w.generation = mode, gen
	w.size = rd.FontSize()
	w.width = 0

	w.widths = make([][]float32, len(w.lines))
	for i, line := range w.lines {
		if run, ok := w.shaped[i]; ok {
			w.width = max(w.width, monoWidth(rd, run))

			continue
		}

		var width float32

		w.widths[i] = make([]float32, len(line))
		for j, tok := range line {
			advance := monoWidth(rd, tok.Value)

			w.widths[i][j] = advance

			width += advance
		}

		w.width = max(w.width, width)
	}
}

func highlight(language, source string) (tokens []chroma.Token) {
	if language == "" {
		return nil
	}

	// Some Chroma lexers panic on incomplete input.
	defer func() {
		if recover() != nil {
			tokens = nil
		}
	}()

	lexer := lexers.Get(language)
	if lexer == nil {
		return nil
	}

	tokens, err := chroma.Tokenise(chroma.Coalesce(lexer), nil, source)
	if err != nil {
		return nil
	}

	return tokens
}

func needsContext(line []chroma.Token) bool {
	for _, tok := range line {
		if strings.IndexFunc(tok.Value, func(r rune) bool { return r >= 128 }) >= 0 {
			return true
		}
	}

	return false
}

func monoWidth(rd *rasm.Renderer, s string) float32 {
	return static.FontWidth(rd, "monospace", 0, rd.FontSize(), s)
}

func rgb(c chroma.Colour) [4]uint8 {
	return [4]uint8{c.Red(), c.Green(), c.Blue(), 255}
}
