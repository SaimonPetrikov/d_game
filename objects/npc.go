package objects

import (
	"d_game/config"
	"d_game/core/astar"
	"d_game/core/gobjects"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	utils "d_game/core/utils"
	"d_game/lighting"
	"d_game/sound"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

// GuardSpec — пост (одна точка) или маршрут (2+ точки, по кругу). Индексы тайлов: строка·30 + столбец.
type GuardSpec struct {
	Route  []int
	Facing float64 // взгляд на посту; у маршрута не используется
}

type Npc[ControllerAccessor any] struct {
	gameObject
	health int
	state  *State[ControllerAccessor]
	scene  *gscene.Scene[*ControllerAccessor] // для пуль; ставится в Init

	spec     GuardSpec
	ai       aiState
	timer    int    // кадры реакции или осмотра
	waypoint int    // индекс цели в spec.Route
	goal     Vector // точка проверки
	lastSeen Vector // где последний раз видел игрока (центр)
	heard    bool   // был Hear с прошлого Update
	heardAt  Vector
	arrived  bool // путь пройден или его нет
	lookBase float64

	path            []astar.Pather // только чтение: срез общий с кэшем
	indexTargetTile int
	pathTo          int  // тайл цели текущего пути; -1 — нет
	combatOnPath    bool // в бою идёт по пути, а не напрямую

	cooldown, recoilFrames, shotFrames int

	dead                    bool
	flashFrames             int
	facing, corpseAngle     float64
	light                   *lighting.Light // фонарик; nil, если света нет
	landed                  bool
	spriteAlive, spriteShot *ebiten.Image
	spriteDead              *ebiten.Image

	legs              []*ebiten.Image
	legsAngle, stride float64
	legsFrame         int
}

// whiteSilhouette — цветовая матрица белого силуэта (альфа сохраняется).
var whiteSilhouette = func() colorm.ColorM {
	var cm colorm.ColorM
	cm.Scale(0, 0, 0, 1)
	cm.Translate(1, 1, 1, 0)
	return cm
}()

func newNpc[ControllerAccessor any](spec GuardSpec, state *State[ControllerAccessor]) *Npc[ControllerAccessor] {
	if len(spec.Route) == 0 {
		log.Fatalf("objects: guard route is empty")
	}
	for _, id := range spec.Route {
		if id < 0 || id >= len(state.Tiles) || state.Tiles[id].IsResolveCollision() {
			log.Fatalf("objects: guard route tile %d is outside the map or a wall", id)
		}
	}
	start := state.Tiles[spec.Route[0]]
	x, y := start.GetPosX(), start.GetPosY()

	object := resolve_collision.NewObject(x, y, 8, 8, "enemy")
	object.SetShape(resolve_collision.NewRectangle(x, y, 8, 8))
	alive := utils.LoadImage("assets/policeman/policeman.png")
	p := &Npc[ControllerAccessor]{
		health: 1,
		gameObject: gobjects.Object{
			Sprite: alive,
			Object: object,
		},
		state:       state,
		spec:        spec,
		pathTo:      -1,
		spriteAlive: alive,
		spriteShot:  utils.LoadImage("assets/policeman/policeman_shot.png"),
		spriteDead:  utils.LoadImage("assets/policeman/policeman_dead.png"),
		legs:        loadStrip("assets/policeman/legs.png", config.Visual.NpcLegs.FrameSize),
	}
	p.facing = spec.Facing
	if len(spec.Route) > 1 {
		p.waypoint = 1
		from, to := state.Tiles[spec.Route[0]], state.Tiles[spec.Route[1]]
		p.facing = math.Atan2(to.GetPosY()-from.GetPosY(), to.GetPosX()-from.GetPosX())
	}
	if state.Light != nil {
		center := p.Center()
		p.light = state.Light.Add(lighting.Light{
			Kind: lighting.KindFlashlight,
			X:    center.X,
			Y:    center.Y,
			Feel: &config.Visual.Lights.Flashlight,
		})
		p.followLight()
	}
	return p
}

func (p *Npc[ControllerAccessor]) Init(s *gscene.Scene[*ControllerAccessor]) {
	//todo вынести в event
	p.scene = s
	s.AddGraphics(p)
}

func (p *Npc[ControllerAccessor]) IsDead() bool {
	return p.dead
}

// Hear — охранник услышал выстрел в точке at; учитывается в ближайшем Update.
func (p *Npc[ControllerAccessor]) Hear(at Vector) {
	if p.dead {
		return
	}
	p.heard, p.heardAt = true, at
}

// TakeHit принимает попадание пули с направлением dir. Возвращает true, если NPC убит этим попаданием.
// На мёртвом NPC — no-op.
func (p *Npc[ControllerAccessor]) TakeHit(dir Vector, knockback float64) (killed bool) {
	if p.dead {
		return false
	}
	p.health--
	p.flashFrames = config.Feel.Impact.NpcFlashFrames
	if p.health > 0 {
		return false
	}

	p.dead = true
	if p.light != nil {
		p.light.Off = true
	}
	p.RemoveTags("enemy")
	p.AddTags("corpse")
	p.Speed = Vector{}
	p.ApplyImpulse(Vector{X: dir.X * knockback, Y: dir.Y * knockback})
	p.corpseAngle = math.Atan2(dir.Y, dir.X) + config.Feel.Npc.CorpseAngleOffset
	return true
}

func (p *Npc[ControllerAccessor]) Draw(screen *ebiten.Image) {
	center := p.Center()
	if !p.dead {
		drawLegs(screen, p.legs, p.legsFrame, p.legsAngle, center, p.state.Cam.X, p.state.Cam.Y, p.flashFrames > 0)
	}

	var geom ebiten.GeoM
	img := p.spriteAlive
	switch {
	case p.dead && p.flashFrames <= 0:
		// труп: 20x20, вращение вокруг центра бокса
		img = p.spriteDead
		geom.Translate(-10, -10)
		geom.Rotate(p.corpseAngle)
	default:
		if p.shotFrames > 0 && !p.dead {
			img = p.spriteShot
		}
		// ось вращения спрайта — в (8, 8)
		geom.Translate(-8, -8)
		geom.Rotate(p.facing)
	}
	geom.Translate(center.X, center.Y)
	// откат спрайта против направления выстрела
	if f := &config.Feel.NpcPistol; !p.dead && p.recoilFrames > 0 && f.RecoilFrames > 0 {
		kick := f.RecoilKick * float64(p.recoilFrames) / float64(f.RecoilFrames)
		geom.Translate(-math.Cos(p.facing)*kick, -math.Sin(p.facing)*kick)
	}
	geom.Translate(p.state.Cam.X, p.state.Cam.Y)

	if p.flashFrames > 0 {
		colorm.DrawImage(screen, img, whiteSilhouette, &colorm.DrawImageOptions{GeoM: geom})
		return
	}
	screen.DrawImage(img, &ebiten.DrawImageOptions{GeoM: geom})
}

func (p *Npc[ControllerAccessor]) Update(delta float64) {
	if p.flashFrames > 0 {
		p.flashFrames--
	}
	if p.cooldown > 0 {
		p.cooldown--
	}
	if p.recoilFrames > 0 {
		p.recoilFrames--
	}
	if p.shotFrames > 0 {
		p.shotFrames--
	}

	if p.dead {
		p.Body.Friction = config.Feel.Npc.CorpseFriction
		p.ApplyFriction(delta)
		p.MoveAndSlide(delta, config.Solid)
		if !p.landed && p.Speed.X == 0 && p.Speed.Y == 0 {
			p.landed = true
			p.state.Sound.Play(sound.BodyFall)
		}
		return
	}

	before := p.Center()

	target, sees := p.canSee()
	if sees {
		p.lastSeen = target
	}
	sense := aiSense{sees: sees, heard: p.heard, timerDone: p.timer <= 0, arrived: p.arrived}
	next := nextAIState(p.ai, sense)
	// Новый шум во время проверки — повторный вход с новой целью.
	if next != p.ai || (next == aiInvestigate && sense.heard) {
		p.enter(next)
	}
	p.heard = false

	p.act(delta, sees)
	p.afterMove(before, delta)
}

// afterMove обновляет ноги и фонарик живого NPC; before — центр до движения.
func (p *Npc[ControllerAccessor]) afterMove(before Vector, delta float64) {
	feel := config.Visual.NpcLegs
	step := p.Center().Sub(before)
	var moving bool
	p.legsAngle, p.stride, moving = legsStep(p.legsAngle, p.stride, step, delta, feel)
	p.legsFrame = walkFrame(p.stride, feel, len(p.legs)-1, moving)
	p.followLight()
}

// followLight держит фонарик в центре NPC и по направлению взгляда.
func (p *Npc[ControllerAccessor]) followLight() {
	if p.light == nil {
		return
	}
	center := p.Center()
	p.light.X, p.light.Y, p.light.Angle = center.X, center.Y, p.facing
}

func (p *Npc[ControllerAccessor]) IsDisposed() bool {
	return false
}
