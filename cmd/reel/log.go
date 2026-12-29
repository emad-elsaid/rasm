// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

type accessLog struct {
	rasm.Base

	status   text.Text
	list     virtuallist.VirtualList
	selected int
}

func logPage() *frame.Frame {
	page := surface(night)
	log := rasm.Init(&accessLog{})

	place(page, label("Access log", 1.65, white), 30, 18, 290, 40)
	place(page, log, 30, 65, 1040, 516)

	for i, name := range []string{"Start", "Middle", "End"} {
		row := []int{0, 500_000, 999_999}[i]
		place(page, action(name, func() {
			log.selectRow(row)
			log.list.ScrollToItem(row)
		}), 772+float32(i)*101, 22, 94, 34)
	}

	for i, name := range []string{"Time", "Level", "Service", "Message", "Latency"} {
		place(page, label(name, .96, muted), []float32{42, 168, 275, 432, 942}[i], 106, 105, 28)
	}

	return page
}

func (l *accessLog) Init() {
	l.list.Count, l.list.Estimate, l.list.Build = 1_000_000, 32, l.build
	l.status.Bold = true
	rasm.InitBase(l)
	l.status.SetColor(rgb(mint))
}

func (*accessLog) ChildCount() int {
	return 2
}

func (l *accessLog) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &l.status
	case 1:
		return &l.list
	}

	return nil
}

func (l *accessLog) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	w, h := c.Clamp(1040, 516)
	rasm.Layout(&l.status, rd, rasm.Tight(w, h*.06))
	rasm.Layout(&l.list, rd, rasm.Tight(w, h*.85))
	rd.Position(&l.status, 0, 0)
	rd.Position(&l.list, 0, h*.15)

	if !rd.Probing() {
		s := fmt.Sprintf("1,000,000 rows      /      %d mounted      /      %d px scrolled      /      selected #%d",
			l.list.ChildCount(), l.list.ScrollPos(), l.selected)
		if s != l.status.String {
			l.status.String = s
			l.status.Invalidate()
		}
	}

	return w, h
}

func (l *accessLog) selectRow(i int) {
	prev := l.selected

	l.selected = i
	l.list.Refresh(prev)
	l.list.Refresh(i)
}

func (l *accessLog) build(i int) rasm.Widget {
	row := rasm.Init(&frame.Frame{})
	row.SetGeometry(rasm.Geom{Reqh: 32})

	if i == l.selected {
		row.BackgroundColor = rgb(0x42263a)
	}

	level, ink := "INFO", muted

	switch {
	case i%17 == 6:
		level, ink = "ERROR", pink
	case i%9 == 4:
		level, ink = "WARN", gold
	}

	service := []string{"api-gateway", "auth", "billing", "queue"}[i%4]
	message := []string{
		"GET /v1/items 200", "cache miss, refilling key", "session refreshed",
		"job queued", "write batch flushed", "upstream timeout, retry 1 of 3",
	}[i%6]
	clock := fmt.Sprintf("%02d:%02d:%02d", i/3600%24, i/60%60, i%60)
	place(row, label(clock, 1, muted), 12, 0, 124, 600)
	place(row, label(level, .95, ink), 146, 0, 106, 600)
	place(row, label(service, 1, muted), 260, 0, 160, 600)
	place(row, label(fmt.Sprintf("#%d   %s", i, message), 1, white), 430, 0, 530, 600)
	place(row, label(fmt.Sprintf("%d ms", 2+i*37%927), 1, muted), 974, 0, 116, 600)

	hit := action("", func() { l.selectRow(i) })

	hit.Flat, hit.Label = true, fmt.Sprintf("Select row %d", i)
	place(row, hit, 0, 0, 1100, 600)

	return row
}
