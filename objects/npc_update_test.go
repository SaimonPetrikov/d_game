package objects

import (
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"d_game/config"
	"d_game/core/astar"
)

// Регресс: newNpc не сохранял spec и pathTo, и все охранники вели себя как посты.
func TestNewNpc(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		route        []int
		facing       float64
		wantWaypoint int
		wantFacing   float64
	}{
		{"пост", []int{at(3, 4)}, math.Pi, 0, math.Pi},
		{"маршрут на восток", []int{at(3, 4), at(8, 4)}, math.Pi, 1, 0},
		{"маршрут на юг", []int{at(3, 4), at(3, 8)}, 0, 1, math.Pi / 2},
		{"три точки", []int{at(8, 4), at(3, 4), at(3, 8)}, 0, 1, math.Pi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.guard(t, tt.facing, tt.route...)
			if !slices.Equal(p.spec.Route, tt.route) || p.spec.Facing != tt.facing {
				t.Errorf("spec = %+v", p.spec)
			}
			if p.pathTo != -1 || p.ai != aiPatrol || p.waypoint != tt.wantWaypoint {
				t.Errorf("pathTo=%d ai=%d waypoint=%d", p.pathTo, p.ai, p.waypoint)
			}
			if math.Abs(angleDiff(p.facing, tt.wantFacing)) > 1e-9 {
				t.Errorf("facing = %v, want %v", p.facing, tt.wantFacing)
			}
			start := tt.route[0]
			if got := tileOf(p.Center()); got != start || p.Center() != centerOf(start%gridW, start/gridW) {
				t.Errorf("старт %v (тайл %d), want тайл %d", p.Center(), got, start)
			}
			if p.health != 1 || p.state != w.state || p.scene == nil {
				t.Error("health, state и scene должны быть заданы")
			}
			if p.light == nil || p.light.X != p.Center().X || p.light.Angle != p.facing {
				t.Errorf("фонарик: %+v", p.light)
			}
			if p.spriteAlive == nil || p.spriteShot == nil || p.spriteDead == nil || len(p.legs) == 0 {
				t.Error("спрайты не загружены")
			}
		})
	}
	t.Run("без карты света", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.state.Light = nil
		if p := w.guard(t, 0, at(1, 1)); p.light != nil {
			t.Error("light должен быть nil")
		}
	})
}

// Неверная расстановка — log.Fatalf при загрузке уровня.
func TestNewNpcBadSpec(t *testing.T) {
	routes := map[string][]int{
		"empty":    {},
		"negative": {-1},
		"beyond":   {at(1, 1), gridW * gridH},
		"wall":     {at(1, 1), at(5, 5)},
	}
	if name := os.Getenv("NPC_BAD_SPEC"); name != "" {
		newNpc(GuardSpec{Route: routes[name]}, newWorld(t, at(5, 5)).state)
		return
	}
	t.Parallel()
	tests := []struct{ name, want string }{
		{"empty", "route is empty"},
		{"negative", "tile -1 "},
		{"beyond", "tile 360 "},
		{"wall", "tile 155 "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(os.Args[0], "-test.run=^TestNewNpcBadSpec$")
			// TestMain дочернего процесса делает ещё один chdir("..").
			cmd.Dir = "objects"
			cmd.Env = append(os.Environ(), "NPC_BAD_SPEC="+tt.name)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tt.want) {
				t.Errorf("err = %v, вывод %q, want %q", err, out, tt.want)
			}
		})
	}
}

// AC-2.2
func TestNpcUpdateWithoutPlayer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(3, 3))
	empty := w.guard(t, 0, at(6, 6))
	empty.spec = GuardSpec{} // пустой маршрут в литерале не должен паниковать
	for i := 0; i < 60; i++ {
		w.step()
		if p.ai != aiPatrol || empty.ai != aiPatrol {
			t.Fatalf("кадр %d: ai = %d, %d", i, p.ai, empty.ai)
		}
	}
	empty.ai = aiReturn
	empty.enter(aiReturn)
	if !empty.arrived || empty.path != nil {
		t.Error("без маршрута возвращаться некуда: arrived")
	}
}

// AC-5.4
func TestNpcUpdateNotice(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		dx    float64
		walls []int
		dead  bool
		want  aiState
	}{
		{"впереди", 100, nil, false, aiReact},
		{"за спиной", -100, nil, false, aiPatrol},
		{"за спиной вплотную", -20, nil, false, aiReact},
		{"стена между", 100, []int{at(13, 5)}, false, aiPatrol},
		{"мёртвый игрок", 100, nil, true, aiPatrol},
		{"дальше дальности", 200, nil, false, aiPatrol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, tt.walls...)
			p := w.guard(t, 0, at(10, 5))
			c := centerOf(10, 5)
			w.player(t, Vector{X: c.X + tt.dx, Y: c.Y}).dead = tt.dead
			w.step()
			if p.ai != tt.want {
				t.Fatalf("после 1 кадра ai = %d, want %d", p.ai, tt.want)
			}
			if tt.want == aiReact {
				if p.Speed != (Vector{}) || p.lastSeen != w.state.Player.Center() {
					t.Errorf("Speed=%v lastSeen=%v", p.Speed, p.lastSeen)
				}
				return
			}
			for i := 0; i < 60; i++ {
				w.step()
			}
			if p.ai != aiPatrol {
				t.Errorf("ai = %d, want patrol", p.ai)
			}
		})
	}
}

// AC-6.1, AC-6.2
func TestNpcFirstShotAndRate(t *testing.T) {
	t.Parallel()
	n := config.Feel.Npc.ReactionFrames
	interval := config.Feel.NpcPistol.FireInterval
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	c := centerOf(10, 5)
	pl := w.player(t, Vector{X: c.X + 100, Y: c.Y})
	pl.health = 1000 // пули не должны прерывать стрельбу

	for frame := 1; frame <= n; frame++ {
		w.step()
		if p.ai != aiReact || p.cooldown != 0 || p.shotFrames != 0 {
			t.Fatalf("кадр %d: ai=%d cooldown=%d — рано", frame, p.ai, p.cooldown)
		}
	}
	if len(flashesOf(w.state.Light)) != 0 {
		t.Fatal("до выстрела вспышек нет")
	}
	w.step()
	if p.ai != aiCombat || p.cooldown != interval || p.shotFrames != config.Feel.NpcPistol.MuzzleFlashFrames ||
		p.recoilFrames != config.Feel.NpcPistol.RecoilFrames {
		t.Fatalf("кадр %d: ai=%d cooldown=%d shot=%d recoil=%d", n+1, p.ai, p.cooldown, p.shotFrames, p.recoilFrames)
	}
	off := config.Visual.Lights.MuzzleOffset
	muzzle := p.Center()
	checkFlash(t, w.state, muzzle.X+off, muzzle.Y, config.Feel.NpcPistol.MuzzleFlashFrames, &config.Visual.Lights.Muzzle)
	if w.state.Cam.X != 0 || w.state.Cam.Y != 0 {
		t.Error("выстрел охранника не трясёт камеру")
	}

	for i := 1; i < interval; i++ {
		w.step()
		if p.cooldown != interval-i {
			t.Fatalf("через %d кадров cooldown = %d: выстрел раньше FireInterval", i, p.cooldown)
		}
	}
	if p.shotFrames != 0 || p.recoilFrames != 0 {
		t.Errorf("таймеры не дошли до нуля: %d, %d", p.shotFrames, p.recoilFrames)
	}
	w.step()
	if p.cooldown != interval {
		t.Errorf("второй выстрел ровно через %d кадров: cooldown = %d", interval, p.cooldown)
	}
}

// AC-6.2: пока ствол не довёрнут, выстрела нет.
func TestNpcHoldsFireWhileTurning(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	c := centerOf(10, 5)
	w.player(t, Vector{X: c.X - 100, Y: c.Y}).health = 1000
	p.ai, p.facing = aiCombat, 0

	frames := 0
	for ; p.cooldown == 0 && frames < 60; frames++ {
		before := p.facing
		w.step()
		if step := angleDiff(before, p.facing); step > config.Feel.Npc.TurnRate*testDelta+1e-9 {
			t.Fatalf("поворот %v за кадр быстрее TurnRate", step)
		}
		diff := angleDiff(p.facing, math.Pi)
		if fired := p.cooldown > 0; fired != (diff <= config.Feel.Npc.AimTolerance) {
			t.Fatalf("кадр %d: fired=%v при расхождении %v", frames, fired, diff)
		}
	}
	if frames < 10 || p.cooldown == 0 {
		t.Errorf("разворот на 180° занял %d кадров", frames)
	}
}

// AC-6.3
func TestNpcShotAlertsOthers(t *testing.T) {
	t.Parallel()
	w := newWorld(t, at(10, 7))
	a := w.guard(t, 0, at(10, 5))
	b := w.guard(t, 0, at(10, 9)) // за стеной, в радиусе слуха
	a.scene = w.root.AsScene()
	a.fire(0)
	if a.heard {
		t.Error("стрелок сам себя не слышит")
	}
	if !b.heard || b.heardAt != a.Center() {
		t.Errorf("heard=%v heardAt=%v, want %v", b.heard, b.heardAt, a.Center())
	}
}

func TestNpcStopDistance(t *testing.T) {
	t.Parallel()
	stop := config.Feel.Npc.StopDistance
	tests := []struct {
		name  string
		dx    float64
		moves bool
	}{
		{"далеко — бежит", 100, true},
		{"чуть дальше — бежит", stop + 1, true},
		{"ровно StopDistance — стоит", stop, false},
		{"вплотную — стоит", 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.guard(t, 0, at(10, 5))
			c := centerOf(10, 5)
			w.player(t, Vector{X: c.X + tt.dx, Y: c.Y}).health = 1000
			p.ai = aiCombat
			w.step()
			if got := p.Center() != c; got != tt.moves {
				t.Errorf("moves = %v, want %v (Speed %v)", got, tt.moves, p.Speed)
			}
			if tt.moves && math.Abs(p.Speed.X-config.Feel.Npc.RunSpeed) > 1e-9 {
				t.Errorf("Speed = %v, want RunSpeed", p.Speed)
			}
		})
	}
}

// AC-5.5
func TestNpcLosesPlayer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	c := centerOf(10, 5)
	pl := w.player(t, Vector{X: c.X + 100, Y: c.Y})
	p.ai = aiCombat
	w.step()
	last := pl.Center()
	pl.dead = true
	w.step()
	if p.ai != aiInvestigate || p.goal != last || p.pathTo != tileOf(last) {
		t.Errorf("ai=%d goal=%v pathTo=%d, want investigate %v", p.ai, p.goal, p.pathTo, last)
	}
}

// AC-5.6 и отступление 1: старый путь сохраняется только внутри aiInvestigate.
func TestNpcEnterInvestigatePath(t *testing.T) {
	t.Parallel()
	goal := centerOf(12, 5)
	tests := []struct {
		name        string
		from        aiState
		arrived     bool
		pathTo      int
		wantRebuild bool
	}{
		{"из боя с устаревшим путём к той же цели", aiCombat, false, at(12, 5), true},
		{"из реакции с устаревшим путём", aiReact, false, at(12, 5), true},
		{"из патруля", aiPatrol, false, at(12, 5), true},
		{"из возврата", aiReturn, false, at(12, 5), true},
		{"проверка: тот же тайл — путь сохраняется", aiInvestigate, false, at(12, 5), false},
		{"проверка: тот же тайл, но путь пройден", aiInvestigate, true, at(12, 5), true},
		{"проверка: другой тайл", aiInvestigate, false, at(2, 2), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			p := w.guard(t, 0, at(5, 5))
			old := []astar.Pather{fakeNode{0, 0}, fakeNode{4, 4}}
			p.ai, p.path, p.pathTo, p.arrived, p.indexTargetTile = tt.from, old, tt.pathTo, tt.arrived, 1
			p.lastSeen, p.heardAt = goal, goal
			p.enter(aiInvestigate)
			rebuilt := len(p.path) != len(old)
			if rebuilt != tt.wantRebuild {
				t.Fatalf("rebuilt = %v, want %v", rebuilt, tt.wantRebuild)
			}
			if p.ai != aiInvestigate || p.goal != goal || p.pathTo != at(12, 5) || p.arrived {
				t.Errorf("ai=%d goal=%v pathTo=%d arrived=%v", p.ai, p.goal, p.pathTo, p.arrived)
			}
			if rebuilt && !samePos(p.path[0], w.state.Tiles[at(5, 5)].GetTile()) {
				t.Errorf("новый путь должен начинаться с тайла охранника")
			}
		})
	}
}

// AC-5.6
func TestNpcHearUpdate(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(5, 5))
	first, second := centerOf(20, 5), centerOf(5, 10)
	p.Hear(first)
	w.step()
	if p.ai != aiInvestigate || p.goal != first || p.heard {
		t.Fatalf("ai=%d goal=%v heard=%v", p.ai, p.goal, p.heard)
	}
	p.Hear(second)
	w.step()
	if p.ai != aiInvestigate || p.goal != second || p.pathTo != tileOf(second) {
		t.Fatalf("ai=%d goal=%v pathTo=%d", p.ai, p.goal, p.pathTo)
	}

	c := p.Center()
	w.player(t, Vector{X: c.X + 60, Y: c.Y}).health = 1000
	p.ai, p.facing = aiCombat, 0
	p.Hear(first)
	w.step()
	if p.ai != aiCombat || p.goal != second || p.heard {
		t.Errorf("в бою шум игнорируется: ai=%d goal=%v heard=%v", p.ai, p.goal, p.heard)
	}
}

// AC-5.7
func TestNpcLookAroundThenReturn(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(5, 5))
	w.state.Tiles = nil // пути нет — arrived сразу
	p.ai, p.timer, p.lookBase = aiLookAround, config.Feel.Npc.LookFrames, 0
	var minA, maxA float64
	for i := 1; i <= config.Feel.Npc.LookFrames; i++ {
		w.step()
		if p.ai != aiLookAround {
			t.Fatalf("кадр %d: ai = %d", i, p.ai)
		}
		minA, maxA = math.Min(minA, p.facing), math.Max(maxA, p.facing)
	}
	if maxA < config.Feel.Npc.LookSwing*0.9 || minA > -config.Feel.Npc.LookSwing*0.9 {
		t.Errorf("осмотр в обе стороны: [%v, %v]", minA, maxA)
	}
	w.step()
	if p.ai != aiReturn || !p.arrived {
		t.Fatalf("ai=%d arrived=%v", p.ai, p.arrived)
	}
	w.step()
	if p.ai != aiPatrol {
		t.Errorf("ai = %d, want patrol", p.ai)
	}
}

// visitCycle прогоняет проверку, осмотр, возврат и патруль, проверяя порядок состояний.
func visitCycle(t *testing.T, w *world, p *Npc[testCtrl], goal Vector) {
	t.Helper()
	run := config.Feel.Npc.RunSpeed
	if !w.until(1, func() bool { return p.ai == aiInvestigate }) {
		t.Fatalf("ai = %d, want investigate", p.ai)
	}
	if !w.until(1200, func() bool {
		if p.ai == aiInvestigate && p.Speed.Magnitude() > run+1e-9 {
			t.Fatalf("Speed = %v быстрее RunSpeed", p.Speed)
		}
		return p.ai == aiLookAround
	}) {
		t.Fatalf("не дошёл до точки: ai=%d pos=%v goal=%v", p.ai, p.Center(), goal)
	}
	if tileOf(p.Center()) != tileOf(goal) {
		t.Errorf("осмотр в тайле %d, want %d", tileOf(p.Center()), tileOf(goal))
	}
	if !w.until(config.Feel.Npc.LookFrames+1, func() bool { return p.ai == aiReturn }) {
		t.Fatalf("ai = %d, want return", p.ai)
	}
	if !w.until(1800, func() bool { return p.ai == aiPatrol }) {
		t.Fatalf("не вернулся: ai=%d pos=%v", p.ai, p.Center())
	}
}

// Стена с проходом сверху: охраннику нужен обход по A*.
func barrier() []int {
	var walls []int
	for row := 2; row < gridH; row++ {
		walls = append(walls, at(14, row))
	}
	return walls
}

func TestNpcPostNoiseCycle(t *testing.T) {
	t.Parallel()
	w := newWorld(t, barrier()...)
	p := w.guard(t, math.Pi/2, at(10, 6))
	goal := centerOf(18, 8)
	p.Hear(goal)
	visitCycle(t, w, p, goal)
	for i := 0; i < 60; i++ {
		w.step()
	}
	if tileOf(p.Center()) != at(10, 6) || p.Speed != (Vector{}) || angleDiff(p.facing, math.Pi/2) > 1e-6 {
		t.Errorf("пост: тайл %d Speed %v facing %v", tileOf(p.Center()), p.Speed, p.facing)
	}
}

// patrolVisits проверяет, что маршрутный охранник обходит все точки по кругу по порядку.
func patrolVisits(t *testing.T, w *world, p *Npc[testCtrl], laps int) {
	t.Helper()
	route := p.spec.Route
	next := p.waypoint
	for i := 0; i < laps*len(route); i++ {
		want := route[next]
		if !w.until(1200, func() bool {
			if p.Speed.Magnitude() > config.Feel.Npc.WalkSpeed+1e-9 {
				t.Fatalf("Speed = %v быстрее WalkSpeed", p.Speed)
			}
			return tileOf(p.Center()) == want
		}) {
			t.Fatalf("точка %d не достигнута: pos=%v waypoint=%d", want, p.Center(), p.waypoint)
		}
		next = (next + 1) % len(route)
		if !w.until(120, func() bool { return p.waypoint == next }) {
			t.Fatalf("после точки %d waypoint = %d, want %d", want, p.waypoint, next)
		}
	}
}

// Регресс через newNpc: маршрут реально ходит по точкам, до и после тревоги.
func TestNpcRoutePatrolAndNoiseCycle(t *testing.T) {
	t.Parallel()
	w := newWorld(t, barrier()...)
	p := w.guard(t, 0, at(3, 3), at(9, 3), at(9, 8))
	patrolVisits(t, w, p, 2)
	goal := centerOf(18, 8)
	p.Hear(goal)
	visitCycle(t, w, p, goal)
	patrolVisits(t, w, p, 1)
}

// Увидел → реакция → бой → потерял → проверка → возврат: охранник не застревает.
func TestNpcCombatThenInvestigateCycle(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	// Начинаем с проверки: путь на восток, затем игрок перехватывает внимание.
	p.Hear(centerOf(18, 5))
	w.step()
	pl := w.player(t, centerOf(16, 9))
	pl.health = 1000
	if !w.until(200, func() bool { return p.ai == aiCombat }) {
		t.Fatalf("ai = %d, want combat", p.ai)
	}
	for i := 0; i < 30; i++ {
		w.step()
	}
	last := p.lastSeen
	pl.dead = true
	visitCycle(t, w, p, last)
	if tileOf(p.Center()) != at(10, 5) {
		t.Errorf("вернулся в тайл %d", tileOf(p.Center()))
	}
}

// P7: вблизи охранник смертелен — реальная пуля из newBullet убивает игрока.
func TestNpcKillsPlayer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	c := centerOf(10, 5)
	pl := w.player(t, Vector{X: c.X + 50, Y: c.Y})
	if !w.until(config.Feel.Npc.ReactionFrames+20, pl.IsDead) {
		t.Fatal("игрок должен погибнуть")
	}
	if w.hitStop != config.Feel.Impact.HitStopDeathFrames {
		t.Errorf("hitStop = %d", w.hitStop)
	}
	cooldown := p.cooldown
	w.step()
	if p.ai != aiInvestigate {
		t.Errorf("после смерти игрока ai = %d", p.ai)
	}
	for i := 0; i < cooldown+config.Feel.NpcPistol.FireInterval; i++ {
		w.step()
		if p.shotFrames == config.Feel.NpcPistol.MuzzleFlashFrames {
			t.Fatal("по трупу не стреляют")
		}
	}
}

func TestNpcDeadDoesNotAct(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	p := w.guard(t, 0, at(10, 5))
	c := centerOf(10, 5)
	w.player(t, Vector{X: c.X + 50, Y: c.Y})
	p.TakeHit(Vector{Y: 1}, 0)
	p.cooldown, p.recoilFrames, p.shotFrames = 1, 1, 1
	p.Hear(c)
	for i := 0; i < 60; i++ {
		w.step()
	}
	if p.ai != aiPatrol || p.heard || p.cooldown != 0 || p.recoilFrames != 0 || p.shotFrames != 0 || len(flashesOf(w.state.Light)) != 0 {
		t.Errorf("труп: ai=%d heard=%v cooldown=%d", p.ai, p.heard, p.cooldown)
	}
}

// Регресс (P5): луч из центров проходит мимо угла стены ближе половины бокса, и при движении
// строго по оси охранник упирался в угол и стоял.
func TestNpcCombatDoesNotSnagOnWallCorner(t *testing.T) {
	t.Parallel()
	w := newWorld(t, at(12, 4)) // нижняя грань стены y = 80
	p := w.guard(t, 0, at(10, 5))
	p.Position.Y -= 6 // центр y = 82: луч проходит под стеной, бокс 78..86 задевает её
	p.Object.Update()
	c := p.Center()
	pl := w.player(t, Vector{X: c.X + 120, Y: c.Y})
	pl.health = 1000
	p.ai = aiCombat
	for i := 0; i < 300; i++ {
		w.step()
	}
	if d := p.Center().Distance(pl.Center()); d > config.Feel.Npc.StopDistance+1 {
		t.Errorf("охранник застрял в %v, до игрока %.1f px", p.Center(), d)
	}
}

// guardNearCorner ставит охранника боком к стене: центр y = 82, бокс 78..86, игрок на 120 px восточнее.
func guardNearCorner(t *testing.T, walls ...int) (*world, *Npc[testCtrl], *Player[testCtrl]) {
	t.Helper()
	w := newWorld(t, walls...)
	p := w.guard(t, 0, at(10, 5))
	p.Position.Y -= 6
	p.Object.Update()
	c := p.Center()
	pl := w.player(t, Vector{X: c.X + 120, Y: c.Y})
	pl.health = 1000
	p.ai = aiCombat
	return w, p, pl
}

// P5: напрямую — только при свободном коридоре ширины бокса.
func TestNpcCombatCorridor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		walls    []int
		wantPath bool
	}{
		{"открытое место", nil, false},
		{"стена в стороне от коридора", []int{at(12, 3)}, false},
		{"стена у верхнего края коридора", []int{at(12, 4)}, true},
		{"стена у нижнего края коридора", []int{at(12, 6)}, false},
		{"стена у края рядом с игроком", []int{at(15, 4)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w, p, pl := guardNearCorner(t, tt.walls...)
			to := pl.Center().Sub(p.Center()).Unit()
			w.step()
			if p.ai != aiCombat {
				t.Fatalf("ai = %d, want combat", p.ai)
			}
			if p.combatOnPath != tt.wantPath || (len(w.state.PathMap) > 0) != tt.wantPath {
				t.Fatalf("combatOnPath=%v PathMap=%d, want path %v", p.combatOnPath, len(w.state.PathMap), tt.wantPath)
			}
			if math.Abs(p.Speed.Magnitude()-config.Feel.Npc.RunSpeed) > 1e-9 {
				t.Errorf("Speed = %v, want RunSpeed", p.Speed)
			}
			direct := p.Speed.Unit().Distance(to) < 1e-9
			if direct == tt.wantPath {
				t.Errorf("Speed = %v, направление на игрока %v", p.Speed, to)
			}
		})
	}
}

// P5: путь пересчитывается только при смене тайла игрока или переходе с прямого движения.
func TestNpcCombatPathRebuild(t *testing.T) {
	t.Parallel()
	w, p, pl := guardNearCorner(t, at(15, 4))
	w.step()
	if !p.combatOnPath || p.pathTo != tileOf(pl.Center()) || p.indexTargetTile != 1 {
		t.Fatalf("combatOnPath=%v pathTo=%d index=%d", p.combatOnPath, p.pathTo, p.indexTargetTile)
	}
	prev := p.indexTargetTile
	// Дольше нельзя: спустившись по пути, охранник освободит коридор и побежит напрямую.
	for i := 0; i < 25; i++ {
		w.step()
		if !p.combatOnPath || p.indexTargetTile < prev {
			t.Fatalf("кадр %d: combatOnPath=%v index %d -> %d", i, p.combatOnPath, prev, p.indexTargetTile)
		}
		prev = p.indexTargetTile
	}
	if prev < 2 {
		t.Fatalf("indexTargetTile = %d, путь пересчитывался", prev)
	}

	pl.Position.X -= 16
	pl.Object.Update()
	w.step()
	if p.pathTo != tileOf(pl.Center()) || p.indexTargetTile != 1 {
		t.Errorf("новый тайл: pathTo=%d index=%d", p.pathTo, p.indexTargetTile)
	}

	p.enter(aiCombat)
	if p.combatOnPath {
		t.Error("вход в бой сбрасывает combatOnPath")
	}
}
