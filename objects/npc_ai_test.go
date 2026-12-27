package objects

import (
	"math"
	"testing"

	"d_game/config"
	"d_game/core/astar"
)

// AC-5.1
func TestNextAIState(t *testing.T) {
	t.Parallel()
	var (
		none    = aiSense{}
		sees    = aiSense{sees: true}
		heard   = aiSense{heard: true}
		done    = aiSense{timerDone: true}
		arrived = aiSense{arrived: true}
	)
	tests := []struct {
		name string
		cur  aiState
		s    aiSense
		want aiState
	}{
		{"patrol sees", aiPatrol, sees, aiReact},
		{"investigate sees", aiInvestigate, sees, aiReact},
		{"look sees", aiLookAround, sees, aiReact},
		{"return sees", aiReturn, sees, aiReact},
		{"react lost", aiReact, none, aiInvestigate},
		{"react timer", aiReact, aiSense{sees: true, timerDone: true}, aiCombat},
		{"react lost и timer", aiReact, done, aiInvestigate},
		{"react ждёт", aiReact, sees, aiReact},
		{"react игнорирует шум", aiReact, aiSense{sees: true, heard: true}, aiReact},
		{"combat lost", aiCombat, none, aiInvestigate},
		{"combat игнорирует шум", aiCombat, aiSense{sees: true, heard: true}, aiCombat},
		{"combat держится", aiCombat, sees, aiCombat},
		{"patrol heard", aiPatrol, heard, aiInvestigate},
		{"look heard", aiLookAround, heard, aiInvestigate},
		{"return heard", aiReturn, heard, aiInvestigate},
		{"investigate heard", aiInvestigate, heard, aiInvestigate},
		{"investigate heard и arrived", aiInvestigate, aiSense{heard: true, arrived: true}, aiInvestigate},
		{"patrol sees и heard", aiPatrol, aiSense{sees: true, heard: true}, aiReact},
		{"investigate arrived", aiInvestigate, arrived, aiLookAround},
		{"look timer", aiLookAround, done, aiReturn},
		{"return arrived", aiReturn, arrived, aiPatrol},
		{"patrol без ощущений", aiPatrol, none, aiPatrol},
		{"patrol arrived", aiPatrol, arrived, aiPatrol},
		{"patrol timer", aiPatrol, done, aiPatrol},
		{"investigate в пути", aiInvestigate, done, aiInvestigate},
		{"look ждёт", aiLookAround, arrived, aiLookAround},
		{"return в пути", aiReturn, done, aiReturn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := nextAIState(tt.cur, tt.s); got != tt.want {
				t.Errorf("nextAIState(%d, %+v) = %d, want %d", tt.cur, tt.s, got, tt.want)
			}
		})
	}
}

// AC-5.2
func TestLookAngle(t *testing.T) {
	t.Parallel()
	const base, swing = 1.0, 0.9
	tests := []struct {
		name      string
		t, frames int
		want      float64
	}{
		{"начало", 0, 80, base},
		{"четверть: вправо", 20, 80, base + swing},
		{"половина: прямо", 40, 80, base},
		{"три четверти: влево", 60, 80, base - swing},
		{"конец", 80, 80, base},
		{"нулевая длительность", 5, 0, base},
		{"отрицательная длительность", 5, -1, base},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := lookAngle(base, swing, tt.t, tt.frames); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("lookAngle = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTileOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   Vector
		want int
	}{
		{"начало", Vector{}, 0},
		{"край клетки", Vector{X: 15.999, Y: 15.999}, 0},
		{"следующая клетка", Vector{X: 16, Y: 16}, 31},
		{"центр старта игрока", Vector{X: 26, Y: 26}, 31},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tileOf(tt.in); got != tt.want {
				t.Errorf("tileOf(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func samePos(a, b astar.Pather) bool { return a.GetPosX() == b.GetPosX() && a.GetPosY() == b.GetPosY() }

// AC-1.1: ключи "31"+"123" и "311"+"23" раньше склеивались.
func TestFindPathKeyNoCollision(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(1, 1))
	first, ok1 := p.findPath(31, 123)
	second, ok2 := p.findPath(311, 23)
	if !ok1 || !ok2 {
		t.Fatalf("ok = %v, %v", ok1, ok2)
	}
	tests := []struct {
		name     string
		path     []astar.Pather
		from, to int
	}{
		{"31→123", first, 31, 123},
		{"311→23", second, 311, 23},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !samePos(tt.path[0], w.state.Tiles[tt.from].GetTile()) {
				t.Errorf("path[0] не тайл %d", tt.from)
			}
			if !samePos(tt.path[len(tt.path)-1], w.state.Tiles[tt.to].GetTile()) {
				t.Errorf("конец пути не тайл %d", tt.to)
			}
		})
	}
	if len(w.state.PathMap) != 2 {
		t.Errorf("записей в кэше %d, want 2", len(w.state.PathMap))
	}
}

// AC-1.2
func TestFindPathFailures(t *testing.T) {
	t.Parallel()
	// Клетка (10,5) окружена стенами.
	walls := []int{at(9, 5), at(11, 5), at(10, 4), at(10, 6)}
	tests := []struct {
		name       string
		from, to   int
		wantCached bool
	}{
		{"изолированная цель", at(1, 1), at(10, 5), true},
		{"цель — стена", at(1, 1), at(9, 5), false},
		{"from = -1", -1, at(2, 2), false},
		{"to = -1", at(1, 1), -1, false},
		{"from = len", gridW * gridH, at(2, 2), false},
		{"to = len", at(1, 1), gridW * gridH, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, walls...)
			p := w.guard(t, 0, at(1, 1))
			for i := 0; i < 2; i++ {
				if path, ok := p.findPath(tt.from, tt.to); ok || path != nil {
					t.Fatalf("вызов %d: (%v, %v), want (nil, false)", i, path, ok)
				}
			}
			path, cached := w.state.PathMap[[2]int{tt.from, tt.to}]
			if cached != tt.wantCached || path != nil {
				t.Errorf("кэш: (%v, %v), want (nil, %v)", path, cached, tt.wantCached)
			}
		})
	}
}

func TestFindPathUsesCache(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(1, 1))
	fake := []astar.Pather{fakeNode{1, 2}}
	w.state.PathMap[[2]int{31, 33}] = fake
	w.state.PathMap[[2]int{31, 34}] = nil
	if path, ok := p.findPath(31, 33); !ok || len(path) != 1 || path[0] != fake[0] {
		t.Errorf("положительный кэш: (%v, %v)", path, ok)
	}
	if path, ok := p.findPath(31, 34); ok || path != nil {
		t.Errorf("отрицательный кэш: (%v, %v)", path, ok)
	}
	w.state.PathMap = nil
	if _, ok := p.findPath(31, 33); !ok {
		t.Error("без кэша путь всё равно строится")
	}
}

func TestSetPathTo(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		walls       []int
		to          int
		wantArrived bool
		wantIndex   int
		wantPath    bool
	}{
		{"свой тайл", nil, at(1, 1), true, 0, false},
		{"сосед", nil, at(2, 1), false, 1, true},
		{"цель — стена", []int{at(5, 5)}, at(5, 5), true, 0, false},
		{"вне карты", nil, -7, true, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, tt.walls...)
			p := w.guard(t, 0, at(1, 1))
			p.indexTargetTile, p.path = 5, []astar.Pather{fakeNode{}}
			p.setPathTo(tt.to)
			if p.pathTo != tt.to || p.arrived != tt.wantArrived || p.indexTargetTile != tt.wantIndex || (p.path != nil) != tt.wantPath {
				t.Errorf("pathTo=%d arrived=%v index=%d path=%v", p.pathTo, p.arrived, p.indexTargetTile, p.path)
			}
		})
	}
}

// AC-5.3
func TestFollowPath(t *testing.T) {
	t.Parallel()
	radius := config.Feel.Npc.ArriveRadius
	line := []astar.Pather{fakeNode{0, 0}, fakeNode{40, 0}, fakeNode{40, 40}}
	tests := []struct {
		name        string
		path        []astar.Pather
		index       int
		pos         Vector
		speed       float64
		wantArrived bool
		wantSpeed   Vector
		wantIndex   int
	}{
		{"nil-путь", nil, 0, Vector{}, 60, true, Vector{}, 0},
		{"индекс за концом", line, 3, Vector{}, 60, true, Vector{}, 3},
		{"идёт к узлу", line, 1, Vector{}, 60, false, Vector{X: 60}, 1},
		{"без перелёта", line, 1, Vector{X: 36}, 600, false, Vector{X: 240}, 1},
		{"узел пройден — следующий", line, 1, Vector{X: 40 - radius}, 60, false, Vector{}, 2},
		{"последний узел", line, 2, Vector{X: 40, Y: 40 - radius}, 60, true, Vector{}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestNpc(t, nil, tt.pos.X, tt.pos.Y, 1)
			p.path, p.indexTargetTile = tt.path, tt.index
			p.Speed = Vector{X: 1, Y: 1}
			got := p.followPath(tt.speed, testDelta)
			if got != tt.wantArrived || p.indexTargetTile != tt.wantIndex {
				t.Fatalf("arrived=%v index=%d, want %v %d", got, p.indexTargetTile, tt.wantArrived, tt.wantIndex)
			}
			if tt.name == "узел пройден — следующий" {
				if p.Speed.Y <= 0 || math.Abs(p.Speed.Magnitude()-tt.speed) > 1e-9 {
					t.Errorf("Speed = %v, нужен разворот к следующему узлу", p.Speed)
				}
				return
			}
			if math.Abs(p.Speed.X-tt.wantSpeed.X) > 1e-9 || math.Abs(p.Speed.Y-tt.wantSpeed.Y) > 1e-9 {
				t.Errorf("Speed = %v, want %v", p.Speed, tt.wantSpeed)
			}
		})
	}
}
