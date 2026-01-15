package crab

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/isensee-bastian/crab/resources/images/sprites"
)

const (
	animationFrameDuration = 100 * time.Millisecond
)

type Player struct {
	*Entity
	sprites      []*ebiten.Image
	frameIndex   int
	lastFrameTime time.Time
	isMoving     bool
	facingRight  bool
}

func NewPlayer() *Player {
	return &Player{
		Entity:       NewEntity(crabStartX, crabStartY, spriteWidth, spriteHeight),
		sprites:      readAnimationImages(sprites.Crab),
		lastFrameTime: time.Now(),
		facingRight:  true,
	}
}

func (p *Player) Update() {
	wasMoving := p.isMoving
	p.isMoving = false

	if inpututil.KeyPressDuration(ebiten.KeyArrowRight) > 0 {
		p.X = min(p.X+crabStepSize, ScreenWidth-spriteWidth-1)
		p.isMoving = true
		p.facingRight = true
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowLeft) > 0 {
		p.X = max(p.X-crabStepSize, 0)
		p.isMoving = true
		p.facingRight = false
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowUp) > 0 {
		p.Y = max(p.Y-crabStepSize, minBoundY)
		p.isMoving = true
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowDown) > 0 {
		p.Y = min(p.Y+crabStepSize, maxBoundY-spriteHeight)
		p.isMoving = true
	}

	if p.isMoving {
		now := time.Now()
		if now.Sub(p.lastFrameTime) >= animationFrameDuration {
			p.frameIndex = (p.frameIndex + 1) % len(p.sprites)
			p.lastFrameTime = now
		}
	} else if wasMoving {
		p.frameIndex = 0
	}
}

func (p *Player) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	if !p.facingRight {
		opts.GeoM.Scale(-1, 1)
		opts.GeoM.Translate(float64(spriteWidth), 0)
	}
	opts.GeoM.Translate(float64(p.X), float64(p.Y))
	screen.DrawImage(p.sprites[p.frameIndex], opts)
}
