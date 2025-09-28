package sprite

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

type Sprite struct {
	spritesheet string
	Image       *ebiten.Image
	X           int
	Y           int
	frames      []ebiten.Image
	frameHeight int
	frameWidth  int
}

func NewSprite(spriteSheet string, frameheight int, framewidth int, spritesheetstart int, spritesheetend int) *Sprite {
	sprite := Sprite{
		spritesheet: spriteSheet,
		frameHeight: frameheight,
		frameWidth:  framewidth,
		frames:      make([]ebiten.Image, 0),
	}
	sprite.LoadSpriteFrames(spritesheetstart, spritesheetend)

	return &sprite
}

func (s *Sprite) LoadSpriteFrames(spritesheetStart int, spritesheetEnd int) {
	numberOfFrames := spritesheetEnd - spritesheetStart
	frameStartX := spirtesheetStart

	for i := range numberOfFrames {
		frameStartX = frameStartX * i
		s.Image.SubImage(image.Rect(frameStartX, 0, frameStartX+s.frameWidth, 0+s.frameHeight))
		frameStartX += frameStartX
	}
}

func (s *Sprite) Update() {

}

func (s *Sprite) Draw(screen *ebiten.Image) {
	// opts := &ebiten.DrawImageOptions{}
	// opts.GeoM.Translate(-float64(frameWidth)/2, -float64(frameHeight)/2)
	// opts.GeoM.Translate(screenWidth/2, screenHeight/2)
}
