// SPDX-License-Identifier: GPL-3.0-or-later

package templates

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestTemplateOwners(t *testing.T) {
	for _, widget := range []kit.Widget{
		NewIDSelector(nil, "", IDSelectorOpts{}),
		NewPathField("", "", PathFieldOpts{}),
		NewColorRamp(nil, ColorRampOpts{}),
		NewCurveMapping(nil, CurveMappingOpts{}),
	} {
		require.Same(t, widget, widget.BaseWidget().Widget)
	}
}

func TestIDSelectorMappingAndCallbacks(t *testing.T) {
	var changed string
	var created string
	unlinked := 0
	sel := NewIDSelector([]string{"Metal", "Glass"}, "Metal", IDSelectorOpts{
		Icon:     "MATERIAL",
		FakeUser: true,
		OnChange: func(name string) { changed = name },
		OnNew:    func(name string) { created = name },
		OnUnlink: func() { unlinked++ },
		Padding:  2,
	})
	checkSelectorControls(t, sel)
	browse := kit.As[*menus.Dropdown](sel.Child(0))
	name := kit.As[*text.Text](sel.Child(1))
	dup, unlink := sel.Kids[3], sel.Kids[4]

	root := kit.NewColumn(sel)
	coretest.Bind(root)

	// picking from the menu selects the name
	browse.SetValue(1)
	require.Equal(t, "Glass", changed)
	require.Equal(t, "Glass", name.Text)
	require.Equal(t, "Glass", IDSelectorValue(sel))

	// renaming the selected item renames it in place
	name.SetValueString("Plastic")
	require.Equal(t, "Plastic", changed)
	require.Equal(t, []string{"Metal", "Plastic"}, IDSelectorItems(sel))
	require.Equal(t, 1, int(browse.Value))
	require.Equal(t, []string{"MATERIAL", "MATERIAL"}, browse.ItemIconsS)

	// a duplicate gets the next free .NNN name and reports OnNew
	kit.Click(dup)
	require.Equal(t, []string{"Metal", "Plastic", "Plastic.001"}, IDSelectorItems(sel))
	require.Equal(t, "Plastic.001", IDSelectorValue(sel))
	require.Equal(t, "Plastic.001", created)
	require.Equal(t, "Plastic.001", changed)
	kit.Click(dup)
	require.Equal(t, "Plastic.001.001", IDSelectorValue(sel))

	// unlink clears the name but keeps the items
	kit.Click(unlink)
	require.Empty(t, IDSelectorValue(sel))
	require.Equal(t, 1, unlinked)
	require.Len(t, IDSelectorItems(sel), 4)

	// an empty selection duplicates the upstream "Data" base name
	kit.Click(dup)
	require.Equal(t, "Data.001", IDSelectorValue(sel))
	require.Contains(t, IDSelectorItems(sel), "Data.001")
	require.Equal(t, "Data.001", created)
	SetIDSelectorValueSilent(sel, "")
	kit.Click(dup)
	require.Equal(t, "Data.002", IDSelectorValue(sel))
	require.Equal(t, "Data.002", created)
}

func TestPathFieldMappingAndBrowse(t *testing.T) {
	var changed []string
	picked := "/tmp/chosen"
	field := NewPathField("Path", "/tmp/start", PathFieldOpts{
		Directory: true,
		OnBrowse:  func() string { return picked },
		OnChange:  func(path string) { changed = append(changed, path) },
	})
	require.Equal(t, "row", field.Type())
	require.Len(t, field.Kids, 2)
	require.True(t, field.Align)
	text := kit.As[*text.Text](field.Child(0))
	button := kit.As[*controls.Button](field.Child(1))
	require.Equal(t, "text", text.Type())
	require.Equal(t, "Path", text.Label)
	require.InDelta(t, 8, text.Weight, 1e-6)
	require.Equal(t, "button", button.Type())
	require.Zero(t, button.Weight)
	require.Equal(t, kit.IconsLookup("FILE_FOLDER"), button.Icon)
	require.True(t, PathFieldDirectory(field))
	require.Equal(t, "/tmp/start", PathFieldValue(field))

	root := kit.NewColumn(field)
	coretest.Bind(root)
	kit.Click(button)
	require.Equal(t, []string{"/tmp/chosen"}, changed)
	require.Equal(t, "/tmp/chosen", PathFieldValue(field))

	// a cancelled host picker changes nothing
	picked = ""
	kit.Click(button)
	require.Equal(t, []string{"/tmp/chosen"}, changed)

	// typing reports through the text field's change
	text.SetValueString("/tmp/typed")
	require.Equal(t, []string{"/tmp/chosen", "/tmp/typed"}, changed)

	// the setters: notifying and silent
	SetPathFieldValue(field, "/tmp/set")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	SetPathFieldValueSilent(field, "/tmp/silent")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	require.Equal(t, "/tmp/silent", PathFieldValue(field))
	require.False(t, PathFieldDirectory(NewPathField("", "", PathFieldOpts{})))

	// without a host callback the kit dialog runs; headless it is a no-op
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	plain := NewPathField("", "/tmp/keep", PathFieldOpts{Directory: true})
	PathFieldBrowse(plain)
	require.Equal(t, "/tmp/keep", PathFieldValue(plain))
}

func TestPathFieldUsesContextPicker(t *testing.T) {
	field := NewPathField("Path", "/old", PathFieldOpts{})
	ctx := kit.NewContext(kit.NewColumn(field))
	defer ctx.Free()
	ctx.Picker = kit.FilePickerFunc(
		func(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
			return []string{"/tmp/picked"}, 1, nil
		},
	)
	PathFieldBrowse(field)
	require.Equal(t, "/tmp/picked", PathFieldValue(field))
}

func TestPathFieldWithoutContextPicker(t *testing.T) {
	field := NewPathField("Path", "/old", PathFieldOpts{})
	ctx := kit.NewContext(kit.NewColumn(field))
	defer ctx.Free()
	PathFieldBrowse(field)
	require.Equal(t, "/old", PathFieldValue(field))
}

func TestTemplatesHeadlessRender(t *testing.T) {
	id := NewIDSelector([]string{"Metal", "Glass"}, "Metal", IDSelectorOpts{})
	path := NewPathField("Path", "/tmp/file", PathFieldOpts{})
	root := kit.NewColumnWith(kit.StackOpts{Padding: 4}, id, path)
	ctx := coretest.Bind(root)
	ctx.Configure(420, 120)
	raster := gpu.NewRaster(420, 120)
	ctx.Render(raster, 420, 120, true)

	for name, n := range map[string]kit.Widget{"id selector": id, "path field": path} {
		require.NotZero(t, n.BaseWidget().W, name)
		require.NotZero(t, n.BaseWidget().H, name)
		require.Greater(t, rectNonZero(raster, n.BaseWidget()), 0, name)
	}
}

func rectNonZero(r *gpu.Raster, n *kit.Base) int {
	x0, y0 := max(n.X, 0), max(n.Y, 0)
	x1, y1 := min(n.X+n.W, r.Width()), min(n.Y+n.H, r.Height())
	count := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if r.Pixels()[y*r.Width()+x] != 0 {
				count++
			}
		}
	}

	return count
}

func checkSelectorControls(t *testing.T, sel *IDSelector) {
	t.Helper()
	require.Equal(t, "row", sel.Type())
	require.Len(t, sel.Kids, 5)
	require.Equal(t, 2, sel.Padding)
	require.True(t, sel.Align)

	browse := kit.As[*menus.Dropdown](sel.Child(0))
	fake := kit.As[*controls.Toggle](sel.Child(2))
	name, dup, unlink := sel.Kids[1], sel.Kids[3], sel.Kids[4]
	require.Equal(t, "dropdown", browse.Type())
	require.True(t, browse.IconOnly)
	require.Zero(t, browse.Weight)
	require.Equal(t, []string{"Metal", "Glass"}, IDSelectorItems(sel))
	require.Equal(t, []string{"MATERIAL", "MATERIAL"}, browse.ItemIconsS, "one icon per item")
	require.Equal(t, "text", name.Type())
	require.InDelta(t, 6, name.Weight, 1e-6)
	require.Equal(t, "Metal", IDSelectorValue(sel))
	empty := NewIDSelector([]string{"Metal", "Glass"}, "", IDSelectorOpts{})
	require.Equal(t, "", IDSelectorValue(empty), "\"\" is upstream's empty selection")
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Emboss)
	require.Equal(t, kit.IconsLookup("FAKE_USER_OFF"), fake.Icon)
	require.Equal(t, kit.IconsLookup("FAKE_USER_ON"), fake.IconOn)
	require.True(t, IDSelectorFakeUser(sel))
	require.Zero(t, dup.Weight)
	require.Zero(t, unlink.Weight)
}

func TestIDSelectorSetters(t *testing.T) {
	var changed string
	sel := NewIDSelector([]string{"Metal", "Plastic"}, "Plastic", IDSelectorOpts{
		Icon: "MATERIAL", FakeUser: true, OnChange: func(name string) { changed = name },
	})
	coretest.Bind(kit.NewColumn(sel))
	browse := sel.browse

	// the value setter selects an item and reports, silent does not
	SetIDSelectorValue(sel, "Metal")
	require.Equal(t, "Metal", changed)
	require.Equal(t, 0, int(browse.Value))
	changed = ""
	SetIDSelectorValueSilent(sel, "Plastic")
	require.Empty(t, changed)
	require.Equal(t, 1, int(browse.Value))

	// external item replacement keeps an icon per item
	SetIDSelectorItems(sel, []string{"Wood", "Stone", "Air"})
	require.Equal(t, []string{"Wood", "Stone", "Air"}, IDSelectorItems(sel))
	require.Equal(t, []string{"MATERIAL", "MATERIAL", "MATERIAL"}, browse.ItemIconsS)

	SetIDSelectorFakeUser(sel, false)
	require.False(t, IDSelectorFakeUser(sel))
}
