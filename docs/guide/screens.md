# Screens and Areas

Component references and runnable examples:

- [Screen](/components/screen)
- [Area](/components/area)
- [Region](/components/region)
- [Two-area screen](/components/two-area-screen)

Side tabs and sidebars are documented separately.

Screens expose area lookup (`ScreenAreas`, `AreaByEditor`,
`AreasByEditor`, `AreaRegionOf`) and layout persistence through
`s.Layout()`/`s.SetLayout(saved)` or `ScreenOpts.Saved`. `OnChange` reports
updated layout text; `OnArea` and `OnWindow` report area actions and detached
areas. Area operations include `SplitArea`, `JoinArea`, `CloseArea`,
`DockArea`, `SwapArea`, `MaximizeArea`, `RestoreArea`, and `FocusArea`.
