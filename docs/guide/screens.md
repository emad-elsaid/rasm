# Screens and areas

Component references and runnable examples:

- [Screen](/components/screen)
- [Area](/components/area)
- [Region](/components/region)
- [Two-area screen](/components/two-area-screen)

For navigation, see [Side tabs](/components/side-tabs) and [Sidebar](/components/sidebar).

Find areas and regions with `screen.Areas`, `AreaByEditor`,
`AreasByEditor`, or `AreaRegionOf`. Save the layout with `s.SaveLayout()` and
restore it with `s.SetLayout(saved)` or `screen.Screen.Saved`. `OnChange` reports
updated layout text. `OnArea` and `OnWindow` report area actions and detached
areas. Area operations include `SplitArea`, `JoinArea`, `CloseArea`,
`DockArea`, `SwapArea`, `MaximizeArea`, `RestoreArea`, and `FocusArea`.
