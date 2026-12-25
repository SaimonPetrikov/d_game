package lighting

import (
	"math"
	"testing"
)

func alphaAt(t *testing.T, px []byte, size, x, y int) byte {
	t.Helper()
	i := 4 * (y*size + x)
	if px[i] != px[i+3] || px[i+1] != px[i+3] || px[i+2] != px[i+3] {
		t.Fatalf("(%d,%d): не premultiplied белый: %v", x, y, px[i:i+4])
	}
	return px[i+3]
}

// AC-2.2
func TestRadialPixels(t *testing.T) {
	t.Parallel()
	for _, size := range []int{0, 1, 16, 128} {
		px := radialPixels(size)
		if len(px) != 4*size*size {
			t.Fatalf("size %d: len = %d", size, len(px))
		}
		if size < 16 {
			continue
		}
		c := size / 2
		center := alphaAt(t, px, size, c, c)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				v := alphaAt(t, px, size, x, y)
				if v > center {
					t.Fatalf("size %d: (%d,%d)=%d ярче центра %d", size, x, y, v, center)
				}
				if v != alphaAt(t, px, size, size-1-x, y) || v != alphaAt(t, px, size, y, x) {
					t.Fatalf("size %d: круг несимметричен в (%d,%d)", size, x, y)
				}
			}
		}
		for _, p := range [][2]int{{0, 0}, {size - 1, 0}, {0, size - 1}, {size - 1, size - 1}} {
			if v := alphaAt(t, px, size, p[0], p[1]); v != 0 {
				t.Errorf("size %d: угол %v = %d", size, p, v)
			}
		}
	}
}

// AC-2.2
func TestConePixels(t *testing.T) {
	t.Parallel()
	const size = 16
	tests := []struct {
		name           string
		half, softness float64
	}{
		{"узкий конус", 0.32, 0.35},
		{"широкий конус", 0.5, 0.35},
		{"без мягкого края", 0.45, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			px := conePixels(size, tt.half, tt.softness)
			if len(px) != 4*size*size {
				t.Fatalf("len = %d", len(px))
			}
			for y := 0; y < size; y++ {
				for x := 0; x < size/2; x++ {
					if v := alphaAt(t, px, size, x, y); v != 0 {
						t.Fatalf("позади вершины (%d,%d) = %d", x, y, v)
					}
				}
			}
			// На оси +X (две строки у центра) конус светит и слабеет с расстоянием.
			for x := size / 2; x < size-1; x++ {
				up, down := alphaAt(t, px, size, x, size/2-1), alphaAt(t, px, size, x, size/2)
				if up != down {
					t.Errorf("x=%d: конус несимметричен: %d и %d", x, up, down)
				}
				if x >= size/2+2 && up == 0 {
					t.Errorf("x=%d: на оси темно", x)
				}
			}
			for _, x := range []int{size / 2, size - 1} {
				for _, y := range []int{0, size - 1} {
					if v := alphaAt(t, px, size, x, y); v != 0 {
						t.Errorf("(%d,%d) вне конуса = %d", x, y, v)
					}
				}
			}
		})
	}
}

func TestSpritePixels(t *testing.T) {
	t.Parallel()
	px := spritePixels(2, func(dx, dy, radius float64) float64 {
		if radius != 1 || math.Abs(dx) != 0.5 || math.Abs(dy) != 0.5 {
			t.Errorf("value(%v, %v, %v)", dx, dy, radius)
		}
		if dx > 0 {
			return 1
		}
		return 0.5
	})
	for i, want := range []byte{128, 255, 128, 255} {
		if got := alphaAt(t, px, 2, i%2, i/2); got != want {
			t.Errorf("пиксель %d = %d, want %d", i, got, want)
		}
	}
}
