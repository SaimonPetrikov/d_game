package objects

import (
	"d_game/config"
	"d_game/core/astar"
	"d_game/core/gmap"
	"d_game/core/gobjects"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	utils "d_game/core/utils"
	"d_game/lighting"
	"d_game/sound"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

// type Npc interface {
// 	pathFind()
// 	setTarget()
// }

// type PatrolledArea struct {
// 	tiles     []maps.TileMapI
// 	startArea maps.TileMapI
// 	nextArea  maps.TileMapI
// }

type Npc[ControllerAccessor any] struct {
	gameObject
	health          int
	path            []astar.Pather
	targetTile      astar.Pather
	indexTargetTile int
	needFindTarget  bool
	state           *State[ControllerAccessor]

	dead                    bool
	flashFrames             int
	facing, corpseAngle     float64
	light                   *lighting.Light // фонарик; nil, если света нет
	landed                  bool
	spriteAlive, spriteDead *ebiten.Image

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

func newNpc[ControllerAccessor any](idStart, idFinish int, state *State[ControllerAccessor]) *Npc[ControllerAccessor] {
	//finish
	from := state.Tiles[idFinish]
	//start
	to := state.Tiles[idStart]

	path, _, _ := astar.Path(from.GetTile(), to.GetTile())

	object := resolve_collision.NewObject(path[0].GetPosX(), path[0].GetPosY(), 8, 8, "enemy")
	object.SetShape(resolve_collision.NewRectangle(path[0].GetPosX(), path[0].GetPosY(), 8, 8))
	alive := utils.LoadImage("assets/policeman/policeman.png")
	p := &Npc[ControllerAccessor]{
		health: 1,
		path:   path,
		gameObject: gobjects.Object{
			Sprite: alive,
			Object: object,
		},
		needFindTarget: true,
		state:          state,
		spriteAlive:    alive,
		spriteDead:     utils.LoadImage("assets/policeman/policeman_dead.png"),
		legs:           loadStrip("assets/policeman/legs.png", config.Visual.NpcLegs.FrameSize),
	}
	p.targetTile = p.path[0]
	p.indexTargetTile = 1
	if state.Light != nil {
		center := p.Center()
		p.light = state.Light.Add(lighting.Light{
			Kind: lighting.KindFlashlight,
			X:    center.X,
			Y:    center.Y,
			Feel: &config.Visual.Lights.Flashlight,
		})
	}
	return p
}

func (p *Npc[ControllerAccessor]) Init(s *gscene.Scene[*ControllerAccessor]) {
	//todo вынести в event
	s.AddGraphics(p)
}

func (p *Npc[ControllerAccessor]) IsDead() bool {
	return p.dead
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
		// 16x16, ось вращения в центре спрайта
		geom.Translate(-8, -8)
		geom.Rotate(p.facing)
	}
	geom.Translate(center.X, center.Y)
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

	line := resolve_collision.NewLineFromVector(
		p.Position,
		*p.state.PlayerPosition,
	)
	notSeeYou := false
	// TODO запускать проверку один раз на тайл в маршруте
	// возможно ограничивать линию максимальной дистанцией
	for _, t := range p.state.Tiles {
		if t.IsResolveCollision() {
			if poly, isPoly := t.GetObject().Shape.(*resolve_collision.ConvexPolygon); isPoly {
				for _, otherLine := range poly.Lines() {
					_, ok := line.IntersectionPointsLine(otherLine)
					if !notSeeYou && ok {
						notSeeYou = true
					}
				}
			}
		}
	}

	if !notSeeYou {
		p.needFindTarget = false
		p.updateTargetTile()
	}

	if notSeeYou {
		p.needFindTarget = true
	}
	if len(p.path) < 2 || p.indexTargetTile >= len(p.path) {
		p.Speed = Vector{}
		p.afterMove(before, delta)
		return
	}
	p.targetTile = p.path[p.indexTargetTile]

	xDiff := math.Abs(p.Object.Position.X - p.targetTile.GetPosX())
	yDiff := math.Abs(p.Object.Position.Y - p.targetTile.GetPosY())
	if xDiff < 3 && yDiff < 3 {
		if p.indexTargetTile < len(p.path)-1 {
			p.indexTargetTile++
			p.targetTile = p.path[p.indexTargetTile]
		}
	}

	toTarget := Vector{
		X: p.targetTile.GetPosX() - p.Position.X,
		Y: p.targetTile.GetPosY() - p.Position.Y,
	}
	if toTarget.X != 0 || toTarget.Y != 0 {
		p.facing = math.Atan2(toTarget.Y, toTarget.X)
	}
	dir := toTarget.Unit()
	walk := config.Feel.Npc.WalkSpeed
	p.Speed = Vector{X: dir.X * walk, Y: dir.Y * walk}
	p.MoveAndSlide(delta, config.Solid)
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

func (p *Npc[ControllerAccessor]) updateTargetTile() {
	npcTileId := gmap.GetTileInSlice(p.Position.X, p.Position.Y)
	playerTileId := *p.state.PlayerTile
	index := strconv.Itoa(npcTileId) + strconv.Itoa(playerTileId)

	path, ok := p.state.PathMap[index]
	if ok {
		p.path = path
		p.targetTile = path[0]
		p.indexTargetTile = 1
		return
	} else {
		from := p.state.Tiles[playerTileId]
		to := p.state.Tiles[npcTileId]
		path, _, _ = astar.Path(from.GetTile(), to.GetTile())

		p.path = path
		p.targetTile = path[0]
		p.indexTargetTile = 1
		p.state.PathMap[index] = path
	}
}

func (p *Npc[ControllerAccessor]) IsDisposed() bool {
	return false
}
