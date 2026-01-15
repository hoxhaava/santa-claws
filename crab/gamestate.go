package crab

type GameState int

const (
	StateMenu GameState = iota
	StatePlaying
	StateGameOver
)
