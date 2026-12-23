// SPDX-License-Identifier: GPL-3.0-or-later

// Package codeview displays scrollable, syntax-highlighted source with a copy button.
package codeview

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
)

// Codeview keeps the toolbar and optional line numbers fixed during horizontal scrolling.
type Codeview struct {
	rasm.Base
	rasm.VerticalScroll
	rasm.HorizontalScroll
	source, language string
	numbers          bool
	maxLines         int
	lines            [][]chroma.Token
	widths           [][]float32
	size             float32
	mode             gpu.TextMode
	generation       *gpu.TextGeneration
	width, gutter    int
}

// New highlights source using the language in o.
func New(source string, o Opt) *Codeview {
	w := &Codeview{language: o.Language, numbers: o.LineNumbers, maxLines: o.MaxLines}
	rasm.InitBase(w, &w.VerticalScroll, &w.HorizontalScroll)
	o.Apply(w)

	if w.maxLines <= 0 {
		w.maxLines = 12
	}

	w.Add(button.New("Copy", button.Opt{Flat: true, OnClick: w.Copy}))
	w.SetSource(source)

	return w
}

// WidgetInfo enables wheel input over the listing.
func (*Codeview) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "codeview", Flags: rasm.ClsInteractive}
}

// Copy writes the original source, including tabs and line endings, to the attached clipboard.
func (w *Codeview) Copy() {
	if ctx := w.Ctx(); ctx != nil {
		ctx.ClipboardSet(w.source)
	}
}

// SetSource highlights new source and returns to its first line.
func (w *Codeview) SetSource(source string) {
	if w.source == source && w.lines != nil {
		return
	}

	w.source = source
	w.Scroll, w.ScrollX = 0, 0
	w.size = 0

	text := strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\t", "    ")
	tokens := highlight(w.language, text)

	if len(tokens) == 0 {
		tokens = []chroma.Token{{Type: chroma.Text, Value: text}}
	}

	w.lines = chroma.SplitTokensIntoLines(tokens)
	for _, line := range w.lines {
		last := &line[len(line)-1]

		last.Value = strings.TrimSuffix(last.Value, "\n")
	}

	w.Relayout()
	w.Invalidate()
}

// Measure reserves a toolbar and up to MaxLines rows.
func (w *Codeview) Measure(rd *rasm.Renderer) (int, int) {
	w.measureLines(rd)

	rows := max(1, min(w.maxLines, len(w.lines)))

	return max(6*rd.Unit(), w.width+w.gutter+rd.Pad()), rd.Unit() + rows*int(rd.LineHeight())
}

// Arrange anchors the copy button and clamps offsets after resizing.
func (w *Codeview) Arrange(rd *rasm.Renderer) {
	w.measureLines(rd)

	width := min(rasm.NaturalW(w.Kids[0], rd), max(0, w.W))
	rasm.Arrange(w.Kids[0], w.X+w.W-width, w.Y, width, min(w.H, rd.Unit()), rd)
	w.clamp(rd)
}

// Wheel scrolls vertically, or horizontally with Shift, passing edge events to the parent.
func (w *Codeview) Wheel(e *rasm.InputEvent) int {
	rd := rasm.RendererOf(w)
	delta := 3 * e.Delta * int(rd.LineHeight())

	if e.WheelY != 0 {
		delta = core.IRound(e.WheelY)
	}

	x, y := w.ScrollX, w.Scroll
	if rasm.EvShift(e) {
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

// Draw clips the visible source rows independently of the toolbar and gutter.
func (w *Codeview) Draw(rd *rasm.Renderer) {
	w.measureLines(rd)
	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), rd.Theme.HeaderBg)
	rd.TextIn(rasm.R(w.X, w.Y, w.W-w.Kids[0].W, rd.Unit()), w.language, rd.Theme.Text, rasm.AlignLeft, true)

	y := w.Y + rd.Unit()
	if w.H <= rd.Unit() || w.W <= 0 {
		return
	}

	style := styles.Get("dracula")
	bg := style.Get(chroma.Background).Background
	rd.Fill(float32(w.X), float32(y), float32(w.W), float32(w.H-rd.Unit()), rgb(bg))
	rd.ClipPush(w.X, y, w.W, w.H-rd.Unit())

	lh := int(rd.LineHeight())
	first := max(0, (rd.Clip[1]-y+w.Scroll)/lh)
	end := min(len(w.lines), (rd.Clip[3]-y+w.Scroll+lh-1)/lh)
	rd.R.SetFont("monospace", int(rd.TextMode()))

	if w.numbers {
		color := rasm.RGBA(rgb(style.Get(chroma.Comment).Colour))

		for i := first; i < end; i++ {
			base := rd.TextBaseline(rasm.R(w.X, y+i*lh-w.Scroll, w.W, lh))
			s := strconv.Itoa(i + 1)
			x := float32(w.X+w.gutter-rd.Pad()) - monoWidth(rd, s)
			rd.R.DrawText(x, base, s, rd.FontSize(), color)
		}
	}

	if w.W > w.gutter {
		rd.ClipPush(w.X+w.gutter, y, w.W-w.gutter, w.H-rd.Unit())

		for i := first; i < end; i++ {
			w.drawLine(rd, style, i, rd.TextBaseline(rasm.R(w.X, y+i*lh-w.Scroll, w.W, lh)))
		}

		rd.ClipPop()
	}

	rd.ClipPop()
}

func (w *Codeview) drawLine(rd *rasm.Renderer, style *chroma.Style, i int, base float32) {
	x := float32(w.X + w.gutter - w.ScrollX)
	for j, tok := range w.lines[i] {
		if x >= float32(rd.Clip[2]) {
			break
		}

		next := x + w.widths[i][j]
		if next > float32(rd.Clip[0]) {
			color := rgb(style.Get(tok.Type).Colour)
			rd.R.DrawText(x, base, tok.Value, rd.FontSize(), rasm.RGBA(color))
		}

		x = next
	}
}

func (w *Codeview) clamp(rd *rasm.Renderer) {
	height := len(w.lines)*int(rd.LineHeight()) + rd.Unit()

	w.Scroll = core.ClampI(w.Scroll, 0, max(0, height-w.H))
	w.ScrollX = core.ClampI(w.ScrollX, 0, max(0, w.width+w.gutter+rd.Pad()-w.W))
}

func (w *Codeview) measureLines(rd *rasm.Renderer) {
	mode, gen := rd.TextMode(), rd.TextResources().TextGeneration()
	if w.size == rd.FontSize() && w.mode == mode && w.generation == gen {
		return
	}

	w.mode, w.generation = mode, gen
	w.size = rd.FontSize()
	w.width = 0
	w.gutter = rd.Pad()

	if w.numbers {
		w.gutter += rd.Pad() + core.IRound(monoWidth(rd, strconv.Itoa(len(w.lines))))
	}

	w.widths = make([][]float32, len(w.lines))
	for i, line := range w.lines {
		var width float32

		w.widths[i] = make([]float32, len(line))
		for j, tok := range line {
			advance := monoWidth(rd, tok.Value)

			w.widths[i][j] = advance

			width += advance
		}

		w.width = max(w.width, core.IRound(width))
	}
}

func highlight(language, text string) (tokens []chroma.Token) {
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

	tokens, err := chroma.Tokenise(chroma.Coalesce(lexer), nil, text)
	if err != nil {
		return nil
	}

	return tokens
}

func monoWidth(rd *rasm.Renderer, s string) float32 {
	if width, ok := rd.TextResources().MeasureText("monospace", int(rd.TextMode()), rd.FontSize(), s); ok {
		return width
	}

	return float32(utf8.RuneCountInString(s)) * rd.FontSize() * 0.6
}

func rgb(c chroma.Colour) [4]uint8 {
	return [4]uint8{c.Red(), c.Green(), c.Blue(), 255}
}
