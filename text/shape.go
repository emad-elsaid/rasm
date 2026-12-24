// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"bytes"
	"slices"
	"unicode"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/segmenter"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type position struct {
	offset  fixed.Point26_6
	cluster int
	id      sfnt.GlyphIndex
	level   bidi.Level
}

type shapedRun struct {
	shaping.Output
	level bidi.Level
}

type shapeFont struct {
	face   *font.Face
	bitmap bool
	color  bool
}

type paragraph struct {
	slot   *fontSlot
	script *runScript
	faces  map[*font.Face]*fontFace
	arabic *fontFace
}

func needsShape(rs []rune, flags int) bool {
	if flags&FontRTL != 0 && len(rs) > 0 {
		return true
	}

	for i, r := range rs {
		if r == 0xfe0f && i > 0 && rs[i-1] >= 0x80 {
			return true
		}

		if r == 0xfe0e || r == 0xfe0f || r == 0x200c || r == 0x200d {
			continue
		}

		if r >= 0x300 && (r < 0x2010 || r >= 0x202a) {
			return true
		}
	}

	return false
}

func shapingFace(f *fontFace) *font.Face {
	if f.shape.face != nil {
		return f.shape.face
	}

	loaders, err := opentype.NewLoaders(bytes.NewReader(f.data))
	if err != nil || f.index >= len(loaders) {
		return nil
	}

	parsed, err := font.NewFont(loaders[f.index])
	if err != nil {
		return nil
	}

	f.shape.face = font.NewFace(parsed)
	f.shape.bitmap = len(parsed.BitmapSizes()) > 0

	return f.shape.face
}

func pickFace(p *paragraph, r rune) *fontFace {
	s := p.slot
	arabicMark := r >= 0x064b && r <= 0x065f || r == 0x0670

	if (unicode.Is(unicode.Arabic, r) || arabicMark) && !hasGlyph(s.primary, r) {
		for _, f := range s.fallbacks {
			if hasGlyph(f, r) {
				return f
			}
		}

		if p.arabic == nil {
			src := &fontSource{reg: s.owner.arabicFont()}

			p.arabic = s.owner.sourceFace(src, s.px, s.flags&(FontBold|FontItalic))
		}

		if p.arabic != nil && hasGlyph(p.arabic, r) {
			return p.arabic
		}
	}

	return s.pick(r, p.script, false)
}

func (p *paragraph) ResolveFace(_ rune) *font.Face {
	return shapingFace(p.slot.primary)
}

func (p *paragraph) clusterFace(rs []rune) *font.Face {
	r := rs[0]
	emoji := r >= 0x1f1e6 && r <= 0x1faff || slices.Contains(rs, rune(0xfe0f)) || slices.Contains(rs, rune(0x20e3))

	var f *fontFace

	if emoji && !slices.Contains(rs, rune(0xfe0e)) {
		f = p.slot.pick(r, p.script, true)
	} else {
		f = pickFace(p, r)
	}

	if len(rs) > 1 && !coversCluster(f, rs) {
		f = p.fallbackCluster(f, rs)
	}

	face := shapingFace(f)
	if face == nil {
		return shapingFace(p.slot.primary)
	}

	p.faces[face] = f

	return face
}

func (p *paragraph) fallbackCluster(f *fontFace, rs []rune) *fontFace {
	for _, candidate := range p.slot.fallbacks {
		if candidate != f && coversCluster(candidate, rs) {
			return candidate
		}
	}

	for _, r := range rs[1:] {
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Variation_Selector, r) {
			continue
		}

		if candidate := pickFace(p, r); candidate != f && coversCluster(candidate, rs) {
			return candidate
		}
	}

	return f
}

func coversCluster(f *fontFace, rs []rune) bool {
	face := shapingFace(f)
	if face == nil {
		return false
	}

	for i, r := range rs {
		switch {
		case r == 0xfe0e || r == 0xfe0f || unicode.Is(unicode.Cf, r):
			continue
		case i > 0 && unicode.Is(unicode.Variation_Selector, r):
			if _, ok := face.VariationGlyph(rs[i-1], r); !ok {
				return false
			}
		default:
			if _, ok := face.NominalGlyph(r); !ok {
				return false
			}
		}
	}

	return true
}

func (p *paragraph) splitFaces(parts []shaping.Input, faces []*font.Face) []shaping.Input {
	var out []shaping.Input

	for _, part := range parts {
		if part.Script == language.Han {
			switch runHanGroup(p.script) {
			case fallbackKana:
				part.Language = "ja"
			case fallbackHangul:
				part.Language = "ko"
			default:
				part.Language = "zh-hans"
			}
		}

		end := part.RunEnd
		for i := part.RunStart; i < end; {
			part.RunStart = i
			part.Face = faces[i]
			i++

			for i < end && faces[i] == part.Face {
				i++
			}

			part.RunEnd = i
			out = append(out, part)
		}
	}

	return out
}

func visualRuns(rs []rune, flags int) []bidi.Run {
	dir := bidi.Neutral
	if flags&FontRTL != 0 {
		dir = bidi.RightToLeft
	} else if flags&FontLTR != 0 {
		dir = bidi.LeftToRight
	}

	var para bidi.Paragraph

	order := para.Segment(rs, dir)
	runs := make([]bidi.Run, order.NumRuns())

	for i := range runs {
		runs[i] = order.Run(i)
	}

	reorder(runs)

	return runs
}

func reorder(runs []bidi.Run) {
	var highest bidi.Level

	for _, run := range runs {
		highest = max(highest, run.Level)
	}

	for level := highest; level > 0; level-- {
		for i := 0; i < len(runs); {
			if runs[i].Level < level {
				i++

				continue
			}

			start := i
			for i < len(runs) && runs[i].Level >= level {
				i++
			}

			slices.Reverse(runs[start:i])
		}
	}
}

func (p *paragraph) shape(rs []rune, order []bidi.Run) []shapedRun {
	var (
		seg    shaping.Segmenter
		shaper shaping.HarfbuzzShaper
		out    []shapedRun
	)

	var clusters segmenter.Segmenter

	clusters.Init(rs)

	faces := make([]*font.Face, len(rs))

	for it := clusters.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		f := p.clusterFace(g.Text)

		for i := range g.Text {
			faces[g.Offset+i] = f
		}
	}

	for _, run := range order {
		in := shaping.Input{Text: rs, RunStart: run.Start, RunEnd: run.End, Size: fixed.I(p.slot.px)}
		if !run.IsLeftToRight() {
			in.Direction = di.DirectionRTL
		}

		parts := p.splitFaces(seg.Split(in, p), faces)
		if !run.IsLeftToRight() {
			slices.Reverse(parts)
		}

		for _, part := range parts {
			part.Direction = in.Direction
			out = append(out, shapedRun{shaper.ShapeNoExtents(part), run.Level})
		}
	}

	return out
}

func shapeRun(s *fontSlot, rs []rune, record bool) ([]runGlyph, float32, bool) {
	return shapeRange(s, rs, visualRuns(rs, s.flags), 0, record)
}

func shapeRange(s *fontSlot, rs []rune, order []bidi.Run, offset int, record bool) ([]runGlyph, float32, bool) {
	s.owner.shapeMu.Lock()
	defer s.owner.shapeMu.Unlock()

	primary := shapingFace(s.primary)
	if primary == nil {
		return nil, 0, false
	}

	p := paragraph{slot: s, script: newRunScript(rs, s.flags), faces: map[*font.Face]*fontFace{primary: s.primary}}
	runs := p.shape(rs, order)

	var (
		glyphs    []runGlyph
		positions []position
	)

	if record {
		count := 0
		for _, run := range runs {
			count += len(run.Glyphs)
		}

		glyphs = make([]runGlyph, 0, count)
		positions = make([]position, count)
	}

	var pen int64

	for _, run := range runs {
		f := p.faces[run.Face]
		for _, g := range run.Glyphs {
			adv := g.Advance
			if adv > 0 {
				adv += f.emboldenStep()
			}

			if Mode(s.flags)&TextWholeAdvances != 0 {
				adv = fixed.I(adv.Round())
			}

			if record {
				pos := &positions[len(glyphs)]

				if g.GlyphID > 0xffff {
					return nil, 0, false
				}

				pos.id = sfnt.GlyphIndex(g.GlyphID)
				pos.offset = fixed.Point26_6{X: g.XOffset, Y: -g.YOffset}
				pos.cluster = g.TextIndex() - offset
				pos.level = run.level
				glyphs = append(glyphs, runGlyph{r: rs[g.TextIndex()], face: f, pen: pen, adv: adv, shape: pos})
			}

			pen += int64(adv)
		}
	}

	return glyphs, float32((pen + 32) >> 6), true
}
