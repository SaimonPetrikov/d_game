package objects

import (
	"d_game/config"
	"d_game/core/gscene"
	"d_game/core/input"
)

type FactoryObject[ControllerAccessor any] struct {
	State *State[ControllerAccessor]
	scene *gscene.RootScene[*ControllerAccessor]
}

func NewFactory[ControllerAccessor any](scene *gscene.RootScene[*ControllerAccessor]) FactoryObject[ControllerAccessor] {
	return FactoryObject[ControllerAccessor]{
		State: &State[ControllerAccessor]{},
		scene: scene,
	}
}

func (f FactoryObject[ControllerAccessor]) CreatePoliceman(spec GuardSpec) *Npc[ControllerAccessor] {
	return newNpc(spec, f.State)
}

func (f FactoryObject[ControllerAccessor]) CreateBullet(center Vector, angle float64, w *config.WeaponFeel) *Bullet[ControllerAccessor] {
	return newBullet(center, angle, w, nil, f.State)
}

func (f FactoryObject[ControllerAccessor]) CreatePlayer(handler *input.Handler) *Player[ControllerAccessor] {
	return newPlayer(handler, f.State)
}
