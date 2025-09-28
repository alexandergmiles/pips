package gamebase

import "github.com/hajimehoshi/ebiten/v2"

type Drawable interface {
	Draw(screen *ebiten.Image)
	LoadSpriteFrames(spritesheetStart int, spritesheetEnd int)
}
