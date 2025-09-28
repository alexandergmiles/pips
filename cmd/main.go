package main

import (
	"fmt"
	"log"

	"github.com/alexandergmiles/pips/internal/sprite"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	print("Starting game!")

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")

	err := ebiten.RunGame(&Game{})

	if err != nil {
		log.Fatal(err)
	}

	sprite := sprite.NewSprite(
		"../resources/dice-first.aseprite",
		68,
		120,
		0,
		280,
	)

	fmt.Println(sprite.frames)
}
