package crab

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/isensee-bastian/crab/resources/images/sprites"
)

type Player struct {
	*Entity
	sprites []*ebiten.Image
}

func NewPlayer() *Player {
	return &Player{
		Entity:  NewEntity(crabStartX, crabStartY, spriteWidth, spriteHeight),
		sprites: readAnimationImages(sprites.Crab),
	}
}

func (p *Player) Update() {
	if inpututil.KeyPressDuration(ebiten.KeyArrowRight) > 0 {
		p.X = min(p.X+crabStepSize, ScreenWidth-spriteWidth-1)
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowLeft) > 0 {
		p.X = max(p.X-crabStepSize, 0)
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowUp) > 0 {
		p.Y = max(p.Y-crabStepSize, minBoundY)
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowDown) > 0 {
		p.Y = min(p.Y+crabStepSize, maxBoundY-spriteHeight)
	}
}

func (p *Player) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Translate(float64(p.X), float64(p.Y))
	screen.DrawImage(p.sprites[0], opts)
}
