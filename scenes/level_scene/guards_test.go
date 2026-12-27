package level_scene

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"d_game/config"
	"d_game/core/gmap"
	"d_game/objects"
)

// floorOf читает first_map и отмечает тайлы пола.
func floorOf(t *testing.T) (floor []bool, width int) {
	t.Helper()
	data, err := os.ReadFile("maps/first_map/first_map.json")
	if err != nil {
		t.Fatal(err)
	}
	var m gmap.Map
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	weight := map[int]int{}
	for _, tl := range m.TileSet.Tiles {
		weight[tl.Id] = tl.Weight
	}
	floor = make([]bool, m.Width*m.Height)
	for i := range floor {
		floor[i] = weight[m.Layers[0].Data[i]] == 0
	}
	return floor, m.Width
}

func reachable(floor []bool, width, from, to int) bool {
	seen := map[int]bool{from: true}
	queue := []int{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			return true
		}
		col := cur % width
		next := []int{cur - width, cur + width}
		if col > 0 {
			next = append(next, cur-1)
		}
		if col < width-1 {
			next = append(next, cur+1)
		}
		for _, n := range next {
			if n >= 0 && n < len(floor) && floor[n] && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return false
}

func TestTile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		col, row, want int
	}{
		{"начало", 0, 0, 0},
		{"старт игрока", 1, 1, 31},
		{"последний", 29, 19, 599},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tile(tt.col, tt.row); got != tt.want {
				t.Errorf("tile = %d, want %d", got, tt.want)
			}
		})
	}
}

// AC-10.1
func TestFirstMapGuards(t *testing.T) {
	t.Parallel()
	floor, width := floorOf(t)
	if width != firstMapWidth {
		t.Fatalf("ширина карты %d, want %d", width, firstMapWidth)
	}
	want := []struct {
		name string
		spec objects.GuardSpec
	}{
		{"G1", objects.GuardSpec{Route: []int{10*30 + 20}, Facing: math.Pi}},
		{"G2", objects.GuardSpec{Route: []int{10*30 + 14}, Facing: math.Pi}},
		{"G3", objects.GuardSpec{Route: []int{12*30 + 1, 12*30 + 9}}},
		{"G4", objects.GuardSpec{Route: []int{2*30 + 12, 2*30 + 27}}},
		{"G5", objects.GuardSpec{Route: []int{3*30 + 27, 13*30 + 27}}},
		{"G6", objects.GuardSpec{Route: []int{17*30 + 13, 17*30 + 28}}},
	}
	guards := firstMapGuards()
	if len(guards) != len(want) {
		t.Fatalf("охранников %d, want %d", len(guards), len(want))
	}
	playerStart := 20 + config.Feel.Player.Hitbox/2
	starts := map[int]bool{}
	for i, w := range want {
		spec := guards[i]
		if starts[spec.Route[0]] {
			t.Errorf("%s: стартовый тайл %d занят", w.name, spec.Route[0])
		}
		starts[spec.Route[0]] = true
		t.Run(w.name, func(t *testing.T) {
			t.Parallel()
			if !reflect.DeepEqual(spec, w.spec) {
				t.Errorf("spec = %+v, want %+v", spec, w.spec)
			}
			for j, id := range spec.Route {
				if id < 0 || id >= len(floor) || !floor[id] {
					t.Fatalf("тайл %d — не пол", id)
				}
				next := spec.Route[(j+1)%len(spec.Route)]
				if !reachable(floor, width, id, next) {
					t.Errorf("%d → %d недостижимо", id, next)
				}
			}
			if len(spec.Route) > 1 && spec.Route[0] == spec.Route[1] {
				t.Error("у маршрута должны быть разные точки")
			}
			x := float64(spec.Route[0]%width*16 + 8)
			y := float64(spec.Route[0]/width*16 + 8)
			if d := math.Hypot(x-playerStart, y-playerStart); d <= config.Feel.Npc.VisionRange {
				t.Errorf("до старта игрока %.0f px", d)
			}
		})
	}
}
