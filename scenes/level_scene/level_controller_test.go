package level_scene

import (
	"testing"

	"d_game/config"
	"d_game/controls"
	"d_game/core/game"
	"d_game/core/gscene"
	"d_game/core/input"
	"d_game/objects"
)

// level — настоящий уровень без окна и рендера: ввод имитируется, звука нет.
type level struct {
	sys  input.System
	ctx  *game.Context
	root *gscene.RootScene[*LevelController]
}

func newLevel(t *testing.T) *level {
	t.Helper()
	l := &level{ctx: game.NewContext()}
	l.sys.Init(input.SystemConfig{DevicesEnabled: input.AnyDevice})
	l.ctx.Input = l.sys.NewHandler(0, controls.DefaultKeymap)
	l.root = gscene.NewRootScene[*LevelController](NewLevelController(l.ctx))
	l.root.Update() // объекты из Init попадают в список обновления
	return l
}

func (l *level) frame(keys ...input.Key) {
	for _, k := range keys {
		l.ctx.Input.EmitKeyEvent(input.SimulatedKeyEvent{Key: k})
	}
	l.sys.UpdateWithDelta(1.0 / 60)
	l.root.Update()
}

// guardTile — тайл под центром охранника.
func guardTile(n *objects.Npc[LevelController]) int {
	c := n.Center()
	return tile(int(c.X)/16, int(c.Y)/16)
}

// Тесты уровня не параллельны: sceneState глобален.
func TestLevelInit(t *testing.T) {
	l := newLevel(t)
	guards := firstMapGuards()
	if len(sceneState.NpcLst) != len(guards) {
		t.Fatalf("охранников %d, want %d", len(sceneState.NpcLst), len(guards))
	}
	if sceneState.Player == nil || sceneState.PathMap == nil || sceneState.Space != l.ctx.Space ||
		sceneState.HitStop != &l.ctx.HitStopFrames || len(sceneState.Tiles) != 600 {
		t.Fatal("состояние уровня не заполнено")
	}
	for i, n := range sceneState.NpcLst {
		if n.Space != l.ctx.Space || n.IsDead() {
			t.Errorf("охранник %d не в Space", i)
		}
		if len(guards[i].Route) == 1 && guardTile(n) != guards[i].Route[0] {
			t.Errorf("пост %d в тайле %d", i, guardTile(n))
		}
	}
}

// routeVisits крутит кадры и считает заходы каждого охранника в тайлы.
func routeVisits(l *level, frames int, onFrame func(frame int)) []map[int]int {
	visits := make([]map[int]int, len(sceneState.NpcLst))
	prev := make([]int, len(sceneState.NpcLst))
	for i := range visits {
		visits[i], prev[i] = map[int]int{}, -1
	}
	for frame := 0; frame < frames; frame++ {
		l.frame()
		for i, n := range sceneState.NpcLst {
			if id := guardTile(n); id != prev[i] {
				visits[i][id]++
				prev[i] = id
			}
		}
		if onFrame != nil {
			onFrame(frame)
		}
	}
	return visits
}

// checkRoutes: посты стоят на местах, маршрутные охранники дважды побывали в каждой точке.
func checkRoutes(t *testing.T, visits []map[int]int) {
	t.Helper()
	for i, spec := range firstMapGuards() {
		n := sceneState.NpcLst[i]
		if len(spec.Route) == 1 {
			if guardTile(n) != spec.Route[0] {
				t.Errorf("пост %d в тайле %d, want %d", i, guardTile(n), spec.Route[0])
			}
			continue
		}
		for _, id := range spec.Route {
			if visits[i][id] < 2 {
				t.Errorf("охранник %d: точка %d посещена %d раз", i, id, visits[i][id])
			}
		}
	}
}

// AC-10.2 и регресс маршрутов: стоя на старте, игрока не замечают за минуту патрулирования.
func TestLevelGuardsPatrol(t *testing.T) {
	l := newLevel(t)
	checkRoutes(t, routeVisits(l, 3600, func(frame int) {
		if sceneState.Player.IsDead() {
			t.Fatalf("игрока заметили на кадре %d", frame)
		}
	}))
}

// Шум: охранники бегут проверять и возвращаются на посты и маршруты. Игрока «нет», чтобы никто
// не отвлёкся на него по дороге.
func TestLevelNoiseAndReturn(t *testing.T) {
	tests := []struct {
		name     string
		col, row int
		posts    []int // посты, которые слышат шум и уходят с места
	}{
		{"дверь офиса", 10, 11, []int{0, 1}},
		{"хранилище", 18, 10, []int{0, 1}},
		{"восточный коридор", 25, 10, []int{0, 1}},
		{"южный коридор", 18, 17, []int{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newLevel(t)
			sceneState.Player = nil
			at := objects.Vector{X: float64(tt.col*16 + 8), Y: float64(tt.row*16 + 8)}
			sceneState.Noise(at, config.Feel.Npc.HearRadius, nil)
			visits := routeVisits(l, 1800, nil)
			for _, i := range tt.posts {
				if len(visits[i]) < 2 {
					t.Errorf("пост %d не пошёл на шум", i)
				}
			}
			checkRoutes(t, routeVisits(l, 3600, nil))
		})
	}
}

// Выстрел на старте → охранники приходят и убивают → экран смерти → R перезапускает уровень.
func TestLevelDeathAndRestart(t *testing.T) {
	l := newLevel(t)
	old := sceneState
	baseGraphics := graphicsCount(l)
	l.frame(input.KeyMouseLeft)
	for frame := 0; !old.Player.IsDead(); frame++ {
		if frame > 1200 {
			t.Fatal("охранники не пришли на выстрел")
		}
		l.frame()
	}
	if l.ctx.HitStopFrames < config.Feel.Impact.HitStopDeathFrames {
		t.Errorf("HitStopFrames = %d", l.ctx.HitStopFrames)
	}
	for i := 0; i < 60; i++ {
		l.frame()
	}
	if graphicsCount(l) <= baseGraphics {
		t.Error("экран смерти не добавил графику")
	}

	l.ctx.HitStopFrames = 5
	l.frame(input.KeyR)
	if sceneState == old || l.ctx.CurrentScene() == nil {
		t.Fatal("R должен создать новый уровень")
	}
	if old.HitStop != nil || l.ctx.HitStopFrames != 0 {
		t.Errorf("hit-stop старого уровня не отключён: %v %d", old.HitStop, l.ctx.HitStopFrames)
	}
	if sceneState.Player.IsDead() || len(sceneState.NpcLst) != len(firstMapGuards()) || len(sceneState.PathMap) != 0 {
		t.Error("новый уровень должен быть чистым")
	}
}

func TestLevelDebugAlarm(t *testing.T) {
	l := newLevel(t)
	before := sceneState.Light.Alarm()
	l.frame(input.KeyT)
	if got := sceneState.Light.Alarm(); got != before.Next() || got == before {
		t.Errorf("alarm = %v, want %v", got, before.Next())
	}
}
