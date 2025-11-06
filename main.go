package main

import (
	"image/color"
	"log"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	resources 
)

type Game struct {
	count int
}

const(
	tileSize = 16
	screenWidth = 240
	screenHeight = 320
	ballSize = 8
	platformWidth = 16
	platformHeight = 6
)



func (g *Game) Update() error {
	g.count++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "Whoah a ball!")
	var myBall *ball
	myBall.image = ebiten.NewImage(10,10)
	myBall.image.Fill(color.Black)
	myBall.

	screen.DrawImage(myImage, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
