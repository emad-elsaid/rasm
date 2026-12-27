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

If an import or constructor differs in your version, run `go list -m -json github.com/emad-elsaid/rasm`.
Open `docs/examples/` under the path in `Dir` to find the matching source for each step.

Save this complete program as `main.go`:

<<< @/examples/todo-step-1/main.go

<ExamplePlayer name="todo-step-1" />

Run these commands after saving each step:

```bash
go mod tidy
go run .
```

`app.New()` creates the app. `a.NewWindowWith` uses your column as the root widget. The column sets the padding and spacing.
The `example.Run(window)` helper runs the app and closes it when the event loop ends.

For steps 2 through 5, replace the code inside `main` before `example.Run(window)`.
Keep that final call. Add each new widget import using `github.com/emad-elsaid/rasm/widgets/<name>`.

## 2. Arrange the controls

Import `button`, `flex`, `row`, and `textfield`. Add a text field and a button in a row under the heading:

::: example todo-step-2
:::

`row.Row` places the field and button side by side. The button keeps its natural width,
and the field fills the rest of the row. The next step connects the button to the list.

## 3. Add a task on click

Import `box` and `scroll`. Give the Add button a click callback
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

Add the `checkbox` widget import and remove the `docs/examples/example` import.
Replace the entire `main` function with this one:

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

Paste the following types and functions below `main`. The checkbox stores its state in `todoTask.done`.
In steps 7 through 9, replace everything below `main` with the new snippet.

::: example todo-step-6
:::

## 7. Delete a task

Each task stores its card in `view` as a `*box.Box`. The Delete button removes
that card from the column and the task from the Go slice:

::: example todo-step-7
:::

## 8. Reorder tasks

Add Up and Down buttons to each task card. The node and Go slice move together,
while the existing checkbox and Delete button keep working:

::: example todo-step-8
:::

## 9. Polish the task manager

Add these imports to the existing import block:

```go
"fmt"

"github.com/emad-elsaid/rasm/colors"
"github.com/emad-elsaid/rasm/icons"
"github.com/emad-elsaid/rasm/widgets/panel"
"github.com/emad-elsaid/rasm/widgets/tooltip"
```

The final version adds a completion count, sample tasks, and a collapsible input panel.
It replaces the Up, Down, and Delete labels with icons:

::: example todo
:::

Add a task and mark it complete. The summary should change from **1 complete · 4 tasks**
to **2 complete · 4 tasks**. Move the task up, then delete it.

`SetText` updates the completion summary without triggering an input callback.
The finished source is
[`docs/examples/todo/main.go`](https://github.com/emad-elsaid/rasm/blob/main/docs/examples/todo/main.go).
Copy its app code into your module to keep building on your own.

Each preview runs the compiled Go example in its own browser canvas. A canvas
starts when it scrolls near the page and keeps its Go runtime until you reload,
so reload the page to release memory used by the examples.

## 10. Test without opening a window

Create `main_test.go` next to `main.go`. This standalone test renders a single button,
clicks its center, and checks that the callback ran:

```go
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/text"
	"testing"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/button"
)

func TestAddButton(t *testing.T) {
	added := false
	button := rasm.Init(&button.Button{Caption: text.Text{Text: "Add"}, OnClick: func() { added = true }})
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

Run `go test .` from your module directory. See
[Headless Testing](/guide/testing) for pixel checks and more input methods.

## What you built

The widgets form a `rasm.Widget` tree. A `rasm.Context` lays it out, dispatches
input, and tracks which areas need redrawing. `app.Window` connects the context to the shared event loop. The widget API uses the same tree and renderer.

Continue with [How the pieces fit](/guide/how-it-fits), then the
[Visual Tour](/guide/tour) or [Events and State](/guide/events).
