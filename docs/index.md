---
layout: page
pageClass: landing
---

<script setup>
import Home from './.vitepress/theme/Home.vue'
import DemoFrame from './.vitepress/theme/DemoFrame.vue'
</script>

<Home>

<section class="tour wide">

<span class="eyebrow">Live showcase</span>

## Explore the widget library

This is the same Go application you can run with `go run ./cmd/showcase`. It’s compiled to WebAssembly here. Open Inputs to edit a vector, try linking nodes in Editors, or switch to Motion to compare easing curves.

<div class="window">

<div class="bar">cmd/showcase <a href="./guide/showcase.html">Open showcase →</a></div>

<DemoFrame name="showcase" title="Interactive bui-go widget showcase" />

</div>
</section>

<section class="tour split">
<div>

<span class="eyebrow">Custom widgets</span>

## Draw your own controls

Adjust the flame’s height, brightness and hue, or try the Amber, Blue and Green presets. Set Speed to zero to freeze the animation.

The fireball embeds `kit.Base` and draws each frame with a fragment shader. A Go renderer draws the same effect in software when shaders are unavailable.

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

## Open your first window

Start in a Go module and [install bui-go](/guide/installation). Save this example as `main.go` and run `go run .` on Linux. Click the button to print a message in your terminal.

Ready to add state? The first app tutorial walks through building a to-do list with text input, callbacks and a changing list of tasks.

[Follow the tutorial →](/guide/first-app)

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

## From a single control to a workspace

<div class="guides">

- [Layout →](/guide/layout)

  Arrange controls in rows, columns and grids. Give a preview the space left over when a sidebar resizes.

- [Events and state →](/guide/events)

  Connect a slider to a value, handle button clicks and update another widget from a callback.

- [Data views →](/guide/data-views)

  Display a scene hierarchy as a tree, a list of layers or a grid of assets.

- [Screens and areas →](/guide/screens)

  Split the workspace into editors with their own headers, sidebars and content regions.

- [Themes and motion →](/guide/theming)

  Switch between light and dark palettes, then animate a property with a tween.

- [Window hosts →](/guide/hosts)

  Run on Wayland or X11, target a browser canvas or draw offscreen for tests.

</div>
</section>

<section class="tour wide">

<span class="eyebrow">Under the hood</span>

## From Blender to Go

[BUI](https://github.com/ppmpreetham/BUI) separates Blender’s interface engine from the 3D application. bui-go ports its widget tree, layout rules, input handling and software rasterizer to Go. The project is open source under GPL-3.0-or-later.

[Explore the architecture →](/guide/how-it-fits)

</section>

</Home>
