package level_scene

import (
	"reflect"
	"testing"

	"d_game/core/resolve_collision"
	"d_game/objects"
)

// AC-9.1
func TestDeathAlpha(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		frames, fade int
		max, want    uint8
	}{
		{"начало", 0, 30, 160, 0},
		{"половина", 15, 30, 160, 80},
		{"конец", 30, 30, 160, 160},
		{"после конца", 99, 30, 160, 160},
		{"без нарастания", 5, 0, 160, 160},
		{"отрицательный fade", 5, -1, 160, 160},
		{"отрицательные кадры", -3, 30, 160, 0},
		{"целочисленное деление", 1, 30, 160, 5},
		{"без переполнения uint8", 254, 255, 255, 254},
		{"очень много кадров", 1 << 30, 30, 255, 255},
		{"max 0", 15, 30, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := deathAlpha(tt.frames, tt.fade, tt.max); got != tt.want {
				t.Errorf("deathAlpha(%d, %d, %d) = %d, want %d", tt.frames, tt.fade, tt.max, got, tt.want)
			}
		})
	}
}

// graphicsCount читает число графических объектов сцены (только чтение через reflect).
func graphicsCount(l *level) int {
	return reflect.ValueOf(l.root).Elem().FieldByName("graphics").Len()
}

func deadPlayer() *objects.Player[LevelController] {
	p := &objects.Player[LevelController]{}
	p.Object = resolve_collision.NewObject(0, 0, 12, 12)
	// Здоровье литерала — 0: любое попадание убивает.
	p.TakeHit(objects.Vector{X: 1}, 0)
	return p
}

// Не параллельно: уровень использует глобальный sceneState.
func TestDeathScreenUpdate(t *testing.T) {
	tests := []struct {
		name      string
		player    *objects.Player[LevelController]
		wantShown bool
	}{
		{"игрока нет", nil, false},
		{"жив", &objects.Player[LevelController]{}, false},
		{"мёртв", deadPlayer(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newLevel(t)
			base := graphicsCount(l)
			d := newDeathScreen(tt.player)
			l.root.AddObject(d)
			if d.scene == nil || graphicsCount(l) != base {
				t.Fatal("Init сохраняет сцену и не добавляет графику")
			}
			l.root.Update() // объект попадает в список обновления
			for i := 0; i < 5; i++ {
				l.root.Update()
			}
			wantFrames, wantGraphics := 0, base
			if tt.wantShown {
				wantFrames, wantGraphics = 5, base+1
			}
			if d.shown != tt.wantShown || d.frames != wantFrames || graphicsCount(l) != wantGraphics || d.IsDisposed() {
				t.Errorf("shown=%v frames=%d graphics=%d", d.shown, d.frames, graphicsCount(l)-base)
			}
		})
	}
}
