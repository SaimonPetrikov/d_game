package objects

import (
	"log"
	"os"
	"testing"

	// в игре декодер PNG регистрирует ebitenutil; в тестах пакета — здесь
	_ "image/png"
)

// newNpc и newPlayer грузят спрайты по путям от корня модуля.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		log.Fatal(err)
	}
	os.Exit(m.Run())
}
