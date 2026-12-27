package objects

import (
	"math"
	"testing"

	"d_game/config"
	"d_game/core/resolve_collision"
)

// AC-7.1
func TestCanHit(t *testing.T) {
	t.Parallel()
	shooter, other := &Npc[testCtrl]{}, &Npc[testCtrl]{}
	corpse := &Npc[testCtrl]{dead: true}
	alive, dead := &Player[testCtrl]{}, &Player[testCtrl]{dead: true}

	npcTests := []struct {
		name            string
		shooter, target *Npc[testCtrl]
		want            bool
	}{
		{"игрок по живому", nil, other, true},
		{"игрок по трупу", nil, corpse, false},
		{"игрок по nil", nil, nil, false},
		{"охранник по другому", shooter, other, true},
		{"охранник по трупу", shooter, corpse, false},
		{"охранник по себе", shooter, shooter, false},
		{"охранник по nil", shooter, nil, false},
		{"мёртвый стрелок по живому", corpse, other, true},
	}
	for _, tt := range npcTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := canHitNpc(tt.shooter, tt.target); got != tt.want {
				t.Errorf("canHitNpc = %v, want %v", got, tt.want)
			}
		})
	}

	playerTests := []struct {
		name    string
		shooter *Npc[testCtrl]
		target  *Player[testCtrl]
		want    bool
	}{
		{"пуля игрока в игрока", nil, alive, false},
		{"пуля игрока, игрока нет", nil, nil, false},
		{"охранник по живому", shooter, alive, true},
		{"охранник по мёртвому", shooter, dead, false},
		{"охранник, игрока нет", shooter, nil, false},
		{"мёртвый стрелок по игроку", corpse, alive, true},
	}
	for _, tt := range playerTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := canHitPlayer(tt.shooter, tt.target); got != tt.want {
				t.Errorf("canHitPlayer = %v, want %v", got, tt.want)
			}
		})
	}
}

// AC-7.2
func TestFindHitByShooter(t *testing.T) {
	t.Parallel()
	const none = -1.0
	tests := []struct {
		name            string
		fromNpc         bool
		bAt, playerAt   float64 // x левого края; none — нет
		playerDead      bool
		want            string
		wantPointAtLeft float64
	}{
		{"пуля игрока: охранник, игрок не цель", false, 100, 60, false, "b", 100},
		{"пуля A: себя пропускает", true, none, 100, false, "player", 100},
		{"пуля A: B ближе игрока", true, 70, 120, false, "b", 70},
		{"пуля A: игрок ближе B", true, 120, 70, false, "player", 70},
		{"пуля A: мёртвый игрок", true, none, 100, true, "wall", 200},
		{"пуля игрока: только игрок", false, none, 100, false, "wall", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := resolve_collision.NewSpace(320, 160, 16, 16)
			wall := rectObject(200, 32, 16, 16, config.Solid)
			sp.Add(wall)
			state := &State[testCtrl]{Space: sp}
			a := newTestNpc(t, sp, 16, 36, 1)
			state.NpcLst = []*Npc[testCtrl]{a}
			var b *Npc[testCtrl]
			if tt.bAt != none {
				b = newTestNpc(t, sp, tt.bAt, 36, 1)
				state.NpcLst = append(state.NpcLst, b)
			}
			if tt.playerAt != none {
				pl := newTestPlayer(tt.playerAt, 34, nil)
				pl.dead = tt.playerDead
				state.Player = pl
			}
			bullet := &Bullet[testCtrl]{state: state}
			if tt.fromNpc {
				bullet.shooter = a
			} else {
				// Пуля игрока не должна задевать A, стоящего в начале отрезка.
				state.NpcLst = state.NpcLst[1:]
			}
			target, hit, found := bullet.findHit(a.Center(), Vector{X: 300, Y: 40})
			if !found {
				t.Fatal("нет попадания")
			}
			got := "wall"
			switch {
			case target.player != nil:
				got = "player"
			case target.npc == b && b != nil:
				got = "b"
			case target.npc != nil:
				got = "a"
			case target.wall != wall:
				got = "?"
			}
			if got != tt.want || math.Abs(hit.Point.X-tt.wantPointAtLeft) > 0.25 {
				t.Errorf("цель %s в x=%v, want %s в x=%v", got, hit.Point.X, tt.want, tt.wantPointAtLeft)
			}
		})
	}
	t.Run("без Space, Player и целей — промах", func(t *testing.T) {
		t.Parallel()
		b := &Bullet[testCtrl]{state: &State[testCtrl]{}}
		if _, _, found := b.findHit(Vector{}, Vector{X: 100}); found {
			t.Error("want false")
		}
	})
	t.Run("цель без Shape пропускается", func(t *testing.T) {
		t.Parallel()
		pl := newTestPlayer(40, 34, nil)
		pl.Shape = nil
		b := &Bullet[testCtrl]{state: &State[testCtrl]{Player: pl}, shooter: &Npc[testCtrl]{}}
		if _, _, found := b.findHit(Vector{Y: 40}, Vector{X: 100, Y: 40}); found {
			t.Error("want false")
		}
	})
}

// AC-7.3
func TestNewBullet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		shooter *Npc[testCtrl]
		weapon  *config.WeaponFeel
		angle   float64
		muzzle  float64
		look    *config.BulletFeel
	}{
		{"пистолет игрока", nil, &config.Feel.Pistol, 0, config.Feel.Player.MuzzleOffset, &config.Feel.Bullet},
		{"автомат игрока", nil, &config.Feel.MachineGun, math.Pi, config.Feel.Player.MuzzleOffset, &config.Feel.Bullet},
		{"охранник", &Npc[testCtrl]{}, &config.Feel.NpcPistol, math.Pi / 2, config.Feel.Npc.MuzzleOffset, &config.Feel.NpcBullet},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := Vector{X: 10, Y: 20}
			b := newBullet(c, tt.angle, tt.weapon, tt.shooter, &State[testCtrl]{})
			if b.muzzle != tt.muzzle || b.pending != tt.muzzle || b.look != tt.look || b.shooter != tt.shooter {
				t.Errorf("muzzle=%v pending=%v look=%p shooter=%p", b.muzzle, b.pending, b.look, b.shooter)
			}
			if b.speed != tt.weapon.BulletSpeed || b.knockback != tt.weapon.Knockback || b.center != c || b.pos != c {
				t.Errorf("speed=%v knockback=%v center=%v pos=%v", b.speed, b.knockback, b.center, b.pos)
			}
			if math.Abs(b.dir.X-math.Cos(tt.angle)) > 1e-9 || math.Abs(b.dir.Y-math.Sin(tt.angle)) > 1e-9 {
				t.Errorf("dir = %v", b.dir)
			}
		})
	}
}

func TestBulletUpdate(t *testing.T) {
	t.Parallel()
	t.Run("первый шаг длиннее на muzzle, живёт MaxFrames", func(t *testing.T) {
		t.Parallel()
		b := newBullet(Vector{}, 0, &config.Feel.NpcPistol, &Npc[testCtrl]{}, &State[testCtrl]{})
		step := config.Feel.NpcPistol.BulletSpeed * testDelta
		b.Update(testDelta)
		if math.Abs(b.pos.X-step-config.Feel.Npc.MuzzleOffset) > 1e-9 {
			t.Errorf("pos = %v", b.pos)
		}
		b.Update(testDelta)
		if math.Abs(b.traveled-2*step-config.Feel.Npc.MuzzleOffset) > 1e-9 {
			t.Errorf("traveled = %v", b.traveled)
		}
		for i := 2; i < config.Feel.NpcBullet.MaxFrames; i++ {
			b.Update(testDelta)
		}
		if b.IsDisposed() {
			t.Fatal("ещё жива на MaxFrames")
		}
		b.Update(testDelta)
		if !b.IsDisposed() {
			t.Error("должна исчезнуть после MaxFrames")
		}
	})
	t.Run("за пределами Space удаляется", func(t *testing.T) {
		t.Parallel()
		sp := resolve_collision.NewSpace(64, 64, 16, 16)
		b := newBullet(Vector{X: 32, Y: 32}, 0, &config.Feel.Pistol, nil, &State[testCtrl]{Space: sp})
		b.Update(testDelta)
		b.Update(testDelta)
		if !b.IsDisposed() {
			t.Error("disposed")
		}
	})
	tests := []struct {
		name   string
		target string
	}{
		{"в стену", "wall"},
		{"в охранника", "npc"},
		{"в игрока", "player"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			var shooter, npc *Npc[testCtrl]
			var pl *Player[testCtrl]
			switch tt.target {
			case "wall":
				w.state.AddToSpace(rectObject(64, 32, 16, 16, config.Solid))
			case "npc":
				npc = w.guard(t, 0, at(4, 2))
			case "player":
				shooter = &Npc[testCtrl]{}
				pl = w.player(t, centerOf(4, 2))
			}
			b := newBullet(Vector{X: 16, Y: 40}, 0, &config.Feel.Pistol, shooter, w.state)
			w.root.AddObject(b)
			w.step() // добавление в сцену
			for i := 0; i < 10 && !b.hit; i++ {
				w.step()
			}
			if !b.hit || b.IsDisposed() {
				t.Fatalf("hit=%v disposed=%v: трассер живёт ещё кадр", b.hit, b.disposed)
			}
			if tt.target == "npc" && !npc.IsDead() {
				t.Error("охранник должен погибнуть")
			}
			if tt.target == "player" && !pl.IsDead() {
				t.Error("игрок должен погибнуть")
			}
			w.step()
			if !b.IsDisposed() {
				t.Error("после попадания удаляется")
			}
		})
	}
}

// AC-8.3
func TestBulletHitPlayer(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		health      int
		wantDead    bool
		wantHitStop int
	}{
		{"смертельное", 1, true, config.Feel.Impact.HitStopDeathFrames},
		{"ранение без hit-stop", 2, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hs := 0
			state := newLitState()
			state.HitStop = &hs
			pl := newTestPlayer(40, 34, nil)
			pl.health = tt.health
			b := &Bullet[testCtrl]{state: state, scene: newTestScene(), dir: Vector{X: 1}, knockback: 200}
			b.hitPlayer(pl, resolve_collision.SegmentHit{Point: Vector{X: 40, Y: 40}})
			if pl.IsDead() != tt.wantDead || hs != tt.wantHitStop {
				t.Errorf("dead=%v hitStop=%d", pl.IsDead(), hs)
			}
			checkFlash(t, state, 40, 40, config.Feel.Impact.PlayerFlashFrames, &config.Visual.Lights.Hit)
			if state.Cam.X == 0 && state.Cam.Y == 0 {
				t.Error("камера должна трястись")
			}
		})
	}
}
