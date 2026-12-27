package level_scene

import (
	"math"

	"d_game/objects"
)

// firstMapWidth — ширина first_map в тайлах.
const firstMapWidth = 30

// tile — индекс тайла по столбцу и строке.
func tile(col, row int) int {
	return row*firstMapWidth + col
}

// firstMapGuards — посты (одна точка) и маршруты (по кругу) охранников first_map.
func firstMapGuards() []objects.GuardSpec {
	return []objects.GuardSpec{
		{Route: []int{tile(20, 10)}, Facing: math.Pi}, // vault: на проём в офис
		{Route: []int{tile(14, 10)}, Facing: math.Pi}, // office: на дверь в холл
		{Route: []int{tile(1, 12), tile(9, 12)}},      // hall, юг
		{Route: []int{tile(12, 2), tile(27, 2)}},      // north
		{Route: []int{tile(27, 3), tile(27, 13)}},     // north → east
		{Route: []int{tile(13, 17), tile(28, 17)}},    // south
	}
}
