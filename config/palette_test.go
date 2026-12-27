package config

import (
	"bufio"
	"image/color"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type gplColor struct {
	name string
	clr  color.RGBA
}

// readGPL разбирает GIMP Palette: заголовок, затем строки «R G B Имя».
func readGPL(t *testing.T, path string) []gplColor {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	if !sc.Scan() || sc.Text() != "GIMP Palette" {
		t.Fatalf("%s: нет заголовка GIMP Palette", path)
	}
	var out []gplColor
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.Contains(line, ":") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 {
			t.Fatalf("строка %q: ожидалось «R G B Имя»", line)
		}
		var rgbv [3]uint8
		for i := range rgbv {
			v, err := strconv.ParseUint(fields[i], 10, 8)
			if err != nil {
				t.Fatalf("строка %q: %v", line, err)
			}
			rgbv[i] = uint8(v)
		}
		out = append(out, gplColor{fields[3], color.RGBA{R: rgbv[0], G: rgbv[1], B: rgbv[2], A: 255}})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func paletteFields() []gplColor {
	v := reflect.ValueOf(Pal)
	out := make([]gplColor, v.NumField())
	for i := range out {
		out[i] = gplColor{v.Type().Field(i).Name, v.Field(i).Interface().(color.RGBA)}
	}
	return out
}

// AC-1.1
func TestPaletteMatchesGPL(t *testing.T) {
	t.Parallel()
	file := readGPL(t, "../assets/palette/neon_night.gpl")
	fields := paletteFields()
	if len(fields) != 31 {
		t.Errorf("полей Pal = %d, want 31", len(fields))
	}
	if len(file) != len(fields) {
		t.Fatalf("цветов в файле %d, полей Pal %d", len(file), len(fields))
	}
	for i, want := range fields {
		t.Run(want.name, func(t *testing.T) {
			t.Parallel()
			if file[i] != want {
				t.Errorf("строка %d файла = %v, want %v", i, file[i], want)
			}
			if want.clr.A != 255 {
				t.Errorf("цвет палитры должен быть непрозрачным: A = %d", want.clr.A)
			}
		})
	}
}

// AC-1.3
func TestPremul(t *testing.T) {
	t.Parallel()
	c := color.RGBA{R: 200, G: 100, B: 50, A: 255}
	tests := []struct {
		name string
		in   color.RGBA
		a    uint8
		want color.RGBA
	}{
		{"половина", c, 128, color.RGBA{R: 100, G: 50, B: 25, A: 128}},
		{"полная альфа не меняет", c, 255, c},
		{"нулевая альфа", c, 0, color.RGBA{}},
		{"округление вниз", color.RGBA{R: 1, G: 254, B: 255, A: 255}, 254, color.RGBA{R: 0, G: 253, B: 254, A: 254}},
		{"белый без переполнения", color.RGBA{R: 255, G: 255, B: 255, A: 255}, 255, color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"альфа источника игнорируется", color.RGBA{R: 100, A: 7}, 255, color.RGBA{R: 100, A: 255}},
		{"чёрный", color.RGBA{A: 255}, 90, color.RGBA{A: 90}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Premul(tt.in, tt.a); got != tt.want {
				t.Errorf("Premul(%v, %d) = %v, want %v", tt.in, tt.a, got, tt.want)
			}
		})
	}
}

func isPaletteColor(c color.RGBA) bool {
	for _, p := range paletteFields() {
		if c == p.clr || c == Premul(p.clr, c.A) {
			return true
		}
	}
	return false
}

// collectColors обходит структуры и срезы и собирает все color.RGBA с путями.
func collectColors(path string, v reflect.Value, out map[string]color.RGBA) {
	if c, ok := v.Interface().(color.RGBA); ok {
		out[path] = c
		return
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			collectColors(path+"."+v.Type().Field(i).Name, v.Field(i), out)
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			collectColors(path+"["+strconv.Itoa(i)+"]", v.Index(i), out)
		}
	}
}

// AC-1.2, включая свет игрока (Visual.Lights.Player)
func TestConfigColorsFromPalette(t *testing.T) {
	t.Parallel()
	colors := map[string]color.RGBA{}
	collectColors("Feel", reflect.ValueOf(Feel), colors)
	collectColors("Visual", reflect.ValueOf(Visual), colors)

	required := []string{
		"Feel.Bullet.TracerColor", "Feel.Bullet.GlowColor",
		"Feel.Blood.Colors[0]", "Feel.Sparks.Colors[0]", "Feel.Dust.Colors[0]",
		"Visual.Light.Ambient", "Visual.Lights.Player.Color", "Visual.Alarm.PulseColor",
		"Feel.NpcBullet.TracerColor", "Visual.Death.DimColor", "Visual.Death.TextColor",
	}
	for _, path := range required {
		if _, ok := colors[path]; !ok {
			t.Errorf("обход не нашёл %s", path)
		}
	}
	for path, c := range colors {
		if !isPaletteColor(c) {
			t.Errorf("%s = %v: не из палитры и не Premul", path, c)
		}
	}
}

func TestIsPaletteColor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   color.RGBA
		want bool
	}{
		{"цвет палитры", Pal.Alarm, true},
		{"premul цвета палитры", Premul(Pal.Street, 90), true},
		{"посторонний цвет", color.RGBA{R: 1, G: 2, B: 3, A: 255}, false},
		{"непремультиплицированная полупрозрачность", color.RGBA{R: 255, G: 255, B: 255, A: 90}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := isPaletteColor(tt.in); got != tt.want {
				t.Errorf("isPaletteColor(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

// Значения раздела R1.
func TestFeelEffectColors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		got, want any
	}{
		{"трассер", Feel.Bullet.TracerColor, Pal.Flashlight},
		{"свечение трассера", Feel.Bullet.GlowColor, Premul(Pal.Street, 90)},
		{"кровь", Feel.Blood.Colors, []color.RGBA{Pal.BloodDark, Pal.BloodDark, Pal.Blood}},
		{"искры", Feel.Sparks.Colors, []color.RGBA{Pal.White, Pal.Flashlight, Pal.Street}},
		{"пыль", Feel.Dust.Colors, []color.RGBA{Premul(Pal.WallEdge, 120), Premul(Pal.WallEdge, 90), Premul(Pal.WallTop, 110)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}
