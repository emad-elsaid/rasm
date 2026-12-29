// SPDX-License-Identifier: GPL-3.0-or-later

// Package markdown renders CommonMark blocks, pipe tables and links as native widgets.
package markdown

import (
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Markdown arranges selectable paragraphs, table cells and code listings at the available width.
type Markdown struct {
	rasm.Base

	Source       string
	OnLink       func(string) // Receives the destination without opening it.
	LineNumbers  bool
	MaxCodeLines int // Zero uses codeview's default height limit.

	children       rasm.ChildList
	rows           []row
	parsed         string
	replacing      bool
	appliedNumbers bool
	appliedLimit   int
}

type row struct {
	first, count  int
	indent        int
	table, header bool
}

// Init binds the markdown at its final address.
func (w *Markdown) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, &w.children)
	w.InvalidateContent()
}

// WidgetInfo identifies the document container.
func (*Markdown) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "markdown"}
}

// SetSource replaces the document and releases its previous child widgets.
func (w *Markdown) SetSource(source string) {
	w.Source = source
	if w.parsed != source {
		w.Redraw()
	}
}

// InvalidateContent applies source and code option changes on redraw.
func (w *Markdown) InvalidateContent() {
	if w.replacing {
		return
	}

	if w.Source != w.parsed {
		w.rebuild()
	} else {
		w.updateCode()
	}

	w.appliedNumbers, w.appliedLimit = w.LineNumbers, w.MaxCodeLines
}

// Layout sizes each table row to its tallest wrapped cell.
func (w *Markdown) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	available := limits.MaxWidth

	if ctx := w.Ctx(); available <= 0 && ctx != nil {
		available = float32(ctx.WinW)
	}

	if !rd.Probing() && limits.MinWidth != limits.MaxWidth {
		natural, _ := rasm.NaturalAtWidth(w, rd, available)

		available, _ = limits.Clamp(natural, 0)
	} else if available == rasm.Unbounded {
		available, _ = w.layoutRows(rd, 0)
	}

	width, height = w.layoutRows(rd, available)
	if !rd.Probing() {
		width = available
	}

	return width, height
}

// Draw shades table headers and separates rows.
func (w *Markdown) Draw(rd *rasm.Renderer) {
	for _, r := range w.rows {
		if !r.table {
			continue
		}

		cell := w.ChildBase(r.first)
		if cell.Parent() != &w.Base {
			continue
		}

		first := cell.LayoutRect
		x, y := first.Xmin-rd.LayoutPad(), first.Ymin-rd.LayoutPad()
		width, height := w.LayoutRect.Xmax-x, first.H()+2*rd.LayoutPad()

		if r.header {
			rd.FillF(x, y, width, height, colors.RGBAAlpha(rd.Theme.Text, 0.08))
		}

		rd.FillF(x, y+height-1, width, 1, colors.RGBAAlpha(rd.Theme.Text, 0.2))
	}
}

func (w *Markdown) layoutRows(rd *rasm.Renderer, width float32) (naturalWidth, naturalHeight float32) {
	var height, natural float32

	for i, r := range w.rows {
		if i > 0 && (!r.table || r.header) {
			height += rd.LayoutPad()
		}

		left := float32(r.indent) * rd.LayoutUnit()

		var pad float32

		if r.table {
			pad = rd.LayoutPad()
		}

		col := max(1, (width-left)/float32(r.count)-2*pad)
		if width <= 0 {
			col = 0
		}

		var cw, ch float32

		for j := range r.count {
			cell := w.Child(r.first + j)
			if cell.BaseWidget().Parent() != &w.Base {
				continue
			}

			x, y := rasm.NaturalAtWidth(cell, rd, col)

			cw, ch = max(cw, x), max(ch, y)
		}

		natural = max(natural, left+(cw+2*pad)*float32(r.count))
		if !rd.Probing() && width > 0 {
			x := left + pad

			for j := range r.count {
				if cell := w.ChildBase(r.first + j); cell.Parent() == &w.Base {
					rasm.Layout(cell, rd, rasm.Tight(col, ch))
					rd.Position(cell, x, height+pad)
				}

				x += col + 2*pad
			}
		}

		height += ch + 2*pad
	}

	return natural, height
}

func (w *Markdown) rebuild() {
	w.replacing = true
	w.rows = w.rows[:0]

	for i := w.ChildCount() - 1; i >= 0; i-- {
		child := w.ChildBase(i)
		if w.children.Remove(child) {
			child.Free()
		}
	}

	w.replacing = false
	w.parsed = w.Source

	data := []byte(w.Source)
	parser := goldmark.New(goldmark.WithExtensions(extension.Table, extension.Linkify, extension.TaskList)).Parser()
	root := parser.Parse(text.NewReader(data))
	w.blocks(root, data, 0, "")
}

func (w *Markdown) updateCode() {
	numbers, limit := w.LineNumbers != w.appliedNumbers, w.MaxCodeLines != w.appliedLimit
	if !numbers && !limit {
		return
	}

	for i := range w.ChildCount() {
		code, ok := w.Child(i).(*codeview.Codeview)
		if !ok {
			continue
		}

		if numbers {
			code.LineNumbers = w.LineNumbers
		}

		if limit {
			code.MaxLines = w.MaxCodeLines
		}

		if code.Borrowed() {
			code.Redraw()
		}
	}
}

func (w *Markdown) blocks(parent ast.Node, data []byte, indent int, prefix string) {
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		switch b := n.(type) {
		case *ast.List:
			start := b.Start
			for item := b.FirstChild(); item != nil; item = item.NextSibling() {
				marker := "• "
				if b.IsOrdered() {
					marker = strconv.Itoa(start) + string(b.Marker) + " "
					start++
				}

				w.blocks(item, data, indent+1, marker)
			}
		case *ast.Blockquote:
			w.blocks(b, data, indent+1, "▎ ")
		case *ext.Table:
			w.table(b, data, indent)
		default:
			if w.children.Add(w.block(n, data, prefix)) {
				w.rows = append(w.rows, row{first: w.ChildCount() - 1, count: 1, indent: indent})
			}
		}

		prefix = ""
	}
}

func (w *Markdown) block(n ast.Node, data []byte, prefix string) rasm.Widget {
	style := richtext.Run{}

	switch b := n.(type) {
	case *ast.Heading:
		style.Bold = true
		style.Scale = 1 + float32(7-b.Level)*0.12
	case *ast.ThematicBreak:
		return &separator.Separator{Line: true}
	case *ast.FencedCodeBlock, *ast.CodeBlock:
		o := &codeview.Codeview{
			Source:      string(n.Lines().Value(data)),
			LineNumbers: w.LineNumbers,
			MaxLines:    w.MaxCodeLines,
		}
		if fence, ok := n.(*ast.FencedCodeBlock); ok {
			o.Language = string(fence.Language(data))
		}

		return o
	case *ast.HTMLBlock:
		style.Text = string(b.Lines().Value(data))
		if b.HasClosure() {
			style.Text += string(b.ClosureLine.Value(data))
		}

		return w.linkedText([]richtext.Run{style})
	}

	return w.paragraph(n, data, prefix, style)
}

func (w *Markdown) table(t *ext.Table, data []byte, indent int) {
	for n := t.FirstChild(); n != nil; n = n.NextSibling() {
		_, header := n.(*ext.TableHeader)

		r := row{first: w.ChildCount(), table: true, header: header, indent: indent}
		for cell := n.FirstChild(); cell != nil; cell = cell.NextSibling() {
			w.children.Add(w.paragraph(cell, data, "", richtext.Run{Bold: header}))
		}

		r.count = w.ChildCount() - r.first
		if r.count > 0 {
			w.rows = append(w.rows, r)
		}
	}
}

func (w *Markdown) paragraph(n ast.Node, data []byte, prefix string, style richtext.Run) *richtext.Richtext {
	var runs []richtext.Run

	if prefix != "" {
		runs = append(runs, richtext.Run{Text: prefix})
	}

	return w.linkedText(inline(runs, n, data, style))
}

func (w *Markdown) linkedText(runs []richtext.Run) *richtext.Richtext {
	p := &richtext.Richtext{Runs: runs}

	p.OnLink = func(target string) {
		if w.OnLink != nil && w.ChildIndex(&p.Base) >= 0 {
			w.OnLink(target)
		}
	}

	return p
}

func inline(runs []richtext.Run, parent ast.Node, data []byte, style richtext.Run) []richtext.Run {
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		run := style

		switch v := n.(type) {
		case *ast.Text:
			if run.Code {
				run.Text = strings.ReplaceAll(string(v.Value(data)), "\n", " ")

				break
			}

			run.Text = decode(v.Value(data))
			if v.HardLineBreak() {
				run.Text += "\n"
			} else if v.SoftLineBreak() {
				run.Text += " "
			}
		case *ast.String:
			run.Text = string(v.Value)
		case *ast.Emphasis:
			run.Italic = run.Italic || v.Level == 1
			run.Bold = run.Bold || v.Level == 2
		case *ast.Link:
			run.Link = decode(v.Destination)
		case *ast.AutoLink:
			run.Text, run.Link = string(v.Label(data)), string(v.URL(data))
			if v.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(run.Link, "mailto:") {
				run.Link = "mailto:" + run.Link
			}
		case *ast.CodeSpan:
			run.Code = true
		case *ast.RawHTML:
			run.Text = string(v.Segments.Value(data))
		case *ext.TaskCheckBox:
			run.Text = "☐ "
			if v.IsChecked {
				run.Text = "☑ "
			}
		}

		if run.Text != "" {
			runs = append(runs, run)
		} else if n.HasChildren() {
			runs = inline(runs, n, data, run)
		}
	}

	return runs
}

func decode(s []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(s))))
}
