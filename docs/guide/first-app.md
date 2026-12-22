# Build a to-do app

This tutorial builds a small interactive app one step at a time. It introduces
the library's usual path: create widgets, arrange them in a tree, respond to
callbacks, and run the app.

You need Go 1.27.5 or newer to run the app on your desktop.
On Linux, use Wayland, X11, or XWayland. You can also run the app on macOS
or try the live example in your browser.

## 1. Create the module

In a new directory:

```bash
mkdir todo
cd todo
go mod init example.com/todo
go get github.com/emad-elsaid/rasm
```

The first five snippets are the body of `main`. Start with these imports:

```go
import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/label"
)
```

Create `main.go`. The first version is a static window:

::: example todo-step-1
:::

`app.New()` creates the app. `a.NewWindowWith` builds the window and its root tree. Here it also sets a compact window
size for the live preview. Import each widget from `github.com/emad-elsaid/rasm/widgets/<name>` as you need it.

## 2. Arrange the controls

Import `text`, `button`, and `row`. Add a text field and a button in a row under the heading:

::: example todo-step-2
:::

`row.New` and `column.New` create containers. Like buttons and labels, each
container forms a node in the tree. It arranges its own children.

## 3. Add a task on click

Import `box`, `column`, and `scroll`. Give the Add button a click callback
that appends a task to a column. Each click adds the same task until you
connect the text field in the next step:

::: example todo-step-3
:::

Callbacks run on the app's event-loop goroutine, so they can update the tree
directly. You don't need a separate data-binding layer.

## 4. Use the text field

Keep the same heading, input, button, and task list. Capture the input's current
value in Go state, then have Add use that value instead of a fixed string. The
field starts with “Plan the week.” Edit it before
clicking Add to try a different task:

::: example todo-step-4
:::

This step needs `"strings"` from the standard library to ignore titles that
contain only whitespace.

Try adding a task in the canvas. The callback updates the existing node tree.
The context detects the change and redraws the affected area.

## 5. Add task descriptions

Import `textarea`. Add an optional description field and show its text inside each task card. The
heading, title input, Add button, and task list are all still there:

::: example todo-step-5
:::

## 6. Mark tasks complete

Import `checkbox` and `github.com/emad-elsaid/rasm` for the task card.
From here on, put the snippet at package level and call `buildWindow` from `main`:

```go
func main() {
    a := app.New()
    buildWindow(a)
    defer a.Close()
    if err := a.Run(); err != nil {
        panic(err)
    }
}
```

Keep the same card and add a checkbox beside it. The checkbox callback stores
completion as ordinary Go state:

::: example todo-step-6
:::

## 7. Delete a task

Add a Delete button to each card. A `rasm.Widget` reference lets the callback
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

The summary uses `fmt` to format its count. The final app also imports `rasm` to
keep each task's node alongside its data.

Try adding a task, marking it complete, deleting it, and moving it up or down.
The final app also uses a scrollable task list and themed cards.

`SetText` updates the completion summary without triggering an input callback.
The finished source is
[`docs/examples/todo/main.go`](https://github.com/emad-elsaid/rasm/blob/main/docs/examples/todo/main.go).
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
	button := button.New("Add", button.Opt{
		OnClick: func() { added = true },
	})
	a := app.New()
	window := a.NewWindowWith("To-do", [2]int{420, 320}, app.Opts{}, button)
	defer a.Close()

	window.RenderRaster(420, 320, true)
	x, y := button.X+button.W/2, button.Y+button.H/2
	window.Ctx.Press(x, y, 0)
	window.Ctx.Release(x, y, 0)

	if !added {
		t.Fatal("button callback did not run")
	}
}
```

Import `testing`, `app` and `widgets/button` in the test file. See
[Headless Testing](/guide/testing) for pixel checks and more input methods.

## What you built

The widgets form a `rasm.Widget` tree. A `rasm.Context` lays it out, dispatches
input, and tracks which areas need redrawing. `app.Window` connects the context to the shared event loop. The widget API uses the same tree and renderer.

Continue with [How the pieces fit](/guide/how-it-fits), then the
[Visual Tour](/guide/tour) or [Events and State](/guide/events).
