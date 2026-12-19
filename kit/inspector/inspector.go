// SPDX-License-Identifier: GPL-3.0-or-later

// Package inspector observes a context on its UI thread and displays a selectable software preview.
package inspector

import (
	"fmt"
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
)

// Stats describes the last frame, counting widget draw calls and clipped paint areas.
type Stats struct {
	Elapsed                time.Duration
	Layouts, Draws, Pixels int
	Regions                []kit.Rect
}

// Inspector observes one tree; mount its panel in a separate context on the same thread.
type Inspector struct {
	Panel                       *column.Column
	Selected                    *kit.Base
	Last                        Stats
	Strict                      bool
	ctx                         *kit.Context
	trace                       kit.Trace
	stack                       []kit.Phase
	start                       time.Time
	clips                       map[*kit.Base][4]int
	events                      []string
	nodes                       []*kit.Base
	tree                        *list.List
	info, focus, stats, history *label.Label
	preview                     *preview
	raster                      *gpu.Raster
}

// Attach reserves the context's trace slot until Close; refresh after rendering the target.
func Attach(ctx *kit.Context, r *gpu.Raster) *Inspector {
	if ctx.Trace != nil {
		panic("inspector: trace already installed")
	}
	i := &Inspector{ctx: ctx, raster: r, clips: make(map[*kit.Base][4]int)}
	i.trace = kit.Trace{Phase: i.phase, Region: i.region, Draw: i.draw, Event: i.event}
	i.tree = list.New(nil, -1, list.Opt{Rows: 6, OnChange: i.selectRow})
	i.info = label.New("", label.Opt{})
	i.focus = label.New("", label.Opt{})
	i.stats = label.New("", label.Opt{})
	i.history = label.New("", label.Opt{})

	i.preview = &preview{i: i}
	kit.InitBase(i.preview)
	i.preview.Meta = kit.Metadata{Name: "preview", Flags: kit.ClsInteractive}
	i.Panel = column.New(column.Opt{}, i.preview, i.tree, i.info, i.focus, i.stats, i.history)
	ctx.Trace = &i.trace
	i.Refresh()

	return i
}

// Close detaches the observer without disturbing a replacement trace.
func (i *Inspector) Close() {
	if i.ctx.Trace == &i.trace {
		i.ctx.Trace = nil
	}
}

// Refresh rebuilds the tree and labels after an input or render pass.
func (i *Inspector) Refresh() {
	i.nodes = nil
	var names []string
	var visit func(*kit.Base, int)
	visit = func(n *kit.Base, depth int) {
		if n == nil {
			return
		}
		i.nodes = append(i.nodes, n)

		names = append(names, strings.Repeat("  ", depth)+name(n))
		for _, child := range n.Kids {
			visit(child, depth+1)
		}
	}
	c := i.ctx
	visit(c.Header(), 0)
	visit(c.Root, 0)

	for _, p := range c.Popups {
		visit(p, 0)
	}
	i.tree.SetItems(names)
	i.selectNode(i.Selected)
	i.focus.SetText(fmt.Sprintf("Focus: %s   Grab: %s   Hover: %s", name(c.Focus), name(c.Grab), name(c.Hover)))
	s := i.Last
	i.stats.SetText(
		fmt.Sprintf(
			"%s   layouts: %d   draws: %d   damage: %d px",
			s.Elapsed.Round(time.Microsecond),
			s.Layouts,
			s.Draws,
			s.Pixels,
		),
	)
	i.history.SetText(strings.Join(i.events, " → "))
}

func (i *Inspector) selectRow(index int) {
	if index >= 0 && index < len(i.nodes) {
		i.selectNode(i.nodes[index])
	}
}

func (i *Inspector) selectNode(n *kit.Base) {
	index := -1

	for j, node := range i.nodes {
		if node == n {
			index = j
			break
		}
	}
	i.tree.SetValueInitial(float64(index))
	i.tree.Invalidate()
	i.preview.Invalidate()
	if index < 0 {
		i.Selected = nil
		i.info.SetText("Select a widget in the preview or tree")

		return
	}
	i.Selected = n
	text := fmt.Sprintf("%s   (%d,%d) %d×%d", name(n), n.X, n.Y, n.W, n.H)
	if s, ok := n.Widget.(interface{ StackState() *kit.StackLayout }); ok {
		text += fmt.Sprintf("   padding: %d", s.StackState().Padding)
	}
	if clip, ok := i.clips[n]; ok {
		text += fmt.Sprintf("   clip: %v", clip)
	}
	i.info.SetText(text)
}

func (i *Inspector) phase(p kit.Phase, begin bool) {
	if !begin {
		i.stack = i.stack[:len(i.stack)-1]
		if p == kit.PhaseFrame && len(i.stack) == 0 {
			i.Last.Elapsed = time.Since(i.start)
		}

		return
	}
	if i.Strict && len(i.stack) > 0 && (p == kit.PhaseFrame || i.stack[len(i.stack)-1] == kit.PhasePaint) {
		panic("inspector: reentrant " + string(p))
	}
	if p == kit.PhaseFrame && len(i.stack) == 0 {
		i.start = time.Now()
		i.Last = Stats{Regions: i.Last.Regions[:0]}
		clear(i.clips)
	}
	if p == kit.PhaseLayout {
		i.Last.Layouts++
	}
	i.stack = append(i.stack, p)
}

func (i *Inspector) region(r kit.Rect) {
	i.Last.Regions = append(i.Last.Regions, r)
	i.Last.Pixels += r.W() * r.H()
}

func (i *Inspector) draw(n *kit.Base, clip [4]int) {
	i.Last.Draws++
	i.clips[n] = clip
}

func (i *Inspector) event(n *kit.Base, e kit.Event) {
	if len(i.events) == 4 {
		i.events = i.events[1:]
	}
	i.events = append(i.events, fmt.Sprintf("%s:%T", name(n), e))
}

func name(n *kit.Base) string {
	if n == nil {
		return "—"
	}

	return n.Meta.Name
}
