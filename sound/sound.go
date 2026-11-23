// Package sound — банк коротких звуковых эффектов поверх ebiten/audio.
package sound

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"

	"d_game/config"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

const (
	sampleRate = 44100
	soundsDir  = "assets/sounds/"
	maxVariant = 9
)

type ID int

const (
	PistolShot ID = iota
	MachineGunShot
	EnemyHit
	BodyFall
	WallHit
	numIDs
)

// baseNames — имя файла без расширения для каждого ID. Вариации: <имя>_2.wav, <имя>_3.wav, ...
var baseNames = [numIDs]string{
	PistolShot:     "pistol_shot",
	MachineGunShot: "machinegun_shot",
	EnemyHit:       "enemy_hit",
	BodyFall:       "body_fall",
	WallHit:        "wall_hit",
}

// ring — кольцо плееров одного файла: позволяет перекрывать быстро повторяющиеся звуки.
type ring struct {
	players []*audio.Player
	next    int
}

// Bank хранит декодированные звуки. Создаётся один раз на процесс (audio.Context один).
type Bank struct {
	ctx      *audio.Context
	variants [numIDs][]*ring
}

// NewBank создаёт audio.Context и загружает все звуки. Вызывать один раз из main().
// Отсутствующий или битый файл даёт одно предупреждение в лог и тишину для этого ID.
func NewBank() *Bank {
	b := &Bank{ctx: audio.NewContext(sampleRate)}
	voices := config.Feel.Sound.Voices
	if voices < 1 {
		voices = 1
	}
	for id := ID(0); id < numIDs; id++ {
		b.load(id, voices)
	}
	return b
}

func (b *Bank) load(id ID, voices int) {
	name := baseNames[id]
	paths := []string{soundsDir + name + ".wav"}
	for i := 2; i <= maxVariant; i++ {
		path := fmt.Sprintf("%s%s_%d.wav", soundsDir, name, i)
		if _, err := os.Stat(path); err != nil {
			break
		}
		paths = append(paths, path)
	}

	for _, path := range paths {
		data, err := decodeFile(path)
		if err != nil {
			log.Printf("sound: %s unavailable, playing silence: %v", path, err)
			continue
		}
		r := &ring{players: make([]*audio.Player, voices)}
		for i := range r.players {
			r.players[i] = b.ctx.NewPlayerFromBytes(data)
		}
		b.variants[id] = append(b.variants[id], r)
	}
}

func decodeFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	stream, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("read decoded: %w", err)
	}
	return data, nil
}

func volume(id ID) float64 {
	s := config.Feel.Sound
	var v float64
	switch id {
	case PistolShot:
		v = s.PistolShot
	case MachineGunShot:
		v = s.MachineGunShot
	case EnemyHit:
		v = s.EnemyHit
	case BodyFall:
		v = s.BodyFall
	case WallHit:
		v = s.WallHit
	}
	return s.Master * v
}

// Play проигрывает звук. nil-safe: на nil-банке и для ID без файлов ничего не делает.
func (b *Bank) Play(id ID) {
	if b == nil || id < 0 || id >= numIDs {
		return
	}
	rings := b.variants[id]
	if len(rings) == 0 {
		return
	}
	r := rings[rand.Intn(len(rings))]
	p := r.players[r.next]
	r.next = (r.next + 1) % len(r.players)

	if err := p.Rewind(); err != nil {
		return
	}
	p.SetVolume(volume(id))
	p.Play()
}
