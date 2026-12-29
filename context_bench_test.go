//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

type benchWorkspace struct {
	root, cursor, menu *frame.Frame
	choices            [8]*frame.Frame
	status             *text.Text
	entries            [600]string
	files              [39]*frame.Frame
	source             [2000]string
	spans              [2000][]textarea.TextSpan
	numbers            [2][42]*text.Text
	lines              [2][42]*textarea.Textarea
	first, line, col   int
}

// Workloads and input sequences: https://github.com/Mail-0/BloodUI/tree/fbf1d9f
func BenchmarkContextFrames(b *testing.B) {
	for _, backend := range []string{"commands", "software", "vulkan", "gl"} {
		b.Run(backend, func(b *testing.B) {
			for _, count := range []int{30, 300, 3000} {
				b.Run(fmt.Sprintf("dashboard_table_%d_refresh", count), func(b *testing.B) {
					benchDashboardTable(b, backend, count, "refresh")
				})
			}

			for _, action := range []string{"hover", "scroll", "repaint"} {
				b.Run("dashboard_table_3000_"+action, func(b *testing.B) {
					benchDashboardTable(b, backend, 3000, action)
				})
			}

			for _, action := range []string{
				"full_refresh", "cursor_blink", "typing", "editor_scroll",
				"project_panel_navigation", "hover", "window_resize",
			} {
				b.Run("realistic_ui_"+action, func(b *testing.B) {
					ws := newBenchWorkspace()
					benchContextFrames(b, backend, ws.root, 1728, 1080, func(ctx *rasm.Context, tick int) (int, int) {
						return ws.step(ctx, action, tick)
					})
				})
			}
		})
	}
}

func benchTarget(b *testing.B, backend string, rt *gpu.Runtime, r *gpu.Raster, size int) (func(), func(int) error) {
	b.Helper()

	switch backend {
	case "commands":
		buffer := gpu.NewCommandBuffer()
		r.AttachSink(buffer)

		return buffer.Reset, nil
	case "software":
		return nil, nil
	}

	var driver gpu.OffscreenDriver

	if backend == "vulkan" {
		driver = vulkan.Driver{}
	} else {
		driver = gl.Driver{}
	}

	device, err := driver.OpenOffscreen(rt)
	require.NoError(b, err)
	b.Cleanup(device.Close)

	switch d := device.(type) {
	case *gl.Backend:
		b.Log(d.Info())
	case *vulkan.Backend:
		b.Log(d.Info())
	}

	r.AttachSink(device.Sink())

	pixels := make([]uint32, size)

	return nil, func(n int) error { return device.ReadFrame(pixels[:n]) }
}

func benchContextFrames(
	b *testing.B,
	backend string,
	root rasm.Widget,
	w, h int,
	step func(*rasm.Context, int) (int, int),
) {
	b.Helper()

	rt := gpu.NewRuntime()
	b.Cleanup(rt.Close)

	r := gpu.NewRaster(w, h)
	reset, read := benchTarget(b, backend, rt, r, w*h)
	ctx := rasm.NewContextWithGPU(root, rt)
	b.Cleanup(ctx.Free)
	ctx.SetAnimations(false)
	ctx.SetTheme("dark")
	ctx.SetFontSize(15)

	draw := func(full bool) bool {
		if reset != nil {
			reset()
		}

		regions, err := ctx.Render(r, w, h, full)
		if err != nil {
			b.Fatal(err)
		}

		if regions == 0 {
			return false
		}

		if read != nil {
			if err := read(w * h); err != nil {
				b.Fatal(err)
			}
		}

		return true
	}
	draw(true)
	draw(true)

	samples := make([]time.Duration, 0, b.N)
	b.ResetTimer()

	for i := range b.N {
		start := time.Now()

		w, h = step(ctx, i+1)

		if draw(false) {
			samples = append(samples, time.Since(start))
		}
	}

	b.StopTimer()
	reportFrameTimes(b, samples)
}

func reportFrameTimes(b *testing.B, samples []time.Duration) {
	b.Helper()
	require.NotEmpty(b, samples)
	slices.Sort(samples)
	b.ReportMetric(float64(b.N-len(samples)), "idle-steps")
	b.ReportMetric(float64(samples[(len(samples)-1)/2])/1e6, "ms/p50")
	b.ReportMetric(float64(samples[(len(samples)*95-1)/100])/1e6, "ms/p95")
}

func benchColor(rgb uint32) color.NRGBA {
	return colors.ARGB(0xff000000 | rgb)
}

func benchPanel(rgb uint32, content rasm.Widget) *frame.Frame {
	panel := rasm.Init(&frame.Frame{BackgroundColor: benchColor(rgb), Content: []rasm.Widget{content}})
	panel.SetChildLayout(content, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

	return panel
}

func benchHover(panel *frame.Frame, normal, hover uint32) {
	panel.SetEvents(true)
	rasm.On(panel, rasm.Handlers{
		Enter: func(rasm.Widget, int) { panel.SetBackgroundColor(benchColor(hover)) },
		Leave: func(rasm.Widget, int) { panel.SetBackgroundColor(benchColor(normal)) },
	})
}

func benchDashboardTable(b *testing.B, backend string, count int, action string) {
	b.Helper()

	header := benchPanel(
		0xf1f5f9,
		&text.Text{String: "Order    Customer    Status    Progress    Amount", Color: new(benchColor(0x111827))},
	)
	table := rasm.Init(&flex.Flex{
		Direction: flex.Column, Spacing: flex.NoGap, DefaultItem: flex.Item{Basis: 44},
		Items: []flex.Item{{Widget: header, Basis: 40}},
	})

	for i := range count {
		table.Add(benchOrder(i))
	}

	benchContextFrames(b, backend, table, 1280, 800, func(ctx *rasm.Context, tick int) (int, int) {
		switch action {
		case "refresh":
			ctx.MeasureReset()
		case "repaint":
			table.Invalidate()
		case "hover":
			ctx.Motion(400, 40+(2+tick%2)*44+22, 0)
		case "scroll":
			ctx.ScrollPx(400, 400, 0, float32(20*(tick/4%2)-10), 0)
		}

		return 1280, 800
	})

	require.Equal(b, 40+44*count, table.Box().H)

	if action == "hover" {
		require.True(b, table.ChildBase(3+b.N%2).Hovered())
	}

	if action == "scroll" {
		phase := (b.N + 1) % 8
		offset := min(phase, 8-phase)

		if b.N < 7 {
			offset--
		}

		require.Equal(b, -10*offset, table.Box().Y)
	}
}

func benchOrder(i int) *frame.Frame {
	k := i % 4
	name := [...]string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Edsger Dijkstra"}[k]
	initials := [...]string{"AL", "GH", "AT", "ED"}[k]
	status := [...]string{"Paid", "Pending", "Refunded", "Shipped"}[k]
	avatar := [...]uint32{0x6366f1, 0xf59e0b, 0x10b981, 0xef4444}[k]
	ink := new(benchColor(0x111827))
	amount := fmt.Sprintf("$%d.%02d", 20+i*7%900, i%100)

	row := &flex.Flex{
		Spacing: flex.NoGap, AlignItems: flex.Center, Insets: flex.Insets{Left: 16, Right: 16},
		Items: []flex.Item{
			{Widget: &text.Text{String: "#" + strconv.Itoa(10000+i), Color: new(benchColor(0x777777))}, Basis: 120},
			{
				Widget: &badge.Badge{
					BackgroundColor: new(benchColor(avatar)),
					String:          initials, Color: new(benchColor(0xffffff)),
				},
				Basis:     28,
				MinHeight: 28,
				MaxHeight: 28,
			},
			{Widget: &text.Text{String: name, Color: ink}, Basis: 222, Margin: flex.Insets{Left: 10}},
			{
				Widget: &badge.Badge{
					BackgroundColor: new(benchColor(0xe0f2fe)),
					String:          status, Color: new(benchColor(0x0369a1)),
				},
				Basis:     100,
				MaxHeight: 22,
				Margin:    flex.Insets{Right: 40},
			},
			{Widget: &progress.Progress{Factor: float64(i*13%100) / 100}, Basis: 160, MaxHeight: 6},
			{Widget: &text.Text{String: amount, Color: ink}, AutoStart: true},
		},
	}
	panel := benchPanel(0xffffff, row)
	benchHover(panel, 0xffffff, 0xf5f5ff)

	return panel
}

func newBenchWorkspace() *benchWorkspace {
	ws := &benchWorkspace{first: 120, line: 140, col: 16}
	for i := range ws.source {
		ws.source[i] = benchSource(i)
		ws.spans[i] = benchHighlights(ws.source[i])
	}

	ws.status = &text.Text{String: "Ln 141, Col 17"}

	title := &flex.Flex{Spacing: 8, AlignItems: flex.Center, Items: []flex.Item{
		{Widget: &badge.Badge{BackgroundColor: new(benchColor(0xff5f57))}},
		{Widget: &badge.Badge{BackgroundColor: new(benchColor(0xfebc2e))}},
		{Widget: &badge.Badge{BackgroundColor: new(benchColor(0x28c840))}},
		{Widget: &text.Text{String: "rasm"}},
		{Widget: &text.Text{String: "main"}},
		{Widget: image.IconLabel(icons.File(), &text.Text{String: "Share"}), AutoStart: true},
	}}
	status := &flex.Flex{Spacing: 16, Content: []rasm.Widget{
		&text.Text{String: "main"}, &text.Text{String: "0 errors"}, ws.status,
		&text.Text{String: "Rust"}, &text.Text{String: "UTF-8"}, &text.Text{String: "15px"},
	}}
	body := &flex.Flex{
		Spacing: flex.NoGap,
		Items:   []flex.Item{{Basis: 280}, flex.Portion(1), flex.Portion(1), {Basis: 420}},
		Content: []rasm.Widget{ws.project(), ws.editor(0), ws.editor(1), benchChat()},
	}
	window := &flex.Flex{
		Direction: flex.Column, Spacing: flex.NoGap,
		Items:   []flex.Item{{Basis: 34}, flex.Portion(1), {Basis: 24}},
		Content: []rasm.Widget{benchPanel(0x0f1728, title), body, benchPanel(0x0f1728, status)},
	}

	ws.root = benchPanel(0x111a2c, window)
	ws.cursor = &frame.Frame{BackgroundColor: benchColor(0x82aaff)}
	ws.root.Add(ws.cursor)

	ws.menu = ws.completions()
	ws.root.Add(ws.menu)
	ws.placeCursor()
	ws.fillEditors()

	return ws
}

func (ws *benchWorkspace) project() *frame.Frame {
	for i := range ws.entries {
		ws.entries[i] = [...]string{
			"crate_" + strconv.Itoa(i/6), "src", "lib.rs",
			fmt.Sprintf("element_%d.rs", i), fmt.Sprintf("window_%d.rs", i), "Cargo.toml",
		}[i%6]
	}

	list := rasm.Init(&flex.Flex{Direction: flex.Column, Spacing: flex.NoGap, DefaultItem: flex.Item{Basis: 26}})

	for i := range ws.files {
		item := benchPanel(0x152036, image.IconLabel(icons.File(), &text.Text{}))
		benchHover(item, 0x152036, 0x22314d)

		ws.files[i] = item
		list.Add(item)
	}

	ws.selectFile(0)

	return benchPanel(0x152036, list)
}

func (ws *benchWorkspace) selectFile(selected int) {
	first := max(0, selected-len(ws.files)+1)
	for i, row := range ws.files {
		index := first + i
		if first > 0 || selected == 0 {
			mark := rasm.As[*image.Image](row.Child(0).Child(0))
			label := rasm.As[*text.Text](row.Child(0).Child(1))
			label.SetText(ws.entries[index])

			label.Inset = 8 + 12*[...]float32{0, 1, 2, 2, 2, 1}[index%6]
			mark.Icon = icons.File()

			if index%6 < 2 {
				mark.Icon = icons.FileFolder()
			}
		}

		if index == selected {
			row.SetBackgroundColor(benchColor(0x2b4a7a))
		} else if index == selected-1 || selected == 0 {
			row.SetBackgroundColor(benchColor(0x152036))
		}
	}
}

func (ws *benchWorkspace) editor(pane int) *frame.Frame {
	tabs := rasm.Init(&flex.Flex{Spacing: 6, DefaultItem: flex.Item{Basis: 148}})

	for i := range 7 {
		title := image.IconLabel(icons.File(), &text.Text{String: fmt.Sprintf("element_%d_%d.rs", pane, i)})
		tabs.Add(benchPanel(0x152036, title))
	}

	rows := rasm.Init(&flex.Flex{Direction: flex.Column, Spacing: flex.NoGap, DefaultItem: flex.Item{Basis: 24}})

	for i := range ws.lines[pane] {
		number := &text.Text{Muted: true}
		line := &textarea.Textarea{Rows: 1}

		ws.numbers[pane][i], ws.lines[pane][i] = number, line
		rows.Add(&flex.Flex{
			Spacing: flex.NoGap, Items: []flex.Item{{Basis: 53}, flex.Portion(1)},
			Content: []rasm.Widget{number, line},
		})
	}

	return benchPanel(0x1e2a40, &flex.Flex{
		Direction: flex.Column, Spacing: flex.NoGap, Items: []flex.Item{{Basis: 32}, flex.Portion(1)},
		Content: []rasm.Widget{benchPanel(0x152036, tabs), rows},
	})
}

func (ws *benchWorkspace) fillEditors() {
	for pane := range ws.lines {
		start := (ws.first + pane*500) % len(ws.source)
		for i, line := range ws.lines[pane] {
			index := start + i
			if index >= len(ws.source) {
				ws.numbers[pane][i].SetText("")
				line.SetTextValue("")

				continue
			}

			ws.numbers[pane][i].SetText(strconv.Itoa(index + 1))
			line.SetTextValue(ws.source[index])
			textarea.SetSpans(line, ws.spans[index])
		}
	}
}

func benchChat() *frame.Frame {
	thread := rasm.Init(
		&flex.Flex{Direction: flex.Column, Justify: flex.End, Spacing: 8, DefaultItem: flex.Item{Basis: 84}},
	)

	for i := range 24 {
		author, fill := "You", uint32(0x22314d)
		body := fmt.Sprintf("Why does the editor re-layout every line when I scroll through file %d?", i)

		if i%2 == 1 {
			author, fill = "Agent", 0x1a253b
			body = fmt.Sprintf(
				"The element tree is rebuilt each frame, so layout runs for every visible line in pane %d.",
				i,
			)
		}

		content := &flex.Flex{
			Direction: flex.Column, Spacing: 4, Insets: flex.Insets{Left: 8, Right: 8, Top: 8},
			Content: []rasm.Widget{&text.Text{String: author, Muted: true}, &text.Text{String: body, Wrap: true}},
		}
		thread.Add(benchPanel(fill, content))
	}

	return benchPanel(0x131c2e, &flex.Flex{
		Direction: flex.Column, Spacing: 8, Items: []flex.Item{{Basis: 28}, flex.Portion(1)},
		Content: []rasm.Widget{
			image.IconLabel(icons.File(), &text.Text{String: "Agent"}),
			benchPanel(0x131c2e, thread),
		},
	})
}

func (ws *benchWorkspace) completions() *frame.Frame {
	menu := rasm.Init(&flex.Flex{Direction: flex.Column, Spacing: flex.NoGap, DefaultItem: flex.Item{Basis: 22}})
	for i := range ws.choices {
		item := &flex.Flex{Spacing: 6, Content: []rasm.Widget{
			image.IconLabel(icons.File(), &text.Text{String: "complete_item_" + strconv.Itoa(i)}),
			&text.Text{String: "fn(u64) -> u64", Muted: true},
		}}

		ws.choices[i] = benchPanel(0x22314d, item)
		menu.Add(ws.choices[i])
	}

	return benchPanel(0x22314d, menu)
}

func (ws *benchWorkspace) placeCursor() {
	x, y := float32(280+53+ws.col*9), float32(34+32+(ws.line-ws.first)*24)
	ws.root.SetChildLayout(ws.cursor, frame.Item{Manager: frame.GeomPlace, X: x, Y: y, Width: 2, Height: 24})
}

func (ws *benchWorkspace) typeChar(tick int) {
	if tick%32 == 0 {
		old := ws.lines[0][ws.line-ws.first]
		old.SetTextValue(ws.source[ws.line])
		textarea.SetSpans(old, ws.spans[ws.line])

		ws.line, ws.col = 140+(tick/32)%8, 16
	}

	line := ws.lines[0][ws.line-ws.first]

	ws.col = min(ws.col, len(line.TextValue()))
	textarea.Insert(line, ws.col, string(rune('a'+tick%26)))

	ws.col++
	ws.status.SetText(fmt.Sprintf("Ln %d, Col %d", ws.line+1, ws.col+1))
	ws.placeCursor()

	ws.choices[(tick-1)%8].SetBackgroundColor(benchColor(0x22314d))
	ws.choices[tick%8].SetBackgroundColor(benchColor(0x2b4a7a))

	pos := ws.root.ChildLayout(ws.cursor)

	pos.Y += 24

	pos.Width, pos.Height = 260, 176
	ws.root.SetChildLayout(ws.menu, pos)
}

func (ws *benchWorkspace) step(ctx *rasm.Context, action string, tick int) (width, height int) {
	switch action {
	case "full_refresh":
		ctx.MeasureReset()
	case "cursor_blink":
		ws.cursor.SetVisible(tick%2 == 0)
	case "typing":
		ws.typeChar(tick)
	case "editor_scroll":
		ws.first += 3
		if ws.first > len(ws.source)-len(ws.lines[0]) {
			ws.first = 0
		}

		ws.fillEditors()
		ws.cursor.SetVisible(ws.line >= ws.first && ws.line < ws.first+len(ws.lines[0]))
		ws.placeCursor()
	case "project_panel_navigation":
		ws.selectFile(tick % len(ws.entries))
	case "hover":
		if tick%48 < 24 {
			ctx.Motion(120, 34+26*(tick%24)+13, 0)
		} else {
			ctx.Motion(340+40*(tick%24), 50, 0)
		}
	case "window_resize":
		delta := min(tick%32, 32-tick%32)

		return 1728 - delta*24, 1080 - delta*12
	}

	return 1728, 1080
}

func benchSource(i int) string {
	n := strconv.Itoa(i)

	return [...]string{
		"pub fn render_item_" + n + "(cx: &mut Context, value: u64) -> AnyElement {",
		`    let label = format!("item {}", value + ` + n + ");",
		"    if value % 2 == 0 { return div().child(label).into_any(); }",
		"    // render " + n + " rows with syntax highlighting",
		"    let offset = self.scroll_top + " + n + " as f32 * LINE_HEIGHT;",
		"    cx.notify();",
		"    div().flex().gap_2().child(Label::new(label)).into_any()",
		"}",
	}[i%8]
}

func benchHighlights(s string) []textarea.TextSpan {
	var spans []textarea.TextSpan

	comment := false
	offset := 0

	for word := range strings.FieldsSeq(s) {
		start := offset + strings.Index(s[offset:], word)

		offset = start + len(word)
		comment = comment || strings.HasPrefix(word, "//")

		ink := uint32(0xd6deeb)

		switch {
		case comment:
			ink = 0x6a7a94
		case slices.Contains([]string{"pub", "fn", "let", "if", "return", "as", "mut"}, word):
			ink = 0xc792ea
		case strings.Contains(word, `"`):
			ink = 0xa5d6a7
		case word[0] >= '0' && word[0] <= '9':
			ink = 0xf2a272
		case strings.Contains(word, "("):
			ink = 0x82aaff
		}

		spans = append(spans, textarea.TextSpan{Start: start, End: offset, HasColor: true, Color: benchColor(ink)})
	}

	return spans
}
