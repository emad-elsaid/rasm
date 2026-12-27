# Widget plugins

A widget is a pointer to a Go value. Embed `rasm.Base` for tree and layout
state, put your own state alongside it, and implement the behaviors you need.

## A custom widget: `Lamp`

Each bulb owns its `On` state. Click it to switch between lit and unlit.
To build one, embed `rasm.Base`, bind it in `Init()`, and
implement the methods that handle layout, drawing, and input.

<<< @/examples/custom-widget/lamp/lamp.go

| Lamp behavior | Effect |
|---|---|
| `On` | Starts `false`. Set it to `true` before mounting to start lit. |
| `WidgetInfo` | Names the widget `lamp` and marks it interactive. |
| `Measure` | Requests a size in the renderer's UI units. |
| `Draw` | Paints the bulb in the space assigned by its parent. |
| `Press` | Toggles this instance and calls `Invalidate` to schedule a redraw. |

### Use the Lamp in your app

Save the widget definition in `lamp/lamp.go` in your module. Import that package from `main.go` using your module path:

```go
package main

import (
	"log"
	"example.com/myapp/lamp"

	"github.com/emad-elsaid/rasm/app"
)

func main() {
    lamp := &lamp.Lamp{On: true}

    a := app.New()
    a.NewWindow("Lamp", lamp)
    defer a.Close()
    if err := a.Run(); err != nil {
        log.Print(err)
    }
}
```

### One lamp

Click the lit bulb to turn it off. The example adds a right-hand panel for
adjusting the shape and light. Each slider changes a field on the same
`Lamp` and requests a redraw.

::: example custom-widget
:::

<details>
<summary>Show the lampInspector function that builds the controls</summary>

<<< @/examples/custom-widget/main.go#lamp-controls

</details>

### Two independent lamps

Create two `lamp.Lamp` values. Only the first bulb starts lit. Toggle either bulb
and check that the other keeps its state.

::: example custom-widget alternate
:::

Call `rasm.InitBase(w)` in the widget's `Init()` method to bind the embedded
base. Pass pointers to `Add`, `NewContext`, or `SetHeader`.
Use `w.BaseWidget()` when an
API requires `*rasm.Base`. Keep widgets by pointer: adding a widget again moves
it, so construct a new one for each occurrence.

See the [Custom Components gallery](/guide/custom-components) for the Lamp
example alongside an animated custom-rendered component.

## Initialize widget literals

You can initialize `text.Text` and `column.Column` in place.
Pass the widget by pointer at its final address. Rasm calls `Init()` when
mounting an unbound root or child. Call `Init()` yourself before adding children to a container.
Don't copy an initialized widget or a struct that contains one.

```go
title := text.Text{Text: "Settings", Bold: true}
title.Init()
root := column.Column{Padding: 12}
root.Init()
root.Add(&title)
```

In a column literal, zero spacing uses the theme gap. Set `Spacing: flex.NoGap` to remove it.
Calling `Init()` again preserves the widget's state and handlers.

If you embed a column, define `Init()` on the outer widget.
The promoted `Column.Init()` receives only the inner column, so it can't bind your widget's methods.

<<< @/examples/declarative/main.go#sidebar

`InitFor` binds `sidebar` first. Rasm then initializes each child at its field address.
If `sidebar` also embeds `rasm.ImageData`, pass the component after the owner: `s.Column.InitFor(s, &s.ImageData)`.
If you embed `rasm.Base` directly, call `rasm.InitBase(s, &s.ImageData)` in `Init()` instead.
Only the first call binds the owner and attaches components.

### Edit several widgets in one frame

Click **Edit title** to change the title and a button caption with one call to
`s.Redraw()`. Click **Publish changes** to update both panes with `w.Ctx().Redraw()`.
Use **Toggle divider** to add or remove the drag handle. Both panes keep their addresses.

::: example declarative
:::

The workspace stores the sidebar, its controls and the preview in one Go value.
The split manages the optional divider. To change the pane width, call `SetSplit`.

<<< @/examples/declarative/main.go#declarative

## Adding input and drawing

Implement only the methods you need. For example, `DrawTree` takes over
subtree traversal, so omit it to let the kernel draw children normally.

- Layout: `Measure`, `Arrange`.
- Drawing: `Draw`, `DrawTree`.
- Pointer: `Hit`, `Press`, `Dbl`, `Drag`, `Release`, `Cancel`, `PointerMove`, `Leave`,
  `Wheel`, `Gesture`, `CursorAt`.
- Keyboard and text: `Key`, `KeyUp`, `Ime`, `DeleteSelection`,
  `DeleteSurrounding`, `ToText`, `FromText`, `FinishEdit`.
- Values: `SetNum`, `GetNum`, `SetStr`, `GetStr`, `SetStrs`, `GetStrs`, `StepBy`,
  `Reset`, `Negate`, `Activate`.
- Popups and menus: `PopupPick`, `ContextItems`.
- Accessibility: `a11y.Items` and `a11y.Actions` define `A11yItem` and `A11yDo`.
  Set `A11yRole` to a role such as `a11y.RoleButton` for every nondecorative widget.

See `widget.go` for the kernel interfaces. The same pattern applies to `Destroy`, `View`, `SetView`,
`AnimTarget`, `Accept`, `Detach`, `Detached`, `ForwardEvent`, `RowText`,
and `IconsChanged`.

Check each behavior at compile time, for example `var _ rasm.ViewProvider = (*list)(nil)`.
The kernel checks `ViewSetter` separately so a read-only view can still report its position.

## The plugin contract

A widget plugin is a plain Go package with two parts:

- A concrete type that implements `rasm.Widget`.
- An `Init()` method that binds the widget at its final address.

Widgets require neither class registration nor a `Plugin` interface. Some built-in packages
use `init` to install kernel hooks. Use a struct literal for each widget.
Rasm uses `Metadata.Name` and `Base.Type()` only for debugging, props, and
accessibility, never for name lookup.

## Wiring

Import the packages for the widgets your app constructs:

```go
import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
)

root := rasm.Init(&column.Column{})
root.Add(&button.Button{})
```

`rasm.Base` provides shared fields. Import the package for each concrete widget.

Composite widgets import the widgets they use. For example, `filebrowser`
imports `filelist`, `textfield`, `panel`, and `menu`. The `colorpicker` package
imports `hsvcontrol`, `slider`, and `textfield`. Go rejects import cycles.

To customize a built-in widget, embed it or compose existing widgets.

## Plugin types

| Type | Contract | Wiring |
|---|---|---|
| Widget | `rasm.Widget` and optional behavior interfaces | a pointer to a concrete widget |
| Host | `rasm.HostWindow` or `rasm.Surface` | `App.WindowFactory` or direct construction |
| Renderer/backend | `gpu.Sink` | `raster.AttachSink(backend.Sink())` |

Find widgets under `widgets/*`, hosts under `host/*`, and renderers under
`gpu/backends/*`. The app selects its host constructor. Either the host
or the app attaches the renderer to a raster.

## Boundaries

A widget plugin can import `rasm` and the lower-level widget packages it
composes. Use `rasm.Renderer` to access `gpu`. The `rasm` kernel package imports
no `widgets/*` package.

`widget_test.go` is the reference for a private widget: it lives in
`package rasm_test`, builds a widget from its own Go type, renders it, and checks a
pixel without editing `rasm`.

`widgets/badge` is a standalone widget that embeds `rasm.Base`.

## Shared options and motion

To support [tooltips](/components/tooltip), embed `tooltip.Support` from `widgets/tooltip`.
Set `Tooltip` on the widget. Call `tooltip.Of(w)`
to read the text from any widget.

To animate a numeric value,
pass its setter to `anim.Setter` and play the animation on `n.AnimationPlayer()`.

Inside `Draw` or `DrawTree`, use the renderer's state helper for automatic
interaction colors. Use `Tween` for geometry that follows the model:

```go
state := rasm.StateOf(w)
palette := rd.WidgetState(&rd.Theme.Regular, state)
x := rd.Tween("thumb", targetX, rd.Theme.Motion.Switch)
rd.R.Circle(x, centerY, radius, 0, colors.RGBA(palette.Text))
```

`WidgetState` owns one palette per widget. For repeated parts, call
`rd.ItemState(key, resolvedColors, state)`.
For each track type, scalar or palette, use comparable, stable keys that are
unique within the widget. Prefer item identity when rows move.

`Tween` starts at the target. Use `rd.TweenFrom(key, initial, target, timing)` to animate from a different value on the first paint.
Invalidate after changing state. Each subsequent target change starts from the current interpolated value.
Call `ForgetTween(key)` when removing a part permanently so a clipped
widget releases the key without waiting for a full repaint.
Pass `theme.Transition{}` while following a pointer directly. Keep hit
testing, accessibility, and callbacks tied to the model.

## Render and surface seams

`gpu.Sink` is the renderer contract. `gpu.SoftwareBackend` and
`gpu.CommandBuffer` provide sinks. Use `gpu.FuncSink` callbacks
to implement optional operations.

`rasm.Surface` defines the presentation contract. `rasm.NewHeadlessSurface`
returns a surface that implements it, as do `*x11.Window`, `*wayland.Window`,
and `*wasm.Window`. Set `App.WindowFactory` to supply the window factory for the app and its
child dialogs. Set `app.Opts.A11y` or `ctx.A11y.Publisher`
to receive the tree and focused node ID after each rendered frame.
The publisher can read the nodes until the callback returns. Copy the nodes
to keep a snapshot beyond the callback.

`a11y` reads the tree through the `a11y.Context` and `a11y.Source` interfaces.
`rasm.Context` and `rasm.Base` implement them. For a `rasm.Widget` interface value, pass `rasm.BaseOf(w)` as the source.

Treat `a11y.ID` values as opaque IDs local to the process. Compare them
with `==` or use them as map keys. A widget keeps its ID when it moves
between contexts. Copy IDs from the tree before the next call to `a11y.Tree`
or `a11y.Action`. An action uses the item's current position and returns
`false` if the item no longer appears in the tree.

For fixed slots, `A11yItem` can leave `Node.ID` empty. For slots that can
change targets, set `Node.ID` to `a11y.ItemID(item, 0)` with a stable pointer
to a nonzero-sized object. You can also pass a collection pointer and a
unique source index. The widget scopes each ID. `A11yDo` receives the current
slot, not the source index.

For lists, grids, enums, and dropdowns, use `SetItems` to replace or reorder
items. Treat `Items` as read-only while mounted. Replacing dropdown choices
closes the old menu. A list rename preserves the row ID.

Custom list models can supply `RowID(row int) a11y.ID` to track rows across
index changes. Otherwise, keep row indices stable until the next `List.ConfigureModel`.
For tables, keep source indices stable until you call `SetData`.
Sorting and filtering preserve the IDs of visible records. Tabs follow
pages, and tree rows follow nodes within the same tree.

If your bridge sends numeric IDs over the wire, assign those numbers in the
bridge. Keep a mapping in both directions instead of serializing `a11y.ID`.
For an incoming action, look up the full ID and pass it to `a11y.Action`.

For `a11y.SetSubtree`, set `ID.Key` to a unique, nonzero number within each
subtree. Reference each widget at most once. The key alone only identifies a
node within its subtree.

`app` installs the default hooks unless you supply all four callbacks in
`app.Opts.A11yHooks`. For a standalone context, call `a11y.Install(ctx)` or
`ctx.SetA11yHooks(hooks)` before using the accessibility APIs. Each context
keeps its first complete set of hooks. Custom hooks can access the publisher through `ctx.A11yState().Publisher`.

Call `rasm.NewEventKind()` once per plugin event and share the returned key
with the sender and handler. Pass that key to `rasm.BindEvent` and return it
from the event's `EventKind()` method. Send it with `ctx.Deliver(nil, event)`
to reach the context handler. Compare keys with `==`. Keys are local to the
process. Use `rasm.BuiltinKind(rasm.EvCall)` for a built-in event.

## Current limits

- Plugin event kinds, theme tokens, and icons don't have per-app tables.
- `rasm.Is[*Lamp](n)` checks the concrete widget type. A matching metadata name
  alone doesn't identify a widget.

## Next

- [Architecture](/guide/architecture)
- [Hosts](/guide/hosts)
- [Renderers](/guide/renderers)
