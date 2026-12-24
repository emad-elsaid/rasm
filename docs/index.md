---
layout: page
pageClass: landing
description: Build desktop and web apps in pure Go. Rasm combines forms, tables and rich text with dockable editors, animation timelines and GPU viewports on Windows, macOS, Linux and WebAssembly.
---

<script setup>
import Home from './.vitepress/theme/Home.vue'
import DemoFrame from './.vitepress/theme/DemoFrame.vue'
import { ref } from 'vue'

const showcase = ref(false)
</script>

<Home>

<section class="tour split">
<div>

<span class="eyebrow">Quick start</span>

## Your UI is Go code

This is a complete desktop app. The button’s click handler is an ordinary Go function. It can print a message, update a preview, or call your app’s code.

When a panel is useful in two places, write a function that returns it. You get typed arguments, editor support and the same refactoring tools you use for the rest of your code.

[Install Rasm →](/guide/installation) · [Build a to-do app →](/guide/first-app)

</div>
<div class="window">
<div class="bar">main.go</div>
<div class="vp-doc">

```go
package main

import (
	"fmt"
	"log"

	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
    a := app.New()
    root := column.New(column.Opt{Padding: 18, Spacing: new(12)},
        label.New("Hello, Rasm", label.Opt{}),
        button.New("Click me", button.Opt{
            OnClick: func() { fmt.Println("clicked") },
        }),
    )
    a.NewWindow("Hello", root)
    defer a.Close()

    if err := a.Run(); err != nil {
        log.Print(err)
    }
}
```

</div>
</div>
</section>

<section class="tour">

<span class="eyebrow">Choosing a UI framework</span>

## Is Rasm a good fit for your app?

<div class="guides">

- [How much code can apps share? →](/guide/hosts)

  Share Go widgets, layouts, and callbacks across desktop and browser builds. The desktop hosts open native windows. The browser host draws to a canvas using WebAssembly.

- [Does it look native? →](/guide/theming)

  Rasm draws its own controls rather than using the operating system’s widgets. Use the same theme everywhere, customize colors and spacing, or draw your own controls.

- [How does it handle large datasets? →](/guide/chat)

  A virtual list creates widgets for the visible rows. The chat example shows how to load older messages while streaming Markdown into a new reply.

- [How do existing renderers fit in? →](/guide/external-renderers)

  Embed a renderer in a viewport. Your code owns the scene and shaders. Rasm handles layout, input, clipping, and composition.

- [How does it integrate with the desktop? →](/guide/hosts#desktop-shell)

  Check the host’s capabilities before adding tray menus, notifications, progress indicators, or recent files. Availability varies by desktop.

- [What license does it use? →](https://github.com/emad-elsaid/rasm/blob/main/LICENSE)

  Rasm uses `GPL-3.0-or-later`. If you distribute an app linked with Rasm, plan to provide the corresponding source under compatible terms.

</div>
</section>

<section class="tour split">
<div>

<span class="eyebrow">Interactive 3D</span>

## Put a 3D viewport in your layout

Drag Suzanne to orbit, then scroll to zoom. Click **Front** to reset the view or **Spin** to start the turntable again.

The scene is a custom Go widget beside ordinary buttons. Your renderer owns the mesh, shaders, and depth buffer. Rasm clips and draws the GPU texture without copying pixels back to the CPU.

[Build a GPU viewport →](/guide/renderers#native-gpu-targets-in-widgets)

</div>
<div class="window">

<div class="bar">Viewport <a href="https://github.com/emad-elsaid/rasm/tree/main/cmd/viewport">View Go source →</a></div>

<DemoFrame name="viewport" title="Interactive 3D viewport with Blender’s Suzanne" />

</div>
</section>

<section class="tour wide">

<span class="eyebrow">Live showcase</span>

## From code review to animation editing

Open **Workspace** to review code and browse task logs. Switch to **Creative** to explore linked animation editors and transform controls.

The same [timeline](/components/timeline) widget can show animation clips in a video editor or the duration of HTTP requests in a network inspector.

<div v-if="!showcase"><button class="launch" @click="showcase = true">Run the full showcase in WebAssembly</button></div>

<div v-else class="window">

<div class="bar">Showcase <a href="./guide/showcase.html">Open showcase →</a></div>

<DemoFrame name="showcase" title="Interactive Rasm widget showcase" />

</div>
</section>

<section class="tour split">
<div>

<span class="eyebrow">Custom rendering</span>

## Turn a fragment shader into a widget

The fireball is a widget, just like the sliders beside it. It gets its size from the layout, and Rasm clips the effect to its bounds. The same approach works for a live texture preview, a waveform, or a heat map.

Go values feed directly into shader uniforms, so the flame can change color without recompiling the shader. An optional Go function can draw the same effect in software.

[Build the fireball widget →](/guide/custom-components#fireball)

</div>
<div class="window">

<div class="bar">Fireball <a href="https://github.com/emad-elsaid/rasm/tree/main/docs/examples/fireball">View Go source →</a></div>

<DemoFrame name="fireball" title="Animated fireball with flame and light controls" />

</div>
</section>

<section class="tour wide">

<span class="eyebrow">Under the hood</span>

## Redraw only what changes

Rasm tracks which parts of the window need repainting. When you drag a color slider, Rasm can redraw the slider and preview without repainting the file browser beside them.

Rasm grew out of [Blender UI](https://github.com/ppmpreetham/BUI) and Blender. The project now develops independently under `GPL-3.0-or-later`.

[Explore the architecture →](/guide/how-it-fits)

</section>

</Home>
