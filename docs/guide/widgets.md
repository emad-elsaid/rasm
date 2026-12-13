# Widgets

Every constructor takes an option struct. The zero value means "the kit's
defaults", so you only set what you need. Optional numbers use a pointer:
`new(12)` for an int or `new(0.0)` for a float. Nil keeps the kit default; a pointer also makes `0` a valid value.

::: example widgets
:::

## Text and labels

::: example labels
:::

`Align` can be `ui.AlignLeft`, `ui.AlignCenter` or `ui.AlignRight`.

## Buttons

::: example buttons
:::

`OnClick` runs when the pointer is released over the button. `Flat` removes the
emboss. `IconButton` takes a Blender icon name.

## Booleans

::: example booleans
:::

`Toggle` is a checkbox drawn as a toggle; `Decorator` draws a checkmark without
a box. All three share `CheckOpts`.

## Numbers

::: example numbers
:::

`Int` starts an integer field; `NumberField` and `NumberSlider` are floats.
`Precision`, `Step`, `Suffix` and `Default` are available on all three.

## Text input

::: example text
:::

`TextOpts.Live` reports every keystroke instead of only on submit, when the
widget supports it.

## Choices

::: example choices
:::

`Dropdown` opens a menu; `EnumRow` is an inline row of buttons. `Icons` is
parallel to `Items`. `IconOnly` hides the text.

## Colors

::: example colors
:::

`Color` is `[4]float32` in `0..1`. `Color3(r, g, b)` builds an opaque color.
`NoAlpha` hides the alpha controls.

## Feedback and decoration

::: example feedback
:::

`Meter` colors a value against low/high/optimum thresholds. `Scrollbar` and
`Separator` are the other feedback nodes shown. `Canvas` is an empty drawing
node for custom rendering.

## Icons

Icons are Blender icon names:

::: example icons
:::

Look up names with `kit.IconsLookup(name)` or enumerate them with
`kit.IconListCount` / `kit.IconListName`. Unknown names render as a blank icon.

## Next

- [Events and State](/guide/events)
- [Lists, Trees, Grids](/guide/data-views)
