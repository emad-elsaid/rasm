// SPDX-License-Identifier: GPL-3.0-or-later

// Package main exercises App.Run, touch, dragging and text input on Android.
package main

import (
	"fmt"
	"image"
	"os"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/host/android"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func init() {
	go main()
}

func main() {
	activity := android.Current()

	f, err := os.OpenFile(activity.FilesDir()+"/events", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := f.Close(); err != nil {
			panic(err)
		}
	}()

	log := func(format string, args ...any) {
		if _, err := fmt.Fprintf(f, format+"\n", args...); err != nil {
			panic(err)
		}
	}
	log("Go started")
	run(activity, log)
}

func counter(log func(string, ...any)) (value *text.Text, add, reset *button.Button) {
	total := 0

	value = rasm.Init(&text.Text{Text: "Taps: 0", Align: rasm.AlignCenter})
	add = rasm.Init(&button.Button{
		Caption: text.Text{Text: "Tap me"},
		OnClick: func() {
			total++
			value.SetText(fmt.Sprintf("Taps: %d", total))
			log("tap %d", total)
		},
	})
	add.SetActiveDefault(true)

	reset = rasm.Init(&button.Button{
		Caption: text.Text{Text: "Reset"},
		OnClick: func() {
			total = 0

			value.SetText("Taps: 0")
			log("reset")
		},
	})

	return value, add, reset
}

func run(activity *android.Activity, log func(string, ...any)) {
	title := rasm.Init(&text.Text{Text: "Rasm   /   Android", Bold: true, Align: rasm.AlignCenter})
	value, add, reset := counter(log)
	level := rasm.Init(&slider.Slider{
		Label: "Level",
		Value: 0.4,
		OnChange: func(v float64) {
			log("level %.3f", v)
		},
	})
	field := rasm.Init(&textfield.TextField{
		Placeholder: "Type here",
		Live:        true,
		OnChange: func(s string) {
			log("length %d", len(s))
		},
	})

	pad, gap := 80, 48
	application := app.New()

	defer application.Close()

	application.WindowFactory = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
		return activity.NewWindow(ctx, "", func(name string) { log("%s", name) })
	}

	a := application.NewWindowWith(
		"Rasm",
		[2]int{},
		app.Opts{},
		rasm.Init(&column.Column{
			Padding: pad,
			Spacing: gap,
			Content: []rasm.Widget{title, value, add, reset, level, field},
		}),
	)

	var logged bool

	a.Ctx.Trace = &rasm.Trace{Region: func(image.Rectangle) {
		if logged {
			return
		}

		logged = true

		controls := map[string]*rasm.Base{
			"button": &add.Base, "resetButton": &reset.Base, "slider": &level.Base, "field": &field.Base,
		}
		logPositions(a, field, controls, log)
	}}

	if err := application.Run(); err != nil {
		panic(err)
	}
}

func logPositions(a *app.Window, field *textfield.TextField, controls map[string]*rasm.Base, log func(string, ...any)) {
	win, ok := a.Host.(*android.Window)
	if !ok {
		return
	}

	o := win.ContentRect().Min
	rd := rasm.RendererOf(field)
	log("word %d %d", o.X+field.X+rd.Pad()+int(rd.TextWidth("b", false)), o.Y+field.Y+field.H/2)

	radius := scalar.IRound(9 * a.Ctx.Scale())
	right := field.X + rd.Pad() + scalar.IRound(rd.TextWidth("rasm", false))
	log("handle %d %d", o.X+right+radius, o.Y+field.Y+field.H+radius)

	h := scalar.IRound(40 * a.Ctx.Scale())
	cut := scalar.IRound(rd.TextWidth("Cut", false)) + h/2
	copyWidth := scalar.IRound(rd.TextWidth("Copy", false)) + h/2
	paste := scalar.IRound(rd.TextWidth("Paste", false)) + h/2
	log(
		"menu %d %d %d %d %d",
		o.Y+field.Y-h*3/4,
		o.X+cut/2,
		o.X+cut+copyWidth/2,
		o.X+cut+copyWidth+paste/2,
		o.X+paste/2,
	)

	for name, node := range controls {
		log("%s %d %d", name, o.X+node.X+node.W/2, o.Y+node.Y+node.H/2)
	}
}
