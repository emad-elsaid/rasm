---
layout: home

hero:
  name: bui-go
  text: Blender's UI engine in pure Go
  tagline: A faithful, no-cgo port of BUI — Blender's widget tree, layout rules, input handling and drawing, decoupled from Blender.
  actions:
    - theme: brand
      text: Build Your First App
      link: /guide/first-app
    - theme: alt
      text: Live Showcase
      link: /guide/showcase
    - theme: alt
      text: Get Started
      link: /guide/introduction
    - theme: alt
      text: See Examples
      link: /guide/examples

features:
  - title: Pure Go
    details: No cgo, no CMake, no C toolchain. Cross-compilation works with GOOS and GOARCH.
  - title: Blender Widgets
    details: Panels, tabs, lists, trees, color pickers, menus, node editors and Blender's screen/area layout.
  - title: Declarative Facade
    details: Build a tree with ui.Column, widgets.Button, views.TreeView and typed callbacks, or drop to kit for exact control.
  - title: Headless Rendering
    details: Render any context into a gpu.Raster, assert pixels in tests, and present through the native Wayland/X11 hosts or the WebGL, GL and Vulkan presenters.
  - title: Pixel Fidelity
    details: The raster follows the C renderer; widgets, spacing and damage tracking are ported from BUI.
  - title: GPL-3.0
    details: A derivative of Blender's and BUI's GPL code, so the port stays GPL-3.0-or-later.
---

Browse the [component directory](/reference/components) or open a component
directly: [List View](/components/list-view),
[Number Slider](/components/number-slider), [Row](/components/row), and
[Color Picker](/components/color-picker).
