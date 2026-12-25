package objects

import (
	"math"
	"reflect"
	"strconv"
	"testing"

	"d_game/camera"
	"d_game/config"
	"d_game/core/astar"
	"d_game/core/gmap"
	"d_game/core/gobjects"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	"d_game/lighting"

	"github.com/hajimehoshi/ebiten/v2"
)

const testDelta = 1.0 / 60

func newTestPlayer(x, y float64, light *lighting.Light) *Player[testCtrl] {
	size := config.Feel.Player.Hitbox
	return &Player[testCtrl]{
		gameObject: gobjects.Object{Object: resolve_collision.NewObject(x, y, size, size, "player")},
		state:      &State[testCtrl]{},
		light:      light,
	}
}

// AC-3.4
func TestNpcTakeHitLight(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		health  int
		hits    int
		wantOff bool
	}{
		{"смертельное попадание гасит фонарик", 1, 1, true},
		{"ранение не гасит", 2, 1, false},
		{"второе попадание убивает и гасит", 2, 2, true},
		{"стрельба по трупу — фонарик остаётся выключенным", 1, 3, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestNpc(t, nil, 0, 0, tt.health)
			p.light = &lighting.Light{Kind: lighting.KindFlashlight}
			for i := 0; i < tt.hits; i++ {
				p.TakeHit(Vector{X: 1}, 100)
			}
			if p.light.Off != tt.wantOff {
				t.Errorf("light.Off = %v, want %v", p.light.Off, tt.wantOff)
			}
		})
	}
}

// Свет игрока (шаг 10 раздела 12).
func TestPlayerFollowLight(t *testing.T) {
	t.Parallel()
	half := config.Feel.Player.Hitbox / 2
	tests := []struct {
		name string
		x, y float64
	}{
		{"старт", 20, 20},
		{"дробная позиция", 100.25, 7.5},
		{"начало координат", 0, 0},
		{"дальний угол карты", 468, 308},
		{"отрицательные координаты", -30, -40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			light := &lighting.Light{Kind: lighting.KindLamp, Angle: 1, Feel: &config.Visual.Lights.Player}
			p := newTestPlayer(tt.x, tt.y, light)
			p.followLight()
			if light.X != tt.x+half || light.Y != tt.y+half {
				t.Errorf("свет (%v, %v), want центр (%v, %v)", light.X, light.Y, tt.x+half, tt.y+half)
			}
			if light.Angle != 1 || light.Off {
				t.Error("followLight меняет только позицию")
			}
		})
	}
	t.Run("без света — no-op", func(t *testing.T) {
		t.Parallel()
		newTestPlayer(1, 2, nil).followLight()
	})
}

func TestPlayerUpdateLegs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		move       Vector
		frames     int
		wantFrame  int
		wantStride float64
		wantMoving bool
	}{
		{"шаг вправо", Vector{X: 1.5}, 7, 1, 1.5, true},
		{"стоит", Vector{}, 7, 0, 0, false},
		{"ниже MinSpeed (упор в стену)", Vector{X: 0.01}, 7, 0, 0, false},
		{"лента не загружена", Vector{X: 1.5}, 0, 0, 1.5, true},
		{"один кадр — только покой", Vector{X: 1.5}, 1, 0, 1.5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestPlayer(20, 20, nil)
			p.legs = make([]*ebiten.Image, tt.frames) // значения не нужны: важна длина
			before := p.Center()
			p.Position.X += tt.move.X
			p.Position.Y += tt.move.Y
			p.updateLegs(before, testDelta)
			if p.legsFrame != tt.wantFrame || math.Abs(p.stride-tt.wantStride) > 1e-9 {
				t.Errorf("frame=%d stride=%v, want %d %v", p.legsFrame, p.stride, tt.wantFrame, tt.wantStride)
			}
			if !tt.wantMoving && p.legsAngle != 0 {
				t.Errorf("угол в покое изменился: %v", p.legsAngle)
			}
		})
	}
}

// fakeNode — узел пути без карты.
type fakeNode struct{ x, y float64 }

func (n fakeNode) GetPosX() float64 { return n.x }
func (n fakeNode) GetPosY() float64 { return n.y }
func (n fakeNode) GetPosAndSize() (float64, float64, float64, float64) {
	return n.x, n.y, 16, 16
}
func (n fakeNode) PathNeighbors() []astar.Pather          { return nil }
func (n fakeNode) PathNeighborCost(astar.Pather) float64  { return 1 }
func (n fakeNode) PathEstimatedCost(astar.Pather) float64 { return 1 }

// Фонарик и ноги обновляются в конце Update живого NPC — и при движении, и стоя.
func TestNpcUpdateMovesLightAndLegs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		path       []astar.Pather
		wantMoving bool
		wantFacing float64
	}{
		{"идёт вниз", []astar.Pather{fakeNode{40, 40}, fakeNode{40, 120}}, true, math.Pi / 2},
		{"идёт вправо", []astar.Pather{fakeNode{40, 40}, fakeNode{120, 40}}, true, 0},
		{"путь из одной точки — стоит", []astar.Pather{fakeNode{40, 40}}, false, 0.7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := resolve_collision.NewSpace(320, 320, 16, 16)
			p := newTestNpc(t, sp, 40, 40, 1)
			playerPos, playerTile := Vector{X: 200, Y: 200}, 5
			p.state.PlayerPosition = &playerPos
			p.state.PlayerTile = &playerTile
			key := strconv.Itoa(gmap.GetTileInSlice(40, 40)) + strconv.Itoa(playerTile)
			p.state.PathMap = map[string][]astar.Pather{key: tt.path}
			p.legs = make([]*ebiten.Image, 7)
			p.facing = 0.7
			p.stride = 3
			p.light = &lighting.Light{Kind: lighting.KindFlashlight}

			p.Update(testDelta)

			c := p.Center()
			if p.light.X != c.X || p.light.Y != c.Y || !sameAngle(p.light.Angle, tt.wantFacing) {
				t.Errorf("фонарик (%v, %v, %v), want (%v, %v, %v)",
					p.light.X, p.light.Y, p.light.Angle, c.X, c.Y, tt.wantFacing)
			}
			if tt.wantMoving {
				if p.legsFrame == 0 || p.stride <= 3 {
					t.Errorf("ноги не шагают: frame=%d stride=%v", p.legsFrame, p.stride)
				}
			} else if p.legsFrame != 0 || p.stride != 0 {
				t.Errorf("стоя нужен покой: frame=%d stride=%v", p.legsFrame, p.stride)
			}
		})
	}
}

func TestNpcFollowLightNil(t *testing.T) {
	t.Parallel()
	newTestNpc(t, nil, 0, 0, 1).followLight() // не должно паниковать
}

// testCtrl служит и контроллером пустой сцены для объектов, которым нужен AddObject.
func (*testCtrl) Init(*gscene.RootScene[*testCtrl]) {}
func (*testCtrl) Update(float64)                    {}

func newTestScene() *gscene.Scene[*testCtrl] {
	return gscene.NewRootScene[*testCtrl](&testCtrl{}).AsScene()
}

type flashInfo struct {
	x, y float64
	ttl  int
	feel uintptr
}

// flashesOf читает неэкспортируемые вспышки карты света (только чтение через reflect).
func flashesOf(m *lighting.Map) []flashInfo {
	v := reflect.ValueOf(m).Elem().FieldByName("flashes")
	out := make([]flashInfo, v.Len())
	for i := range out {
		f := v.Index(i)
		out[i] = flashInfo{
			x:    f.FieldByName("X").Float(),
			y:    f.FieldByName("Y").Float(),
			ttl:  int(f.FieldByName("ttl").Int()),
			feel: f.FieldByName("Feel").Pointer(),
		}
	}
	return out
}

func newLitState() *State[testCtrl] {
	return &State[testCtrl]{
		Cam:   camera.NewCamera(0, 0),
		Light: lighting.NewMap(camera.NewCamera(0, 0), config.ScreenWidth, config.ScreenHeight),
	}
}

func checkFlash(t *testing.T, state *State[testCtrl], x, y float64, ttl int, feel *config.LightFeel) {
	t.Helper()
	got := flashesOf(state.Light)
	if len(got) != 1 {
		t.Fatalf("вспышек %d, want 1", len(got))
	}
	f := got[0]
	if math.Abs(f.x-x) > 1e-9 || math.Abs(f.y-y) > 1e-9 || f.ttl != ttl || f.feel != reflect.ValueOf(feel).Pointer() {
		t.Errorf("вспышка %+v, want (%v, %v) ttl=%d", f, x, y, ttl)
	}
}

// Вспышка при попадании в стену сдвинута по нормали на сторону стрелка.
func TestBulletHitWallSpark(t *testing.T) {
	t.Parallel()
	back := config.Visual.Lights.SparkBackoff
	tests := []struct {
		name   string
		normal Vector
		wantX  float64
		wantY  float64
	}{
		{"левая грань", Vector{X: -1}, 64 - back, 40},
		{"правая грань", Vector{X: 1}, 64 + back, 40},
		{"верхняя грань", Vector{Y: -1}, 64, 40 - back},
		{"нижняя грань", Vector{Y: 1}, 64, 40 + back},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			state := newLitState()
			b := &Bullet[testCtrl]{state: state, scene: newTestScene(), dir: Vector{X: 1}}
			wall := resolve_collision.NewObject(64, 32, 16, 16, config.Solid)
			b.hitWall(wall, resolve_collision.SegmentHit{Point: Vector{X: 64, Y: 40}, Normal: tt.normal})
			checkFlash(t, state, tt.wantX, tt.wantY, config.Visual.Lights.SparkFrames, &config.Visual.Lights.Spark)
		})
	}
}

// D11: вспышка в точке попадания по NPC.
func TestBulletHitNpcFlash(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		health int
	}{
		{"убийство", 1},
		{"ранение", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			state := newLitState()
			npc := newTestNpc(t, nil, 40, 40, tt.health)
			b := &Bullet[testCtrl]{state: state, scene: newTestScene(), dir: Vector{X: 1}}
			b.hitNpc(npc, resolve_collision.SegmentHit{Point: Vector{X: 40, Y: 44}})
			checkFlash(t, state, 40, 44, config.Feel.Impact.NpcFlashFrames, &config.Visual.Lights.Hit)
		})
	}
}

// Вспышка выстрела смещена от центра игрока по прицелу.
func TestPlayerFireMuzzleFlash(t *testing.T) {
	t.Parallel()
	off := config.Visual.Lights.MuzzleOffset
	tests := []struct {
		name   string
		weapon *config.WeaponFeel
		angle  float64
		dx, dy float64
	}{
		{"пистолет вправо", &config.Feel.Pistol, 0, off, 0},
		{"пистолет вниз", &config.Feel.Pistol, math.Pi / 2, 0, off},
		{"автомат влево", &config.Feel.MachineGun, math.Pi, -off, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := newTestPlayer(100, 100, nil)
			p.state = newLitState()
			p.scene = newTestScene()
			p.weapons[p.current].feel = tt.weapon
			p.angle = tt.angle
			c := p.Center()
			p.fire()
			checkFlash(t, p.state, c.X+tt.dx, c.Y+tt.dy, tt.weapon.MuzzleFlashFrames, &config.Visual.Lights.Muzzle)
		})
	}
}
