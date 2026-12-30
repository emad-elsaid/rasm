// SPDX-License-Identifier: GPL-3.0-or-later

// Package inspector provides in-process developer tools for a running widget tree.
package inspector

import (
	"fmt"
	"image"
	"image/color"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/viewport"
)

type span struct {
	phase rasm.Phase
	start time.Time
}

// Inspector owns a tools panel mounted separately from its observed context.
type Inspector struct {
	elements
	overlay
	performance
	memory
	accessibility
	console

	Panel                     *column.Column
	Selected                  *rasm.Base
	Last                      Stats
	Strict                    bool
	ctx                       *rasm.Context
	trace                     rasm.Trace
	stack                     []span
	clips                     map[*rasm.Base]image.Rectangle
	dirty                     bool
	start                     time.Time
	tabs                      *tabs.Tabs
	picker                    *toggle.Toggle
	target, status, selection *text.Text
	events                    events
	network                   network
}

const (
	elementsTab = iota
	consoleTab
	eventsTab
	performanceTab
	memoryTab
	renderingTab
	accessibilityTab
	networkTab
)

// Attach reserves the target trace slot; mount Panel separately and call Refresh on the UI goroutine.
func Attach(ctx *rasm.Context) *Inspector {
	if ctx.Trace != nil {
		panic("inspector: trace already installed")
	}

	i := &Inspector{ctx: ctx, start: time.Now(), clips: make(map[*rasm.Base]image.Rectangle)}

	i.trace = rasm.Trace{Phase: i.phase, Region: i.region, Draw: i.draw, Event: i.event, Overlay: i.drawOverlay}
	i.picker = rasm.Init(&toggle.Toggle{
		Label: text.Text{String: "Pick widget"},
		Icon:  icons.Eyedropper(),

		Tooltip:  tooltip.Text("Select a widget in the application (Ctrl+Shift+C)"),
		OnChange: i.pick,
	})
	i.target = rasm.Init(&text.Text{Muted: true, Align: rasm.AlignRight})
	i.status = rasm.Init(&text.Text{Muted: true})
	i.selection = rasm.Init(&text.Text{Bold: true})
	i.tag = rasm.Init(&text.Text{
		Align: rasm.AlignCenter,
		Bold:  true,
		Color: &color.NRGBA{228, 243, 255, 255},
	})
	i.tabs = rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: "Elements", Page: i.elementsPage()},
			{Title: "Console", Page: i.consolePage()},
			{Title: "Events", Page: i.eventsPage()},
			{Title: "Performance", Page: i.performancePage()},
			{Title: "Memory", Page: i.memoryPage()},
			{Title: "Rendering", Page: i.renderingPage()},
			{Title: "Accessibility", Page: i.accessibilityPage()},
			{Title: "Network", Page: i.networkPage()},
		},
		OnChange: func(int) { i.dirty = true },
	})
	i.Panel = rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {Grow: 1}},
		Padding: 6,
		Spacing: 6,
		Content: []rasm.Widget{
			i.header(),
			i.tabs,
			rasm.Init(&row.Row{Padding: 3, Content: []rasm.Widget{picture.IconLabel(icons.Time(), i.status)}}),
		},
	})

	i.Panel.SetEvents(true)
	rasm.On(i.Panel, rasm.Handlers{Key: i.panelKey})

	ctx.Trace = &i.trace
	i.Refresh()

	return i
}

// Close removes the diagnostics and repaints the target without the overlay.
func (i *Inspector) Close() {
	if i.ctx.Trace == &i.trace {
		i.ctx.Trace = nil
	}

	if i.highlight != nil || i.outlines || i.damage {
		i.repaint()
	}
}

// Refresh reconciles the widget tree and updates the active tool after dispatch.
func (i *Inspector) Refresh() {
	i.dirty = false
	i.clearFlashes(time.Now())
	i.syncTree()

	if i.picked != nil {
		i.reveal(i.picked)

		i.picked = nil
	}

	i.syncHighlight()

	c := i.ctx
	renderer := "headless"

	if w, ok := c.Host.(rasm.HostWindow); ok {
		renderer = w.RendererName()
	}

	setLabel(i.target, fmt.Sprintf("%s    %d × %d    %.0f%%", renderer, c.WinW, c.WinH, c.Scale()*100))
	setLabel(i.selection, i.selectionText())
	setLabel(i.status, fmt.Sprintf(
		"%s    ·    %d draws    ·    %d px    ·    %d widgets         Focus: %s     Grab: %s     Hover: %s",
		i.Last.Elapsed.Round(time.Microsecond),
		i.Last.Draws,
		i.Last.Pixels,
		len(i.nodes),
		name(c.Focus),
		name(c.Grab),
		name(c.Hover),
	))

	switch i.tabs.Current {
	case elementsTab:
		i.updateProperties()
	case eventsTab:
		if i.events.changed || i.events.selectedOnly {
			i.updateEvents()
		}
	case performanceTab:
		if i.changed {
			i.updatePerformance()
		}
	case memoryTab:
		i.updateMemory()
	case renderingTab:
		i.updateRendering()
	case accessibilityTab:
		i.updateAccessibility()
	case networkTab:
		if i.network.changed {
			i.updateNetwork()
		}
	}
}

func (i *Inspector) phase(p rasm.Phase, begin bool) {
	if begin {
		if i.Strict && len(i.stack) > 0 && (p == rasm.PhaseFrame || i.stack[len(i.stack)-1].phase == rasm.PhasePaint) {
			panic("inspector: reentrant " + string(p))
		}

		if p == rasm.PhaseFrame && len(i.stack) == 0 {
			i.Last = Stats{Regions: i.Last.Regions[:0]}
			clear(i.clips)
		}

		if p == rasm.PhaseLayout {
			i.Last.Layouts++
		}

		i.stack = append(i.stack, span{p, time.Now()})

		return
	}

	last := len(i.stack) - 1
	elapsed := time.Since(i.stack[last].start)

	i.stack = i.stack[:last]
	i.dirty = true

	switch p {
	case rasm.PhaseInput, rasm.PhaseMeasure, rasm.PhaseArrange:
	case rasm.PhaseFrame:
		i.Last.Elapsed = elapsed
		if last == 0 && !i.paused && !i.clearing && len(i.Last.Regions) > 0 {
			i.recordFrame()
		}

		i.clearing = false
	case rasm.PhaseLayout:
		i.Last.Layout += elapsed
	case rasm.PhasePaint:
		i.Last.Paint += elapsed
	case rasm.PhaseSubmit:
		i.Last.Submit += elapsed
	}
}

func (i *Inspector) region(r image.Rectangle) {
	i.Last.Regions = append(i.Last.Regions, r)

	i.Last.Pixels += r.Dx() * r.Dy()
}

func (i *Inspector) draw(n *rasm.Base, clip image.Rectangle) {
	i.Last.Draws++

	i.clips[n] = clip
}

func (i *Inspector) event(n *rasm.Base, e rasm.Event) {
	i.dirty = true
	if i.events.paused {
		return
	}

	var k int

	switch ev := e.(type) {
	case rasm.PointerEvent:
		k = ev.Kind
	case rasm.RawEvent:
		k = ev.Kind
	}

	kind := strings.TrimPrefix(fmt.Sprintf("%T", e), "rasm.")

	if k > 0 {
		names := [...]string{
			rasm.EvPress:        "Press",
			rasm.EvRelease:      "Release",
			rasm.EvDouble:       "Double",
			rasm.EvMotion:       "Motion",
			rasm.EvEnter:        "Enter",
			rasm.EvLeave:        "Leave",
			rasm.EvContextClick: "ContextClick",
			rasm.EvCall:         "Call",
			rasm.EvView:         "View",
			rasm.EvScroll:       "Scroll",
			rasm.EvConfigure:    "Configure",
			rasm.EvArea:         "Area",
			rasm.EvResize:       "Resize",
			rasm.EvA11yTree:     "A11yTree",
			rasm.EvA11yAction:   "A11yAction",
		}
		if k < len(names) && names[k] != "" {
			kind = names[k]
		}
	}

	target := name(n)
	if n != nil {
		target = caption(n)
	}

	entry := eventRecord{time.Since(i.start), kind, target, weak.Make(n)}

	i.events.records = appendBounded(i.events.records, entry, 500)
	i.events.changed = true
}

func (i *Inspector) accessibilityPage() rasm.Widget {
	a := &i.accessibility

	a.summary = rasm.Init(&text.Text{Bold: true})
	a.detail = rasm.Init(&text.Text{String: "Select a row to inspect its accessible state"})
	a.rows = rasm.Init(&list.List{Value: -1, Rows: 5, OnChange: i.describeAccessible})
	a.rows.NoRename = true
	a.rows.NoUndo = true

	filter := rasm.Init(&textfield.TextField{
		Live:        true,
		Placeholder: "Filter by role or accessible name",
		OnChange: func(s string) {
			a.filter = strings.ToLower(s)

			i.updateAccessibility()
		},
	})

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {Grow: 1}},
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}, {}},
				Content: []rasm.Widget{
					filter,
					rasm.Init(&checkbox.Checkbox{
						Label: text.Text{String: "Missing names"},
						OnChange: func(on bool) {
							a.issues = on

							i.updateAccessibility()
						},
					}),
					action("Copy tree", func() { i.copyText(strings.Join(a.rows.Items, "\n")) }),
				},
			}),
			a.summary,
			a.rows,
			a.detail,
		},
	})
}

func (i *Inspector) updateAccessibility() {
	a := &i.accessibility
	nodes, focus := a11y.Tree(i.ctx, "Application")
	depth := make([]int, len(nodes))

	var (
		lines    []string
		selected a11y.ID
	)

	if j := int(a.rows.ScalarValue()); j >= 0 && j < len(a.entries) {
		selected = a.entries[j].ID
	}

	index := -1

	clear(a.entries)

	a.entries = a.entries[:0]

	missing := 0

	for j, n := range nodes {
		if n.Parent >= 0 && int(n.Parent) < j {
			depth[j] = depth[n.Parent] + 1
		}

		desc := role(n.Role) + "    " + n.Name
		if n.Name == "" && n.Flags&(a11y.Focusable|a11y.Clickable|a11y.Editable) != 0 {
			missing++

			desc += "    ⚠ Missing name"
		} else if a.issues {
			continue
		}

		if a.filter != "" && !strings.Contains(strings.ToLower(desc), a.filter) {
			continue
		}

		if n.ID == focus {
			desc += "    [focused]"
		}

		if n.Flags&a11y.Disabled != 0 {
			desc += "    [disabled]"
		}

		lines = append(lines, strings.Repeat("   ", min(depth[j], 32))+desc)

		if n.ID == selected {
			index = len(a.entries)
		}

		n.Widget = nil
		a.entries = append(a.entries, n)
	}

	a.updateSummary(len(lines), len(nodes), missing)
	setSelection(a.rows, lines, index)
	i.describeAccessible(int(a.rows.ScalarValue()))
}

func (i *Inspector) describeAccessible(index int) {
	a := &i.accessibility
	if index < 0 || index >= len(a.entries) {
		setLabel(a.detail, "Select a row to inspect its accessible state")

		return
	}

	n := a.entries[index]
	setLabel(
		a.detail,
		fmt.Sprintf(
			"%s    %.0f × %.0f    Focusable: %t    Editable: %t    Checked: %t    Selected: %t",
			role(n.Role),
			n.W,
			n.H,
			n.Flags&a11y.Focusable != 0,
			n.Flags&a11y.Editable != 0,
			n.Flags&a11y.Checked != 0,
			n.Flags&a11y.Selected != 0,
		),
	)
}

func (i *Inspector) consolePage() rasm.Widget {
	i.log = rasm.Init(&logview.LogView{Rows: 5, Limit: 1000})
	i.prompt = rasm.Init(
		&textfield.TextField{Label: "›", Placeholder: "Enter a command and press Return", Live: true, Events: true},
	)
	rasm.On(i.prompt, rasm.Handlers{Submit: func(rasm.Widget, float64, float64) {
		if edit := i.prompt.Edit; edit != nil {
			line := edit.Text

			edit.Text = ""

			i.command(line)
		}
	}})

	filter := rasm.Init(&textfield.TextField{Placeholder: "Filter output", Live: true, OnChange: i.log.SetFilter})
	i.command("help")

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {Grow: 1}},
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items:   []flex.Item{flex.Portion(1), {}, {}},
				Content: []rasm.Widget{filter, action("Clear", i.log.Clear), action("Copy", i.copyLog)},
			}),
			i.log,
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}, {}},
				Content: []rasm.Widget{
					i.prompt,
					action("Run", func() {
						i.command(i.prompt.Text)
						i.prompt.SetTextValue("")
					}),
					action("Help", func() { i.command("help") }),
				},
			}),
		},
	})
}

func (i *Inspector) write(s string) {
	i.log.Append(s)
}

func (i *Inspector) copyLog() {
	lines := make([]string, 0, i.log.Len())

	for j := range i.log.Len() {
		line, _ := i.log.Line(j)

		lines = append(lines, line)
	}

	i.copyText(strings.Join(lines, "\n"))
}

func (i *Inspector) command(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	i.write("› " + line)

	cmd, arg, _ := strings.Cut(line, " ")
	switch cmd {
	case "help":
		i.write(
			"inspect  ·  parent  ·  children  ·  find <text>  ·  focus  ·  pick  ·  frame  ·  repaint  ·  undo  ·  clear",
		)
	case "clear":
		i.log.Clear()
	case "pick":
		i.pick(true)
	case "find":
		i.tabs.Select(elementsTab)
		i.search.SetTextValue(arg)
		i.filter(arg)
	case "frame":
		i.write(i.status.String)
	case "repaint":
		i.repaint()
	case "focus":
		i.write(name(i.ctx.Focus))
		i.reveal(i.ctx.Focus)
	case "undo":
		i.undoEdit()
	case "inspect", "parent", "children":
		i.querySelection(cmd)
	default:
		i.write("Unknown command: " + cmd + "   ·   Type help to list commands")
	}
}

func (i *Inspector) querySelection(cmd string) {
	n := i.current()
	if n == nil {
		i.write("No widget selected")

		return
	}

	switch cmd {
	case "parent":
		i.parentNode()
		i.write(i.pathText())
	case "inspect":
		i.updateProperties()
		i.write(i.details())
	case "children":
		i.write(fmt.Sprintf("%d children", n.ChildCount()))

		for j, k := range n.ChildBases() {
			i.write(fmt.Sprintf("[%d]  %s", j, caption(k)))
		}
	}
}

func (i *Inspector) elementsPage() rasm.Widget {
	i.tree = rasm.Init(&tree.Tree{
		Rows: 5,
		OnChange: func(item *tree.Node) {
			if item != nil {
				n, _ := item.Data.(*rasm.Base)
				i.selectNode(n)
			}
		},
	})
	i.tree.NoRename = true
	i.search = rasm.Init(&textfield.TextField{
		Live:        true,
		Placeholder: "Find by type, label or description    Ctrl+F",
		OnChange:    i.filter,
	})
	i.count = rasm.Init(&text.Text{Muted: true, Align: rasm.AlignRight})

	left := rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {Grow: 1}},
		Padding: 6,
		Spacing: 7,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					picture.IconLabel(icons.Outliner(), &text.Text{String: "Widget tree", Bold: true}),
					i.count,
				},
			}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}, {}, {}},
				Content: []rasm.Widget{
					i.search,
					toolButton(icons.X(), "Clear search", func() {
						i.search.SetTextValue("")
						i.filter("")
					}),
					toolButton(icons.Add(), "Expand all", func() { i.expand(true) }),
					toolButton(icons.Remove(), "Collapse all", func() { i.expand(false) }),
				},
			}),
			i.tree,
		},
	})

	panes := rasm.Init(
		&split.Split{Left: left, Right: i.properties(), InitialRatio: 0.54, Resizable: true, MinPaneUnits: 14},
	)
	panes.Divider().SetTooltip(tooltip.Text("Drag to resize · Double-click to reset"))

	return panes
}

func (i *Inspector) itemFields() {
	i.shrink = rasm.Init(&checkbox.Checkbox{
		Label: text.Text{String: "Shrink"},
		OnChange: func(on bool) {
			n := i.current()
			if p := parentLayout(n); p != nil {
				item := p.Item(n)
				change(
					i,
					n,
					&i.shrink.Base,
					item.Shrink,
					float32(scalar.Btof(on)),
					func(value float32) {
						current := p.Item(n)

						current.Shrink = value
						p.SetItem(n, current)
					},
				)
			}
		},
	})
	i.grow = i.field("Grow", false, func(n *rasm.Base, v float64) {
		if p := parentLayout(n); p != nil {
			change(i, n, &i.grow.Base, p.Item(n).Grow, float32(v), func(value float32) {
				item := p.Item(n)

				item.Grow = value
				p.SetItem(n, item)
			})
		}
	})
}

func (i *Inspector) properties() rasm.Widget {
	i.trail = rasm.Init(&breadcrumb.Breadcrumb{OnNavigate: i.navigate})
	i.info = rasm.Init(&text.Text{Bold: true})
	i.geometry = rasm.Init(&text.Text{})
	i.natural = rasm.Init(&text.Text{})
	i.state = rasm.Init(&text.Text{})
	i.clip = rasm.Init(&text.Text{})
	i.value = rasm.Init(&text.Text{})
	i.description = rasm.Init(&text.Text{Muted: true})

	i.enabled = rasm.Init(&checkbox.Checkbox{
		Label: text.Text{String: "Enabled"},
		OnChange: func(on bool) {
			if n := i.current(); n != nil {
				change(i, n, &i.enabled.Base, !n.Disabled, on, n.SetEnabled)
			}
		},
	})
	i.itemFields()

	i.height = i.field(
		"Height (units)",
		false,
		func(n *rasm.Base, v float64) { change(i, n, &i.height.Base, n.HeightUnits, float32(v), n.SetHeight) },
	)
	i.padding = i.field("Padding (px)", true, func(n *rasm.Base, v float64) {
		if s := guttersOf(n); s != nil {
			change(i, n, &i.padding.Base, s.Padding, int(v), s.SetPadding)
		}
	})
	i.spacing = i.field("Gap (px)", true, func(n *rasm.Base, v float64) {
		if s := guttersOf(n); s != nil {
			change(i, n, &i.spacing.Base, s.Spacing, int(v), s.SetSpacing)
		}
	})

	i.enabled.NoUndo = true
	i.shrink.NoUndo = true

	for _, s := range []*number.Number{i.grow, i.height, i.padding, i.spacing} {
		s.NoUndo = true
	}

	return i.propertyPane()
}

func (i *Inspector) header() rasm.Widget {
	status := rasm.Init(&badge.Badge{
		String: "Attached", Color: &color.NRGBA{255, 255, 255, 255},
		BackgroundColor: &color.NRGBA{20, 97, 77, 255},
	})
	controls := rasm.Init(&row.Row{
		Items:   []flex.Item{{}, flex.Portion(1), {}, {}},
		Spacing: 12,
		Content: []rasm.Widget{i.picker, i.selection, i.target, status},
	})

	return rasm.Init(&box.Box{Padding: 7, Content: []rasm.Widget{controls}})
}

func (i *Inspector) emptyPane() *column.Column {
	return rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 10,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "No widget selected", Bold: true}),
			rasm.Init(&text.Text{String: "Select a tree row or pick a widget in the app.", Muted: true}),
			rasm.Init(&button.Button{
				String: "Pick widget    Ctrl+Shift+C", Icon: icons.Eyedropper(),

				OnClick: func() { i.pick(true) },
			}),
			rasm.Init(&panel.Panel{
				Title: text.Text{String: "Shortcuts"},
				Content: []rasm.Widget{
					shortcut("Find widgets", "Ctrl+F"),
					shortcut("Cancel picker", "Esc"),
					shortcut("Reset panes", "Double-click divider"),
				},
			}),
		},
	})
}

func (i *Inspector) propertyPane() rasm.Widget {
	i.empty = i.emptyPane()
	i.stackFields = rasm.Init(&row.Row{Content: []rasm.Widget{i.padding, i.spacing}})
	i.undoButton = rasm.Init(&button.Button{String: "Undo edit", Icon: icons.LoopBack(), OnClick: i.undoEdit})
	i.detailsPane = rasm.Init(&column.Column{
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&box.Box{
				Padding: 8,
				Spacing: 5,
				Content: []rasm.Widget{
					rasm.Init(&row.Row{
						Items: []flex.Item{flex.Portion(1), {}, {}, {}},
						Content: []rasm.Widget{
							i.info,
							toolButton(icons.TriaUp(), "Select parent", i.parentNode),
							toolButton(icons.Copydown(), "Copy widget path", func() { i.copyText(i.pathText()) }),
							toolButton(icons.X(), "Deselect", func() { i.selectNode(nil) }),
						},
					}),
					i.trail, i.description,
				},
			}),
			rasm.Init(
				&panel.Panel{Title: text.Text{String: "Layout"}, Content: []rasm.Widget{i.geometry, i.natural, i.clip}},
			),
			rasm.Init(&panel.Panel{Title: text.Text{String: "State"}, Content: []rasm.Widget{i.value, i.state}}),
			rasm.Init(&panel.Panel{
				Title: text.Text{String: "Live properties"},
				Icon:  icons.Preferences(),
				Content: []rasm.Widget{
					rasm.Init(&row.Row{Content: []rasm.Widget{i.enabled, i.shrink}}),
					rasm.Init(&row.Row{Content: []rasm.Widget{i.grow, i.height}}),
					i.stackFields,
				},
			}),
			rasm.Init(&row.Row{
				Items:   []flex.Item{{}, {}},
				Content: []rasm.Widget{i.undoButton, action("Copy details", func() { i.copyText(i.details()) })},
			}),
		},
	})

	content := rasm.Init(&column.Column{Spacing: flex.NoGap, Content: []rasm.Widget{i.empty, i.detailsPane}})

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {Grow: 1}},
		Padding: 6,
		Spacing: 7,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					picture.IconLabel(icons.Properties(), &text.Text{String: "Properties", Bold: true}),
					i.inspectFocusButton(),
				},
			}),
			rasm.Init(&scroll.Scroll{Content: content, HeightUnits: 5.0}),
		},
	})
}

func (i *Inspector) inspectFocusButton() rasm.Widget {
	return rasm.Init(&button.Button{
		String:  "Inspect focus",
		Flat:    true,
		OnClick: func() { i.reveal(i.ctx.Focus) },
	})
}

func (i *Inspector) field(title string, integer bool, apply func(*rasm.Base, float64)) *number.Number {
	var units map[string]float64

	if integer {
		units = map[string]float64{"px": 1}
	}

	return rasm.Init(&number.Number{
		Label:   text.Text{String: title},
		Integer: integer,
		Units:   units,
		Vmin:    0.0,
		HasMin:  true,
		Vmax:    4096.0,
		HasMax:  true,
		OnChange: func(v float64) {
			if n := i.current(); n != nil {
				apply(n, v)
			}
		},
	})
}

func (i *Inspector) commitEdit() {
	if len(i.pending.changes) > 0 {
		i.undo = appendBounded(i.undo, i.pending, 50)
		i.redo = nil
	}

	i.pending = propertyEdit{}
}

func (i *Inspector) undoEdit() {
	i.replay(false)
}

func (i *Inspector) replay(redo bool) {
	i.commitEdit()

	from, to := &i.undo, &i.redo
	if redo {
		from, to = to, from
	}

	for len(*from) > 0 {
		j := len(*from) - 1
		edit := (*from)[j]

		*from = slices.Delete(*from, j, j+1)

		if edit.target.Ctx() != i.ctx {
			continue
		}

		for _, change := range edit.changes {
			if redo {
				change.redo()
			} else {
				change.undo()
			}
		}

		*to = append(*to, edit)

		i.updateProperties()

		i.dirty = true
		i.repaint()

		break
	}
}

func (i *Inspector) panelKey(_ rasm.Widget, _ string, key string, mods int) {
	c := i.Panel.Ctx()
	if input.Matches("ctrl+shift+c", mods, key) && c.Focus == nil {
		c.KeyTaken()
		i.pick(i.trace.Pick == nil)

		return
	}

	if c.Focus != nil || i.tabs.Current != elementsTab || c.Grab != nil {
		return
	}

	redo := input.Matches("ctrl+y", mods, key) || input.Matches("ctrl+shift+z", mods, key)
	if redo || input.Matches("ctrl+z", mods, key) {
		c.KeyTaken()
		i.replay(redo)
	}
}

func (i *Inspector) current() *rasm.Base {
	if i.Selected != nil && i.Selected.Ctx() == i.ctx {
		return i.Selected
	}

	return nil
}

func (i *Inspector) parentNode() {
	if n := i.current(); n != nil && n.Parent() != nil {
		i.reveal(n.Parent())
	}
}

func (i *Inspector) filter(s string) {
	i.query = strings.ToLower(strings.TrimSpace(s))
	i.rebuild = true
	i.syncTree()
}

func (i *Inspector) expand(open bool) {
	for _, item := range i.items {
		item.SetExpanded(open)
	}

	i.tree.Invalidate()
}

func (i *Inspector) syncTree() {
	liveRoots := func() []*rasm.Base {
		var roots []*rasm.Base

		for root := range i.ctx.Layers.All {
			roots = append(roots, root)
		}

		return roots
	}
	roots := liveRoots()

	count := 0

	var scan func(*rasm.Base)

	scan = func(n *rasm.Base) {
		if n == nil {
			return
		}

		if count >= len(i.nodes) || i.nodes[count] != n {
			i.rebuild = true
		}

		count++

		if !i.rebuild {
			i.syncItem(n)
		}

		for _, child := range n.ChildBases() {
			scan(child)
		}
	}
	for _, n := range roots {
		scan(n)
	}

	currentRoots := liveRoots()
	if !slices.Equal(roots, currentRoots) {
		i.rebuild = true
	}

	if i.items == nil || count != len(i.nodes) || i.rebuild {
		roots = currentRoots
		i.buildTree(roots)

		if currentRoots = liveRoots(); !slices.Equal(roots, currentRoots) {
			i.buildTree(currentRoots)
		}
	}
}

func (i *Inspector) syncItem(n *rasm.Base) {
	item := i.items[n]
	prev := i.snapshots[n]
	label := nodeLabel(n)
	filterChanged := i.query != "" && (prev.desc != tooltip.Of(n) || prev.label != label)

	if item == nil || prev.parent != n.Parent() || filterChanged {
		i.rebuild = true

		return
	}

	if icon := nodeIcon(n); item.Icon != icon {
		item.Icon = icon

		i.tree.Invalidate()
	}

	if prev.label == label && prev.name == name(n) {
		return
	}

	prev.label, prev.name = label, name(n)
	i.snapshots[n] = prev

	if title := caption(n); title != item.Label {
		item.SetLabel(title)
		i.tree.Invalidate()

		i.rebuild = i.query != ""
	}
}

func (i *Inspector) buildTree(roots []*rasm.Base) {
	old, prev := i.items, i.snapshots

	i.items = make(map[*rasm.Base]*tree.Node, len(i.nodes))
	i.snapshots = make(map[*rasm.Base]treeSnapshot, len(i.nodes))
	clear(i.nodes)

	i.nodes = i.nodes[:0]

	rows, matches := i.buildTreeRows(roots, old, prev)
	i.tree.SetRoots(rows)
	setLabel(i.count, fmt.Sprintf("%d of %d widgets", matches, len(i.nodes)))
	i.reconcileSelection()

	i.rebuild = false
	i.filtered = i.query != ""
}

func (i *Inspector) buildTreeRows(
	roots []*rasm.Base, old map[*rasm.Base]*tree.Node, prev map[*rasm.Base]treeSnapshot,
) (rows []*tree.Node, matches int) {
	var build func(*rasm.Base) *tree.Node

	build = func(n *rasm.Base) *tree.Node {
		if n == nil || i.items[n] != nil {
			return nil
		}

		i.nodes = append(i.nodes, n)

		collapsed := prev[n].collapsed

		if old[n] != nil && !i.filtered {
			collapsed = !old[n].IsExpanded()
		}

		item := &tree.Node{Label: caption(n), Collapsed: i.query == "" && collapsed, Data: n, Icon: nodeIcon(n)}

		i.items[n] = item

		snapshot := treeSnapshot{
			parent:    n.Parent(),
			desc:      tooltip.Of(n),
			collapsed: collapsed,
			label:     nodeLabel(n),
			name:      name(n),
		}

		for _, child := range n.ChildBases() {
			if k := build(child); k != nil {
				item.Children = append(item.Children, k)
			}
		}

		if i.query == "" ||
			strings.Contains(strings.ToLower(snapshot.name+" "+snapshot.label+" "+snapshot.desc), i.query) {
			matches++
		} else if item.ChildCount() == 0 {
			snapshot.hidden = true
			i.snapshots[n] = snapshot

			return nil
		}

		i.snapshots[n] = snapshot

		return item
	}

	for _, n := range roots {
		if item := build(n); item != nil {
			rows = append(rows, item)
		}
	}

	return rows, matches
}

func (i *Inspector) reconcileSelection() {
	detached := func(e propertyEdit) bool { return i.items[e.target] == nil }
	if detached(i.pending) {
		i.pending = propertyEdit{}
	}

	i.undo = slices.DeleteFunc(i.undo, detached)
	i.redo = slices.DeleteFunc(i.redo, detached)

	if i.items[i.Selected] == nil || i.snapshots[i.Selected].hidden {
		i.Selected = nil
	}

	i.tree.Select(i.items[i.Selected])
}

func (i *Inspector) selectNode(n *rasm.Base) {
	if n != nil && n.Ctx() != i.ctx {
		n = nil
	}

	if n != nil && i.items[n] == nil {
		i.syncTree()
	}

	i.Selected = n

	i.tree.Reveal(i.items[n])
	i.updateProperties()
	i.syncHighlight()

	i.dirty = true
}

func (i *Inspector) reveal(n *rasm.Base) {
	if n == nil || n.Ctx() != i.ctx {
		return
	}

	i.search.SetTextValue("")
	i.filter("")
	i.tabs.Select(elementsTab)
	i.selectNode(n)
}

func (i *Inspector) selectionText() string {
	if i.trace.Pick != nil {
		return "Click in the app to select   ·   Esc cancels"
	}

	if n := i.current(); n != nil {
		return fmt.Sprintf("%s    %d × %d", caption(n), n.W, n.H)
	}

	return "No selection"
}

func (i *Inspector) updateProperties() {
	n := i.current()
	i.empty.SetVisible(n == nil)
	i.detailsPane.SetVisible(n != nil)
	i.undoButton.SetEnabled(len(i.undo) > 0 || len(i.pending.changes) > 0)
	i.description.SetVisible(n != nil && tooltip.Of(n) != "")

	for _, b := range []*rasm.Base{&i.enabled.Base, &i.shrink.Base, &i.grow.Base, &i.height.Base} {
		b.SetEnabled(n != nil)
	}

	s := guttersOf(n)
	i.stackFields.SetVisible(s != nil)
	i.padding.SetEnabled(s != nil)
	i.spacing.SetEnabled(s != nil)

	if n == nil {
		i.setPath(nil)

		for _, l := range []*text.Text{i.info, i.geometry, i.natural, i.state, i.value, i.clip, i.description} {
			setLabel(l, "")
		}

		setLabel(i.info, "Select a widget to inspect its properties")
		i.updateFields(&rasm.Base{}, nil)

		return
	}

	i.setPath(n)
	setLabel(i.info, fmt.Sprintf("%T", n.Widget()))
	setLabel(i.description, tooltip.Of(n))
	setLabel(i.geometry, fmt.Sprintf("Position    %d, %d px     Size    %d × %d px", n.X, n.Y, n.W, n.H))

	nw, nh := n.CachedSize()
	setLabel(i.natural, fmt.Sprintf("Natural    %g × %g px     Children    %d", nw, nh, n.ChildCount()))
	setLabel(i.state, i.widgetState(n))

	value := caption(n)
	if v, ok := n.Widget().(interface{ ScalarValue() float64 }); ok {
		value = fmt.Sprintf("Value    %g", v.ScalarValue())
	}

	setLabel(i.value, value)

	if clip, ok := i.clips[n]; ok {
		setLabel(i.clip, fmt.Sprintf("Draw clip    %v", clip))
	} else {
		setLabel(i.clip, "Not drawn in the last frame")
	}

	i.updateFields(n, s)
}

func (i *Inspector) widgetState(n *rasm.Base) string {
	states := []string{"Visible"}
	if i.visibleBounds(n).Empty() {
		states[0] = "Hidden or clipped"
	}

	if !n.Enabled() {
		states = append(states, "Disabled")
	}

	if n == i.ctx.Focus {
		states = append(states, "Focused")
	}

	if n == i.ctx.Hover {
		states = append(states, "Hovered")
	}

	if n == i.ctx.Grab {
		states = append(states, "Grabbed")
	}

	return strings.Join(states, "    ·    ")
}

func (i *Inspector) updateFields(n *rasm.Base, s *flex.Gutters) {
	i.enabled.SetValueSilent(scalar.Btof(!n.Disabled))

	p := parentLayout(n)
	i.shrink.SetEnabled(p != nil)
	i.grow.SetEnabled(p != nil)

	var grow, shrink float32

	if p != nil {
		grow = p.Item(n).Grow
		shrink = p.Item(n).Shrink
	}

	i.shrink.SetValueSilent(scalar.Btof(shrink > 0))
	i.grow.SetValueSilent(float64(grow))
	i.height.SetValueSilent(float64(n.HeightUnits))

	if s == nil {
		s = &flex.Gutters{}
	}

	i.padding.SetValueSilent(float64(s.Padding))
	i.spacing.SetValueSilent(float64(s.Spacing))
}

func (i *Inspector) details() string {
	return strings.Join(
		[]string{
			i.pathText(),
			i.info.String,
			i.description.String,
			i.geometry.String,
			i.natural.String,
			i.state.String,
			i.value.String,
			i.clip.String,
		},
		"\n",
	)
}

func (i *Inspector) pathText() string {
	return strings.Join(i.path, " › ")
}

func (i *Inspector) navigate(index int) {
	n := i.current()
	for depth := len(i.path) - 1; depth > index && n != nil; depth-- {
		n = n.Parent()
	}

	i.reveal(n)
}

func (i *Inspector) setPath(n *rasm.Base) {
	var parts []string

	for a := range n.Lineage() {
		part := name(a)
		if _, index := i.ctx.Layers.Position(a); index >= 0 {
			if popup := i.ctx.Popups.Index(a); popup >= 0 {
				part = fmt.Sprintf("Popup[%d] %s", popup, part)
			}

			parts = append(parts, part)

			break
		}

		if a.Parent() != nil {
			part += fmt.Sprintf("[%d]", a.Parent().ChildIndex(a))
		}

		parts = append(parts, part)
	}

	slices.Reverse(parts)

	if !slices.Equal(parts, i.path) {
		i.path = parts
		i.trail.SetPath(parts)
	}
}

func (i *Inspector) copyText(s string) {
	if c := i.Panel.Ctx(); c != nil {
		c.Host.ClipSet(s)
	}
}

func (i *Inspector) eventRows() {
	e := &i.events

	e.changed = true
	e.rows = rasm.Init(&list.List{
		Rows:   5,
		Events: true,
		OnChange: func(index int) {
			if c := i.Panel.Ctx(); c != nil && c.Grab == nil && index >= 0 && index < len(e.shown) {
				i.reveal(e.shown[index].node.Value())
			}
		},
	})
	e.rows.NoUndo = true
	e.rows.NoRename = true
	rasm.On(e.rows, rasm.Handlers{Release: func(_ rasm.Widget, _, button, x, y int) {
		index := e.rows.RowAt(e.rows.Y + y)
		if button != 1 || !e.rows.Contains(e.rows.X+x, e.rows.Y+y) {
			return
		}

		if index >= 0 && index < len(e.shown) && index == int(e.rows.ScalarValue()) &&
			index == e.rows.RowAt(e.rows.Ctx().PressY) {
			i.reveal(e.shown[index].node.Value())
		}
	}})
}

func (i *Inspector) eventsPage() rasm.Widget {
	i.eventRows()

	e := &i.events

	e.info = rasm.Init(&text.Text{Muted: true})

	filter := rasm.Init(&textfield.TextField{
		Placeholder: "Filter events or targets",
		Live:        true,
		OnChange: func(s string) {
			e.filter = strings.ToLower(s)

			i.updateEvents()
		},
	})

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {Grow: 1}},
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{{}, {}, flex.Portion(1), {}, {}},
				Content: []rasm.Widget{
					rasm.Init(
						&toggle.Toggle{Label: text.Text{String: "Pause"}, OnChange: func(on bool) { e.paused = on }},
					),
					action("Clear", func() {
						e.records = nil

						i.updateEvents()
					}),
					filter,
					rasm.Init(&checkbox.Checkbox{
						Label: text.Text{String: "Selection only"},
						OnChange: func(on bool) {
							e.selectedOnly = on

							i.updateEvents()
						},
					}),
					action("Copy log", func() { i.copyText(strings.Join(e.rows.Items, "\n")) }),
				},
			}),
			e.info,
			e.rows,
		},
	})
}

func (i *Inspector) updateEvents() {
	e := &i.events
	if c := e.rows.Ctx(); c != nil && c.Grab == &e.rows.Base {
		i.dirty = true

		return
	}

	e.changed = false
	clear(e.shown)

	e.shown = e.shown[:0]

	var lines []string

	for _, r := range slices.Backward(e.records) {
		if e.selectedOnly && (i.Selected == nil || r.node.Value() != i.Selected) {
			continue
		}

		if e.filter != "" && !strings.Contains(strings.ToLower(r.kind+" "+r.target), e.filter) {
			continue
		}

		lines = append(lines, fmt.Sprintf("+%8.3f s       %s      →      %s", r.at.Seconds(), r.kind, r.target))
		e.shown = append(e.shown, r)
	}

	setSelection(e.rows, lines, -1)
	setLabel(
		e.info,
		fmt.Sprintf(
			"%d of %d events    ·    Newest first    ·    Select an event to inspect its target",
			len(lines),
			len(e.records),
		),
	)
}

func (i *Inspector) memoryPage() rasm.Widget {
	m := &i.memory

	m.heap = rasm.Init(&text.Text{})
	m.cache = rasm.Init(&text.Text{})
	m.decode = rasm.Init(&text.Text{})
	m.census = rasm.Init(&list.List{Value: -1, Rows: 5})
	m.census.NoRename = true

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {}, {Grow: 1}},
		Padding: 10,
		Spacing: 9,
		Content: []rasm.Widget{
			rasm.Init(&box.Box{
				Padding: 8,
				Content: []rasm.Widget{
					picture.IconLabel(
						icons.Time(),
						&text.Text{String: "Go process    ·    sampled once per second", Bold: true},
					),
					m.heap,
				},
			}),
			rasm.Init(&box.Box{
				Padding: 8,
				Content: []rasm.Widget{
					picture.IconLabel(icons.ImageData(), &text.Text{String: "Image cache", Bold: true}),
					m.cache,
					m.decode,
				},
			}),
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}},
				Content: []rasm.Widget{
					rasm.Init(&text.Text{String: "Widget counts by type", Bold: true}),
					action("Set baseline", func() {
						m.baseline = i.counts()
						i.sampleMemory()
					}),
					action("Reset", func() {
						m.baseline = nil

						i.sampleMemory()
					}),
					action("Copy counts", func() { i.copyText(strings.Join(m.census.Items, "\n")) }),
				},
			}),
			m.census,
		},
	})
}

func (i *Inspector) memoryDue() bool {
	return i.tabs.Current == memoryTab && time.Now().After(i.next)
}

func (i *Inspector) updateMemory() {
	if i.memoryDue() {
		i.sampleMemory()
	}
}

func (i *Inspector) counts() map[string]int {
	counts := map[string]int{}
	for _, n := range i.nodes {
		counts[name(n)]++
	}

	return counts
}

func (i *Inspector) sampleMemory() {
	m := &i.memory

	m.next = time.Now().Add(time.Second)

	s := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/objects:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/sched/goroutines:goroutines"},
	}
	metrics.Read(s)

	const mb = 1024 * 1024

	setLabel(m.heap, fmt.Sprintf("Heap %.2f MiB     %d objects     %d collections     %d goroutines",
		float64(s[0].Value.Uint64())/mb, s[1].Value.Uint64(), s[2].Value.Uint64(), s[3].Value.Uint64()))

	c := i.ctx.ImageCache().Stats()
	setLabel(m.cache, fmt.Sprintf("%.2f MiB used     %.2f MiB budget     %d entries     %d pending",
		float64(c.Bytes)/mb, float64(c.Budget)/mb, c.Entries, c.Pending))
	setLabel(m.decode, fmt.Sprintf("Decoded %d in %s     Failed %d     Evicted %d",
		c.Decoded, c.DecodeTime.Round(time.Millisecond), c.Failed, c.Evicted))

	counts := i.counts()
	for key := range m.baseline {
		counts[key] += 0
	}

	lines := make([]string, 0, len(counts))

	for k, v := range counts {
		line := fmt.Sprintf("%s      %d", k, v)
		if m.baseline != nil {
			line += fmt.Sprintf("      (%+d)", v-m.baseline[k])
		}

		lines = append(lines, line)
	}

	slices.Sort(lines)
	setRows(m.census, lines)
}

func (i *Inspector) networkRows() {
	n := &i.network

	n.changed = true
	n.inbox = &inbox{pending: make(chan request, 256)}
	n.info = rasm.Init(&text.Text{Muted: true})
	n.detail = rasm.Init(&text.Text{})
	n.rows = rasm.Init(&list.List{Value: -1, Rows: 5, OnChange: i.requestDetail})
	n.rows.NoRename = true
	n.rows.NoUndo = true
	n.chart = rasm.Init(&timeline.Timeline{
		Rows:    5,
		OnRange: n.summary,
		Format: func(seconds float64) string {
			return time.Duration(seconds * float64(time.Second)).Round(time.Microsecond).String()
		},
		OnSelect: func(index int) {
			n.rows.SetValue(float64(index))
			n.rows.ScrollIntoView()
		},
	})
}

func (i *Inspector) networkPage() rasm.Widget {
	i.networkRows()

	n := &i.network
	filter := rasm.Init(&textfield.TextField{
		Live:        true,
		Placeholder: "Filter URL, method or status",
		OnChange: func(s string) {
			n.filter = strings.ToLower(s)

			i.updateNetwork()
		},
	})
	failures := rasm.Init(&checkbox.Checkbox{
		Label: text.Text{String: "Errors only"},
		OnChange: func(on bool) {
			n.errorsOnly = on

			i.updateNetwork()
		},
	})
	clearLog := action("Clear", func() {
		for range len(n.inbox.pending) {
			<-n.inbox.pending
		}

		n.records = nil
		n.inbox.dropped.Store(0)
		i.updateNetwork()
	})

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {}, {Grow: 1}},
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{flex.Portion(1), {}, {}, {}},
				Content: []rasm.Widget{
					filter,
					failures,
					clearLog,
					action("Copy log", func() { i.copyText(strings.Join(n.rows.Items, "\n")) }),
				},
			}),
			n.info,
			n.chart,
			n.rows,
			n.detail,
		},
	})
}

func (i *Inspector) drainRequests() {
	n := &i.network
	for range len(n.inbox.pending) {
		q := <-n.inbox.pending
		n.sequence++

		q.id = n.sequence
		n.records = appendBounded(n.records, q, 500)
		n.changed = true

		if i.tabs.Current == networkTab {
			i.dirty = true
		}
	}
}

func (i *Inspector) updateNetwork() {
	n := &i.network

	n.changed = false

	var selected uint64

	if j := int(n.rows.ScalarValue()); j >= 0 && j < len(n.shown) {
		selected = n.shown[j].id
	}

	clear(n.shown)

	n.shown = n.shown[:0]

	var lines []string

	for _, r := range slices.Backward(n.records) {
		if n.errorsOnly && r.status > 0 && r.status < 400 {
			continue
		}

		status := strconv.Itoa(r.status)
		if r.status == 0 {
			status = "Failed"
		}

		line := fmt.Sprintf("%s     %s     %s     %s", status, r.method, r.elapsed.Round(time.Microsecond), r.url)
		if n.filter != "" && !strings.Contains(strings.ToLower(line), n.filter) {
			continue
		}

		n.shown = append(n.shown, r)
		lines = append(lines, line)
	}

	index := slices.IndexFunc(n.shown, func(q request) bool { return q.id == selected })
	setSelection(n.rows, lines, index)
	n.updateChart()
	n.summary(n.chart.Range())
	i.requestDetail(int(n.rows.ScalarValue()))
}

func (i *Inspector) requestDetail(index int) {
	n := &i.network
	n.chart.Select(index)

	if index < 0 || index >= len(n.shown) {
		setLabel(n.detail, "Connect a Go HTTP client with client.Transport = tools.Transport(client.Transport)")

		if len(n.records) > 0 {
			setLabel(n.detail, "Select a request to inspect its details")
		}

		return
	}

	r := n.shown[index]
	size := "unknown length"

	if r.size >= 0 {
		size = fmt.Sprintf("%d bytes", r.size)
	}

	setLabel(n.detail, fmt.Sprintf("%s    %s    %s    %s", r.protocol, r.mime, size, r.url))
}

func (i *Inspector) pick(on bool) {
	i.trace.Pick = nil
	if on {
		i.tabs.Select(elementsTab)

		i.trace.Pick = func(n *rasm.Base) {
			i.picked = n
			i.trace.Pick = nil
			i.dirty = true
		}
	}

	i.dirty = true
	i.syncHighlight()
}

func (i *Inspector) syncHighlight() {
	n := i.Selected
	if i.hideSelection {
		n = nil
	}

	if i.trace.Pick != nil {
		n = i.ctx.InspectAt(i.ctx.PointerX, i.ctx.PointerY)
	} else if i.tabs.Current == elementsTab && i.tree.Hovered() {
		if item := i.tree.Row(i.tree.Hot); item != nil {
			n, _ = item.Data.(*rasm.Base)
		}
	}

	i.picker.SetValueSilent(scalar.Btof(i.trace.Pick != nil))

	bounds := i.visibleBounds(n)
	if n != i.highlight || bounds != i.lastBox {
		i.highlight, i.lastBox = n, bounds
		i.repaint()
	}
}

func (i *Inspector) repaint() {
	i.ctx.FullDirty = true
	i.ctx.Request()
}

func (i *Inspector) clearFlashes(now time.Time) {
	if i.flashUntil.IsZero() || now.Before(i.flashUntil) {
		return
	}

	i.flashUntil = time.Time{}
	i.clearing = true
	i.repaint()
}

func (i *Inspector) visibleBounds(n *rasm.Base) image.Rectangle {
	if n == nil || !n.AnimationVisible() || n.Ctx() != i.ctx {
		return image.Rectangle{}
	}

	b := rasm.Pixels(0, 0, i.ctx.WinW, i.ctx.WinH)
	for a := range n.Lineage() {
		b = b.Intersect(rasm.NodeRect(a))
		if g := a.Geom; g != nil && g.HasClip {
			b = b.Intersect(g.Clip)
		}

		if a == i.ctx.Root() && i.ctx.Layers.Bounds(a) == (rasm.Rect{}) {
			b.Min.Y = max(b.Min.Y, i.ctx.HeaderHeight())
		}

		if _, index := i.ctx.Layers.Position(a); index >= 0 {
			break
		}
	}

	return b
}

func (i *Inspector) drawOverlay(rd *rasm.Renderer) {
	if i.outlines {
		for _, n := range i.nodes {
			if b := i.visibleBounds(n); !b.Empty() && rd.ClipVisible(b) {
				frame(rd, b, 1, [4]float32{0.78, 0.48, 1, 0.85})
			}
		}
	}

	if i.damage && !i.clearing && len(i.Last.Regions) > 0 {
		if i.flashUntil.IsZero() {
			i.flashUntil = time.Now().Add(250 * time.Millisecond)
		}

		frame(rd, i.Last.Regions[len(i.Last.Regions)-1], 2, [4]float32{0.1, 1, 0.4, 1})
	}

	n := i.highlight
	b := i.visibleBounds(n)

	if b.Empty() {
		return
	}

	tint(rd, b, [4]float32{0.15, 0.55, 1, 0.32})

	if s := guttersOf(n); s != nil && s.Padding > 0 {
		content := rasm.Pixels(n.X+s.Padding, n.Y+s.Padding, n.W-2*s.Padding, n.H-2*s.Padding)
		inside := content.Intersect(b)

		if !inside.Empty() {
			frame(rd, inside, 2, [4]float32{0.42, 1, 0.53, 1})
		}
	}

	frame(rd, b, 2, [4]float32{0.18, 0.7, 1, 1})
	i.drawTag(rd, n, b)
}

func (i *Inspector) drawTag(rd *rasm.Renderer, n *rasm.Base, b image.Rectangle) {
	s := fmt.Sprintf("%s   %d × %d", name(n), n.W, n.H)
	h := rd.Unit() + 6
	w := int(i.tag.Width(rd, s)) + 20
	x := max(0, min(b.Min.X, i.ctx.WinW-w))
	y := b.Min.Y - h - 3

	if y < 0 {
		y = max(0, min(b.Max.Y+3, i.ctx.WinH-h))
	}

	tag := rasm.Pixels(x, y, w, h)
	tint(rd, tag, [4]float32{0.06, 0.1, 0.16, 0.98})
	i.tag.SetText(s)
	rasm.Arrange(i.tag, float32(x+rd.Pad()), float32(y), float32(w-2*rd.Pad()), float32(h), rd)
	i.tag.Draw(rd)
}

func (i *Inspector) renderingPage() rasm.Widget {
	i.paintInfo = rasm.Init(&text.Text{Bold: true})
	i.regions = rasm.Init(&list.List{Value: -1, Rows: 5})
	i.regions.NoRename = true

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {}, {}, {Grow: 1}},
		Padding: 10,
		Spacing: 10,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Application overlays", Bold: true}),
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					rasm.Init(&checkbox.Checkbox{
						Label: text.Text{String: "Highlight selection"},
						Value: 1,
						OnChange: func(on bool) {
							i.hideSelection = !on
							i.syncHighlight()
						},
					}),
					rasm.Init(&checkbox.Checkbox{
						Label: text.Text{String: "Widget boundaries"},
						OnChange: func(on bool) {
							i.outlines = on
							i.repaint()
						},
					}),
					rasm.Init(&checkbox.Checkbox{
						Label: text.Text{String: "Flash paint borders"},
						OnChange: func(on bool) {
							i.damage = on
							i.flashUntil = time.Time{}
							i.repaint()
						},
					}),
					action("Repaint window", i.repaint),
				},
			}),
			rasm.Init(&text.Text{
				String: "Blue: selected bounds     Green inset: content inside padding     Purple: widget edges",
				Muted:  true,
			}),
			i.paintInfo,
			i.regions,
		},
	})
}

func (i *Inspector) updateRendering() {
	setLabel(i.paintInfo, fmt.Sprintf("Last frame    %d regions    %d pixels    %d layout passes    %d draws",
		len(i.Last.Regions), i.Last.Pixels, i.Last.Layouts, i.Last.Draws))

	rows := make([]string, 0, len(i.Last.Regions))

	for j, r := range i.Last.Regions {
		rows = append(
			rows,
			fmt.Sprintf(
				"#%d      x %d    y %d       %d × %d       %d px",
				j+1,
				r.Min.X,
				r.Min.Y,
				r.Dx(),
				r.Dy(),
				r.Dx()*r.Dy(),
			),
		)
	}

	setRows(i.regions, rows)
}

func (i *Inspector) performancePage() rasm.Widget {
	p := &i.performance

	p.changed = true
	p.chart = rasm.Init(&viewport.Viewport{OnPress: p.pressChart, Fallback: p.drawChart})

	p.chart.Meta = rasm.Metadata{Name: "frame timeline", Flags: rasm.FlagInteractive, Cursor: input.CursorHand}
	p.chart.SetTooltip(tooltip.Text("Click a bar to locate its frame in the table"))

	p.summary = rasm.Init(&text.Text{Bold: true})
	p.rows = rasm.Init(&table.Table[*frameSample]{
		Columns: frameColumns(),
		Rows:    4,
		OnChange: func(index int) {
			p.selected = p.samples[index]
			p.chart.Invalidate()
		},
	})
	p.rows.SortBy(0, true)
	p.rows.SetFilter(func(s *frameSample) bool { return s.visible })

	return rasm.Init(&column.Column{
		Items:   []flex.Item{{}, {}, {}, {}, {Grow: 1}},
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{{}, {}, {}, flex.Portion(1)},
				Content: []rasm.Widget{
					rasm.Init(
						&toggle.Toggle{
							Label:    text.Text{String: "Pause recording"},
							OnChange: func(on bool) { p.paused = on },
						},
					),
					action("Clear", func() {
						p.recording = nil

						i.updatePerformance()
					}),
					action("Copy CSV", i.copyFrames),
					p.summary,
				},
			}),
			p.chart,
			rasm.Init(&row.Row{
				Items:   []flex.Item{{}, {}, {}, {}, flex.Portion(1)},
				Spacing: 10,
				Content: []rasm.Widget{
					legend("Layout", color.NRGBA{77, 179, 255, 255}),
					legend("Paint", color.NRGBA{171, 115, 255, 255}),
					legend("Submit", color.NRGBA{255, 168, 64, 255}),
					legend("Other", color.NRGBA{148, 166, 179, 255}),
					rasm.Init(&text.Text{String: "60 Hz budget  ·  16.67 ms", Muted: true, Align: rasm.AlignRight}),
				},
			}),
			i.frameFilters(),
			p.rows,
		},
	})
}

func (i *Inspector) frameFilters() rasm.Widget {
	p := &i.performance
	headers := p.rows.Headers[1:]

	p.metric = rasm.Init(&dropdown.Dropdown{
		Label:    "Filter",
		Items:    headers,
		Initial:  headers[0],
		OnChange: func(string) { i.updatePerformance() },
	})
	p.minimum = rasm.Init(&number.Number{
		Label:     text.Text{String: "Minimum"},
		Vmin:      0.0,
		HasMin:    true,
		Precision: 3,
		OnChange:  func(float64) { i.updatePerformance() },
	})

	slow := rasm.Init(&checkbox.Checkbox{
		Label: text.Text{String: "Over budget only"},
		OnChange: func(on bool) {
			p.slowOnly = on

			i.updatePerformance()
		},
	})

	return rasm.Init(&row.Row{
		Items: []flex.Item{flex.Portion(1), flex.Portion(1), {}, {}},
		Content: []rasm.Widget{
			p.metric,
			p.minimum,
			slow,
			action("Reset filters", func() {
				p.metric.SetValueSilent(0)
				p.minimum.SetValueSilent(0)
				slow.SetValueSilent(0)

				p.slowOnly = false

				i.updatePerformance()
			}),
		},
	})
}

func (i *Inspector) recordFrame() {
	i.changed = true

	s := i.Last

	s.Regions = nil
	i.sequence++

	i.recording = appendBounded(i.recording, &frameSample{Stats: s, id: i.sequence}, 180)
}

func (i *Inspector) updatePerformance() {
	p := &i.performance

	p.changed = false
	clear(p.samples)

	p.samples = append(p.samples[:0], p.recording...)
	p.chart.Invalidate()

	col := int(p.metric.Value) + 1
	minimum := p.minimum.Value

	if col <= 4 {
		minimum *= float64(time.Millisecond)
	}

	var (
		total, peak time.Duration
		slow        int
	)

	for _, s := range p.samples {
		total += s.Elapsed

		peak = max(peak, s.Elapsed)

		if s.Elapsed > time.Second/60 {
			slow++
		}

		s.visible = (!p.slowOnly || s.Elapsed > time.Second/60) && float64(s.values()[col]) >= minimum
	}

	p.rows.SetData(p.samples)

	if p.selected != nil {
		p.rows.Select(slices.Index(p.samples, p.selected))

		if p.rows.Selected() < 0 {
			p.selected = nil
		}
	}

	avg := total / time.Duration(max(1, len(p.samples)))
	setLabel(p.summary, fmt.Sprintf("%d/%d shown    All frames: avg %s    max %s    %d over budget",
		p.rows.Len(), len(p.samples), avg.Round(time.Microsecond), peak.Round(time.Microsecond), slow))
}

func (i *Inspector) copyFrames() {
	var csv strings.Builder

	csv.WriteString("frame,elapsed_ns,layout_ns,paint_ns,submit_ns,layouts,draws,pixels\n")

	for j := range i.performance.rows.Len() {
		s := i.performance.rows.Row(j)
		fmt.Fprintf(
			&csv,
			"%d,%d,%d,%d,%d,%d,%d,%d\n",
			s.id,
			s.Elapsed,
			s.Layout,
			s.Paint,
			s.Submit,
			s.Layouts,
			s.Draws,
			s.Pixels,
		)
	}

	i.copyText(csv.String())
}

func (i *Inspector) newPanelContext() *rasm.Context {
	panelCtx := rasm.NewContext(i.Panel)
	menu.Bind(panelCtx)
	panelCtx.Bind("ctrl+shift+c", func() { i.pick(i.trace.Pick == nil) })
	panelCtx.Bind("escape", func() { i.pick(false) })
	panelCtx.Bind("ctrl+f", func() {
		i.tabs.Select(elementsTab)
		i.search.Activate()
	})

	return panelCtx
}

func appendBounded[T any](items []T, item T, limit int) []T {
	if len(items) == limit {
		copy(items, items[1:])

		items = items[:limit-1]
	}

	return append(items, item)
}

func name(n *rasm.Base) string {
	if n == nil {
		return "—"
	}

	if n.Meta.Name == "" {
		return fmt.Sprintf("%T", n.Widget())
	}

	return n.Meta.Name
}

func setLabel(l *text.Text, s string) {
	if l.String != s {
		l.SetText(s)
	}
}

func action(title string, fn func()) *button.Button {
	var icon icons.Icon

	switch {
	case strings.HasPrefix(title, "Copy"):
		icon = icons.Copydown()
	case title == "Clear":
		icon = icons.X()
	case strings.HasPrefix(title, "Reset"):
		icon = icons.LoopBack()
	case title == "Run":
		icon = icons.Play()
	}

	return rasm.Init(&button.Button{String: title, Icon: icon, OnClick: fn})
}
