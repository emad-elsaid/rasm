# Visual tour

Start with one label. Each step adds one idea and runs the code beside it.
The guide imports the usage section of each program from `docs/examples/`.

Every step is live: the frame is a canvas running the example's own Go code as
a WebAssembly module. Each example starts as you scroll near it. Its Go runtime
and heap use tens of megabytes and stay in memory until you reload the page.

## 1. A label

The smallest component: text. `Bold` is one of the label's options.

::: example tour-label
:::

## 2. Add a button

A button is another node. The app's root column places it under the label.

::: example tour-button
:::

## 3. Put widgets in a row

`Row` shares the width between its children. The `Save` button uses
`Fixed: true`, so it keeps its natural size while the other two share the rest.

::: example tour-row
:::

## 4. Build a form

A column of rows: label + text field, number + dropdown, and two buttons.

::: example tour-form
:::

## 5. Wrap it in a panel

A panel adds a header, a collapse control, and a body. The progress bar is just
another child. Drag the header grip to float the panel and reorder it.

::: example tour-panel
:::

## 6. Switch pages with tabs

`Tabs` shows one child page at a time and keeps the others hidden.

::: example tour-tabs
:::

## 7. Scroll a taller column

Use `ScrollView` to scroll a tall child inside a fixed-height viewport.

::: example tour-scroll
:::

## 8. Split the window

`Split` places two panes side by side. `Factor` sets the first pane's
share of the available width.

::: example tour-split
:::

## 9. Add data views

Lists, trees, and grids look up items by index. This row shows one panel
for each view.

::: example tour-data
:::

## 10. Embed a node editor

Pan and zoom the node editor to explore its nodes, sockets, controls, and links.

::: example tour-editor
:::

## 11. Lay out a screen

A screen splits the window into areas. Each area has an editor type, a header,
and a body.

::: example tour-screen
:::

## Where to go next

- [Widgets](/guide/widgets): variants of every widget family
- [Layout](/guide/layout): columns, rows, boxes, grids, and panels
- [Lists, Trees, Grids](/guide/data-views)
- [Node Editor](/guide/node-editor)
- [Screens and Areas](/guide/screens)
