// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for script fallback: the range table, the group filename lists,
// the per-glyph face choice and its per-face synthetic style.

package text

import (
	"encoding/binary"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/go-text/typesetting/font/opentype/tables"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/math/fixed"
)

func TestRun_Mask(t *testing.T) {
	fonts := fontsIn(t.TempDir())

	t.Run("bitmap bearings and overhang", func(t *testing.T) {
		data, err := os.ReadFile("testdata/Bitmap.ttf")
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("Bitmap", 0, data))

		line := fonts.Layout("Bitmap", 0, 109, "👨‍👩‍👧‍👦")
		require.Len(t, line.layout, 1)

		line.layout[0].shape.offset = fixed.P(-48, -42)

		_, w, h, ox, oy, ok := line.Mask()
		require.True(t, ok)
		require.GreaterOrEqual(t, ox, 48)
		require.GreaterOrEqual(t, oy, 101+42)
		require.GreaterOrEqual(t, w-ox, 136-48)
		require.GreaterOrEqual(t, h, 128)

		var ink image.Rectangle

		for i, pixel := range line.ColorPixels(0) {
			if pixel>>24 != 0 {
				x, y := i%w-ox, i/w-oy

				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}

		require.Equal(t, image.Rect(7, 4, 128, 124).Sub(image.Pt(48, 143)), ink)
	})

	t.Run("Script fixtures", func(t *testing.T) {
		for _, tc := range []struct{ name, file, s string }{
			{"Latin", "", "Café"},
			{"Arabic", "", "السَّلَامُ"},
			{"Persian", "", "می\u200cخواهم"},
			{"Urdu", "", "پاکستان"},
			{"Hebrew", "Hebrew.ttf", "שלום עולם"},
			{"Indic", "Devanagari.ttf", "नमस्ते दुनिया क्षि"},
			{"Thai", "Thai.ttf", "สวัสดีภาษาไทย"},
			{"CJK", "CJK.otf", "日本語、世界。한글"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if tc.file != "" {
					data, err := os.ReadFile("testdata/" + tc.file)
					require.NoError(t, err)
					require.NoError(t, fonts.AddFont(tc.name, 0, data))
				}

				run := fonts.Layout(tc.name, 0, 32, tc.s)
				require.NotEmpty(t, run.layout)

				for _, g := range run.layout {
					if g.shape != nil {
						require.NotZero(t, g.shape.id)
					}
				}

				mask, _, _, _, _, ok := run.Mask()
				require.True(t, ok)
				require.NotZero(t, slices.Max(mask))

				width, ok := fonts.MeasureText(tc.name, 0, 32, tc.s)
				require.True(t, ok)
				require.InDelta(t, width, run.Width(), 0)
			})
		}
	})

	t.Run("Localized Han", func(t *testing.T) {
		data, err := os.ReadFile("testdata/CJK.otf")
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("Han", 0, data))

		plain := fonts.Layout("Han", FontHanJA, 32, "海")
		for _, s := range []string{"海\ufe00", "海\U000e0100"} {
			variant := fonts.Layout("Han", FontHanJA, 32, s)
			require.Equal(t, len(s), variant.Move(0, true))
			require.NotEqual(t, plain.layout[0].shape.id, variant.layout[0].shape.id)
		}

		masks := make([][]byte, 0, 3)

		for _, flags := range []int{0, FontHanJA, FontHanKO} {
			run := fonts.Layout("Han", flags, 32, "骨直令返辺海")
			mask, _, _, _, _, ok := run.Mask()
			require.True(t, ok)
			require.InDelta(t, 192, run.Width(), 0)
			require.NotContains(t, masks, mask)

			masks = append(masks, mask)
		}
	})
}

func TestRun_Line(t *testing.T) {
	fonts := fontsIn(t.TempDir())

	const prefix = "a\u202e"

	paragraph := fonts.Layout("", 0, 24, prefix+"abc\u202c")
	line := paragraph.Line(len(prefix), len(prefix)+3)
	require.True(t, line.Contextual())
	require.Equal(t, FontLTR, line.Direction())
	require.Equal(t, []rune{'c', 'b', 'a'}, []rune{line.layout[0].r, line.layout[1].r, line.layout[2].r})
	require.Equal(t, 0, line.layout[2].shape.cluster)
	require.Nil(t, fonts.Layout("", 0, 24, "a\u0301b").Line(1, 3))
}

func TestRun_Drawable(t *testing.T) {
	fonts := fontsIn(t.TempDir())
	line := fonts.LayoutFragment("", FontRTL, 24, "ببب", 2, 4)
	draw := line.Drawable()
	require.NotEmpty(t, draw.mask)
	require.Empty(t, line.mask)
	require.Same(t, draw, line.Drawable())
	fonts.SetTextCacheBudgets(-1, 0)
	require.NotSame(t, draw, line.Drawable())
}

func TestResources_Layout(t *testing.T) {
	fonts := fontsIn(t.TempDir())

	t.Run("Shaped tab", func(t *testing.T) {
		tab := fonts.Layout("", 0, 24, "A\tب")
		space := fonts.Layout("", 0, 24, "A ب")
		require.InDelta(t, space.Width(), tab.Width(), 0.001)
		require.InDelta(t, space.Caret(2), tab.Caret(2), 0.001)
		require.Equal(t, space.layout[1].shape.id, tab.layout[1].shape.id)
	})

	t.Run("Reshaped lines", func(t *testing.T) {
		const s = "بببببببببببب"

		line := fonts.Layout("", 0, 24, s)
		start := 0

		for end := range line.Wrap(40) {
			require.LessOrEqual(t, fonts.Layout("", 0, 24, s[start:end]).Width(), float32(40))

			start = end
		}

		require.LessOrEqual(t, fonts.Layout("", 0, 24, s[start:]).Width(), float32(40))
	})

	t.Run("Continuation kerning", func(t *testing.T) {
		const s = "سلام AVAVAVAV"

		line := fonts.Layout("", 0, 12, s)
		forced := fonts.Layout("", FontRTL, 12, s)
		require.Equal(t, FontRTL, line.Direction())
		require.Equal(t, slices.Collect(forced.Wrap(16)), slices.Collect(line.Wrap(16)))
	})

	t.Run("Arabic", func(t *testing.T) {
		const s = "سلام"

		line := fonts.Layout("", 0, 24, s)
		require.NotEmpty(t, line.layout)
		require.NotNil(t, line.layout[0].shape)
		require.Greater(t, line.Caret(0), line.Caret(len(s)))
		require.Equal(t, len(s), line.HitTest(0))
		require.Equal(t, 2, line.Move(0, false))
		require.Equal(t, 0, line.Move(2, true))

		for _, g := range line.layout {
			require.NotZero(t, g.shape.id)
		}

		prepared, advance := fonts.PrepareText("", 0, 24, s)
		require.Same(t, line, prepared)
		require.InDelta(t, line.Width(), advance, 0)
		require.NotEmpty(t, prepared.mask)
	})

	t.Run("Mixed", func(t *testing.T) {
		const s = "ab سلام 123"

		line := fonts.Layout("", 0, 24, s)
		require.Less(t, line.Caret(len(s)-2), line.Caret(len(s)-1))

		var spans int

		for x, y := range line.Selection(0, len("ab س")) {
			require.Less(t, x, y)

			spans++
		}

		require.Equal(t, 2, spans)
	})

	t.Run("DirectionBoundaries", func(t *testing.T) {
		for _, tc := range []struct {
			flags int
			s     string
		}{{FontRTL, "abc"}, {FontLTR, "سلام"}, {FontRTL, "aبc"}, {FontLTR, "بaب"}} {
			line := fonts.Layout("", tc.flags, 24, tc.s)
			for i := range tc.s {
				require.Equal(t, i, line.HitTest(line.Caret(i)), tc.s)
			}

			require.Equal(t, len(tc.s), line.HitTest(line.Caret(len(tc.s))), tc.s)
		}

		line := fonts.Layout("", 0, 24, "aبc")
		require.Less(t, line.Caret(1), line.Caret(3))
		require.Equal(t, 3, line.Move(1, true))
		require.Equal(t, 1, line.HitTest(line.Caret(1)))

		for _, s := range []string{"aب", "بa", "aبب", "بaa", "aب1", "aب12c", "aب12بc", "ب1aب"} {
			line = fonts.Layout("", 0, 24, s)
			require.Equal(t, len(s), line.HitTest(line.Caret(len(s))), s)

			for i := range s {
				require.Equal(t, i, line.HitTest(line.Caret(i)), s)
			}
		}
	})

	t.Run("Malformed", func(t *testing.T) {
		line := fonts.Layout("", 0, 24, "\xffA")
		require.Equal(t, 1, line.Move(0, true))
		require.Equal(t, 1, line.Fit(line.Caret(1)))
	})

	t.Run("SkippedRune", func(t *testing.T) {
		line := fonts.Layout("", 0, 24, "A\u200BB")
		require.InDelta(t, line.Caret(1), line.Caret(4), 0)
	})

	t.Run("Cluster", func(t *testing.T) {
		for _, s := range []string{"e\u0301", "👍🏽", "🇪🇬", "👩🏽‍💻", "1️⃣"} {
			line := fonts.Layout("", 0, 24, s)
			require.Equal(t, len(s), line.Move(0, true), s)
			require.Equal(t, 0, line.Move(len(s), false), s)
		}
	})
}

func TestRun_ColorPixels(t *testing.T) {
	for _, name := range []string{"Bitmap", "COLR"} {
		t.Run(name, func(t *testing.T) {
			fonts := fontsIn(t.TempDir())
			data, err := os.ReadFile("testdata/" + name + ".ttf")
			require.NoError(t, err)
			require.NoError(t, fonts.AddFont(name, 0, data))

			sequences := []string{"👨‍👩‍👧‍👦"}
			if name == "COLR" {
				sequences = append(sequences, "😀", "🔥", "🇯🇵", "1️⃣", "#️⃣", "❤️", "👍🏾", "🏳️‍🌈", "🧑🏽‍🚀",
					"🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f")
			}

			for _, s := range sequences {
				line := fonts.Layout(name, 0, 40, s)
				require.Equal(t, len(s), line.Move(0, true))
				require.Zero(t, line.Move(len(s), false))

				pixels := line.ColorPixels(0)
				require.NotEmpty(t, pixels, s)
				require.NotZero(t, slices.Max(pixels), s)
				require.Same(t, &pixels[0], &line.ColorPixels(0)[0])
			}
		})
	}

	fonts := fontsIn(t.TempDir())
	primary := fonts.fontGet("", 0, 32).primary

	primary.shape.color = true

	face := shapingFace(primary)
	line := fonts.Layout("", 0, 32, "H")
	require.NotNil(t, line.layout[0].shape)

	id := uint16(line.layout[0].shape.id)
	data := []byte{0, 0, 0, 1, 0, 0, 0, 14, 0, 0, 0, 20, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 255, 255}
	binary.BigEndian.PutUint16(data[14:], id)
	binary.BigEndian.PutUint16(data[20:], id)

	colr, err := tables.ParseCOLR(data)
	require.NoError(t, err)

	face.COLR = &colr
	face.CPAL = [][]tables.ColorRecord{{{Alpha: 255}}}

	red := line.ColorPixels(0xff0000)
	require.Contains(t, red, uint32(0xffff0000))

	blue := line.ColorPixels(0x0000ff)
	require.Contains(t, blue, uint32(0xff0000ff))
	require.Contains(t, red, uint32(0xffff0000))
	require.Same(t, &blue[0], &line.ColorPixels(0x0000ff)[0])
}

func TestRun_VisualRanges(t *testing.T) {
	fonts := fontsIn(t.TempDir())

	const s = "aبب12ت "

	line := fonts.Layout("", FontLTR, 24, s)

	for _, tc := range []struct {
		start, end int
		want       [][2]int
	}{
		{0, len(s), [][2]int{{0, 1}, {9, 7}, {5, 7}, {5, 1}, {9, 10}}},
		{1, 7, [][2]int{{5, 7}, {5, 1}}},
		{7, len(s), [][2]int{{9, 7}, {9, 10}}},
	} {
		var ranges [][2]int

		for a, b := range line.VisualRanges(tc.start, tc.end) {
			ranges = append(ranges, [2]int{a, b})
		}

		require.Equal(t, tc.want, ranges)
	}
}

func TestRunGet(t *testing.T) {
	fonts := NewResources()

	t.Run("UncachedSlot", func(t *testing.T) {
		slot := *fonts.openSlot("", 0, 16)
		first := runGet(&slot, "abc")
		require.NotSame(t, first, runGet(&slot, "abc"))
	})

	tr := NewResources()

	tr.runs.budget = 1024

	s := tr.openSlot("", 0, 64)
	gen := tr.TextGeneration()
	first := runGet(s, "a")
	second := runGet(s, "b")
	require.Same(t, first, runGet(s, "a"))
	runGet(s, "c")

	require.Same(t, first, runGet(s, "a"))
	require.NotSame(t, second, runGet(s, "b"))

	large, _ := tr.PrepareText("", 0, 64, "a")
	require.NotNil(t, large)
	require.NotSame(t, large, runGet(s, "a"))
	tr.SetTextCacheBudgets(-1, 0)

	uncached := runGet(s, "a")
	require.NotSame(t, uncached, runGet(s, "a"))
	require.Same(t, gen, tr.TextGeneration())
}

func TestAsksEmoji(t *testing.T) {
	require.True(t, asksEmoji([]rune("A\uFE0F"), 0))
	require.False(t, asksEmoji([]rune("A"), 0))
	require.False(t, asksEmoji([]rune("\uFE0FB"), 0), "the lookahead is the next rune")
	require.True(t, asksEmoji([]rune("A\uFE0F\uFE0F"), 1))
	require.True(t, asksEmoji([]rune("AB\uFE0F"), 1))
	require.False(t, asksEmoji(nil, 0))
}

func TestUtf8Next(t *testing.T) {
	for _, tt := range []struct {
		name string
		in   string
		want rune
		next int
	}{
		{"ascii", "A", 'A', 1},
		{"two bytes", "\xc3\xa9", 'é', 2},
		{"four bytes", "\xf0\x9f\x98\x80", 0x1F600, 4},
		{"truncated sequence is one replacement", "\xe4\xb8", 0xFFFD, 2},
		{"broken sequence consumes its lead", "\xe4A\x80", 0xFFFD, 1},
		{"bad lead byte", "\xff", 0xFFFD, 1},
		{"overlong decodes as its scalar", "\xc0\x80", 0, 2},
		{"surrogate decodes as its scalar", "\xed\xa0\x80", 0xD800, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, n := utf8Next(tt.in)
			require.Equal(t, tt.want, r)
			require.Equal(t, tt.next, n)
		})
	}

	runes := runRunes("A\xffB")
	require.Equal(t, []rune{'A', 0xFFFD, 'B'}, runes)
}

func TestKernAdvance(t *testing.T) {
	fonts := NewResources()

	t.Run("KerningUsesLegacyKernOnly", func(t *testing.T) {
		s := fonts.fontGet("", 0, 16)
		require.NotNil(t, s)
		require.False(t, s.primary.kern, "the embedded Inter has no kern table")
		require.Zero(t, kernAdvance(s.primary, 'A', 'V'), "no legacy kern table, no kerning")
	})

	t.Run("KernAdvanceScalesToPixels", func(t *testing.T) {
		path := ""

		for _, p := range []string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSansCondensed.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
			"/usr/share/fonts/liberation/LiberationSans-Regular.ttf",
		} {
			if _, err := os.Stat(p); err == nil {
				path = p

				break
			}
		}

		if path == "" {
			t.Skip("no legacy-kern font installed")
		}

		src := &fontSource{path: path}
		require.NotNil(t, fonts.sourceFont(src))

		f := fonts.sourceFace(src, 13, 0)
		require.NotNil(t, f)
		require.True(t, f.kern)

		raw := f.face.Kern('T', 'o') // font units (upem passed as ppem)
		if raw == 0 {
			t.Skip("no kern pair")
		}

		upem := float64(f.sfnt.UnitsPerEm())
		want := fixed.Int26_6(math.Round(float64(raw) * float64(f.ppem) / upem))
		got := kernAdvance(f, 'T', 'o')
		require.Equal(t, want, got)
		require.NotEqual(t, raw, got, "the value is in pixels")
		require.Greater(t, absInt(int(got)), 1, "a real kern pair is not rounded away")
	})
}
