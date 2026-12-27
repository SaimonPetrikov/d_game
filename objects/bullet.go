package objects

import (
	"d_game/config"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	"d_game/particles"
	"d_game/sound"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Bullet[ControllerAccessor any] struct {
	center, dir, pos   Vector                   // точка выстрела, единичное направление, голова трассера
	traveled, speed    float64                  // путь от center; px/с
	pending, knockback float64                  // доп. путь первого шага (MuzzleOffset); импульс трупу
	muzzle             float64                  // смещение дула стрелка
	look               *config.BulletFeel       // вид и время жизни трассера
	shooter            *Npc[ControllerAccessor] // nil — пуля игрока
	frames             int
	hit, disposed      bool
	scene              *gscene.Scene[*ControllerAccessor]
	state              *State[ControllerAccessor]
}

func newBullet[ControllerAccessor any](center Vector, angle float64, f *config.WeaponFeel, shooter *Npc[ControllerAccessor], state *State[ControllerAccessor]) *Bullet[ControllerAccessor] {
	muzzle, look := config.Feel.Player.MuzzleOffset, &config.Feel.Bullet
	if shooter != nil {
		muzzle, look = config.Feel.Npc.MuzzleOffset, &config.Feel.NpcBullet
	}
	return &Bullet[ControllerAccessor]{
		muzzle:    muzzle,
		look:      look,
		shooter:   shooter,
		center:    center,
		dir:       Vector{X: math.Cos(angle), Y: math.Sin(angle)},
		pos:       center,
		speed:     f.BulletSpeed,
		pending:   muzzle,
		knockback: f.Knockback,
		state:     state,
	}
}

func (b *Bullet[ControllerAccessor]) Init(s *gscene.Scene[*ControllerAccessor]) {
	b.scene = s
	s.AddGraphics(b)
}

// Draw рисует трассер: сначала свечение, поверх ядро.
func (b *Bullet[ControllerAccessor]) Draw(screen *ebiten.Image) {
	muzzle := b.muzzle
	if b.traveled <= muzzle {
		return // голова ещё внутри ствола
	}
	cfg := b.look
	tailDist := math.Max(b.traveled-cfg.TracerLength, muzzle)

	camX, camY := b.state.Cam.X, b.state.Cam.Y
	x0 := float32(b.center.X + b.dir.X*tailDist + camX)
	y0 := float32(b.center.Y + b.dir.Y*tailDist + camY)
	x1 := float32(b.pos.X + camX)
	y1 := float32(b.pos.Y + camY)

	vector.StrokeLine(screen, x0, y0, x1, y1, float32(cfg.GlowWidth), cfg.GlowColor, false)
	vector.StrokeLine(screen, x0, y0, x1, y1, float32(cfg.TracerWidth), cfg.TracerColor, false)
}

func (b *Bullet[ControllerAccessor]) Update(delta float64) {
	if b.hit {
		b.disposed = true
		return
	}
	b.frames++

	step := b.speed*delta + b.pending
	b.pending = 0
	from := b.pos
	to := Vector{X: from.X + b.dir.X*step, Y: from.Y + b.dir.Y*step}

	target, hit, found := b.findHit(from, to)
	if !found {
		b.pos = to
		b.traveled += step
		if b.frames > b.look.MaxFrames || b.outOfSpace() {
			b.disposed = true
		}
		return
	}

	b.pos = hit.Point
	b.traveled += hit.Dist
	b.hit = true
	switch {
	case target.player != nil:
		b.hitPlayer(target.player, hit)
	case target.npc != nil:
		b.hitNpc(target.npc, hit)
	default:
		b.hitWall(target.wall, hit)
	}
}

func (b *Bullet[ControllerAccessor]) IsDisposed() bool {
	return b.disposed
}

type bulletTarget[C any] struct {
	wall   *resolve_collision.Object
	npc    *Npc[C]
	player *Player[C]
}

// canHitNpc — живой охранник, кроме самого стрелка.
func canHitNpc[C any](shooter, npc *Npc[C]) bool {
	return npc != nil && !npc.IsDead() && npc != shooter
}

// canHitPlayer — в игрока попадают только пули охранников.
func canHitPlayer[C any](shooter *Npc[C], p *Player[C]) bool {
	return shooter != nil && p != nil && !p.IsDead()
}

// findHit ищет ближайшее попадание отрезка from→to среди стен (solid) и целей стрелка.
func (b *Bullet[ControllerAccessor]) findHit(from, to Vector) (bulletTarget[ControllerAccessor], resolve_collision.SegmentHit, bool) {
	var (
		best   bulletTarget[ControllerAccessor]
		bestHt resolve_collision.SegmentHit
		found  bool
	)
	consider := func(shape resolve_collision.IShape, t bulletTarget[ControllerAccessor]) {
		poly, ok := shape.(*resolve_collision.ConvexPolygon)
		if !ok {
			return
		}
		h, ok := resolve_collision.SegmentPolygonHit(from, to, poly)
		if ok && (!found || h.Dist < bestHt.Dist) {
			best, bestHt, found = t, h, true
		}
	}

	if b.state.Space != nil {
		for _, o := range b.state.Space.ObjectsAlongSegment(from, to, config.Solid) {
			consider(o.Shape, bulletTarget[ControllerAccessor]{wall: o})
		}
	}
	for _, npc := range b.state.NpcLst {
		if !canHitNpc(b.shooter, npc) {
			continue
		}
		consider(npc.Shape, bulletTarget[ControllerAccessor]{npc: npc})
	}
	if pl := b.state.Player; canHitPlayer(b.shooter, pl) {
		consider(pl.Shape, bulletTarget[ControllerAccessor]{player: pl})
	}
	return best, bestHt, found
}

func (b *Bullet[ControllerAccessor]) outOfSpace() bool {
	if b.state.Space == nil {
		return false
	}
	return b.state.Space.Cell(b.state.Space.WorldToSpace(b.pos.X, b.pos.Y)) == nil
}

func (b *Bullet[ControllerAccessor]) hitNpc(npc *Npc[ControllerAccessor], hit resolve_collision.SegmentHit) {
	killed := npc.TakeHit(b.dir, b.knockback)
	b.state.Sound.Play(sound.EnemyHit)
	b.state.Light.Flash(hit.Point.X, hit.Point.Y, &config.Visual.Lights.Hit, config.Feel.Impact.NpcFlashFrames)
	b.scene.AddObject(particles.NewBurst[ControllerAccessor](hit.Point.X, hit.Point.Y, math.Atan2(b.dir.Y, b.dir.X), &config.Feel.Blood, b.state.Effects()))
	if killed {
		b.state.RequestHitStop(config.Feel.Impact.HitStopKillFrames)
	}
}

func (b *Bullet[ControllerAccessor]) hitPlayer(p *Player[ControllerAccessor], hit resolve_collision.SegmentHit) {
	impact := &config.Feel.Impact
	killed := p.TakeHit(b.dir, b.knockback)
	b.state.Sound.Play(sound.EnemyHit)
	b.state.Light.Flash(hit.Point.X, hit.Point.Y, &config.Visual.Lights.Hit, impact.PlayerFlashFrames)
	b.scene.AddObject(particles.NewBurst[ControllerAccessor](hit.Point.X, hit.Point.Y, math.Atan2(b.dir.Y, b.dir.X), &config.Feel.Blood, b.state.Effects()))
	b.state.Cam.Shake(b.dir.X, b.dir.Y, impact.PlayerHitShakeAmp, impact.PlayerHitShakeJitter, impact.PlayerHitShakeFrames)
	if killed {
		b.state.RequestHitStop(impact.HitStopDeathFrames)
	}
}

func (b *Bullet[ControllerAccessor]) hitWall(wall *resolve_collision.Object, hit resolve_collision.SegmentHit) {
	if wall.Sprite != nil {
		wall.TriggerChangeSprite(config.Feel.Impact.WallDamage)
	}
	b.state.Sound.Play(sound.WallHit)
	// Точка попадания лежит на грани стены: сдвигаем вспышку в комнату стрелка.
	lights := &config.Visual.Lights
	b.state.Light.Flash(
		hit.Point.X+hit.Normal.X*lights.SparkBackoff,
		hit.Point.Y+hit.Normal.Y*lights.SparkBackoff,
		&lights.Spark, lights.SparkFrames,
	)
	env := b.state.Effects()
	reflected := resolve_collision.Reflect(b.dir, hit.Normal)
	b.scene.AddObject(particles.NewBurst[ControllerAccessor](hit.Point.X, hit.Point.Y, math.Atan2(reflected.Y, reflected.X), &config.Feel.Sparks, env))
	b.scene.AddObject(particles.NewBurst[ControllerAccessor](hit.Point.X, hit.Point.Y, math.Atan2(hit.Normal.Y, hit.Normal.X), &config.Feel.Dust, env))
}
