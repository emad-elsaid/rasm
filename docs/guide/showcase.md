---
aside: false
pageClass: showcase-page
---

# Showcase

The showcase is the whole package in one window: a tour of the widget API
with one tab per family of components. Run it natively with `go run ./cmd/showcase`
or try the WebAssembly build here. The browser shows the inspector controls,
but you need a desktop window to use them.

<ExamplePlayer name="showcase" aspect="1180 / 840" caption="cmd/showcase, running as a WebAssembly module on a canvas" />

## What each tab shows

| Tab | Contents |
| --- | --- |
| Overview | A live summary, what the demo exercises, and shortcuts to each tab |
| Buttons | Button variants, icon buttons, weights in a row, tooltips, and click feedback |
| Inputs | Text fields, a text area, a search field, number fields, sliders, vector fields, toggles, checkboxes, and hotkey capture |
| Choices | Dropdowns, enum rows, color swatches, and the color picker |
| Feedback | Progress bars, meters, scrollbars, and separators |
| Data | Tree, list, and grid views, plus the file browser |
| Editors | Color ramp, curve mapping, normal ball, histogram, node editor, and templates |
| Motion | Easing curves, staggered delays, animated color, and buttons that replay each effect |
| Layout | Boxes, columns, rows, grids, splits, panels, tabs, and scroll views |
| Menus | Menu bar, menu buttons, context and pie menus, and popovers |
| Screen | Editor-style areas, split areas, a sidebar, and a saved screen layout |
| Media | Images with each object-fit mode, still and animated images, and video states |
| Custom | A custom node, a canvas, a widget plugin, and the icon set |
| Text | Compare text rendering modes and their drawing times |
| Creative | Linked animation editors, transform tools, multi-object properties, and image scopes |
| Workspace | Code review, task logs, virtual history, and a viewport fallback |

## Keys

On desktop, click **Inspector** in the header or **Open inspector** in the
Editors tab’s node graph to [inspect the live showcase](./architecture.md#inspect-a-frame).
Choose **Pick widget** in Developer Tools, then click a control in the showcase
to reveal its tree entry and live properties without activating it.

| Key | Action |
| --- | --- |
| `Ctrl+Shift+I` | Open the desktop inspector |
| `Ctrl+1` through `Ctrl+0` | Jump to a tab |
| `F12` | Switch between the dark and light theme |

Click the canvas once to give it keyboard focus. Until then, the page receives keystrokes.

## Running it natively

```bash
go run ./cmd/showcase                  # a live window (Wayland or X11)
go run ./cmd/showcase -tab 5           # start on the Data tab
go run ./cmd/showcase -bench           # uncapped offscreen FPS for five seconds
go run ./cmd/showcase -bench -tab 5 -timeout 10s
go run ./cmd/showcase -dump-tabs out   # render every tab to PNGs, no display
```

The top-right counter measures frames submitted by the window. Toggle **VSync**
beside **Transitions** to change pacing while an animation is running.
The compositor can still limit presentation, and idle windows stay idle.

`-bench` warms up the selected
tab, then redraws the entire frame without waiting for display refresh. It
prints the renderer, dimensions, frames per second, and mean frame time.
It tries Vulkan, GL, and finally software. To force a backend, set `RASM_GPU`
to `vulkan`, `gl`, or `software`.
The result includes each backend's offscreen costs. Vulkan waits for a
readback copy every frame, while GL can queue work until the final readback.

## Differences in the browser

The browser build is the same Go code, with a few differences:

- **Renderer.** Like every example in this guide, the showcase uses WebGL
  when available. Otherwise, it draws into an `ImageData` buffer in software.
  Browsers cap live WebGL contexts per page. If the browser evicts a context,
  the example automatically switches to software. The native showcase picks
  Vulkan or GL when available. The footer shows the active renderer.
- **Media tab.** A browser tab has no filesystem, so the demo generates images
  in memory and passes them to each widget through its `FS` option.
- **File browser.** The Data tab's file browser reads the real filesystem, so
  in a browser tab it lists nothing.
- **Memory.** The canvas starts when it scrolls near the viewport and then
  holds a full Go runtime and heap until you reload the page.

Each tab has a small function in [`cmd/showcase`](https://github.com/emad-elsaid/rasm/tree/main/cmd/showcase)
that you can use as a recipe. Continue with the
[Visual Tour](/guide/tour) for a step-by-step build-up, or the
[Quick Start](/guide/quick-start) to write your own.
