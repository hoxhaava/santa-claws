package crab

import "image"

type Entity struct {
	X      int
	Y      int
	Width  int
	Height int
}

func NewEntity(x, y, width, height int) *Entity {
	return &Entity{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}
}

func (e *Entity) Bounds() image.Rectangle {
	return image.Rect(e.X, e.Y, e.X+e.Width-1, e.Y+e.Height-1)
}

func (e *Entity) Overlaps(other *Entity) bool {
	return e.Bounds().Overlaps(other.Bounds())
}

func (e *Entity) ClampPosition(minX, minY, maxX, maxY int) {
	if e.X < minX {
		e.X = minX
	}
	if e.Y < minY {
		e.Y = minY
	}
	if e.X+e.Width > maxX {
		e.X = maxX - e.Width
	}
	if e.Y+e.Height > maxY {
		e.Y = maxY - e.Height
	}
}
