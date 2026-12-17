// SPDX-License-Identifier: GPL-3.0-or-later

package fireball

import "testing"

func TestFireball_Shade(t *testing.T) {
	t.Run("ShadeFireball", testShadeFireball)
	t.Run("ShadeFireballShapeAndMotion", testShadeFireballShapeAndMotion)
	t.Run("ShadeFireballIgnoresInvalidBuffers", testShadeFireballIgnoresInvalidBuffers)
}

func testShadeFireball(t *testing.T) {
	const width, height = 16, 16
	dst := make([]byte, width*height*4)

	shadeFireball(dst, width, height, 0.5)

	changed := false

	for i := 0; i < len(dst); i += 4 {
		if dst[i] != 0 || dst[i+1] != 0 || dst[i+2] != 0 {
			changed = true
		}
		if dst[i+3] != 255 {
			t.Fatalf("pixel %d alpha = %d, want 255", i/4, dst[i+3])
		}
	}
	if !changed {
		t.Fatal("shading left every pixel black")
	}
}

func testShadeFireballShapeAndMotion(t *testing.T) {
	const width, height = 160, 180
	first := make([]byte, width*height*4)
	second := make([]byte, width*height*4)

	shadeFireball(first, width, height, 0.4)
	shadeFireball(second, width, height, 1.7)

	different := false
	brightPixels := 0

	for i := 0; i < len(first); i += 4 {
		if first[i] != second[i] || first[i+1] != second[i+1] || first[i+2] != second[i+2] {
			different = true
		}
		if first[i] > 180 && first[i+1] > 130 {
			brightPixels++
		}
		if first[i+3] != 255 {
			t.Fatalf("pixel %d alpha = %d, want 255", i/4, first[i+3])
		}
	}
	if !different {
		t.Fatal("fireball did not change between frames")
	}
	if brightPixels == 0 {
		t.Fatal("fireball has no hot regions")
	}
	if first[0] != 0 || first[1] != 0 || first[2] != 0 {
		t.Fatalf("background corner = %v, want black", first[:3])
	}
}

func testShadeFireballIgnoresInvalidBuffers(t *testing.T) {
	dst := []byte{1, 2, 3, 4}
	shadeFireball(dst, 2, 2, 0)
	if dst[0] != 1 || dst[1] != 2 || dst[2] != 3 || dst[3] != 4 {
		t.Fatalf("short buffer changed: %v", dst)
	}
}

func shadeFireball(dst []byte, w, h int, seconds float64) {
	f := Fireball{seconds: seconds, heightScale: 1, brightness: 1, hue: 30}
	f.shade(dst, w, h)
}
