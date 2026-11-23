package objects

import (
	"testing"

	"d_game/config"
	"d_game/core/gmap"
)

// Регресс: стартовый TileId игрока = тайл центра (newPlayer вызвать нельзя без LoadImage),
// а не 0 (стена → паника A* у NPC).
func TestPlayerStartTileFromCenter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		x, y, hitbox float64
		want         int
	}{
		{"старт (20,20), бокс из конфига", 20, 20, config.Feel.Player.Hitbox, 1*30 + 1},
		{"бокс 12", 20, 20, 12, 31},
		{"начало координат", 0, 0, 12, 0},
		{"граница клетки", 25, 25, 12, 1*30 + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := gmap.GetTileInSlice(tt.x+tt.hitbox/2, tt.y+tt.hitbox/2)
			if got != tt.want {
				t.Errorf("tile = %d, want %d", got, tt.want)
			}
		})
	}
	if gmap.GetTileInSlice(20+config.Feel.Player.Hitbox/2, 20+config.Feel.Player.Hitbox/2) == 0 {
		t.Error("стартовый тайл не должен быть 0")
	}
}
