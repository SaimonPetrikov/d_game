package level_scene

import (
	"image"
	"math"
	"testing"

	"d_game/config"
	"d_game/lighting"
)

// Интерьеры (без стен) из AC-2.5.
var (
	officeInterior = image.Rect(176, 128, 240, 208)
	vaultInterior  = image.Rect(256, 128, 336, 208)
)

func TestFirstMapRooms(t *testing.T) {
	t.Parallel()
	rooms := firstMapRooms()
	// Порядок задаёт приоритет RoomAt: таблица 4.1.
	want := []struct {
		name     string
		rect     image.Rectangle
		interior bool
	}{
		{"office", image.Rect(160, 112, 256, 224), true},
		{"vault", image.Rect(240, 112, 352, 224), true},
		{"hall", image.Rect(0, 0, 176, 320), false},
		{"north", image.Rect(160, 0, 480, 128), false},
		{"east", image.Rect(336, 96, 480, 240), false},
		{"south", image.Rect(0, 208, 480, 320), false},
	}
	if len(rooms) != len(want) {
		t.Fatalf("комнат %d, want %d", len(rooms), len(want))
	}
	for i, w := range want {
		t.Run(w.name, func(t *testing.T) {
			t.Parallel()
			if rooms[i] != w.rect {
				t.Errorf("комната %d = %v, want %v", i, rooms[i], w.rect)
			}
			if w.interior {
				return
			}
			// AC-2.5: внешняя комната не заходит в интерьеры.
			for _, in := range []image.Rectangle{officeInterior, vaultInterior} {
				if rooms[i].Overlaps(in) {
					t.Errorf("%v пересекает интерьер %v", rooms[i], in)
				}
			}
		})
	}
}

func TestFirstMapLights(t *testing.T) {
	t.Parallel()
	f := &config.Visual.Lights
	const (
		lamp   = lighting.KindLamp
		neon   = lighting.KindNeon
		window = lighting.KindWindow
		beacon = lighting.KindBeacon
	)
	up, left := -math.Pi/2, math.Pi
	tests := []struct {
		name  string
		kind  lighting.Kind
		x, y  float64
		angle float64
		phase int
		room  image.Rectangle
		feel  *config.LightFeel
	}{
		{"L1", lamp, 80, 64, 0, 0, roomHall, &f.LampHall},
		{"L2", lamp, 80, 216, 0, 0, roomHall, &f.LampHall},
		{"L3", neon, 20, 140, 0, 0, roomHall, &f.NeonPink},
		{"L4", lamp, 216, 72, 0, 0, roomNorth, &f.LampCorridor},
		{"L5", lamp, 424, 56, 0, 0, roomNorth, &f.LampCorridor},
		{"L6", neon, 312, 20, 0, 17, roomNorth, &f.NeonCyan},
		{"L7", lamp, 408, 168, 0, 0, roomEast, &f.LampCorridor},
		{"L8", lamp, 264, 264, 0, 0, roomSouth, &f.LampCorridor},
		{"L9", lamp, 424, 264, 0, 0, roomSouth, &f.LampCorridor},
		{"L10", lamp, 208, 168, 0, 0, roomOffice, &f.LampOffice},
		{"L11", lamp, 296, 168, 0, 0, roomVault, &f.LampVault},
		{"W1", window, 88, 312, up, 0, roomSouth, &f.Window},
		{"W2", window, 248, 312, up, 9, roomSouth, &f.Window},
		{"W3", window, 408, 312, up, 18, roomSouth, &f.Window},
		{"W4", window, 472, 56, left, 27, roomNorth, &f.Window},
		{"W5", window, 472, 184, left, 5, roomEast, &f.Window},
		{"B1", beacon, 88, 152, 0, 0, roomHall, nil},
		{"B2", beacon, 344, 64, 1.2, 0, roomNorth, nil},
		{"B3", beacon, 168, 280, 2.4, 0, roomSouth, nil},
		{"B4", beacon, 312, 184, 3.6, 0, roomVault, nil},
	}
	lights := firstMapLights()
	if len(lights) != len(tests) {
		t.Fatalf("источников %d, want %d", len(lights), len(tests))
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := lights[i]
			want := lighting.Light{Kind: tt.kind, X: tt.x, Y: tt.y, Angle: tt.angle, Phase: tt.phase, Room: tt.room, Feel: tt.feel}
			if l != want {
				t.Errorf("источник = %+v, want %+v", l, want)
			}
			// AC-2.5: источник внутри своей комнаты; Feel есть у всех, кроме маяков.
			if !image.Pt(int(l.X), int(l.Y)).In(l.Room) {
				t.Errorf("(%v, %v) вне комнаты %v", l.X, l.Y, l.Room)
			}
			if (l.Kind == lighting.KindBeacon) != (l.Feel == nil) {
				t.Errorf("Feel = %v для Kind %d", l.Feel, l.Kind)
			}
		})
	}
}
