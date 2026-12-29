---
aside: false
---

# Custom components

Use [Fireball](#fireball) when you already have a renderer that produces pixels.
Use [Lamp](#lamp-a-minimal-custom-widget) when you want to draw with Rasm's
own shapes and handle input yourself. Both examples run from the repository root.

## Fireball

<ExamplePlayer name="fireball" aspect="16 / 10" caption="Fireball with live flame and light controls" />

Try **Blue** or **Green**, then drag **Height** to shorten or stretch the
flames. Set **Speed** to zero to inspect a single frame. You can still
change its hue and brightness while the flame stands still.

```sh
go run ./docs/examples/fireball
```

Fireball and Lamp both embed `rasm.Base`. In `DrawTree`, Fireball
runs a fragment shader through the renderer, while Lamp
paints circles, rectangles, and lines. Neither widget manages a graphics context.

### 1. Define the widget and its defaults

<<< @/examples/fireball/fireball/fireball.go#fireball-state

`//go:embed` reads `fireball.frag` into a string at build time. Import
`_ "embed"` to enable the directive. Every instance shares this source,
but the settings and clock belong to the individual widget.

| Field | Purpose |
|---|---|
| `rasm.Base` | Provides the node, its bounds, context, and invalidation methods. |
| `timer` | Holds the pending wake-up or `nil` if no timer is pending. |
| `last`, `elapsed` | Track the previous clock reading and the animation's elapsed time. |
| `speed`, `heightScale` | Control the rate of motion and how high the flame stretches. |
| `brightness`, `hue` | Control light intensity and palette rotation. |

`Fireball.Init` sets the starting values and calls `rasm.InitBase(w)` to bind
the embedded base to the concrete widget. `Metadata` names it for the UI.
`Layout` requests 320 × 240 pixels. The parent sets the actual bounds.

### 2. Put the widget in a window

<<< @/examples/fireball/main.go#fireball

1. `rasm.Init(&fireball.Fireball{})` creates one widget with its own animation state.
2. `split.Split` takes the widget's node on the left and `fire.Controls()` on
   the right. Both panes use the same instance. `InitialRatio: .64` gives
   the preview 64% of the available width and the controls 36%. To change
   that proportion, edit `InitialRatio` and rerun the example.
3. `(*app.App).NewWindowWith` takes the title, starting size, options, and root widget.
   The split fills the window.
4. `example.Run` opens the app, reports startup errors, and closes it on exit.

### 3. Connect the controls to the same instance

<<< @/examples/fireball/fireball/fireball.go#fireball-controls

The `slider` helper takes a pointer to a field, for example `&f.heightScale`.
`*value` supplies the starting number. `Min` and `Max` limit the drag range,
`Default` preserves the reset value, and `Precision` sets the decimal places.
When the user drags, `OnChange` writes the new number through that pointer and
invalidates the widget so even a paused flame updates.

The three buttons call `SetValue` on **the same Hue slider**. This updates
its displayed value and invokes the same callback as a drag. `row.Row` places
the presets side by side. `column.Column` stacks two collapsible `panel.Panel`
groups in the right pane.

### 4. Draw the shader or its software fallback

<<< @/examples/fireball/fireball/fireball.go#fireball-draw

Skip empty bounds. `rasm.NodeRect(f)` supplies the widget's actual position
and size. `rd.Shader` respects the renderer's clip, so the effect stays
inside the preview when you resize the window.

| Argument | What the renderer receives |
|---|---|
| `rect` | Where to draw. Its size becomes the built-in `vec2 uResolution`. |
| `fireShader` | OpenGL ES Shading Language 3.00 source. The renderer caches compiled programs by source within the UI context. |
| `gpu.Uniforms` | A map of shader `float` names to Go `float64` values for this draw. |
| `f.shade` | An optional Go function to call if the platform can't run the shader. |

`uTime` is the animation clock. `uHeight` and `uBrightness` are offsets
from 1. `uHue` rotates the warm palette by `(hue - 30) / 360` turns.
Dragging a slider changes a uniform without recompiling the program.

**The fallback is optional.** Its signature is `func(dst []byte, w, h int)`.
Fill the buffer from the top row down. For each pixel, write the red, green,
blue, and alpha bytes in that order. Use straight alpha.
The renderer handles pixel packing, clipping, and compositing.

Pass `""` instead of `fireShader` to exercise `f.shade` on a GPU machine.
Omit the last argument to receive `gpu.ErrShaderUnavailable` instead.

`rd.Shader` returns compilation errors to the caller. This example draws
the diagnostic with `Text.Paint` so you can spot typos.

### 5. Schedule one redraw at a time

<<< @/examples/fireball/fireball/fireball.go#fireball-schedule

`Frame` runs after layout on first display, resize, and request.
It stops the timer when speed is zero. Resetting
`last` prevents a jump after a pause. Otherwise `Ctx()` finds the host and
`CanSchedule()` checks that it runs timers. The `timer == nil` guard prevents
multiple redraws from starting multiple timers. `After(16*time.Millisecond, f.tick)` asks
the event loop to call `tick` once after about 16 milliseconds.

<<< @/examples/fireball/fireball/fireball.go#fireball-frame

`tick` ignores canceled timers and clears the completed timer. If the
animation is running, it multiplies the elapsed interval by the current
speed, saves the new clock reading, and calls `RequestFrame(0)` and `Invalidate`.
The next `Frame` schedules the next tick, and `DrawTree` paints the flame.

### 6. Stop the timer when you remove the widget {#_6-stop-the-timer-when-the-widget-is-removed}

<<< @/examples/fireball/fireball/fireball.go#fireball-free

`Destroy` stops the outstanding callback and clears the handle. The UI
context owns the shader cache and releases it on `Context.Free()`.

### Complete `Fireball` source

Keep these files together in `docs/examples/fireball/`. The same shader
runs on Linux OpenGL ES 3 and browser WebGL 2.
[Masatatsu Nakamura's `THREE.Fire`](https://github.com/mattatz/THREE.Fire)
inspired the rising, distorted layers of heat.

<details>
<summary>main.go: complete widget, controls, imports, and window setup</summary>

<<< @/examples/fireball/main.go

<<< @/examples/fireball/fireball/fireball.go

</details>

<details>
<summary>fireball.frag: shared fragment shader</summary>

<<< @/examples/fireball/fireball/fireball.frag{glsl}

</details>

<details>
<summary>fallback.go: software rendering when the shader is unavailable</summary>

<<< @/examples/fireball/fireball/fallback.go

</details>

## Lamp: a minimal custom widget

Click the bulb on the left to turn it on or off. Drag **Size** to scale the whole
bulb or **Height** to stretch its neck. With the bulb on, change **Hue**
to tint the glass and halo, then drag **Glow** to adjust the halo's strength.

::: example custom-widget
:::

### 1. Define the widget

<<< @/examples/custom-widget/lamp/lamp.go#lamp-state

`rasm.Base` provides the node, its bounds, and tree operations. Each lamp
keeps its own settings:

| Field | Initial value | Effect |
|---|---|---|
| `On` | `false` | The example sets it to `true` before mounting. |
| `Size` | `1` | Scales all drawing distances, without changing the layout. |
| `Height` | `1` | Lengthens the neck and filament while keeping the glass round. |
| `Glow` | `0` | Zero hides the halo. The example sets `Glow` to `1`. |
| `Hue` | `0` | Sets the color in degrees. Use 0 for red or 44 for the example's warm yellow. |

`Lamp.Init` calls `rasm.InitBase(w)` so the
embedded base knows which concrete widget owns it. `Metadata` supplies
the name and the interactive flag. `Layout` requests six UI units of
width and seven of height, using `rd.Unit()` to follow the UI scale.

### 2. Handle a press

<<< @/examples/custom-widget/lamp/lamp.go#lamp-press

Rasm delivers a press to the widget under the pointer. The Lamp doesn't
need the pointer coordinates, so it leaves the event unnamed. `!l.On`
flips just this bulb's state. `Invalidate()` requests a repaint. Return `1`
to mark the press as handled.

### 3. Draw with the built-in raster

<<< @/examples/custom-widget/lamp/lamp.go#lamp-draw

1. `min(l.W, l.H)` fits a square inside the assigned bounds. Return early
   if there is no space. `rd.R` is the raster for this draw.
2. `u` divides the square into seven drawing units, scaled by `Size`.
   `neck` sets the length of the glass below the dome. The center `x, y`
   accounts for the node's position and shifts up to leave room for the base.
3. Each color has red, green, blue, and alpha channels. When `On` is true,
   `lampColor` converts the hue into red, green, and blue values. Overlapping translucent circles build
   a halo. When `On` is false, the gray palette stays in place.
4. A filled circle and a rectangle form the bulb. The local `line`
   helper converts filament coordinates into raster positions. The last
   loop draws the screw threads, followed by the metal contact.

### 4. Redraw when a setting changes

<<< @/examples/custom-widget/main.go#lamp-controls

`split.Split` gives the left pane the lamp and the right pane the result of
`lampInspector(lamp)`. Both refer to the same pointer. The helper binds a
slider to each field, converting the slider's `float64` to the raster's
`float32` values. `OnChange` writes the field and invalidates the lamp.
Unlike the Fireball, the Lamp has no animation timer to trigger another draw.

### 5. Mount two independent lamps

::: example custom-widget alternate
:::

`row.Row` places the bulbs side by side. `example.ShowFilled` gives the row
the available height. Two `lamp.Lamp` literals give each child a separate
`On` field. Set only `first.On` before `Add`, then click either bulb to
check that its neighbor stays unchanged.

### Complete `Lamp` source

Run either version from the repository root:

```sh
go run ./docs/examples/custom-widget
RASM_EXAMPLE_VARIANT=alternate go run ./docs/examples/custom-widget
```

<details>
<summary>lamp/lamp.go: reusable widget, including the package and import</summary>

<<< @/examples/custom-widget/lamp/lamp.go

</details>

<details>
<summary>main.go: both layouts and the example window</summary>

<<< @/examples/custom-widget/main.go

</details>

The [Widget Plugins guide](/guide/plugins#a-custom-widget-lamp) shows
how to use `lamp/lamp.go` in your own app without the documentation helper.
