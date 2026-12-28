// SPDX-License-Identifier: GPL-3.0-or-later

// Command chat demonstrates a streaming conversation with an offline provider.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

type block struct {
	text string
	user bool
}

type chat struct {
	history *virtuallist.VirtualList
	recent  menu.RecentSearches
	prompt  *autocomplete.Autocomplete
	action  *button.Button
	latest  *markdown.Markdown
	blocks  []block
	produce func(string, chan<- string, <-chan struct{})
	cancel  func()
}

func main() {
	c := &chat{produce: generate}
	a := app.New()

	defer a.Close()
	defer c.stop()

	win := a.NewWindowWith("Chat", [2]int{780, 680}, app.Opts{}, c.view(c.message))
	win.Ctx.FocusNode(c.prompt)

	if err := a.Run(); err != nil {
		log.Print(err)
	}
}

func (c *chat) view(build func(int) rasm.Widget) *column.Column {
	c.blocks = []block{
		{text: "### Offline chat\nSend a message for a sample Go response, or try `/table` or `/long`."},
	}

	c.history = rasm.Init(&virtuallist.VirtualList{Count: len(c.blocks), Build: build, FollowEnd: true, Estimate: 80})
	c.prompt = rasm.Init(&autocomplete.Autocomplete{Rows: 2, OnSubmit: c.send, Suggestions: suggest})
	c.prompt.SetGrow(true)
	c.prompt.SetMaxHeight(160)

	c.action = rasm.Init(&button.Button{
		Caption: text.Text{Text: "Send"},
		OnClick: func() {
			if c.cancel != nil {
				c.stop()

				return
			}

			c.send(c.prompt.TextValue())
		},
	})

	header := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Simulated provider", Bold: true}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Commands   Ctrl+Shift+P"}, OnClick: c.commands}),
		},
	})
	footer := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Enter to send · Shift+Enter for a new line", Muted: true}),
			c.action,
		},
	})

	root := rasm.Init(&column.Column{
		Padding: 8, Spacing: 6, Items: []flex.Item{{}, {Grow: 1}},
		Content: []rasm.Widget{header, c.history, c.prompt, footer},
	})

	root.SetEvents(true)
	rasm.On(root, rasm.Handlers{Key: func(_ rasm.Widget, _, key string, mods int) {
		if input.Matches("ctrl+shift+p", mods, key) {
			root.Ctx().KeyTaken()
			c.commands()
		}
	}})

	return root
}

func (c *chat) message(i int) rasm.Widget {
	b := c.blocks[i]
	if b.user {
		return rasm.Init(&richtext.Richtext{
			Runs: []richtext.Run{
				{Text: "You\n", Bold: true}, {Text: b.text + "\n"},
			},
		})
	}

	doc := rasm.Init(&markdown.Markdown{Source: b.text})
	if i == len(c.blocks)-1 {
		c.latest = doc
	}

	return doc
}

func (c *chat) commands() {
	menu.OpenPalette(c.history.Ctx(), []menu.Item{
		{Text: "Jump to latest", OnClick: c.history.ScrollToEnd},
		{Text: "Stop response", Disabled: c.cancel == nil, OnClick: c.stop},
		{Text: "Load 10,000 older messages", OnClick: c.prepend},
		{Text: "Clear conversation", OnClick: func() {
			c.stop()

			c.blocks = []block{{text: "### New conversation"}}
			c.history.SetCount(1)
			c.history.Refresh(0)
		}},
	}, &c.recent)
}

func (c *chat) prepend() {
	older := make([]block, 10000, 10000+len(c.blocks))
	for i := range older {
		older[i] = block{text: fmt.Sprintf("Earlier message %d\n", i+1), user: i%2 == 0}
	}

	c.blocks = append(older, c.blocks...)
	c.history.Prepend(len(older))
}

func (c *chat) send(prompt string) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || c.cancel != nil {
		return
	}

	c.prompt.SetTextValue("")

	c.blocks = append(c.blocks, block{text: prompt, user: true}, block{text: "### Assistant\n"})
	c.history.SetCount(len(c.blocks))
	c.history.ScrollToEnd()
	c.action.Caption.SetText("Stop")

	c.latest = nil
	c.cancel = stream(c.history.Ctx().Host, reply(prompt), c.produce, c.selecting, func(batch string, done bool) {
		if batch != "" {
			c.appendBatch(batch)
		}

		if done {
			c.cancel = nil
			c.action.Caption.SetText("Send")
		}
	})
}

func (c *chat) selecting() bool {
	ctx := c.history.Ctx()
	if c.latest == nil || ctx.Focus == nil || !ctx.Focus.IsWithin(&c.latest.Base) {
		return false
	}

	selection, ok := ctx.Focus.Widget().(*richtext.Richtext)

	return ctx.Grab != nil || ok && selection.SelectedText() != ""
}

// The simulated provider uses blank lines only between independent Markdown blocks.
func (c *chat) appendBatch(batch string) {
	i := len(c.blocks) - 1
	parts := strings.Split(c.blocks[i].text+batch, "\n\n")

	c.blocks[i].text = parts[0]
	c.history.Refresh(i)

	for _, part := range parts[1:] {
		c.blocks = append(c.blocks, block{text: part})
	}

	c.history.SetCount(len(c.blocks))
}

func (c *chat) stop() {
	if c.cancel != nil {
		c.cancel()

		c.cancel = nil
		c.action.Caption.SetText("Send")
	}
}

func suggest(trigger rune, query string) []string {
	if trigger != '/' {
		return nil
	}

	var matches []string

	for _, name := range []string{"code", "table", "long"} {
		if query != name && strings.HasPrefix(name, query) {
			matches = append(matches, name)
		}
	}

	return matches
}

func reply(prompt string) string {
	switch prompt {
	case "/table":
		return "| Stage | Owner |\n| --- | --- |\n| Generate tokens | Worker |\n| Render messages | UI loop |"
	case "/long":
		var paragraphs [40]string

		for i := range paragraphs {
			paragraphs[i] = fmt.Sprintf(
				"**%02d** · Scroll up to pause following. Use the command palette to jump back.",
				i+1,
			)
		}

		return strings.Join(paragraphs[:], "\n\n")
	default:
		return fmt.Sprintf("Your prompt contains **%d words**. This demo passes text through a channel:\n\n"+
			"```go\ntokens := make(chan string, 32)\ngo generate(reply, tokens, stop)\n```\n\n"+
			"The UI reads a batch on each timer tick.", len(strings.Fields(prompt)))
	}
}
