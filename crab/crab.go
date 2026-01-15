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

type Crab struct {
	*Entity
	sprites       []*ebiten.Image
	frameIndex    int
	lastFrameTime time.Time
	isMoving      bool
	facingRight   bool
}

func NewCrab() *Crab {
	return &Crab{
		Entity:        NewEntity(crabStartX, crabStartY, spriteWidth, spriteHeight),
		sprites:       readAnimationImages(sprites.Crab),
		lastFrameTime: time.Now(),
		facingRight:   true,
	}
}

func (c *Crab) Update() {
	wasMoving := c.isMoving
	c.isMoving = false

	if inpututil.KeyPressDuration(ebiten.KeyArrowRight) > 0 {
		c.X = min(c.X+crabStepSize, ScreenWidth-spriteWidth-1)
		c.isMoving = true
		c.facingRight = true
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowLeft) > 0 {
		c.X = max(c.X-crabStepSize, 0)
		c.isMoving = true
		c.facingRight = false
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowUp) > 0 {
		c.Y = max(c.Y-crabStepSize, minBoundY)
		c.isMoving = true
	}

	if inpututil.KeyPressDuration(ebiten.KeyArrowDown) > 0 {
		c.Y = min(c.Y+crabStepSize, maxBoundY-spriteHeight)
		c.isMoving = true
	}

	if c.isMoving {
		now := time.Now()
		if now.Sub(c.lastFrameTime) >= animationFrameDuration {
			c.frameIndex = (c.frameIndex + 1) % len(c.sprites)
			c.lastFrameTime = now
		}
	} else if wasMoving {
		c.frameIndex = 0
	}
}

func (c *Crab) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	if !c.facingRight {
		opts.GeoM.Scale(-1, 1)
		opts.GeoM.Translate(float64(spriteWidth), 0)
	}
	opts.GeoM.Translate(float64(c.X), float64(c.Y))
	screen.DrawImage(c.sprites[c.frameIndex], opts)
}
