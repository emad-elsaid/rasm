// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

type look struct {
	background, card, ink, accent colors.Color
	radius                        float32
}

type studio struct {
	rasm.Base

	mode, track                      int
	current, from, target            look
	start, last                      time.Time
	duration, bounce, room, progress float64
	playing                          bool
	titles                           [2]*text.Text
	play                             [2]*button.Button
}

func studioPage() *frame.Frame {
	page := surface(night)
	s := rasm.Init(&studio{duration: 420, bounce: .25, room: 1, playing: true, progress: .37, track: 1})
	preview := rasm.Init(&frame.Frame{})
	place(page, preview, 12, 59, 808, 527)
	place(preview, s, 0, 0, 1100, 600)
	s.controls(page)

	pages := []*frame.Frame{s.dashboard(), s.inbox(), s.player(false), s.shop(), s.player(true)}
	for _, p := range pages {
		place(preview, p, 0, 0, 1100, 600)
	}

	switcher(page, []string{"Dashboard", "Inbox", "Player", "Shop", "Phone"}, 0, 12, 12, 766, func(i int) {
		for j, p := range pages {
			p.SetVisible(i == j)
		}

		s.mode = i
		s.last = time.Time{}
		s.RequestFrame(0)
		s.Invalidate()
	})

	return page
}

func (s *studio) Init() {
	rasm.InitBase(s)
}

func (s *studio) Frame() {
	now := s.Ctx().Now()
	moving := s.Ctx().AnimationsEnabled()

	if !s.start.IsZero() {
		spring := anim.SpringBounce(float32(s.bounce), time.Duration(s.duration)*time.Millisecond)
		t, _ := spring.Eval(0, 1, now.Sub(s.start))

		if !moving || now.Sub(s.start) >= spring.Settle(0, 1) {
			t, s.start = 1, time.Time{}
		}

		s.current = look{
			mix(s.from.background, s.target.background, t), mix(s.from.card, s.target.card, t),
			mix(s.from.ink, s.target.ink, t), mix(s.from.accent, s.target.accent, t),
			max(0, s.from.radius+(s.target.radius-s.from.radius)*t),
		}
	}

	play := (s.mode == 2 || s.mode == 4) && s.playing
	if play && !s.last.IsZero() && moving {
		s.progress = math.Mod(s.progress+min(.1, now.Sub(s.last).Seconds())/24, 1)
	}

	s.last = now
	s.Invalidate()

	if moving && (play || !s.start.IsZero()) {
		s.RequestFrame(16 * time.Millisecond)
	}
}

func (s *studio) Draw(rd *rasm.Renderer) {
	s.rect(rd, 0, 0, 1100, 600, 0, s.current.background)

	switch s.mode {
	case 0:
		s.energy(rd)
	case 1:
		for i := range 5 {
			s.card(rd, 32, 104+float32(i)*94, 1036, 80)
		}
	case 2, 4:
		s.album(rd)
	case 3:
		s.products(rd)
	}
}

func (s *studio) controls(page *frame.Frame) {
	presets := []look{
		{rgb(0x151127), rgb(0x25203b), rgb(white), rgb(coral), 24},
		{rgb(0xf1efe9), rgb(0xffffff), rgb(night), rgb(0x4458c9), 12},
		{rgb(0xf9d7e5), rgb(0xffffff), rgb(0x180f22), rgb(0x7136e6), 4},
		{rgb(0x030907), rgb(0x0c1b15), rgb(0xdbffeb), rgb(0x62ffa6), 0},
	}

	s.current, s.target = presets[0], presets[0]

	place(page, label("Design kit", 1.3, white), 850, 22, 220, 38)

	corners := control("Corners", 24, 0, 36, func(v float64) {
		s.target.radius = float32(v)
		s.transition()
	})

	for i, name := range []string{"Dusk", "Paper", "Poster", "Console"} {
		b := action(name, func() {
			s.target = presets[i]
			corners.SetValueSilent(float64(s.target.radius))
			s.transition()
		})
		b.SetColor(mix(presets[i].accent, rgb(white), .4))
		place(page, b, 848+float32(i%2)*116, 86+float32(i/2)*50, 107, 39)
	}

	for i, value := range []int{coral, pink, violet, 0x5274ed, mint, gold} {
		b := action("●", func() {
			s.target.accent = rgb(value)
			s.transition()
		})
		b.SetColor(rgb(value))
		b.SetFontScale(1.45)

		b.Flat = true
		place(page, b, 844+float32(i)*39, 202, 38, 36)
	}

	place(page, corners, 848, 274, 224, 36)
	place(page, control("Room", 1, .4, 1.4, func(v float64) {
		s.room = v
		s.Invalidate()
	}), 848, 341, 224, 36)
	place(page, control("Speed (ms)", 420, 80, 900, func(v float64) { s.duration = v }), 848, 408, 224, 36)
	place(page, control("Bounce", .25, 0, .7, func(v float64) { s.bounce = v }), 848, 475, 224, 36)
}

func (s *studio) transition() {
	s.from, s.start = s.current, s.Ctx().Now()
	s.RequestFrame(0)
}

func (s *studio) caption(str string, scale float32) *text.Text {
	l := label(str, scale, white)

	l.Color = &s.current.ink

	return l
}

func (s *studio) dashboard() *frame.Frame {
	p := rasm.Init(&frame.Frame{})
	place(p, s.caption("Energy at home", 1.7), 34, 18, 650, 55)
	place(p, s.caption("Fri, week 38", 1), 895, 20, 180, 48)

	for i, str := range []string{"Sun", "House", "Sold"} {
		x := float32(58 + i*355)
		place(p, s.caption(str, 1), x, 99, 270, 32)
		place(p, s.caption([]string{"18.4 kWh", "11.2 kWh", "7.2 kWh"}[i], 1.6), x, 133, 270, 48)
	}

	place(p, s.caption("Production and use", 1.2), 60, 235, 520, 46)
	place(p, s.caption("Running now", 1.2), 748, 235, 290, 46)

	for i, str := range []string{"Heat pump", "Car charger", "Water heater"} {
		y := float32(316 + i*80)
		place(p, s.caption(str, 1), 748, y, 200, 40)

		sw := &toggle.Toggle{Switch: true}

		sw.Value = float64(1 - i%2)
		place(p, sw, 986, y, 62, 40)
	}

	return p
}

func (s *studio) inbox() *frame.Frame {
	p := rasm.Init(&frame.Frame{})
	place(p, s.caption("Inbox", 1.7), 34, 18, 650, 55)

	for i, subject := range []string{"A new release", "Weekend plans", "Energy report", "New arrivals", "Studio notes"} {
		y := float32(124 + i*94)
		place(p, s.caption(subject, 1.1), 66, y, 650, 40)

		b := action("Mark read", nil)

		b.OnClick = func() {
			if b.String == "Mark read" {
				b.SetText("Mark unread")
			} else {
				b.SetText("Mark read")
			}
		}
		place(p, b, 842, y, 184, 40)
	}

	return p
}

func (s *studio) player(phone bool) *frame.Frame {
	p := rasm.Init(&frame.Frame{})
	tracks := []string{"Harbour lights", "Two hills over", "Slow elevator", "Paper boats", "Last train"}
	index := 0

	if phone {
		index = 1
	}

	title := s.caption(tracks[s.track], 1.45)
	play := action("Pause", func() {
		s.playing = !s.playing

		caption := "Play"

		if s.playing {
			caption = "Pause"
		}

		for _, b := range s.play {
			b.SetText(caption)
		}

		s.RequestFrame(0)
	})

	s.titles[index], s.play[index] = title, play

	if phone {
		place(p, title, 412, 222, 286, 40)
		place(p, play, 412, 272, 124, 32)
	} else {
		place(p, title, 362, 113, 313, 62)
		place(p, s.caption("The Ferry Timetable", 1), 362, 175, 300, 44)
		place(p, play, 362, 241, 139, 46)
	}

	for i, str := range tracks {
		b := action(str, func() {
			s.track, s.progress = i, 0
			for _, t := range s.titles {
				t.SetText(tracks[i])
			}

			s.Invalidate()
		})

		b.Flat, b.Color = true, &s.current.ink

		if phone {
			place(p, b, 409, 383+float32(i)*37, 282, 36)
		} else {
			place(p, b, 732, 55+float32(i)*65, 313, 55)
		}
	}

	return p
}

func (s *studio) shop() *frame.Frame {
	p := rasm.Init(&frame.Frame{})
	place(p, s.caption("Round things and square things", 1.55), 35, 18, 752, 55)

	count := 0
	basket := action("Basket · 0", nil)

	basket.OnClick = func() {
		count = 0

		basket.SetText("Basket · 0")
	}
	place(p, basket, 863, 28, 192, 42)

	for i, str := range []string{"Desk lamp", "Moon stool", "Arch shelf", "Sun bar", "Cube seat", "Orbit light"} {
		b := action("", func() {
			count++
			basket.SetText(fmt.Sprintf("Basket · %d", count))
		})

		x, y := 38+float32(i%3)*349, 95+float32(i/3)*241
		name := s.caption(str, 1)

		name.Align = rasm.AlignCenter
		place(p, name, x, y+162, 325, 42)

		b.Flat, b.Label = true, "Add "+str
		place(p, b, x, y, 325, 219)
	}

	return p
}

func (s *studio) rect(rd *rasm.Renderer, x, y, w, h, r float32, c colors.Color) {
	sx, sy := float32(s.W)/1100, float32(s.H)/600
	rd.R.RoundRect(float32(s.X)+x*sx, float32(s.Y)+y*sy, w*sx, h*sy, r*min(sx, sy), c)
}

func (s *studio) card(rd *rasm.Renderer, x, y, w, h float32) {
	gap := float32(6 * s.room)
	s.rect(rd, x+gap, y+gap, w-gap*2, h-gap*2, s.current.radius, s.current.card)
}

func (s *studio) energy(rd *rasm.Renderer) {
	for i := range 3 {
		s.card(rd, 20+float32(i)*355, 80, 354, 122)
	}

	s.card(rd, 20, 210, 680, 367)
	s.card(rd, 708, 210, 372, 367)

	for i, v := range []float32{91, 74, 130, 162, 200, 227, 188, 140, 119, 70} {
		x := float32(65 + 61*i)
		c := s.current.accent

		if i != 5 {
			c = mix(s.current.card, c, .5)
		}

		h := float32(58 + i*73%144)

		s.rect(rd, x, 538-v, 24, v, s.current.radius*.32, c)
		s.rect(rd, x+26, 538-h, 24, h, s.current.radius*.32, mix(s.current.ink, s.current.accent, .35))
	}
}

func (s *studio) album(rd *rasm.Renderer) {
	x, y, w, h := float32(60), float32(59), float32(268), float32(255)
	waveX, waveY, step, amplitude := float32(60), float32(437), float32(13), float32(13)
	highlight := mix(s.current.card, s.current.accent, .25)

	if s.mode == 4 {
		s.card(rd, 372, 5, 356, 590)

		x, y, w, h = 412, 34, 276, 184
		waveX, waveY, step, amplitude = 412, 343, 6, 4

		s.rect(rd, 409, 383+float32(s.track)*37, 282, 36, s.current.radius, highlight)
	} else {
		s.card(rd, 20, 20, 664, 560)
		s.card(rd, 694, 20, 386, 560)
		s.rect(rd, 732, 55+float32(s.track)*65, 313, 55, s.current.radius, highlight)
	}

	s.rect(rd, x, y, w, h, s.current.radius, s.current.accent)
	s.rect(rd, x+w*.24, y+h*.1, w*.5, h*.62, 90, rgb([]int{mint, gold, pink, violet, coral}[s.track]))
	s.rect(rd, x, y+h*.66, w, h*.15, 0, s.current.ink)
	s.rect(rd, x+w*.58, y+h*.44, w*.25, h*.28, 9, s.current.background)

	for i := range 46 {
		size := amplitude * float32(4+3*math.Sin(float64(i*49+s.track))+.9*math.Cos(float64(i)*1.5))
		c := mix(s.current.card, s.current.ink, .27)

		if float64(i)/46 < s.progress {
			c = s.current.accent
		}

		s.rect(rd, waveX+float32(i)*step, waveY-size, step*.68, size*2, 4, c)
	}
}

func (s *studio) products(rd *rasm.Renderer) {
	for i := range 6 {
		x, y := 30+float32(i%3)*349, 87+float32(i/3)*241
		s.card(rd, x, y, 340, 235)

		w, h := []float32{94, 85, 80, 48, 85, 90}[i], []float32{45, 78, 101, 110, 78, 80}[i]
		c := s.current.accent

		if i%2 == 1 {
			c = rgb(gold)
		}

		s.rect(rd, x+170-w/2, y+97-h/2, w, h, []float32{28, 45, 40, 22, 5, 50}[i], c)

		if i == 5 {
			s.rect(rd, x+141, y+71, 58, 52, 30, s.current.card)
		}
	}
}
