package crab

import (
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/isensee-bastian/crab/resources/images/sprites"
)

type Fish struct {
	*Entity
	sprite *ebiten.Image
}

func NewFish() *Fish {
	rand.Seed(time.Now().UnixNano())
	x := rand.Intn(ScreenWidth - spriteWidth)
	y := minBoundY + rand.Intn(maxBoundY-minBoundY-spriteHeight)
	
	return &Fish{
		Entity: NewEntity(x, y, spriteWidth, spriteHeight),
		sprite: readImage(sprites.Fish),
	}
}

func (f *Fish) Respawn() {
	rand.Seed(time.Now().UnixNano())
	f.X = rand.Intn(ScreenWidth - spriteWidth)
	f.Y = minBoundY + rand.Intn(maxBoundY-minBoundY-spriteHeight)
}

func (f *Fish) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Translate(float64(f.X), float64(f.Y))
	screen.DrawImage(f.sprite, opts)
}
