// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type frameTimes struct {
	start   time.Time
	samples [120]time.Duration
	count   int
}

type grid struct {
	rasm.Base

	cards, chart, paused bool
	start                time.Time
	elapsed              time.Duration
	times                *frameTimes
	labels               []text.Text
}

func gridPage(cards bool, times *frameTimes) *frame.Frame {
	page := surface(night)
	g := rasm.Init(&grid{cards: cards, times: times})
	title := "600 cells, new in every frame"

	if cards {
		title = "150 cards, all in motion"
	}

	place(page, label(title, 1.45, white), 22, 10, 620, 40)

	pause := action("Pause", nil)

	pause.OnClick = func() {
		g.paused = !g.paused
		if g.paused {
			pause.SetText("Resume")
		} else {
			pause.SetText("Pause")

			g.start = time.Time{}
			g.RequestFrame(0)
		}
	}

	chart := action("Frame cost", nil)

	chart.OnClick = func() {
		g.chart = !g.chart
		chart.SetEmboss(!g.chart)
		g.Invalidate()
	}

	place(page, pause, 820, 12, 105, 34)
	place(page, chart, 936, 12, 140, 34)
	place(page, g, 12, 60, 1076, 528)

	return page
}

func (t *frameTimes) phase(p rasm.Phase, begin bool) {
	if p != rasm.PhaseFrame {
		return
	}

	if begin {
		t.start = time.Now()
	} else {
		t.samples[t.count%len(t.samples)] = time.Since(t.start)
		t.count++
	}
}

func (g *grid) Init() {
	count := 600
	if g.cards {
		count = 150
	}

	g.labels = make([]text.Text, count+1)
	for i := range g.labels {
		g.labels[i].String = strconv.Itoa(i + 1)
		g.labels[i].Bold = g.cards
	}

	rasm.InitBase(g)
}

func (g *grid) ChildCount() int {
	return len(g.labels)
}

func (g *grid) Child(i int) rasm.Widget {
	if i >= 0 && i < len(g.labels) {
		return &g.labels[i]
	}

	return nil
}

func (g *grid) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	for i := range g.labels {
		rd.FillParent(&g.labels[i])
	}

	return c.Clamp(1080, 520)
}

func (g *grid) Frame() {
	if g.paused || !g.Ctx().AnimationsEnabled() {
		return
	}

	now := g.Ctx().Now()
	if g.start.IsZero() {
		g.start = now.Add(-g.elapsed)
	}

	g.elapsed = now.Sub(g.start)
	g.Invalidate()
	g.RequestFrame(16 * time.Millisecond)
}

func (g *grid) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(g.X, g.Y, g.W, g.H)
	defer rd.ClipPop()

	cols, rows := 30, 20
	if g.cards {
		cols, rows = 15, 10
	}

	w, h := float32(g.W)/float32(cols), float32(g.H)/float32(rows)
	t := g.elapsed.Seconds()

	for i := range cols * rows {
		col, row := i%cols, i/cols
		x, y := float32(g.X)+float32(col)*w, float32(g.Y)+float32(row)*h

		if g.cards {
			g.card(rd, i, x, y, w, h, t)
		} else {
			a, b := float64(col)*.32+t*1.6, float64(row)*.44+t*1.2
			v := float32(.5 + .25*(math.Sin(a+.9*math.Sin(b))+math.Cos(b+.5*math.Cos(a))))
			c := mix(rgb(panel), rgb(0x7652b8), min(v*1.7, 1))

			c = mix(c, rgb(coral), max(0, v*2.5-1.5))
			rd.R.RoundRect(x+1, y+1, w-2, h-2, 3, c)
			g.labels[i].Paint(rd, rasm.Pixels(int(x), int(y), int(w), int(h)),
				strconv.Itoa(int(999*v)), rgb(white).Bytes(), rasm.AlignCenter, 0)
		}
	}

	if g.chart {
		g.drawTimes(rd)
	}
}

func (g *grid) card(rd *rasm.Renderer, i int, x, y, w, h float32, t float64) {
	a := 3*t + float64(i%15)*.42 + float64(i/15)*.66
	pulse := float32(math.Sin(a))
	scale := .75 + .105*pulse

	x += w * ((1-scale)/2 + .05*float32(math.Cos(a)))
	y += h * ((1-scale)/2 + .06*pulse)

	w, h = w*scale, h*scale

	c := rgb([]int{coral, 0x6949b1, violet, 0x393255, 0x67698b}[i%5])

	rd.R.Shadow(x, y+2, w, h, 7, 5, .45)
	rd.R.RoundRect(x, y, w, h, 7, c.WithAlpha(.78+.22*pulse))

	l := &g.labels[i]
	l.Paint(rd, rasm.Pixels(int(x), int(y), int(w), int(h)), l.String, rgb(white).Bytes(), rasm.AlignCenter, 0)
}

func (g *grid) drawTimes(rd *rasm.Renderer) {
	samples := g.times.samples
	s := samples[:min(len(samples), g.times.count)]

	if len(s) == 0 {
		return
	}

	slices.Sort(s)

	w, h := g.W*7/10, g.H*3/4
	x, y := g.X+(g.W-w)/2, g.Y+(g.H-h)/2
	rd.R.RoundRect(float32(x), float32(y), float32(w), float32(h), 18, rgb(night).WithAlpha(.97))

	caption := func(str string, top int, ink int) {
		g.labels[len(g.labels)-1].Paint(rd, rasm.Pixels(x+24, top, w-48, h/7), str, rgb(ink).Bytes(), rasm.AlignLeft, 0)
	}
	caption(fmt.Sprintf("Rasm   /   Render time in ms   /   last %d frames", len(s)), y, white)

	for i, name := range []string{"Median", "95th", "99th", "Max"} {
		d := s[(len(s)-1)*[]int{50, 95, 99, 100}[i]/100]
		c := []int{coral, violet, violet, violet}[i]
		top := y + (i+1)*h/6
		caption(fmt.Sprintf("%s    %.2f", name, float64(d)/1e6), top, c)

		bar := float32(w-180) * float32(d) / float32(max(1, s[len(s)-1]))
		rd.R.RoundRect(float32(x+145), float32(top+h/24), bar, float32(h/17), 4, rgb(c))
	}

	caption("Wall time inside Context.Render, excluding display wait.", y+h*6/7, muted)
}
