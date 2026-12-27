package objects

import (
	"d_game/config"
	"d_game/core/resolve_collision"
	"math"
)

// angleDiff — модуль кратчайшей разницы углов, [0, π].
func angleDiff(a, b float64) float64 {
	return math.Abs(math.Remainder(b-a, 2*math.Pi))
}

// inVisionCone: вплотную (near) цель замечается с любой стороны, дальше — только в конусе
// с полууглом halfAngle и дальностью rng.
func inVisionCone(from, to Vector, facing, halfAngle, rng, near float64) bool {
	d := from.Distance(to)
	if d <= near {
		return true
	}
	if d > rng {
		return false
	}
	return angleDiff(facing, math.Atan2(to.Y-from.Y, to.X-from.X)) <= halfAngle
}

// lineOfSight — отрезок from→to не пересекает стены (solid). Без Space видно всё.
func lineOfSight(sp *resolve_collision.Space, from, to Vector) bool {
	if sp == nil {
		return true
	}
	for _, o := range sp.ObjectsAlongSegment(from, to, config.Solid) {
		poly, ok := o.Shape.(*resolve_collision.ConvexPolygon)
		if !ok {
			continue
		}
		if _, hit := resolve_collision.SegmentPolygonHit(from, to, poly); hit {
			return false
		}
	}
	return true
}

// corridorClear — пройдёт ли бокс по прямой до to: прямая видимость по центру и по двум краям.
func (p *Npc[ControllerAccessor]) corridorClear(to Vector) bool {
	from := p.Center()
	n := to.Sub(from).Unit()
	n = Vector{X: -n.Y, Y: n.X}
	// Опорное расстояние квадратного бокса вдоль нормали.
	half := p.Size.X / 2 * (math.Abs(n.X) + math.Abs(n.Y))
	for _, k := range []float64{0, half, -half} {
		shift := Vector{X: n.X * k, Y: n.Y * k}
		if !lineOfSight(p.state.Space, from.Add(shift), to.Add(shift)) {
			return false
		}
	}
	return true
}

// canSee — виден ли игрок; target — центр игрока.
func (p *Npc[ControllerAccessor]) canSee() (target Vector, ok bool) {
	pl := p.state.Player
	if pl == nil || pl.IsDead() {
		return Vector{}, false
	}
	feel := config.Feel.Npc
	from, to := p.Center(), pl.Center()
	var inRange bool
	if p.ai == aiReact || p.ai == aiCombat {
		// Охранник уже знает об игроке: конус не нужен, пока он доворачивается.
		inRange = from.Distance(to) <= feel.VisionRange
	} else {
		inRange = inVisionCone(from, to, p.facing, feel.VisionHalfAngle, feel.VisionRange, feel.NearRadius)
	}
	return to, inRange && lineOfSight(p.state.Space, from, to)
}
