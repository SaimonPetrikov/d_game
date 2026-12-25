package lighting

import (
	"math"
	"reflect"
	"regexp"
	"testing"

	"d_game/config"
)

// AC-5.1: набор uniform-ов совпадает с объявленными в шейдере.
func TestPostUniformsKeys(t *testing.T) {
	t.Parallel()
	decl := regexp.MustCompile(`(?m)^var (\w+) (float|vec2)$`).FindAllStringSubmatch(string(postShaderSrc), -1)
	if len(decl) == 0 {
		t.Fatal("в шейдере не найдены uniform-ы")
	}
	u := postUniforms(config.Visual.Post, 1, 340, 240)
	if len(u) != len(decl) {
		t.Errorf("ключей %d, объявлено в шейдере %d", len(u), len(decl))
	}
	for _, d := range decl {
		v, ok := u[d[1]]
		if !ok {
			t.Errorf("нет uniform %s", d[1])
			continue
		}
		switch d[2] {
		case "float":
			if _, ok := v.(float32); !ok {
				t.Errorf("%s: тип %T, want float32", d[1], v)
			}
		case "vec2":
			if s, ok := v.([]float32); !ok || len(s) != 2 {
				t.Errorf("%s: %T %v, want []float32 длины 2", d[1], v, v)
			}
		}
	}
}

// AC-5.1
func TestPostUniformsValues(t *testing.T) {
	t.Parallel()
	f := config.PostFeel{
		VignetteStrength: 0.4, VignetteRadius: 0.5, VignetteSoftness: 0.6,
		ScanlineStrength: 0.1, ScanlinePeriod: 2,
		BandSpeed: 2, BandHeight: 10, BandStrength: 0.05, BandShift: 1,
	}
	with := func(mod func(f *config.PostFeel)) config.PostFeel {
		c := f
		mod(&c)
		return c
	}
	tests := []struct {
		name            string
		f               config.PostFeel
		frame, w, h     int
		bandY, scanline float32
	}{
		{"старт: полоса над экраном", f, 0, 320, 90, -5, 0.1},
		{"середина прохода", f, 25, 320, 90, 45, 0.1},
		{"перед возвратом", f, 49, 320, 90, 93, 0.1},
		{"полоса вернулась по модулю", f, 50, 320, 90, -5, 0.1},
		{"много проходов", f, 50*1000 + 25, 320, 90, 45, 0.1},
		{"период 1 выключает строки", with(func(c *config.PostFeel) { c.ScanlinePeriod = 1 }), 0, 320, 90, -5, 0},
		{"период 0 выключает строки", with(func(c *config.PostFeel) { c.ScanlinePeriod = 0 }), 0, 320, 90, -5, 0},
		{"нулевой ход полосы — без NaN", with(func(c *config.PostFeel) { c.BandHeight = 0 }), 7, 320, 0, 0, 0.1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u := postUniforms(tt.f, tt.frame, tt.w, tt.h)
			want := map[string]any{
				"Time":             float32(tt.frame),
				"Size":             []float32{float32(tt.w), float32(tt.h)},
				"BandY":            tt.bandY,
				"BandHeight":       float32(tt.f.BandHeight),
				"BandStrength":     float32(tt.f.BandStrength),
				"BandShift":        float32(tt.f.BandShift),
				"ScanlineStrength": tt.scanline,
				"ScanlinePeriod":   float32(tt.f.ScanlinePeriod),
				"VignetteStrength": float32(tt.f.VignetteStrength),
				"VignetteRadius":   float32(tt.f.VignetteRadius),
				"VignetteSoftness": float32(tt.f.VignetteSoftness),
			}
			if !reflect.DeepEqual(u, want) {
				t.Errorf("uniforms = %v, want %v", u, want)
			}
			if y := u["BandY"].(float32); math.IsNaN(float64(y)) {
				t.Error("BandY = NaN")
			}
		})
	}
}
