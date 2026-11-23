package resolve_collision

import "math"

// SegmentHit — результат пересечения отрезка с полигоном.
type SegmentHit struct {
	Point  Vector  // точка входа
	Normal Vector  // нормаль ребра, развёрнутая навстречу отрезку; при старте внутри — −dir
	Dist   float64 // расстояние от from
}

// SegmentPolygonHit возвращает ближайшее пересечение отрезка from→to с рёбрами poly.
// Если from внутри полигона — попадание в from.
func SegmentPolygonHit(from, to Vector, poly *ConvexPolygon) (SegmentHit, bool) {
	dir := to.Sub(from).Unit()

	if poly.PointInside(from) {
		return SegmentHit{
			Point:  from,
			Normal: Vector{X: -dir.X, Y: -dir.Y},
			Dist:   0,
		}, true
	}

	segment := NewLineFromVector(from, to)

	var best SegmentHit
	found := false
	for _, edge := range poly.Lines() {
		point, ok := segment.IntersectionPointsLine(edge)
		if !ok {
			continue
		}
		dist := from.Distance(point)
		if found && dist >= best.Dist {
			continue
		}
		normal := edge.Normal()
		if normal.Dot(dir) > 0 {
			normal = Vector{X: -normal.X, Y: -normal.Y}
		}
		best = SegmentHit{Point: point, Normal: normal, Dist: dist}
		found = true
	}

	return best, found
}

// ObjectsAlongSegment возвращает уникальные объекты с тегами tags из ячеек,
// покрывающих AABB отрезка from→to.
func (sp *Space) ObjectsAlongSegment(from, to Vector, tags ...string) []*Object {
	x0, y0 := sp.WorldToSpace(math.Min(from.X, to.X), math.Min(from.Y, to.Y))
	x1, y1 := sp.WorldToSpace(math.Max(from.X, to.X), math.Max(from.Y, to.Y))

	candidates := sp.CheckCells(x0, y0, x1-x0+1, y1-y0+1, tags...)

	seen := make(map[*Object]struct{}, len(candidates))
	res := make([]*Object, 0, len(candidates))
	for _, o := range candidates {
		if _, dup := seen[o]; dup {
			continue
		}
		seen[o] = struct{}{}
		res = append(res, o)
	}
	return res
}

// Reflect отражает v от поверхности с единичной нормалью n: v − 2(v·n)n.
func Reflect(v, n Vector) Vector {
	k := 2 * v.Dot(n)
	return Vector{X: v.X - k*n.X, Y: v.Y - k*n.Y}
}
