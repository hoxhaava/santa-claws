package crab

import (
	"fmt"
	"time"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/isensee-bastian/crab/resources/images/sprites"
	"github.com/isensee-bastian/crab/resources/sounds"
	"image/color"
)

// Constant values like static screen positions are defined here.
const (
	ScreenWidth      = 1000
	ScreenHeight     = 800
	crabStartX       = 450
	crabStartY       = 500
	crabStepSize     = 2
	minBoundY        = 140 * 2
	maxBoundY        = 340 * 2
	birdSpawnDelay   = 3 * time.Second
	maxBirds         = 3
)

// Game holds our data required for managing state. All data, like images, object positions, and scores, go here.
type Game struct {
	beach         *ebiten.Image
	player        *Player
	fish          *Fish
	birds         []*Bird
	score         int
	lastBirdSpawn time.Time
	pickupSound   *AudioPlayer
	jabSound      *AudioPlayer
}

// NewGame prepares a fresh game state required for startup.
func NewGame() *Game {
	return &Game{
		beach:         readImage(sprites.Beach),
		player:        NewPlayer(),
		fish:          NewFish(),
		birds:         []*Bird{},
		score:         0,
		lastBirdSpawn: time.Now(),
		pickupSound:   newMp3AudioPlayer(sounds.ItemPickup),
		jabSound:      newMp3AudioPlayer(sounds.Jab),
	}
}

// Update processes all games rules, like checking user input and keeping score. All state updates must occur here, NOT in Draw.
func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	g.player.Update()

	if g.player.Overlaps(g.fish.Entity) {
		g.fish.Respawn()
		g.score++
		g.pickupSound.Replay()
	}

	if len(g.birds) < maxBirds && time.Since(g.lastBirdSpawn) >= birdSpawnDelay {
		g.birds = append(g.birds, NewBird())
		g.lastBirdSpawn = time.Now()
	}

	var activeBirds []*Bird
	for _, bird := range g.birds {
		bird.Update()
		if bird.IsOffScreen() {
			continue
		}
		if g.player.Overlaps(bird.Entity) {
			g.jabSound.Replay()
			return ebiten.Termination
		}
		activeBirds = append(activeBirds, bird)
	}
	g.birds = activeBirds

	return nil
}

// Draw renders all game images to the screen according to the current game state.
func (g *Game) Draw(screen *ebiten.Image) {
	{
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(0, 0)
		opts.GeoM.Scale(2, 2)
		screen.DrawImage(g.beach, opts)
	}

	g.player.Draw(screen)
	g.fish.Draw(screen)

	for _, bird := range g.birds {
		bird.Draw(screen)
	}

	drawText(screen, 10, 10, color.White, fmt.Sprintf("Score: %d", g.score))
}

// Layout returns the logical screen size of the game. It can differ from the native outside size and will be scaled if needed.
func (g *Game) Layout(width, height int) (screenWidth, screenHeight int) {
	return width, height
}
