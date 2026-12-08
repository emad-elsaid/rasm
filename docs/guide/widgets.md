# Widgets

Every constructor takes an option struct. The zero value means "the kit's
defaults", so you only set what you need. Optional numbers use pointers via
`ui.Ptr`.

::: example widgets
:::

## Text and labels

```go
ui.Label("Static text", ui.LabelOpts{})
ui.Label("Bold", ui.LabelOpts{Bold: true})
ui.Label("Colored", ui.LabelOpts{Color: &ui.Color{1, 0.4, 0.2, 1}})
ui.Label("Icon", ui.LabelOpts{Icon: "CHECKMARK"})
```

`Align` can be `ui.AlignLeft`, `ui.AlignCenter` or `ui.AlignRight`.

## Buttons

```go
ui.Button("Save", ui.ButtonOpts{OnClick: save})
ui.Button("Run", ui.ButtonOpts{Icon: "PLAY", OnClick: run})
ui.Button("Flat", ui.ButtonOpts{Flat: true, OnClick: flat})
ui.IconButton("TRASH", ui.IconButtonOpts{OnClick: remove})
```

`OnClick` runs when the pointer is released over the button. `Flat` removes the
emboss. `IconButton` takes a Blender icon name.

## Booleans

```go
ui.Checkbox("Visible", true, ui.CheckOpts{
	OnChange: func(v bool) { fmt.Println(v) },
})
ui.Toggle("Enabled", false, ui.CheckOpts{})
ui.Decorator(true, ui.CheckOpts{})
```

`Toggle` is a checkbox drawn as a toggle; `Decorator` draws a checkmark without
a box. All three share `CheckOpts`.

## Numbers

```go
ui.NumberField("Count", 42, ui.NumberOpts{
	Min: ui.Ptr(0.0), Max: ui.Ptr(100.0), Integer: true,
	OnChange: func(v float64) { fmt.Println(v) },
})
ui.NumberSlider("Mix", 0.5, ui.NumberOpts{Min: ui.Ptr(0.0), Max: ui.Ptr(1.0)})
ui.Int("Count", 5, ui.NumberOpts{})
```

`Int` starts an integer field; `NumberField` and `NumberSlider` are floats.
`Precision`, `Step`, `Suffix` and `Default` are available on all three.

## Text input

```go
ui.TextField("Name", "Cube", ui.TextOpts{
	Placeholder: "Object name",
	OnChange:    func(s string) { fmt.Println(s) },
})
ui.SearchField("", ui.TextOpts{})
ui.HotkeyField("Shortcut", "Ctrl S", ui.TextOpts{})
ui.TextArea("line one\nline two", ui.TextAreaOpts{Rows: 4})
```

`TextOpts.Live` reports every keystroke instead of only on submit, when the
widget supports it.

## Choices

```go
ui.Dropdown("Mode", []string{"Add", "Multiply"}, "Add", ui.DropdownOpts{
	ChoiceOpts: ui.ChoiceOpts{OnChange: func(s string) { fmt.Println(s) }},
})
ui.EnumRow("Axis", []string{"X", "Y", "Z"}, "X", ui.EnumOpts{})
```

`Dropdown` opens a menu; `EnumRow` is an inline row of buttons. `Icons` is
parallel to `Items`. `IconOnly` hides the text.

## Colors

```go
ui.ColorSwatch("Base Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.SwatchOpts{
	OnChange: func(c ui.Color) { fmt.Println(c) },
})
ui.ColorPicker("Color", ui.Color{0.2, 0.5, 0.9, 1}, ui.ColorPickerOpts{})
```

`Color` is `[4]float32` in `0..1`. `Color3(r, g, b)` builds an opaque color.
`NoAlpha` hides the alpha controls.

## Feedback and decoration

```go
ui.Progress(0.6, ui.ProgressOpts{Text: "60%"})
ui.Meter(0.7, ui.MeterOpts{Low: ui.Ptr(0.2), High: ui.Ptr(0.8)})
ui.Scrollbar(ui.ScrollbarOpts{First: 0.25, Last: 0.5})
ui.Separator(ui.SeparatorOpts{})
ui.Spacer(ui.Opts{})
ui.Canvas(ui.Opts{})
```

`Meter` colors a value against low/high/optimum thresholds. `Canvas` is an empty
drawing node for custom rendering.

## Icons

Icons are Blender icon names:

```go
ui.Label("Mesh", ui.LabelOpts{Icon: "MESH_DATA"})
ui.Button("Delete", ui.ButtonOpts{Icon: "TRASH"})
```

Look up names with `kit.IconsLookup(name)` or enumerate them with
`kit.IconListCount` / `kit.IconListName`. Unknown names render as a blank icon.

## Next

- [Events and State](/guide/events)
- [Lists, Trees, Grids](/guide/data-views)
