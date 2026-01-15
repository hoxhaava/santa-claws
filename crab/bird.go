package crab

import (
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/isensee-bastian/crab/resources/images/sprites"
)

const (
	birdSpeed            = 1.5
	birdAnimationDuration = 150 * time.Millisecond
)

type Bird struct {
	*Entity
	sprites       []*ebiten.Image
	velX          float64
	frameIndex    int
	lastFrameTime time.Time
}

func NewBird() *Bird {
	rand.Seed(time.Now().UnixNano())
	
	var x, y int
	var velX float64
	
	if rand.Float64() < 0.5 {
		x = -spriteWidth
		velX = birdSpeed
	} else {
		x = ScreenWidth
		velX = -birdSpeed
	}
	
	y = minBoundY + rand.Intn(maxBoundY-minBoundY-spriteHeight)
	
	return &Bird{
		Entity:        NewEntity(x, y, spriteWidth, spriteHeight),
		sprites:       readAnimationImages(sprites.Bird),
		velX:          velX,
		lastFrameTime: time.Now(),
	}
}

func (b *Bird) Update() {
	b.X += int(b.velX)
	
	now := time.Now()
	if now.Sub(b.lastFrameTime) >= birdAnimationDuration {
		b.frameIndex = (b.frameIndex + 1) % len(b.sprites)
		b.lastFrameTime = now
	}
}

func (b *Bird) IsOffScreen() bool {
	return b.X < -spriteWidth || b.X > ScreenWidth
}

func (b *Bird) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	if b.velX < 0 {
		opts.GeoM.Scale(-1, 1)
		opts.GeoM.Translate(float64(spriteWidth), 0)
	}
	opts.GeoM.Translate(float64(b.X), float64(b.Y))
	screen.DrawImage(b.sprites[b.frameIndex], opts)
}
