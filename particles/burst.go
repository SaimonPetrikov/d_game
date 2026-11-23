package particles

import (
	"image/color"
	"math"
	"math/rand"

	"d_game/camera"
	"d_game/config"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Stamper оставляет постоянный отпечаток в мировых координатах (слой крови).
type Stamper interface {
	Stamp(x, y, size float64, clr color.RGBA)
}

// Env — внешние зависимости всплеска.
type Env struct {
	Cam   *camera.Camera
	Space *resolve_collision.Space // nil — без столкновений
	Stamp Stamper                  // nil — без отпечатков
}

type particle struct {
	x, y     float64
	vx, vy   float64
	life     int
	lifeMax  int
	clr      color.RGBA
	finished bool
}

// Burst — один объект сцены на всплеск частиц.
type Burst[C any] struct {
	particles []particle
	feel      *config.ParticleFeel
	env       Env
	alive     int
}

func NewBurst[C any](x, y, angle float64, p *config.ParticleFeel, env Env) *Burst[C] {
	count := p.CountMin
	if p.CountMax > p.CountMin {
		count += rand.Intn(p.CountMax - p.CountMin + 1)
	}
	b := &Burst[C]{
		particles: make([]particle, 0, count),
		feel:      p,
		env:       env,
	}
	for i := 0; i < count; i++ {
		a := angle + (rand.Float64()*2-1)*p.Spread
		speed := p.SpeedMin + rand.Float64()*(p.SpeedMax-p.SpeedMin)
		life := p.LifeMin
		if p.LifeMax > p.LifeMin {
			life += rand.Intn(p.LifeMax - p.LifeMin + 1)
		}
		clr := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		if len(p.Colors) > 0 {
			clr = p.Colors[rand.Intn(len(p.Colors))]
		}
		b.particles = append(b.particles, particle{
			x:       x,
			y:       y,
			vx:      math.Cos(a) * speed,
			vy:      math.Sin(a) * speed,
			life:    life,
			lifeMax: life,
			clr:     clr,
		})
	}
	b.alive = len(b.particles)
	return b
}

func (b *Burst[C]) Init(s *gscene.Scene[*C]) {
	s.AddGraphics(b)
}

func (b *Burst[C]) Update(delta float64) {
	for i := range b.particles {
		pt := &b.particles[i]
		if pt.finished {
			continue
		}
		b.step(pt, delta)
	}
}

func (b *Burst[C]) step(pt *particle, delta float64) {
	// линейное трение
	speed := math.Hypot(pt.vx, pt.vy)
	newSpeed := math.Max(speed-b.feel.Friction*delta, 0)
	if speed > 0 {
		k := newSpeed / speed
		pt.vx *= k
		pt.vy *= k
	}
	if newSpeed == 0 {
		b.finish(pt, true)
		return
	}

	pt.x += pt.vx * delta
	pt.y += pt.vy * delta

	if b.feel.Collide && b.env.Space != nil {
		cell := b.env.Space.Cell(b.env.Space.WorldToSpace(pt.x, pt.y))
		if cell == nil {
			b.finish(pt, false) // за картой — без отпечатка
			return
		}
		if cell.ContainsTags(config.Solid) {
			b.finish(pt, true) // отпечаток на стене
			return
		}
	}

	pt.life--
	if pt.life <= 0 {
		b.finish(pt, true)
	}
}

func (b *Burst[C]) finish(pt *particle, stamp bool) {
	pt.finished = true
	b.alive--
	if stamp && b.feel.Stamp && b.env.Stamp != nil {
		b.env.Stamp.Stamp(pt.x, pt.y, b.feel.StampSize, pt.clr)
	}
}

func (b *Burst[C]) Draw(screen *ebiten.Image) {
	var camX, camY float64
	if b.env.Cam != nil {
		camX, camY = b.env.Cam.X, b.env.Cam.Y
	}
	size := float32(b.feel.Size)
	for i := range b.particles {
		pt := &b.particles[i]
		if pt.finished {
			continue
		}
		clr := pt.clr
		if b.feel.FadeOut && pt.lifeMax > 0 {
			// цвета premultiplied — масштабируем все 4 канала
			k := float64(pt.life) / float64(pt.lifeMax)
			clr = color.RGBA{
				R: uint8(float64(clr.R) * k),
				G: uint8(float64(clr.G) * k),
				B: uint8(float64(clr.B) * k),
				A: uint8(float64(clr.A) * k),
			}
		}
		vector.DrawFilledRect(screen, float32(pt.x+camX), float32(pt.y+camY), size, size, clr, false)
	}
}

func (b *Burst[C]) IsDisposed() bool {
	return b.alive <= 0
}
