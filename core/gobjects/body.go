package gobjects

import (
	"math"

	"d_game/core/resolve_collision"
)

// Body — параметры движения тела с инерцией. Скорость хранится в Object.Speed (px/с).
type Body struct {
	MaxSpeed float64 // px/с — целевая скорость при полном вводе
	Accel    float64 // px/с² — разгон к целевой скорости
	Friction float64 // px/с² — торможение без ввода; скольжение трупа
}

// MoveTowards сдвигает v к target не более чем на maxDelta (евклидово расстояние).
func MoveTowards(v, target resolve_collision.Vector, maxDelta float64) resolve_collision.Vector {
	if maxDelta < 0 {
		maxDelta = 0
	}
	diff := target.Sub(v)
	dist := diff.Magnitude()
	if dist == 0 || dist <= maxDelta {
		return target
	}
	k := maxDelta / dist
	return resolve_collision.Vector{X: v.X + diff.X*k, Y: v.Y + diff.Y*k}
}

// Steer разгоняет скорость к wishDir·MaxSpeed; при нулевом wishDir — тормозит к нулю.
// wishDir — единичный или нулевой вектор.
func (o *Object) Steer(wishDir resolve_collision.Vector, delta float64) {
	if wishDir.X == 0 && wishDir.Y == 0 {
		o.Speed = MoveTowards(o.Speed, resolve_collision.Vector{}, o.Body.Friction*delta)
		return
	}
	target := resolve_collision.Vector{X: wishDir.X * o.Body.MaxSpeed, Y: wishDir.Y * o.Body.MaxSpeed}
	o.Speed = MoveTowards(o.Speed, target, o.Body.Accel*delta)
}

// ApplyFriction уменьшает модуль скорости на Friction·delta, не ниже нуля; направление сохраняется.
func (o *Object) ApplyFriction(delta float64) {
	o.Speed = MoveTowards(o.Speed, resolve_collision.Vector{}, o.Body.Friction*delta)
}

// ApplyImpulse мгновенно прибавляет dv к скорости; результат может превысить MaxSpeed.
func (o *Object) ApplyImpulse(dv resolve_collision.Vector) {
	o.Speed = o.Speed.Add(dv)
}

// MoveAndSlide сдвигает объект на Speed·delta с проверкой столкновений с объектами тегов tags.
// Оси обрабатываются раздельно (X, затем Y) подшагами не длиннее половины ячейки.
// При упоре объект прижимается вплотную, а компонента скорости по этой оси обнуляется.
func (o *Object) MoveAndSlide(delta float64, tags ...string) (hitX, hitY bool) {
	dx := o.Speed.X * delta
	dy := o.Speed.Y * delta

	if o.Space == nil {
		o.Position.X += dx
		o.Position.Y += dy
		o.Object.Update()
		return false, false
	}

	maxStep := float64(o.Space.CellWidth) / 2
	if h := float64(o.Space.CellHeight) / 2; h < maxStep {
		maxStep = h
	}

	hitX = o.slideAxis(dx, true, maxStep, tags)
	if hitX {
		o.Speed.X = 0
	}
	hitY = o.slideAxis(dy, false, maxStep, tags)
	if hitY {
		o.Speed.Y = 0
	}

	o.Object.Update()
	return hitX, hitY
}

// slideAxis двигает объект по одной оси на d подшагами. Возвращает true при упоре.
func (o *Object) slideAxis(d float64, horizontal bool, maxStep float64, tags []string) bool {
	if d == 0 {
		return false
	}
	n := int(math.Ceil(math.Abs(d) / maxStep))
	step := d / float64(n)
	for i := 0; i < n; i++ {
		if o.stepAxis(step, horizontal, tags) {
			return true
		}
	}
	return false
}

// stepAxis делает один подшаг. Возвращает true, если упёрся в препятствие.
func (o *Object) stepAxis(d float64, horizontal bool, tags []string) bool {
	pos := &o.Position.X
	size := o.Size.X
	cellSize := float64(o.Space.CellWidth)
	if !horizontal {
		pos = &o.Position.Y
		size = o.Size.Y
		cellSize = float64(o.Space.CellHeight)
	}

	// Check считает правый/нижний край как pos+size+d-1, поэтому при движении
	// вперёд проверяем d+1, иначе клетка в (c, c+1) пикселях не видна.
	look := d
	if d > 0 {
		look = d + 1
	}
	var cc *resolve_collision.Collision
	if horizontal {
		cc = o.Check(look, 0, tags...)
	} else {
		cc = o.Check(0, look, tags...)
	}
	if cc == nil {
		*pos += d
		return false
	}

	center := *pos + size/2
	// target — ближайшая допустимая позиция по оси; blocked — вплотную уже нельзя.
	target := *pos + d
	limited := false
	for _, cell := range cc.Cells {
		c := float64(cell.X) * cellSize
		if !horizontal {
			c = float64(cell.Y) * cellSize
		}
		var edge float64 // позиция объекта вплотную к клетке
		if d > 0 {
			edge = c - size
			if edge < *pos {
				// Уже перекрывает клетку: можно только выходить от неё.
				if c+cellSize/2 >= center {
					edge = *pos
				} else {
					continue
				}
			}
			if edge <= target {
				target = edge
				limited = true
			}
		} else {
			edge = c + cellSize
			if edge > *pos {
				if c+cellSize/2 <= center {
					edge = *pos
				} else {
					continue
				}
			}
			if edge >= target {
				target = edge
				limited = true
			}
		}
	}

	*pos = target
	return limited
}
