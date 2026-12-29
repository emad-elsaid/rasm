// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// LayoutEpoch identifies a measurement pass across independent contexts.
type LayoutEpoch byte

type layoutRecord struct {
	Bounds

	shown                    image.Rectangle
	layoutGen                *LayoutEpoch
	arrange, translatable    bool
	damageReady, reuseDamage bool
	selected                 LayoutResult
	cache                    []layoutCache
}

type layoutCache struct {
	request  Constraints
	epoch    *LayoutEpoch
	revision uint64
	result   LayoutResult
}

type placement struct {
	result  LayoutResult
	x, y    float32
	omitted bool
}

// Layout evaluates one set of constraints without changing the widget or its selected bounds.
func Layout(widget Widget, rd *Renderer, c Constraints) LayoutResult {
	if rd.Ctx != nil && rd.Ctx.closed {
		return LayoutResult{}
	}

	n := widget.BaseWidget()
	if n.freed {
		return LayoutResult{}
	}

	font := n.fontScale(rd)
	epoch := rd.LayoutEpoch()
	g := n.current
	cache := g.entry(c)
	valid := cache.epoch == epoch && cache.revision == n.layoutRevision && cache.request == c

	if valid && cache.result.scale == rd.ViewScale && cache.result.font == font {
		return cache.result
	}

	revision := n.layoutRevision
	result := rd.evaluate(n, c, font, cache.result.children)

	if revision != n.layoutRevision || result.node == nil {
		return result
	}

	if c.MinWidth != c.MaxWidth && n.ChildCount() > 0 {
		fixed := c

		fixed.MinWidth, fixed.MaxWidth = result.W, result.W

		chosen := Layout(n, rd, fixed)

		result.H, result.children = chosen.H, chosen.children
	}

	*cache = layoutCache{c, epoch, revision, result}

	return result
}

func (g *layoutRecord) entry(c Constraints) *layoutCache {
	slot := 0

	switch {
	case c.MinWidth != c.MaxWidth && c.MaxWidth == Unbounded:
		slot = 3
	case c.MinWidth != c.MaxWidth:
		slot = 2
	case c.MinHeight != c.MaxHeight:
		slot = 1
	}

	if slot >= len(g.cache) {
		g.cache = append(g.cache, make([]layoutCache, slot+1-len(g.cache))...)
	}

	return &g.cache[slot]
}

// AllowScrollTranslation opts in when scrolling only translates descendants.
func AllowScrollTranslation(w Widget) {
	n := w.BaseWidget()
	if n.widget == w {
		n.geometry().translatable = true
	}
}

func samePlacements(previous, next []placement) bool {
	if len(previous) != len(next) {
		return false
	}

	for i := range previous {
		a, b := &previous[i], &next[i]
		if a.x != b.x || a.y != b.y || a.omitted != b.omitted || !sameLayout(&a.result, &b.result) {
			return false
		}
	}

	return true
}
