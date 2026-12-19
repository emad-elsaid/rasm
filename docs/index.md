---
layout: page
pageClass: landing
description: Build creative tools for Linux, macOS, Windows and the web with a pure Go UI toolkit featuring dockable workspaces, node editors, interactive 3D viewports and headless testing.
---

<script setup>
import Home from './.vitepress/theme/Home.vue'
import DemoFrame from './.vitepress/theme/DemoFrame.vue'
</script>

<Home>

<section class="tour split">
<div>

<span class="eyebrow">Interactive 3D</span>

## Put a 3D viewport in your layout

Drag Suzanne to orbit, then scroll to zoom. Click **Front** to reset the view or **Spin** to start the turntable again.

The scene is a custom Go widget beside ordinary buttons. Your renderer owns the mesh, shaders and depth buffer. bui-go clips and draws the GPU texture without copying pixels back to the CPU.

[Build a GPU viewport →](/guide/renderers#native-gpu-targets-in-widgets)

</div>
<div class="window">

<div class="bar">cmd/viewport <a href="https://github.com/emad-elsaid/bui-go/tree/main/cmd/viewport">View Go source →</a></div>

<DemoFrame name="viewport" title="Interactive 3D viewport with Blender’s Suzanne" />

</div>
</section>

<section class="tour wide">

<span class="eyebrow">Live showcase</span>

## A node editor is a widget, too

The same layout that puts a button beside a text field can put a curve editor beside a histogram. Even a node can hold other widgets, like the color ramp in the marble editor above.

Try the controls below. This is a Go app compiled to WebAssembly, with the same widgets, layout and callbacks as its desktop build.

<div class="window">

<div class="bar">cmd/showcase <a href="./guide/showcase.html">Open showcase →</a></div>

<DemoFrame name="showcase" title="Interactive bui-go widget showcase" />

</div>
</section>

<section class="tour split">
<div>

<span class="eyebrow">Custom rendering</span>

## Turn a fragment shader into a widget

The fireball is a widget, just like the sliders beside it. It gets its size from the layout, and bui-go clips the effect to its bounds. The same approach works for a live texture preview, a waveform or a heat map.

Go values feed directly into GLSL uniforms, so the flame can change color without recompiling the shader. An optional Go function can draw the same effect in software.

[Build the fireball widget →](/guide/custom-components#fireball)

</div>
<div class="window">

<div class="bar">Fireball <a href="https://github.com/emad-elsaid/bui-go/tree/main/docs/examples/fireball">View Go source →</a></div>

<DemoFrame name="fireball" title="Animated fireball with flame and light controls" />

</div>
</section>

<section class="tour split">
<div>

<span class="eyebrow">Quick start</span>

## Your UI is Go code

This is a complete desktop app. The button’s click handler is an ordinary Go function. It can print a message, update a preview or call straight into your application.

When a panel is useful in two places, write a function that returns it. You get typed arguments, editor support and the same refactoring tools you use for the rest of your code.

[Install bui-go →](/guide/installation) · [Build a to-do app →](/guide/first-app)

</div>
<div class="window">
<div class="bar">main.go</div>
<div class="vp-doc">

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
    app := app.NewApp("Hello",
        label.New("Hello, BUI", label.Opt{}),
        button.New("Click me", button.Opt{
            OnClick: func() { fmt.Println("clicked") },
        }),
    )
    defer app.Close()

    if err := app.Run(); err != nil {
        log.Print(err)
    }
}
```

</div>
</div>
</section>

<section class="tour">

<span class="eyebrow">Guides</span>

## What goes into a creative tool?

<div class="guides">

- [Layout →](/guide/layout)

  Rows, columns, grids and nested panels keep dense property editors organized.

- [Events and state →](/guide/events)

  A slider and a numeric field can share one Go value, so a precise edit and a quick drag change the same setting.

- [Data views →](/guide/data-views)

  Trees reveal a scene’s hierarchy. Lists keep layers in order. Grids give assets room for thumbnails.

- [Screens and areas →](/guide/screens)

  A single window can hold several editors, each with its own header, sidebar and resizable content area.

- [Themes and motion →](/guide/theming)

  A shared palette gives widgets a consistent look. Easing curves control how colors and sizes change over time.

- [Window hosts →](/guide/hosts)

  See how Linux, macOS and browser hosts handle windows, input and display scaling.

</div>
</section>

<section class="tour wide">

<span class="eyebrow">Under the hood</span>

## A small edit deserves a small redraw

When a slider changes the color of a preview, the file browser beside it can stay untouched. The software renderer tracks which regions need repainting, so a small change doesn’t have to redraw the whole window.

bui-go grew out of [BUI](https://github.com/ppmpreetham/BUI) and Blender. It’s developed independently under GPL-3.0-or-later.

[Explore the architecture →](/guide/how-it-fits)

</section>

</Home>
