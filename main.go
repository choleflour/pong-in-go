package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"log"
)

type Game struct {
	ballX, ballY   float64
	ballVX, ballVY float64
}

const (
	screenWidth  = 600
	screenHeight = 400
	ballDiameter = 40
)

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)

	ball := ebiten.NewImage(ballDiameter, ballDiameter)
	vector.DrawFilledCircle(ball, float32(ballDiameter)/2, float32(ballDiameter)/2, float32(ballDiameter)/2, color.White, false)
	ballOpts := &ebiten.DrawImageOptions{}
	ballOpts.GeoM.Translate(g.ballX, g.ballY)
	screen.DrawImage(ball, ballOpts)
}

func NewGame() *Game {
	return &Game{
		ballX:  screenWidth/2 - ballDiameter/2,
		ballY:  screenHeight/2 - ballDiameter/2,
		ballVX: 2,
		ballVY: 2,
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func (g *Game) Update() error {
	g.ballX += g.ballVX
	g.ballY += g.ballVY

	if g.ballX <= 0 || g.ballX+ballDiameter >= screenWidth {
		g.ballVX *= -1
	}

	if g.ballY <= 0 || g.ballY+ballDiameter >= screenHeight {
		g.ballVY *= -1
	}
	return nil
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("pong")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
