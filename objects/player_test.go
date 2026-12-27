package objects

import (
	"math"
	"testing"

	"d_game/camera"
	"d_game/config"
	"d_game/controls"
	"d_game/core/input"
	"d_game/lighting"
)

// AC-8.1
func TestPlayerTakeHit(t *testing.T) {
	t.Parallel()
	flash := config.Feel.Impact.PlayerFlashFrames
	off := config.Feel.Player.CorpseAngleOffset
	tests := []struct {
		name      string
		health    int
		dir       Vector
		knockback float64
		wantKill  bool
		wantSpeed Vector
		wantAngle float64
	}{
		{"вправо", 1, Vector{X: 1}, 200, true, Vector{X: 200}, off},
		{"по диагонали", 1, Vector{X: 0.6, Y: 0.8}, 150, true, Vector{X: 90, Y: 120}, math.Atan2(0.8, 0.6) + off},
		{"влево", 1, Vector{X: -1}, 200, true, Vector{X: -200}, math.Pi + off},
		{"нулевой knockback", 1, Vector{X: 1}, 0, true, Vector{}, off},
		{"нулевое направление", 1, Vector{}, 200, true, Vector{}, off},
		{"огромный импульс", 1, Vector{Y: 1}, 1e9, true, Vector{Y: 1e9}, math.Pi/2 + off},
		{"здоровья 2 — не убит", 2, Vector{X: 1}, 200, false, Vector{X: 5}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestPlayer(40, 40, nil)
			p.health = tt.health
			p.Speed = Vector{X: 5} // скорость бега сбрасывается только при смерти
			if got := p.TakeHit(tt.dir, tt.knockback); got != tt.wantKill || p.IsDead() != tt.wantKill {
				t.Fatalf("killed=%v dead=%v", got, p.IsDead())
			}
			if p.hurtFrames != flash {
				t.Errorf("hurtFrames = %d", p.hurtFrames)
			}
			if math.Abs(p.Speed.X-tt.wantSpeed.X) > 1e-6 || math.Abs(p.Speed.Y-tt.wantSpeed.Y) > 1e-6 {
				t.Errorf("Speed = %v, want %v", p.Speed, tt.wantSpeed)
			}
			if math.Abs(p.corpseAngle-tt.wantAngle) > 1e-9 {
				t.Errorf("corpseAngle = %v, want %v", p.corpseAngle, tt.wantAngle)
			}
			if !tt.wantKill {
				if !p.TakeHit(tt.dir, tt.knockback) {
					t.Error("второе попадание убивает")
				}
				return
			}
			speed, angle, hp := p.Speed, p.corpseAngle, p.health
			p.hurtFrames = 0
			if p.TakeHit(Vector{X: -1}, 999) || p.Speed != speed || p.corpseAngle != angle || p.health != hp || p.hurtFrames != 0 {
				t.Error("повторное попадание — no-op")
			}
		})
	}
}

// AC-8.2
func TestPlayerDeadUpdate(t *testing.T) {
	t.Parallel()
	light := &lighting.Light{}
	p := newTestPlayer(100, 100, light)
	p.state.Cam = camera.NewCamera(0, 0)
	p.health = 1
	p.cooldown, p.recoilFrames, p.angle = 5, 2, 1.5
	p.TakeHit(Vector{X: 1}, 200)
	for i := 0; i < 120; i++ {
		p.Update(testDelta) // Handler == nil: чтение ввода дало бы панику
	}
	if p.Position.X <= 100 || p.Speed != (Vector{}) || !p.landed {
		t.Errorf("pos=%v speed=%v landed=%v", p.Position, p.Speed, p.landed)
	}
	if p.hurtFrames != 0 || p.cooldown != 5 || p.recoilFrames != 2 || p.angle != 1.5 {
		t.Errorf("у трупа меняется только hurtFrames: %d %d %d %v", p.hurtFrames, p.cooldown, p.recoilFrames, p.angle)
	}
	if light.X != p.Center().X || light.Off {
		t.Errorf("свет следует за трупом и не гаснет: %+v", light)
	}
}

// AC-8.4
func TestPlayerShapeFollowsPosition(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		speed Vector
	}{
		{"вправо", Vector{X: 90}},
		{"по диагонали", Vector{X: -45, Y: 30}},
		{"стоит", Vector{}},
		{"большая скорость", Vector{X: 3000, Y: 3000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestPlayer(100, 100, nil)
			p.Speed = tt.speed
			p.MoveAndSlide(testDelta, config.Solid)
			if got := p.Shape.Position(); got != p.Position {
				t.Errorf("shape %v, position %v", got, p.Position)
			}
		})
	}
}

// inputRig — настоящий игрок из newPlayer и имитация ввода.
type inputRig struct {
	sys input.System
	w   *world
	p   *Player[testCtrl]
}

func newInputRig(t *testing.T) *inputRig {
	t.Helper()
	r := &inputRig{w: newWorld(t)}
	r.sys.Init(input.SystemConfig{DevicesEnabled: input.AnyDevice})
	f := NewFactory(r.w.root)
	f.State = r.w.state
	r.p = f.CreatePlayer(r.sys.NewHandler(0, controls.DefaultKeymap))
	r.w.state.AddToSpace(r.p.Object)
	r.w.state.Player = r.p
	r.w.root.AddObject(r.p)
	r.w.step()
	return r
}

// frame прогоняет один кадр с нажатыми клавишами.
func (r *inputRig) frame(keys ...input.Key) {
	for _, k := range keys {
		r.p.EmitKeyEvent(input.SimulatedKeyEvent{Key: k})
	}
	r.sys.UpdateWithDelta(testDelta)
	r.w.step()
}

func TestNewPlayer(t *testing.T) {
	tests := []struct {
		name string
		hits int
		want int
	}{
		{"из конфига", config.Feel.Player.Hits, 1},
		{"два попадания", 2, 2},
		{"ноль — одно", 0, 1},
		{"отрицательное — одно", -5, 1},
	}
	// Не параллельно: тест меняет глобальный конфиг.
	old := config.Feel.Player.Hits
	defer func() { config.Feel.Player.Hits = old }()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.Feel.Player.Hits = tt.hits
			r := newInputRig(t)
			p := r.p
			if p.health != tt.want {
				t.Errorf("health = %d, want %d", p.health, tt.want)
			}
			if got := p.Shape.Position(); got != (Vector{X: 20, Y: 20}) || got != p.Position {
				t.Errorf("shape %v, position %v", got, p.Position)
			}
			if p.spriteDead == nil || p.Sprite == nil || p.light == nil || p.IsDisposed() {
				t.Errorf("player not fully built: spriteDead=%v sprite=%v light=%v", p.spriteDead != nil, p.Sprite != nil, p.light != nil)
			}
		})
	}
}

func TestPlayerUpdateInput(t *testing.T) {
	t.Parallel()
	moves := []struct {
		name string
		key  input.Key
		want Vector
	}{
		{"вправо", input.KeyD, Vector{X: 1}},
		{"вниз", input.KeyS, Vector{Y: 1}},
		{"влево", input.KeyA, Vector{X: -1}},
		{"вверх", input.KeyW, Vector{Y: -1}},
	}
	for _, tt := range moves {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newInputRig(t)
			r.p.Position.X, r.p.Position.Y = 100, 100
			before := r.p.Center()
			r.frame(tt.key)
			d := r.p.Center().Sub(before)
			if d.Unit() != tt.want {
				t.Errorf("смещение %v, want направление %v", d, tt.want)
			}
		})
	}
	t.Run("выстрел будит охранника и взводит cooldown", func(t *testing.T) {
		t.Parallel()
		r := newInputRig(t)
		g := newNpc(GuardSpec{Route: []int{at(8, 8)}}, r.w.state) // только слушает, не обновляется
		r.w.state.NpcLst = append(r.w.state.NpcLst, g)
		r.frame(input.KeyMouseLeft)
		if r.p.cooldown != config.Feel.Pistol.FireInterval || !g.heard || g.heardAt != r.p.Center() {
			t.Fatalf("cooldown=%d heard=%v", r.p.cooldown, g.heard)
		}
		r.frame()
		if r.p.cooldown != config.Feel.Pistol.FireInterval-1 || r.p.flashFrames != config.Feel.Pistol.MuzzleFlashFrames-1 ||
			r.p.recoilFrames != config.Feel.Pistol.RecoilFrames-1 {
			t.Errorf("таймеры: %d %d %d", r.p.cooldown, r.p.flashFrames, r.p.recoilFrames)
		}
	})
	t.Run("смена оружия сбрасывает разброс", func(t *testing.T) {
		t.Parallel()
		r := newInputRig(t)
		r.frame(input.Key2)
		if r.p.current != weaponMachineGun || r.p.spread != config.Feel.MachineGun.SpreadMin {
			t.Fatalf("current=%d spread=%v", r.p.current, r.p.spread)
		}
		r.p.spread = 0.1
		r.frame(input.Key2)
		if r.p.spread >= 0.1 || r.p.spread <= config.Feel.MachineGun.SpreadMin {
			t.Errorf("то же оружие: разброс только восстанавливается, %v", r.p.spread)
		}
		r.frame(input.Key1)
		if r.p.current != weaponPistol || r.p.spread != config.Feel.Pistol.SpreadMin {
			t.Errorf("current=%d spread=%v", r.p.current, r.p.spread)
		}
	})
}

func TestFactory(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	f := NewFactory(w.root)
	if f.State == nil || f.scene != w.root {
		t.Fatal("NewFactory")
	}
	f.State = w.state
	if p := f.CreatePoliceman(GuardSpec{Route: []int{at(2, 2)}}); p.state != w.state || tileOf(p.Center()) != at(2, 2) {
		t.Error("CreatePoliceman")
	}
	if b := f.CreateBullet(Vector{}, 0, &config.Feel.Pistol); b.shooter != nil || b.look != &config.Feel.Bullet {
		t.Error("CreateBullet — пуля игрока")
	}
}
