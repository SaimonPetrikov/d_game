package objects

import (
	"d_game/config"
	"d_game/core/astar"
	"d_game/core/gmap"
	"d_game/sound"
	"math"
	"math/rand"
)

type aiState int

const (
	aiPatrol      aiState = iota // пост или маршрут
	aiReact                      // увидел, но ещё не стреляет
	aiCombat                     // видит и атакует
	aiInvestigate                // бежит в точку
	aiLookAround                 // осматривается
	aiReturn                     // возвращается на пост или маршрут
)

// aiSense — ощущения охранника за кадр.
type aiSense struct{ sees, heard, timerDone, arrived bool }

// nextAIState — переходы между состояниями: побеждает первое подходящее условие.
func nextAIState(cur aiState, s aiSense) aiState {
	switch cur {
	case aiPatrol, aiInvestigate, aiLookAround, aiReturn:
		if s.sees {
			return aiReact
		}
	}
	switch {
	case cur == aiReact && !s.sees:
		return aiInvestigate
	case cur == aiReact && s.timerDone:
		return aiCombat
	case cur == aiCombat && !s.sees:
		return aiInvestigate
	case (cur == aiPatrol || cur == aiLookAround || cur == aiReturn || cur == aiInvestigate) && s.heard:
		return aiInvestigate
	case cur == aiInvestigate && s.arrived:
		return aiLookAround
	case cur == aiLookAround && s.timerDone:
		return aiReturn
	case cur == aiReturn && s.arrived:
		return aiPatrol
	}
	return cur
}

// lookAngle — взгляд при осмотре: вправо, влево и обратно за frames кадров.
func lookAngle(base, swing float64, t, frames int) float64 {
	if frames <= 0 {
		return base
	}
	return base + swing*math.Sin(2*math.Pi*float64(t)/float64(frames))
}

// enter переводит охранника в состояние next; p.ai ещё содержит прежнее.
func (p *Npc[ControllerAccessor]) enter(next aiState) {
	prev := p.ai
	p.ai = next
	switch next {
	case aiReact:
		p.timer = config.Feel.Npc.ReactionFrames
		p.Speed = Vector{}
	case aiCombat:
		p.combatOnPath = false
	case aiInvestigate:
		if prev == aiReact || prev == aiCombat {
			p.goal = p.lastSeen
		} else {
			p.goal = p.heardAt
		}
		tile := tileOf(p.goal)
		// Путь не перестраивается, только если охранник и так идёт по нему.
		if prev == aiInvestigate && tile == p.pathTo && !p.arrived {
			return
		}
		p.setPathTo(tile)
	case aiLookAround:
		p.timer = config.Feel.Npc.LookFrames
		p.lookBase = p.facing
	case aiReturn:
		p.pathToWaypoint()
	case aiPatrol:
		if len(p.spec.Route) > 1 {
			p.pathToWaypoint()
		}
	}
}

// pathToWaypoint строит путь к текущей точке маршрута; без маршрута идти некуда.
func (p *Npc[ControllerAccessor]) pathToWaypoint() {
	if len(p.spec.Route) == 0 {
		p.path, p.arrived = nil, true
		return
	}
	p.setPathTo(p.spec.Route[p.waypoint])
}

// act задаёт скорость и взгляд по состоянию, двигает охранника и стреляет в бою.
func (p *Npc[ControllerAccessor]) act(delta float64, sees bool) {
	feel := config.Feel.Npc
	look := p.facing

	switch p.ai {
	case aiPatrol:
		if len(p.spec.Route) < 2 {
			p.Speed = Vector{}
			look = p.spec.Facing
			break
		}
		if p.pathTo != p.spec.Route[p.waypoint] {
			p.pathToWaypoint()
		}
		p.arrived = p.followPath(feel.WalkSpeed, delta)
		look = p.speedAngle(look)
		if p.arrived {
			p.waypoint = (p.waypoint + 1) % len(p.spec.Route)
			p.pathToWaypoint()
		}
	case aiReact:
		p.Speed = Vector{}
		look = p.angleTo(p.lastSeen)
		p.timer--
	case aiCombat:
		p.Speed = Vector{}
		to := p.lastSeen.Sub(p.Center())
		if to.Magnitude() > feel.StopDistance {
			p.chase(to.Unit(), delta)
		}
		look = p.angleTo(p.lastSeen)
	case aiInvestigate:
		p.arrived = p.followPath(feel.RunSpeed, delta)
		look = p.speedAngle(look)
	case aiLookAround:
		p.Speed = Vector{}
		look = lookAngle(p.lookBase, feel.LookSwing, feel.LookFrames-p.timer, feel.LookFrames)
		p.timer--
	case aiReturn:
		p.arrived = p.followPath(feel.WalkSpeed, delta)
		look = p.speedAngle(look)
	}

	p.facing = turnTowards(p.facing, look, feel.TurnRate*delta)
	p.MoveAndSlide(delta, config.Solid)

	if p.ai == aiCombat && sees && p.cooldown == 0 {
		toPlayer := p.angleTo(p.lastSeen)
		if angleDiff(p.facing, toPlayer) <= feel.AimTolerance {
			p.fire(shotAngle(toPlayer, config.Feel.NpcPistol.SpreadMin, rand.Float64()*2-1))
		}
	}
}

// chase ведёт охранника к lastSeen: напрямую по dir, если бокс пройдёт, иначе по пути к тайлу игрока.
func (p *Npc[ControllerAccessor]) chase(dir Vector, delta float64) {
	speed := config.Feel.Npc.RunSpeed
	if p.corridorClear(p.lastSeen) {
		p.combatOnPath = false
		p.Speed = Vector{X: dir.X * speed, Y: dir.Y * speed}
		return
	}
	// Не каждый кадр: setPathTo начинает путь заново, и охранник срезал бы углы.
	if tile := tileOf(p.lastSeen); !p.combatOnPath || tile != p.pathTo {
		p.combatOnPath = true
		p.setPathTo(tile)
	}
	p.followPath(speed, delta)
}

// fire — выстрел из пистолета под углом angle. Камера не трясётся: это эффект оружия игрока.
func (p *Npc[ControllerAccessor]) fire(angle float64) {
	f := &config.Feel.NpcPistol
	center := p.Center()
	p.scene.AddObject(newBullet(center, angle, f, p, p.state))

	p.state.Sound.Play(sound.PistolShot)
	p.cooldown = f.FireInterval
	p.recoilFrames = f.RecoilFrames
	p.shotFrames = f.MuzzleFlashFrames

	// Вспышка — по стволу на спрайте, а не по пуле с разбросом.
	offset := config.Visual.Lights.MuzzleOffset
	p.state.Light.Flash(center.X+math.Cos(p.facing)*offset, center.Y+math.Sin(p.facing)*offset,
		&config.Visual.Lights.Muzzle, f.MuzzleFlashFrames)
	p.state.Noise(center, config.Feel.Npc.HearRadius, p)
}

// angleTo — направление от центра охранника на точку.
func (p *Npc[ControllerAccessor]) angleTo(v Vector) float64 {
	c := p.Center()
	return math.Atan2(v.Y-c.Y, v.X-c.X)
}

// speedAngle — направление движения; стоя остаётся fallback.
func (p *Npc[ControllerAccessor]) speedAngle(fallback float64) float64 {
	if p.Speed.X == 0 && p.Speed.Y == 0 {
		return fallback
	}
	return math.Atan2(p.Speed.Y, p.Speed.X)
}

// tileOf — индекс тайла, в котором лежит точка.
func tileOf(v Vector) int {
	return gmap.GetTileInSlice(v.X, v.Y)
}

// findPath возвращает путь от тайла from к тайлу to (path[0] — from). Результат, включая неудачу,
// кэшируется; срезы общие для всех охранников и только читаются.
func (p *Npc[ControllerAccessor]) findPath(from, to int) ([]astar.Pather, bool) {
	tiles := p.state.Tiles
	if from < 0 || from >= len(tiles) || to < 0 || to >= len(tiles) || tiles[to].IsResolveCollision() {
		return nil, false
	}
	key := [2]int{from, to}
	if path, ok := p.state.PathMap[key]; ok {
		return path, path != nil
	}
	// A* возвращает путь от второго аргумента к первому.
	path, _, found := astar.Path(tiles[to].GetTile(), tiles[from].GetTile())
	if !found {
		path = nil
	}
	if p.state.PathMap != nil {
		p.state.PathMap[key] = path
	}
	return path, path != nil
}

// setPathTo строит путь от тайла охранника к tile.
func (p *Npc[ControllerAccessor]) setPathTo(tile int) {
	p.pathTo = tile
	p.indexTargetTile = 0
	from := tileOf(p.Center())
	if from == tile {
		p.path, p.arrived = nil, true
		return
	}
	path, ok := p.findPath(from, tile)
	p.path, p.arrived = path, !ok
	if ok {
		p.indexTargetTile = 1
	}
}

// followPath задаёт скорость к очередному узлу пути; true — путь пройден или его нет.
func (p *Npc[ControllerAccessor]) followPath(speed, delta float64) (arrived bool) {
	if p.indexTargetTile >= len(p.path) {
		p.Speed = Vector{}
		return true
	}
	node := p.path[p.indexTargetTile]
	to := Vector{X: node.GetPosX() - p.Position.X, Y: node.GetPosY() - p.Position.Y}
	if to.Magnitude() <= config.Feel.Npc.ArriveRadius {
		if p.indexTargetTile >= len(p.path)-1 {
			p.Speed = Vector{}
			return true
		}
		p.indexTargetTile++
		node = p.path[p.indexTargetTile]
		to = Vector{X: node.GetPosX() - p.Position.X, Y: node.GetPosY() - p.Position.Y}
	}
	// Без перелёта и дрожания у цели.
	if dist := to.Magnitude(); delta > 0 && dist < speed*delta {
		speed = dist / delta
	}
	dir := to.Unit()
	p.Speed = Vector{X: dir.X * speed, Y: dir.Y * speed}
	return false
}
