// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type console struct {
	log    *logview.LogView
	prompt *text.Text
}

// Log appends an application message to the open console on the UI goroutine.
func (w *Window) Log(message string) {
	if w.view != nil {
		w.view.write(message)
	}
}

func (i *Inspector) consolePage() rasm.Widget {
	i.log = logview.New(logview.Opt{Rows: 5, Fill: true, Limit: 1000})
	i.prompt = text.New("›", "", text.Opt{Placeholder: "Enter a command and press Return", Live: true, Events: true})
	rasm.On(i.prompt, rasm.Handlers{Submit: func(rasm.Widget, float64, float64) {
		if edit := i.prompt.Edit; edit != nil {
			line := edit.Text

			edit.Text = ""

			i.command(line)
		}
	}})

	filter := text.New("", "", text.Opt{Placeholder: "Filter output", Live: true, OnChange: i.log.SetFilter})
	i.command("help")

	return column.New(column.Opt{Padding: 8, Spacing: new(8)},
		row.New(row.Opt{}, filter, action("Clear", i.log.Clear), action("Copy", i.copyLog)),
		i.log, row.New(row.Opt{}, i.prompt, action("Run", func() {
			i.command(i.prompt.Text)
			i.prompt.SetTextValue("")
		}), action("Help", func() { i.command("help") })))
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
		i.write(i.status.Text)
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
		i.write(fmt.Sprintf("%d children", len(n.Kids)))

		for j, k := range n.Kids {
			i.write(fmt.Sprintf("[%d]  %s", j, caption(k)))
		}
	}
}
