package crab

import (
	"fmt"
	_ "image/png"
	"time"

	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/isensee-bastian/crab/resources/images/sprites"
	"github.com/isensee-bastian/crab/resources/sounds"
)

// Constant values like static screen positions are defined here.
const (
	ScreenWidth    = 1000
	ScreenHeight   = 800
	crabStartX     = 450
	crabStartY     = 500
	crabStepSize   = 2
	minBoundY      = 140 * 2
	maxBoundY      = 340 * 2
	birdSpawnDelay = 3 * time.Second
	maxBirds       = 3
)

// Game holds our data required for managing state. All data, like images, object positions, and scores, go here.
type Game struct {
	beach         *ebiten.Image
	player        *Player
	fish          *Fish
	birds         []*Bird
	score         int
	highScore     int
	state         GameState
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
		highScore:     0,
		state:         StateMenu,
		lastBirdSpawn: time.Now(),
		pickupSound:   newMp3AudioPlayer(sounds.ItemPickup),
		jabSound:      newMp3AudioPlayer(sounds.Jab),
	}
}

func (g *Game) reset() {
	g.player = NewPlayer()
	g.fish = NewFish()
	g.birds = []*Bird{}
	g.score = 0
	g.lastBirdSpawn = time.Now()
	g.state = StatePlaying
}

func drawOverlay(screen *ebiten.Image, alpha float32) {
	overlayColor := color.RGBA{R: 0, G: 0, B: 0, A: uint8(255 * alpha)}
	vector.DrawFilledRect(screen, 0, 0, float32(ScreenWidth), float32(ScreenHeight), overlayColor, false)
}

func drawPanel(screen *ebiten.Image, x, y, width, height float32) {
	panelColor := color.RGBA{R: 20, G: 20, B: 40, A: 230}
	borderColor := color.RGBA{R: 100, G: 150, B: 200, A: 255}
	
	vector.DrawFilledRect(screen, x, y, width, height, panelColor, false)
	vector.StrokeRect(screen, x, y, width, height, 3, borderColor, false)
}

// Update processes all games rules, like checking user input and keeping score. All state updates must occur here, NOT in Draw.
func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	switch g.state {
	case StateMenu:
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.reset()
		}
	case StatePlaying:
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
				if g.score > g.highScore {
					g.highScore = g.score
				}
				g.state = StateGameOver
			}
			activeBirds = append(activeBirds, bird)
		}
		g.birds = activeBirds
	case StateGameOver:
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.reset()
		}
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

	switch g.state {
	case StateMenu:
		drawOverlay(screen, 0.7)
		panelWidth := float32(500)
		panelHeight := float32(300)
		panelX := float32(ScreenWidth)/2 - panelWidth/2
		panelY := float32(ScreenHeight)/2 - panelHeight/2
		drawPanel(screen, panelX, panelY, panelWidth, panelHeight)
		
		drawBigText(screen, int(panelX+panelWidth/2-120), int(panelY+50), color.RGBA{R: 255, G: 100, B: 100, A: 255}, "Santa Claws")
		drawText(screen, int(panelX+panelWidth/2-100), int(panelY+120), color.White, "Press ENTER to start")
		if g.highScore > 0 {
			drawText(screen, int(panelX+panelWidth/2-80), int(panelY+160), color.RGBA{R: 255, G: 215, B: 0, A: 255}, fmt.Sprintf("High Score: %d", g.highScore))
		}
	case StatePlaying:
		g.player.Draw(screen)
		g.fish.Draw(screen)

		for _, bird := range g.birds {
			bird.Draw(screen)
		}

		drawText(screen, 10, 10, color.White, fmt.Sprintf("Score: %d", g.score))
	case StateGameOver:
		drawOverlay(screen, 0.8)
		panelWidth := float32(500)
		panelHeight := float32(350)
		panelX := float32(ScreenWidth)/2 - panelWidth/2
		panelY := float32(ScreenHeight)/2 - panelHeight/2
		drawPanel(screen, panelX, panelY, panelWidth, panelHeight)
		
		drawBigText(screen, int(panelX+panelWidth/2-100), int(panelY+40), color.RGBA{R: 255, G: 50, B: 50, A: 255}, "Game Over")
		drawText(screen, int(panelX+panelWidth/2-60), int(panelY+120), color.White, fmt.Sprintf("Score: %d", g.score))
		drawText(screen, int(panelX+panelWidth/2-80), int(panelY+160), color.RGBA{R: 255, G: 215, B: 0, A: 255}, fmt.Sprintf("High Score: %d", g.highScore))
		drawText(screen, int(panelX+panelWidth/2-100), int(panelY+220), color.RGBA{R: 150, G: 200, B: 255, A: 255}, "Press ENTER to restart")
	}
}

// Layout returns the logical screen size of the game. It can differ from the native outside size and will be scaled if needed.
func (g *Game) Layout(width, height int) (screenWidth, screenHeight int) {
	return width, height
}
