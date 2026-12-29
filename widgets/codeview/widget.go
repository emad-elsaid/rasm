// SPDX-License-Identifier: GPL-3.0-or-later

// Package codeview displays scrollable, syntax-highlighted source with a copy button.
package codeview

import (
	"image/color"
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
	metrics

	caption          static.Text
	copyButton       button.Button
	Scroll, ScrollX  int
	Source, Language string
	LineNumbers      bool
	MaxLines         int // Nonpositive values use twelve rows.

	tokenSource   string
	tokenLanguage string
	lines         [][]chroma.Token
	shaped        map[int]string
}

type metrics struct {
	widths        [][]float32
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

	w.caption.Meta.SetDecorative()

	w.caption.Bold = true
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

// Metadata enables wheel input over the listing.
func (*Codeview) Metadata() rasm.Metadata {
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

// Layout reserves a toolbar and up to MaxLines rows.
func (w *Codeview) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	m := w.measureLines(rd)
	limit := w.MaxLines

	if limit <= 0 {
		limit = 12
	}

	rows := max(1, min(limit, len(w.lines)))

	width = max(6*rd.LayoutUnit(), m.width+m.gutter+rd.LayoutPad())
	height = rd.LayoutUnit() + float32(rows)*rd.LineHeight()

	cw, ch := c.Clamp(width, height)
	buttonW := min(rasm.Layout(&w.copyButton, rd, rasm.Loose(0)).PreferredWidth, cw)
	rd.Place(rasm.Layout(&w.copyButton, rd, rasm.Tight(buttonW, min(ch, rd.LayoutUnit()))), cw-buttonW, 0)

	return width, height
}

// InvalidateContent tokenizes changes to the source or language on redraw.
func (w *Codeview) InvalidateContent() {
	w.syncSource()
}

// Placed refreshes the line index and clamps offsets after resizing.
func (w *Codeview) Placed(rd *rasm.Renderer) {
	w.metrics = w.measureLines(rd)
	w.clamp(rd)
}

// Wheel scrolls vertically, or horizontally with Shift, passing edge events to the parent.
func (w *Codeview) Wheel(e *input.Event) int {
	rd := rasm.RendererOf(w)

	w.metrics = w.measureLines(rd)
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
	defer rasm.DrawTree(&w.copyButton, rd)

	rd.Fill(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H), rd.Theme.HeaderBg)

	w.caption.Paint(
		rd,
		rasm.Pixels(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W-w.copyButton.Box().W, rd.Unit()),
		w.Language,
		rd.Theme.Text,
		rasm.AlignLeft,
		rd.Pad(),
	)

	y := rd.Bounds.Y + rd.Unit()
	if rd.Bounds.H <= rd.Unit() || rd.Bounds.W <= 0 {
		return
	}

	style := styles.Get("dracula")
	bg := style.Get(chroma.Background).Background
	rd.Fill(float32(rd.Bounds.X), float32(y), float32(rd.Bounds.W), float32(rd.Bounds.H-rd.Unit()), rgb(bg))
	rd.ClipPush(rd.Bounds.X, y, rd.Bounds.W, rd.Bounds.H-rd.Unit())

	lh := int(rd.LineHeight())
	first := max(0, (rd.Clip.Min.Y-y+w.Scroll)/lh)
	end := min(len(w.lines), (rd.Clip.Max.Y-y+w.Scroll+lh-1)/lh)

	if w.LineNumbers {
		ink := rgb(style.Get(chroma.Comment).Colour)

		for i := first; i < end; i++ {
			base := rd.TextBaseline(rasm.Pixels(rd.Bounds.X, y+i*lh-w.Scroll, rd.Bounds.W, lh))
			s := strconv.Itoa(i + 1)
			x := rd.Bounds.LayoutRect.Xmin + w.gutter - rd.LayoutPad() - monoWidth(rd, s)
			w.caption.PaintAt(rd, x, base, s, ink, true)
		}
	}

	gutter := scalar.IRound(rd.Bounds.LayoutRect.Xmin+w.gutter) - rd.Bounds.X
	if rd.Bounds.W > gutter {
		rd.ClipPush(rd.Bounds.X+gutter, y, rd.Bounds.W-gutter, rd.Bounds.H-rd.Unit())

		for i := first; i < end; i++ {
			w.drawLine(rd, style, i, rd.TextBaseline(rasm.Pixels(rd.Bounds.X, y+i*lh-w.Scroll, rd.Bounds.W, lh)))
		}

		rd.ClipPop()
	}

	rd.ClipPop()
}

func (w *Codeview) drawLine(rd *rasm.Renderer, style *chroma.Style, i int, base float32) {
	x := rd.Bounds.LayoutRect.Xmin + w.gutter - float32(w.ScrollX)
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
			ink := rgb(style.Get(tok.Type).Colour)
			w.caption.PaintAt(rd, x, base, tok.Value, ink, true)
		}

		x = next
	}
}

func (w *Codeview) clamp(rd *rasm.Renderer) {
	height := len(w.lines)*int(rd.LineHeight()) + rd.Unit()

	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, height-w.Box().H))
	w.ScrollX = scalar.Clamp(
		w.ScrollX,
		0,
		max(0, scalar.IRound(w.width+w.gutter+rd.LayoutPad()-w.Box().LayoutRect.W())),
	)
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

func (w *Codeview) measureLines(rd *rasm.Renderer) metrics {
	m := w.metrics

	m.gutter = rd.LayoutPad()
	if w.LineNumbers {
		m.gutter += rd.LayoutPad() + monoWidth(rd, strconv.Itoa(len(w.lines)))
	}

	mode, gen := rd.TextMode(), rd.TextResources().TextGeneration()
	if m.size == rd.FontSize() && m.mode == mode && m.generation == gen {
		return m
	}

	m.mode, m.generation = mode, gen
	m.size = rd.FontSize()
	m.width = 0

	m.widths = make([][]float32, len(w.lines))
	for i, line := range w.lines {
		if run, ok := w.shaped[i]; ok {
			m.width = max(m.width, monoWidth(rd, run))

			continue
		}

		var width float32

		m.widths[i] = make([]float32, len(line))
		for j, tok := range line {
			advance := monoWidth(rd, tok.Value)

			m.widths[i][j] = advance

			width += advance
		}

		m.width = max(m.width, width)
	}

	return m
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

func rgb(c chroma.Colour) color.NRGBA {
	return color.NRGBA{c.Red(), c.Green(), c.Blue(), 255}
}
