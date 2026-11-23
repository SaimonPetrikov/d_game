package level_scene

import (
	"d_game/config"
	"d_game/maps"
)

type mapNode struct {
	levelMap *maps.LevelMap
}

func newMap() *mapNode {
	levelMap := maps.InitMap("first_map")
	return &mapNode{levelMap: levelMap}
}

func (mapNode *mapNode) Init(s *scene) {
	for _, tile := range mapNode.levelMap.TileSet {
		tileNode := newTile(tile)
		s.AddObject(tileNode)
	}
}

func (mapNode *mapNode) IsDisposed() bool {
	return false
}

func (mapNode *mapNode) Update(delta float64) {
	sceneState.Cam.Constrain(
		float64(mapNode.levelMap.WidthCount)*16.0,
		float64(mapNode.levelMap.HeightCount)*16.0,
		config.ScreenWidth,
		config.ScreenHeight,
	)
}
