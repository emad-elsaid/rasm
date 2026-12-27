# Events and state

Components expose typed callbacks in their option structs. For anything not
covered, `rasm.On` installs a raw `rasm` handler.

## Typed callbacks

```go
count := 0
label := rasm.Init(&text.Text{Text: "0"})

button := rasm.Init(&button.Button{
	Caption: text.Text{Text: "+1"},
	OnClick: func() {
		count++
		label.SetText(fmt.Sprint(count))
	},
})
```

The window loop runs callbacks on its own goroutine during event dispatch.
You can safely update the tree in a callback.

| Component | Callback |
|---|---|
| Button, IconButton, `menu.Item` | `OnClick` |
| Checkbox, Toggle, Decorator | `OnChange(bool)` |
| NumberField, NumberSlider, Int | `OnChange(float64)` |
| TextField, TextArea, SearchField | `OnChange(string)` |
| Dropdown, EnumRow | `OnChange(string)` |
| Color picker | `OnChange(colors.Color)` on the swatch |
| Panel | `OnToggle(bool)`, `OnPin(bool)`, `OnMove(from, to int)` |
| Tabs, SideTabs | `OnChange(int)` |
| ListView | `OnChange(int)`, `OnRename(int, string)` |
| TreeView | `OnChange(*tree.Node)`, `OnToggle`, `OnRename` |
| GridView | `OnChange(int)`, `OnActivate(int)` |
| FileBrowser | `OnChange(dir)`, `OnSubmit(paths)` |

## Streaming from a goroutine

A channel transfers data between goroutines. The window loop also needs a
reason to wake up and read it. The [chat example](/guide/chat) starts a
`Host.After` timer on the UI goroutine when a response begins. Each callback
drains a bounded batch without blocking, updates one message, and schedules
the next callback only while the stream is active. The producer can block
on a full channel without holding up input. Stop cancels the timer and
signals the producer even if a send blocks.

## Raw handlers

`rasm.On` attaches any subset of Rasm's event set:

```go
rasm.On(node, rasm.Handlers{
	Click: func() { fmt.Println("click") },
	Key: func(n rasm.Widget, text, keysym string, mods int) {
		fmt.Println(text, keysym, mods)
	},
	Wheel: func(n rasm.Widget, delta float64, mods int) {
		fmt.Println(delta)
	},
	Motion: func(n rasm.Widget, mods, x, y int) {
		fmt.Println(x, y)
	},
})
```

`Handlers` includes press, release, double click, motion, enter, leave, key
release, wheel, gesture, resize, configure, area, and submit callbacks.

Callbacks receive the owning widget. The `Ref` slot stays available to the caller. A later `On` call merges fields instead of replacing the
whole handler.

## Silent and notifying setters

Use a silent setter when you want to update a control without calling `OnChange`.
Attach the controls to a window before changing their values so the context can dispatch events.
This example prints `12` and `Draft` without opening the window:

```go
amount := rasm.Init(&number.Number{Label: "Amount", Value: 10, OnChange: func(value float64) { fmt.Println(value) }})
title := rasm.Init(&textfield.TextField{Label: "Title", OnChange: func(value string) { fmt.Println(value) }})
a := app.New()
defer a.Close()
a.NewWindow("Edit", rasm.Init(&column.Column{Content: []rasm.Widget{amount, title}}))

amount.SetValue(12)
amount.SetValueSilent(10)
title.SetValueString("Draft")
title.SetTextValue("")
```

Numeric fields use `float64` even for integer input. `number.Number` uses the
starting value as the reset default unless you specify `Defval` and `DefaultSet`.
Call `SetDefault` to change the reset value without changing the displayed value.

### Changes to tabs, ID selectors, and directions

Use `Select`, `SetIDSelectorValue`, or `SetNormalBallValue` to report a change.
Tabs and side tabs share the same selection behavior.

| Operation | What listeners receive |
|---|---|
| Set the initial value in the literal | No event |
| Repeat the same index, name, or normalized direction | No event from the setter |
| Call `SetCurrent`, `SetIDSelectorValueSilent`, or `SetColor` | No event |
| Change the value with a notifying setter | One `ChangeEvent` from the control |
| Select a different tab, rename an item, or drag the ball | One event from the control per change |
| Change the value with a notifying setter before mounting or after removal | Only the control’s local handler receives the event |

`ChangeEvent.Deliver` calls `Context.Deliver` for mounted controls.
The context calls `Tap`, then any forwarding target, then the source handler.
The source handler runs `OnChange`. A tab event carries the selected index in `A`.
For composite controls, check `N` to distinguish the control’s event from its children’s events.
Undoing a rename reports the restored name once. Calling a setter outside input creates no undo entry.

## Panels and tabs

```go
settings := rasm.Init(&panel.Panel{
	Title:    "Settings",
	OnToggle: func(open bool) { fmt.Println("open", open) },
	OnPin:    func(pinned bool) { fmt.Println("pinned", pinned) },
	Content:  []rasm.Widget{body},
})

tabs := rasm.Init(&tabs.Tabs{Tabs: pages, OnChange: func(i int) { fmt.Println("tab", i) }})
```

If the labels don't fit, scroll the strip with the mouse wheel or the chevron
buttons at either end. Selecting a tab scrolls it into view. Ctrl+wheel cycles tabs.

Call `p.SetCollapsed(true)` or `p.Toggle()` on a panel. Call `tabs.Select(i)`
to change pages. `tabs.Current` and `tabs.Page()` give the index and widget.

## Headless input

The same input methods the window host uses are public:

```go
ctx.Press(x, y, 0)   // left button
ctx.Release(x, y, 0)
ctx.Motion(x, y, 0)
ctx.Key("a", "a", 0)
ctx.Wheel(x, y, -1, 0)
```

To simulate a click, follow the X11 and Wayland hosts:

| Button | Press | Release |
|---|---|---|
| Left | `ctx.Press(x, y, mods)` | `ctx.Release(x, y, mods)` |
| Middle | `ctx.Button(x, y, 2, false, mods)` | `ctx.Button(x, y, 2, true, mods)` |
| Right | `ctx.ContextMenu(x, y, mods)` | `ctx.Button(x, y, 3, true, mods)` |

See [Headless Testing](/guide/testing).

## Typed events

For direct access to typed events, set the widget’s `On` field before calling `rasm.On`:

```go
n.On = func(e rasm.Event) {
    switch ev := e.(type) {
    case rasm.ChangeEvent:
        fmt.Println("value", ev.A)
    case rasm.ClickEvent:
        fmt.Println("clicked")
    }
}
```

In tests and custom hosts, send an event with
`ctx.Deliver(n, rasm.ChangeEvent{N: n, A: 1})`. Use `ctx.Tap` to trace
every event before dispatch.
`rasm.NewEvent(n, kind, ref, a, b)` constructs a typed event from its kind and payload.

## Binding

`unbind := window.Bind("ctrl+s", save)` registers a window shortcut. Call
`unbind()` when the shortcut is no longer needed. If several bindings match,
the first one still registered wins. `ctx.Bind` returns the same kind of
cleanup function for shortcuts that dispatch a `rasm.CallEvent`.

Use `+` between modifiers and the key name. Write `+` for the plus key
alone or `Ctrl++` for Ctrl and the plus key. Modifier and key names ignore
case for letters `A` through `Z`. The shortcut matches only the specified combination of `Ctrl`,
`Shift`, and `Alt`. Unknown, repeated, or empty modifiers and missing keys
make the shortcut invalid.

`menu.Bind(ctx)` handles context clicks, menu actions, and hotkeys. A context
click arrives as a `rasm.PointerEvent` with kind `rasm.EvContextClick` and
window coordinates. Widgets with explicit actions can send a `menu.Request`
with the same kind. Call `rasm.BindEvent(ctx, rasm.BuiltinKind(rasm.EvContextClick), handle)`
before `menu.Bind` to handle that kind yourself. Component callbacks belong
to their node and work without a binding.

Call `menu.Bind(ctx)` once, after `rasm.NewContext` and before `host.NewWindow`.
`(*app.App).NewWindow` binds for you. Call `rasm.Unbind(ctx)` to stop delivery.
`ctx.Deliver` runs registered context handlers before `ctx.On`. Binding and
unbinding leave the observer in `ctx.On` intact.

<a id="disabled-and-hidden"></a>

## Control input and visibility

`Disabled` and `Hidden` set the initial state. Change them later with:

```go
node.SetEnabled(false)
node.SetVisible(false)
```

`SetEnabled(false)` stops the widget from receiving input.
`SetVisible(false)` also removes it from layout.

## Next

- [Lists, Trees, Grids](/guide/data-views)
- [Headless Testing](/guide/testing)
