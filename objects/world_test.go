package objects

import (
	"sync"
	"testing"

	"d_game/camera"
	"d_game/config"
	"d_game/core/astar"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	"d_game/lighting"
	"d_game/maps"
)

// maps кэширует шейдер и маски стен в пакетных переменных без синхронизации
// (игра однопоточна), поэтому параллельные тесты строят стены по очереди.
var wallMu sync.Mutex

func newWall(root *maps.RootTileMap) *maps.Wall {
	wallMu.Lock()
	defer wallMu.Unlock()
	return maps.NewWall(root)
}

const (
	gridW = 30 // как у tileOf
	gridH = 12
)

func at(col, row int) int { return row*gridW + col }

// centerOf — центр тайла в мировых координатах.
func centerOf(col, row int) Vector {
	return Vector{X: float64(col*16 + 8), Y: float64(row*16 + 8)}
}

// newGrid строит карту gridW×gridH из настоящих тайлов maps; walls — индексы стен.
func newGrid(t *testing.T, walls ...int) ([]maps.TileMapI, *resolve_collision.Space) {
	t.Helper()
	isWall := map[int]bool{}
	for _, w := range walls {
		isWall[w] = true
	}
	sp := resolve_collision.NewSpace(gridW*16, gridH*16, 16, 16)
	tiles := make([]maps.TileMapI, gridW*gridH)
	for i := range tiles {
		x, y := float64(i%gridW*16), float64(i/gridW*16)
		root := &maps.RootTileMap{TileId: i, PosX: x, PosY: y, Width: 16, Height: 16, Cost: 1}
		if isWall[i] {
			wall := newWall(root)
			sp.Add(wall.GetObject())
			tiles[i] = wall
			continue
		}
		tiles[i] = root
	}
	for i, tile := range tiles {
		col, row := i%gridW, i/gridW
		for _, n := range [][2]int{{col, row - 1}, {col, row + 1}, {col - 1, row}, {col + 1, row}} {
			if n[0] < 0 || n[0] >= gridW || n[1] < 0 || n[1] >= gridH {
				continue
			}
			if to := tiles[at(n[0], n[1])]; !to.IsResolveCollision() {
				tile.AddLink(tile, to)
			}
		}
	}
	return tiles, sp
}

// world — уровень без рендера: настоящие тайлы, Space, карта света и корневая сцена.
type world struct {
	state   *State[testCtrl]
	root    *gscene.RootScene[*testCtrl]
	hitStop int
	pending bool // есть охранники в очереди добавления сцены
}

func newWorld(t *testing.T, walls ...int) *world {
	t.Helper()
	tiles, sp := newGrid(t, walls...)
	cam := camera.NewCamera(0, 0)
	w := &world{root: gscene.NewRootScene[*testCtrl](&testCtrl{})}
	w.state = &State[testCtrl]{
		Tiles:   tiles,
		Space:   sp,
		Cam:     cam,
		PathMap: map[[2]int][]astar.Pather{},
		Light:   lighting.NewMap(cam, config.ScreenWidth, config.ScreenHeight),
		HitStop: &w.hitStop,
	}
	return w
}

// guard создаёт охранника так же, как уровень: через newNpc.
func (w *world) guard(t *testing.T, facing float64, route ...int) *Npc[testCtrl] {
	t.Helper()
	p := newNpc(GuardSpec{Route: route, Facing: facing}, w.state)
	w.state.NpcLst = append(w.state.NpcLst, p)
	w.state.AddToSpace(p.Object)
	w.root.AddObject(p)
	w.pending = true
	return p
}

// player ставит игрока центром в точку c. В сцену не добавляется: стоит неподвижно.
func (w *world) player(t *testing.T, c Vector) *Player[testCtrl] {
	t.Helper()
	half := config.Feel.Player.Hitbox / 2
	pl := newTestPlayer(c.X-half, c.Y-half, nil)
	pl.health = 1
	pl.state = w.state
	w.state.AddToSpace(pl.Object)
	w.state.Player = pl
	return pl
}

// step — один игровой кадр: только что созданные охранники обновляются уже в нём.
func (w *world) step() {
	if w.pending {
		w.pending = false
		w.root.Update() // переносит объекты из очереди в список обновления
	}
	w.root.Update()
}

// until крутит кадры, пока cond не станет истинным; false — не дождались за limit.
func (w *world) until(limit int, cond func() bool) bool {
	for i := 0; i < limit; i++ {
		w.step()
		if cond() {
			return true
		}
	}
	return false
}
