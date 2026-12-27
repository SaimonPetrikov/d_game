package level_scene

import (
	"log"
	"os"
	"testing"
)

// Уровень грузит карту и спрайты по путям от корня модуля.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		log.Fatal(err)
	}
	os.Exit(m.Run())
}
