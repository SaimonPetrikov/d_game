package objects

import (
	"math"
	"testing"

	"d_game/config"
	"d_game/core/gobjects"
	"d_game/core/resolve_collision"
)

// newTestNpc собирает NPC литералом, без A*, спрайтов и звука (nil Bank безопасен).
func newTestNpc(t *testing.T, sp *resolve_collision.Space, x, y float64, health int) *Npc[testCtrl] {
	t.Helper()
	obj := resolve_collision.NewObject(x, y, 8, 8, "enemy")
	obj.SetShape(resolve_collision.NewRectangle(x, y, 8, 8))
	if sp != nil {
		sp.Add(obj)
	}
	return &Npc[testCtrl]{
		gameObject: gobjects.Object{Object: obj},
		health:     health,
		state:      &State[testCtrl]{Space: sp},
	}
}

func hasTag(o *resolve_collision.Object, tag string) bool { return o.HasTags(tag) }

// AC-5.1
func TestNpcTakeHit(t *testing.T) {
	t.Parallel()
	flash := config.Feel.Impact.NpcFlashFrames
	off := config.Feel.Npc.CorpseAngleOffset
	tests := []struct {
		name      string
		health    int
		dir       Vector
		knockback float64
		wantKill  bool
		wantSpeed Vector
		wantAngle float64
	}{
		{"убийство вправо", 1, Vector{X: 1}, 200, true, Vector{X: 200}, 0 + off},
		{"убийство по диагонали", 1, Vector{X: 0.6, Y: 0.8}, 150, true, Vector{X: 90, Y: 120}, math.Atan2(0.8, 0.6) + off},
		{"убийство влево", 1, Vector{X: -1}, 200, true, Vector{X: -200}, math.Pi + off},
		{"нулевой knockback", 1, Vector{X: 1}, 0, true, Vector{}, 0 + off},
		{"нулевое направление", 1, Vector{}, 200, true, Vector{}, 0 + off},
		{"здоровья больше — не убит, вспышка", 2, Vector{X: 1}, 200, false, Vector{}, 0},
		{"здоровье 0 или меньше — убит", 0, Vector{Y: 1}, 100, true, Vector{Y: 100}, math.Pi/2 + off},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := resolve_collision.NewSpace(160, 160, 16, 16)
			p := newTestNpc(t, sp, 40, 40, tt.health)

			killed := p.TakeHit(tt.dir, tt.knockback)
			if killed != tt.wantKill {
				t.Fatalf("killed = %v, want %v", killed, tt.wantKill)
			}
			if p.flashFrames != flash {
				t.Errorf("flashFrames = %d, want %d", p.flashFrames, flash)
			}
			if !tt.wantKill {
				if p.IsDead() || !hasTag(p.Object, "enemy") || hasTag(p.Object, "corpse") {
					t.Error("живой NPC не должен менять теги и состояние")
				}
				if p.Speed != (Vector{}) {
					t.Errorf("Speed = %v, want 0", p.Speed)
				}
				return
			}
			if !p.IsDead() {
				t.Error("должен быть dead")
			}
			if hasTag(p.Object, "enemy") {
				t.Error("тег enemy должен сниматься")
			}
			if !hasTag(p.Object, "corpse") {
				t.Error("тег corpse должен добавляться")
			}
			if math.Abs(p.Speed.X-tt.wantSpeed.X) > 1e-9 || math.Abs(p.Speed.Y-tt.wantSpeed.Y) > 1e-9 {
				t.Errorf("Speed = %v, want %v", p.Speed, tt.wantSpeed)
			}
			if math.Abs(p.corpseAngle-tt.wantAngle) > 1e-9 {
				t.Errorf("corpseAngle = %v, want %v", p.corpseAngle, tt.wantAngle)
			}
		})
	}
}

func TestNpcTakeHit_SecondCallNoop(t *testing.T) {
	t.Parallel()
	sp := resolve_collision.NewSpace(160, 160, 16, 16)
	p := newTestNpc(t, sp, 40, 40, 1)
	if !p.TakeHit(Vector{X: 1}, 200) {
		t.Fatal("первое попадание должно убить")
	}
	p.flashFrames = 0
	speed, angle, hp := p.Speed, p.corpseAngle, p.health

	if p.TakeHit(Vector{Y: -1}, 999) {
		t.Error("повторное попадание не должно «убивать» снова")
	}
	if p.Speed != speed || p.corpseAngle != angle || p.health != hp || p.flashFrames != 0 {
		t.Errorf("состояние изменилось: speed=%v angle=%v hp=%d flash=%d", p.Speed, p.corpseAngle, p.health, p.flashFrames)
	}
	if n := countTag(p.Object, "corpse"); n != 1 {
		t.Errorf("тег corpse продублирован: %d", n)
	}
}

func countTag(o *resolve_collision.Object, tag string) int {
	n := 0
	for _, t := range o.Tags() {
		if t == tag {
			n++
		}
	}
	return n
}

func TestNpcTakeHit_MultiHealth(t *testing.T) {
	t.Parallel()
	p := newTestNpc(t, nil, 0, 0, 2)
	if p.TakeHit(Vector{X: 1}, 100) {
		t.Fatal("первое попадание не убивает")
	}
	if !p.TakeHit(Vector{X: 1}, 100) {
		t.Fatal("второе попадание убивает")
	}
	if !p.IsDead() {
		t.Error("NPC должен быть мёртв")
	}
}

func TestNpcCorpseUpdate(t *testing.T) {
	t.Parallel()
	dt := 1.0 / 60
	t.Run("труп скользит и останавливается, flash снимается", func(t *testing.T) {
		t.Parallel()
		sp := resolve_collision.NewSpace(320, 320, 16, 16)
		p := newTestNpc(t, sp, 40, 40, 1)
		p.TakeHit(Vector{X: 1}, config.Feel.Pistol.Knockback)
		start := p.Position.X
		p.Update(dt)
		if p.flashFrames != config.Feel.Impact.NpcFlashFrames-1 {
			t.Errorf("flashFrames = %d", p.flashFrames)
		}
		for i := 0; i < 120; i++ {
			p.Update(dt)
		}
		if p.Position.X <= start {
			t.Errorf("труп должен сдвинуться вправо: %v → %v", start, p.Position.X)
		}
		if p.Speed != (Vector{}) {
			t.Errorf("Speed = %v, должен затухнуть до нуля", p.Speed)
		}
		if !p.landed {
			t.Error("landed должен выставиться при остановке")
		}
		if p.Body.Friction != config.Feel.Npc.CorpseFriction {
			t.Errorf("Friction = %v", p.Body.Friction)
		}
		if p.Position.Y != 40 {
			t.Errorf("Y не должен меняться: %v", p.Position.Y)
		}
	})
	t.Run("труп упирается в стену solid", func(t *testing.T) {
		t.Parallel()
		sp := resolve_collision.NewSpace(320, 320, 16, 16)
		wall := resolve_collision.NewObject(64, 32, 16, 32, config.Solid)
		wall.SetShape(resolve_collision.NewRectangle(64, 32, 16, 32))
		sp.Add(wall)
		p := newTestNpc(t, sp, 40, 40, 1)
		p.TakeHit(Vector{X: 1}, 3000)
		for i := 0; i < 60; i++ {
			p.Update(dt)
		}
		if got := p.Right(); math.Abs(got-64) > 1e-6 {
			t.Errorf("Right() = %v, want 64 (вплотную к стене)", got)
		}
		if !p.landed {
			t.Error("после упора труп останавливается: landed")
		}
	})
}

func TestNpcIsDisposed(t *testing.T) {
	t.Parallel()
	if newTestNpc(t, nil, 0, 0, 1).IsDisposed() {
		t.Error("NPC не удаляется из сцены")
	}
}
