package crab

import (
	"fmt"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/isensee-bastian/crab/resources/images/sprites"
	"image/color"
)

// Constant values like static screen positions are defined here.
const (
	ScreenWidth  = 1000
	ScreenHeight = 800
	crabStartX   = 450
	crabStartY   = 500
	crabStepSize = 2
	minBoundY    = 140 * 2
	maxBoundY    = 340 * 2
)

// Game holds our data required for managing state. All data, like images, object positions, and scores, go here.
type Game struct {
	beach *ebiten.Image
	player *Player
	fish   *Fish
	score  int
}

// NewGame prepares a fresh game state required for startup.
func NewGame() *Game {
	return &Game{
		beach:  readImage(sprites.Beach),
		player: NewPlayer(),
		fish:   NewFish(),
		score:  0,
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
	}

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

	drawText(screen, 10, 10, color.White, fmt.Sprintf("Score: %d", g.score))
}

// Layout returns the logical screen size of the game. It can differ from the native outside size and will be scaled if needed.
func (g *Game) Layout(width, height int) (screenWidth, screenHeight int) {
	return width, height
}
