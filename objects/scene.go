package objects

import (
	"d_game/camera"
	"d_game/core/astar"
	"d_game/core/resolve_collision"
	"d_game/lighting"
	"d_game/maps"
	"d_game/particles"
	"d_game/sound"
)

type State[ControllerAccessor any] struct {
	NpcLst         []*Npc[ControllerAccessor]
	Tiles          []maps.TileMapI
	Cam            *camera.Camera
	PathMap        map[string][]astar.Pather
	PlayerPosition *Vector
	PlayerTile     *int
	Space          *resolve_collision.Space
	HitStop        *int                  // = &ctx.HitStopFrames
	Blood          *particles.BloodLayer // слой крови уровня
	Light          *lighting.Map         // карта освещённости уровня
	Sound          *sound.Bank           // = ctx.Sound
}

func (s *State[ControllerAccessor]) AddToSpace(object *resolve_collision.Object) {
	s.Space.Add(object)
}

// RequestHitStop просит заморозить сцену на frames кадров: берётся максимум, а не сумма.
func (s *State[ControllerAccessor]) RequestHitStop(frames int) {
	if s.HitStop == nil {
		return
	}
	if frames > *s.HitStop {
		*s.HitStop = frames
	}
}

// Effects возвращает окружение для частиц. Stamp — nil-интерфейс, если слоя крови нет.
func (s *State[ControllerAccessor]) Effects() particles.Env {
	env := particles.Env{Cam: s.Cam, Space: s.Space}
	if s.Blood != nil {
		env.Stamp = s.Blood
	}
	return env
}
