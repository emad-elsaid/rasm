// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// oksvg keeps the local matrix and presence of fill and stroke private.
type style struct {
	matrix            rasterx.Matrix2D
	fill, stroke, cap string
}

func pathStyles(text string) []style {
	d := xml.NewDecoder(strings.NewReader(text))
	stack := []style{{matrix: rasterx.Identity, stroke: "none"}}

	var paths []style

	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			return paths
		}

		if err != nil {
			log.Fatal(err)
		}

		switch el := t.(type) {
		case xml.StartElement:
			s := stack[len(stack)-1]
			for _, attr := range el.Attr {
				s.apply(attr.Name.Local, attr.Value)
			}

			stack = append(stack, s)

			switch el.Name.Local {
			case "circle", "ellipse", "rect", "path":
				if !zeroRadius(el) {
					paths = append(paths, s)
				}
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
}

func zeroRadius(el xml.StartElement) bool {
	for _, a := range el.Attr {
		if a.Name.Local == "r" && a.Value == "0" {
			return true
		}
	}

	return false
}

func (s *style) apply(key, value string) {
	switch key {
	case "style":
		for pair := range strings.SplitSeq(value, ";") {
			k, v, _ := strings.Cut(pair, ":")
			s.apply(strings.TrimSpace(k), strings.TrimSpace(v))
		}
	case "transform":
		s.matrix = transform(s.matrix, value)
	case "fill":
		s.fill = value
	case "stroke":
		s.stroke = value
	case "stroke-linecap":
		s.cap = value
	}
}

func transform(m rasterx.Matrix2D, value string) rasterx.Matrix2D {
	op, args, _ := strings.Cut(strings.TrimSuffix(value, ")"), "(")

	p, err := oksvg.ReadFloatList(args)
	if err != nil {
		log.Fatal(err)
	}

	switch {
	case op == "matrix" && len(p) == 6:
		return m.Mult(rasterx.Matrix2D{A: p[0], B: p[1], C: p[2], D: p[3], E: p[4], F: p[5]})
	case op == "translate" && len(p) == 1:
		return m.Translate(p[0], 0)
	case op == "translate" && len(p) == 2:
		return m.Translate(p[0], p[1])
	case op == "scale" && (len(p) == 1 || len(p) == 2):
		return m.Scale(p[0], p[len(p)-1])
	default:
		panic("unsupported transform: " + value)
	}
}

func (s *style) strokeCode(p oksvg.SvgPath) string {
	if s.stroke == "none" {
		return "nil"
	}

	if s.cap != "round" || len(p.Dash) != 0 || p.LineGap != nil || p.LeadLineCap != nil {
		log.Fatal("unsupported stroke style")
	}

	ink := rasterx.ApplyOpacity(p.GetLineColor(), p.LineOpacity)

	return fmt.Sprintf("&stroke{%#v,%d,%d,%d}", ink, int32(p.LineWidth*64), int32(p.MiterLimit*64), p.LineJoin)
}

func (s *style) gradientCode(icon *oksvg.SvgIcon, p oksvg.SvgPath) string {
	if !strings.HasPrefix(s.fill, "url(") {
		return "nil"
	}

	id := strings.TrimSuffix(strings.TrimPrefix(s.fill, "url(#"), ")")
	g := icon.Grads[id]

	if g == nil || g.Units != rasterx.UserSpaceOnUse {
		log.Fatal("unsupported gradient: ", id)
	}

	return fmt.Sprintf("func() any {g := %#v; return g.GetColorFunction(%g)}", *g, p.FillOpacity)
}
