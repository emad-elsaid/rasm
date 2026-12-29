// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"math"
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type motionBoard struct {
	rasm.Base

	number   *text.Text
	start    time.Time
	elapsed  time.Duration
	from, to int
}

func motionPage() *frame.Frame {
	page := surface(night)
	number := label("4719", 3.8, night)

	number.Align = rasm.AlignCenter
	place(page, &motionBoard{number: number, to: 1}, 0, 0, 1100, 600)
	place(page, number, 390, 425, 320, 108)

	for _, tile := range []struct {
		title string
		x, y  float32
		color int
	}{
		{"Springs", 38, 144, white},
		{"Open and close", 748, 144, night},
		{"One after another", 38, 340, white},
		{"Shared element   /   Pick a swatch", 443, 340, white},
		{"Loops", 38, 535, white},
		{"Any property", 406, 535, night},
		{"Giving way", 763, 535, white},
	} {
		place(page, label(tile.title, 1.15, tile.color), tile.x, tile.y, 320, 34)
	}

	return page
}

func (b *motionBoard) Init() {
	rasm.InitBase(b)

	b.Meta.Flags = rasm.ClsInteractive
	b.SetCursor(input.CursorHand)
}

func (b *motionBoard) Press(e *input.Event) int {
	next := (b.to + 1) % 4
	if y := e.Ly * 600 / b.H; e.Lx*1100/b.W >= 989 && y >= 226 && y < 338 {
		next = (y - 226) / 28
	}

	b.advance(next, b.Ctx().Now())
	b.RequestFrame(0)

	return 1
}

func (b *motionBoard) Frame() {
	now := b.Ctx().Now()
	if b.start.IsZero() || now.Sub(b.start) >= 2400*time.Millisecond {
		b.advance((b.to+1)%4, now)
	}

	b.elapsed = now.Sub(b.start)
	if b.Ctx().AnimationsEnabled() {
		b.RequestFrame(16 * time.Millisecond)
	} else {
		b.elapsed = 2 * time.Second
	}

	value := 4719 + int(3333*b.progress())

	b.number.String = strconv.Itoa(value)
	b.Invalidate()
}

func (b *motionBoard) Draw(rd *rasm.Renderer) {
	b.box(rd, 12, 12, 696, 178, 15, rgb(panel))
	b.box(rd, 720, 12, 368, 178, 15, rgb(coral))
	b.box(rd, 12, 202, 393, 183, 15, rgb(0x261d43))
	b.box(rd, 417, 202, 671, 183, 15, rgb(0x371e49))
	b.box(rd, 12, 397, 356, 190, 15, rgb(panel))
	b.box(rd, 380, 397, 341, 190, 15, rgb(gold))
	b.box(rd, 733, 397, 355, 190, 15, rgb(0x16273a))

	b.tracks(rd)
	b.shared(rd)
	b.loops(rd)
}

func (b *motionBoard) advance(next int, now time.Time) {
	b.start = now
	b.from, b.to = b.to, next
}

func (b *motionBoard) progress() float32 {
	s := anim.SpringBounce(.22, 510*time.Millisecond)
	v, _ := s.Eval(0, 1, b.elapsed)

	if b.to%2 == 0 {
		return 1 - v
	}

	return v
}

func (b *motionBoard) tracks(rd *rasm.Renderer) {
	p := b.progress()

	for i, color := range []int{coral, pink, violet, mint} {
		f := float32(i)
		s := anim.SpringBounce(.13+f*.15, 530*time.Millisecond)
		pos, _ := s.Eval(0, 1, b.elapsed)

		if b.to%2 == 0 {
			pos = 1 - pos
		}

		b.box(rd, 38, 34+27*f, 642, 18, 9, rgb(0x2a2742))
		b.box(rd, 38+120+340*pos, 34+27*f, 55, 18, 9, rgb(color))

		delay := max(0, b.elapsed-time.Duration(i)*100*time.Millisecond)
		k, _ := s.Eval(0, 1, delay)
		x := 38 + 140*(1-k)
		b.box(rd, x, 226+28*f, 18, 18, 5, rgb(color))
		b.box(rd, x+30, 231+28*f, 115-f*12, 8, 4, rgb(0x56496d))
	}

	for i := range 3 {
		y := 36 + float32(i)*(26+20*p)
		b.box(rd, 748, y, 104-float32(i)*12, 8, 4, rgb(0x642e2d))
		b.box(rd, 1046, y, 8, 8, 4, rgb(night))

		if i == 0 {
			for j := range 3 {
				b.box(rd, 748, y+14+float32(j)*7, 210*p, 4, 2, rgb(0xb75649))
			}
		}
	}
}

func (b *motionBoard) shared(rd *rasm.Renderer) {
	s := anim.SpringBounce(.12, 440*time.Millisecond)
	progress, _ := s.Eval(0, 1, b.elapsed)

	for i, color := range []int{coral, mint, gold, violet} {
		var t float32

		switch i {
		case b.to:
			t = progress
		case b.from:
			t = 1 - progress
		}

		y := float32(226 + i*28)
		b.box(rd, 1002-558*t, y+(226-y)*t, 61+480*t, 21+86*t, 9+6*t, rgb(color))
	}
}

func (b *motionBoard) loops(rd *rasm.Renderer) {
	for i := range 30 {
		x, y := float64(i%6)-2.5, float64(i/6)-2
		r := float32(4 + 3*math.Cos(b.elapsed.Seconds()*6-math.Hypot(x, y)*2))
		b.box(rd, 190+float32(x)*23-r, 472+float32(y)*23-r, 2*r, 2*r, r, rgb(coral))
	}

	p := b.progress()

	for i, color := range []int{pink, gold, white, violet, 0x6583ed, coral, mint, 0x554472} {
		x := float32(i % 4)
		b.box(rd, 816+53*(x+(3-2*x)*p), 433+float32(i/4)*51, 40, 40, 8+12*float32(i%2), rgb(color))
	}
}

func (b *motionBoard) box(rd *rasm.Renderer, x, y, w, h, radius float32, c colors.Color) {
	sx, sy := float32(b.W)/1100, float32(b.H)/600
	rd.R.RoundRect(float32(b.X)+sx*x, float32(b.Y)+sy*y, sx*w, sy*h, min(sx, sy)*radius, c)
}
