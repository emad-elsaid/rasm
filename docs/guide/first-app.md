# Build a to-do app

This tutorial builds a small interactive app one step at a time. It introduces
the library's usual path: create widgets, arrange them in a tree, respond to
callbacks, and run the app.

You need Go 1.27.4 or newer. A native window needs Linux with X11/XWayland or
Wayland; the live example below also runs in the browser.

## 1. Create the module

In a new directory:

```bash
mkdir todo
cd todo
go mod init example.com/todo
go get github.com/emad-elsaid/bui-go
```

The first five snippets are the body of `main`. Start with these imports:

```go
import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)
```

Create `main.go`. The first version is a static window:

::: example todo-step-1
:::

`app.NewAppWith` builds the app and root tree; here it also sets a compact window
size for the live preview. Widgets come from feature packages such as
`kit/widgets/controls`, which you import explicitly.

## 2. Arrange the controls

Add a text field and a button in a row, then put that row under the heading:

::: example todo-step-2
:::

`kit.NewRow` and `kit.NewColumn` are containers. They are nodes in the same tree as
buttons and labels. The parent controls how its children are arranged.

## 3. Add a task on click

Give the Add button a click callback and append a task to a column. For now,
every click adds the same “New task”; the next step connects the text field:

::: example todo-step-3
:::

Callbacks run on the app's event-loop goroutine, so they can update the tree
directly. No separate data-binding layer is required.

## 4. Use the text field

Keep the same heading, input, button, and task list. Capture the input's current
value in Go state, then have Add use that value instead of a fixed string. The
field starts with “Plan the week” so the new value is visible; edit it before
clicking Add to try a different task:

::: example todo-step-4
:::

This step needs `"strings"` from the standard library to ignore titles that
contain only whitespace.

Try adding a task in the canvas. The callback updates the existing node tree;
the context notices the change and redraws the affected area.

## 5. Add task descriptions

Add an optional description field and show its text inside each task card. The
heading, title input, Add button, and task list are all still there:

::: example todo-step-5
:::

## 6. Mark tasks complete

Add `github.com/emad-elsaid/bui-go/kit` to the imports for the task card’s node.
From here on, put the snippet at package level and call `buildApp` from `main`:

```go
func main() {
    app := buildApp()
    defer app.Close()
    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

Keep the same card and add a checkbox beside it. The checkbox callback stores
completion as ordinary Go state:

::: example todo-step-6
:::

## 7. Delete a task

Add a Delete button to each card. A `kit.Widget` reference lets the callback
remove that exact card from its parent list:

::: example todo-step-7
:::

## 8. Reorder tasks

Add Up and Down buttons to each task card. The node and Go slice move together,
while the existing checkbox and Delete button keep working:

::: example todo-step-8
:::

## 9. Polish the task manager

Now add a completion summary, sample tasks, scrollable cards, and the Daybook
styling. All controls and fields from the previous step remain:

::: example todo
:::

The summary uses `fmt` to format its count. The final app also imports `kit` to
keep each task's node alongside its data.

Try adding a task, marking it complete, deleting it, and moving it up or down.
The final app also uses a scrollable task list and themed cards.

`SetText` updates the completion summary without triggering an input callback.
The finished source is
[`docs/examples/todo/main.go`](https://github.com/emad-elsaid/bui-go/blob/main/docs/examples/todo/main.go).
Copy its app code into your module to keep building on your own.

Each preview runs the compiled Go example in its own browser canvas. A canvas
starts when it scrolls near the page and keeps its Go runtime until you reload,
so reload the page to release memory used by the examples.

## 10. Test without opening a window

The same tree can render headlessly. A test can create the app, render once to
lay out its nodes, drive input through its context, and assert on Go state:

```go
func TestAddButton(t *testing.T) {
	added := false
	button := controls.NewButton("Add", controls.ButtonOpts{
		OnClick: func() { added = true },
	})
	app := app.NewAppWith("To-do", [2]int{420, 320}, app.AppOpts{}, button)
	defer app.Close()

	app.RenderRaster(420, 320, true)
	x, y := button.X+button.W/2, button.Y+button.H/2
	app.Ctx.Press(x, y, 0)
	app.Ctx.Release(x, y, 0)

	if !added {
		t.Fatal("button callback did not run")
	}
}
```

Import `testing`, `kit/app` and `kit/widgets/controls` in the test file. See
[Headless Testing](/guide/testing) for pixel checks and more input methods.

## What you built

The widgets form a `kit.Widget` tree. A `kit.Context` lays it out, dispatches
input and tracks which areas need redrawing. `app.App` connects that context to a
window and its event loop. The widget API builds this same tree; it does not
replace the renderer or widget system.

Continue with [How the pieces fit](/guide/how-it-fits), then the
[Visual Tour](/guide/tour) or [Events and State](/guide/events).
