package main

import (
	"fmt"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

func (g *Game) drawStartScreen(screen *ebiten.Image) {
	label := "Press Enter To Start..."
	// basicfont.Face7x13 is a built-in bitmap font
	text.Draw(
		screen,
		label,
		basicfont.Face7x13,
		0,                             // 10px padding from left
		6+basicfont.Face7x13.Ascent/2, // vertically centered
		color.White,
	)
}

func (g *Game) drawGameScreen(screen *ebiten.Image) {
	ebitenutil.DrawRect(screen, float64(48), float64(28), float64(404), float64(804), color.RGBA{0x22, 0x88, 0xff, 0xff})
	ebitenutil.DrawRect(screen, float64(50), float64(30), float64(400), float64(800), color.Black)

	text.Draw(
		screen,
		"score:",
		basicfont.Face7x13,
		0,                             // 10px padding from left
		6+basicfont.Face7x13.Ascent/2, // vertically centered
		color.White,
	)
	text.Draw(
		screen,
		strconv.Itoa(g.score),
		basicfont.Face7x13,
		45,                            // 10px padding from left
		7+basicfont.Face7x13.Ascent/2, // vertically centered
		color.White,
	)
	text.Draw(
		screen,
		"level: ",
		basicfont.Face7x13,
		0,                             // 10px padding from left
		int(18+basicfont.Face7x13.Ascent/2), // vertically centered
		color.White,
	)
	text.Draw(
		screen,
		strconv.Itoa(g.level),
		basicfont.Face7x13,
		45,                            // 10px padding from left
		int(19+basicfont.Face7x13.Ascent/2), // vertically centered
		color.White,
	)

	if g.currentBlock != nil {
		ebitenutil.DrawRect(screen, float64(50+(g.currentBlock.x1*40)), float64(30+(g.currentBlock.y1*40)), float64(40), float64(40), g.currentBlock.blockColor)
		ebitenutil.DrawRect(screen, float64(50+(g.currentBlock.x2*40)), float64(30+(g.currentBlock.y2*40)), float64(40), float64(40), g.currentBlock.blockColor)
		ebitenutil.DrawRect(screen, float64(50+(g.currentBlock.x3*40)), float64(30+(g.currentBlock.y3*40)), float64(40), float64(40), g.currentBlock.blockColor)
		ebitenutil.DrawRect(screen, float64(50+(g.currentBlock.x4*40)), float64(30+(g.currentBlock.y4*40)), float64(40), float64(40), g.currentBlock.blockColor)
	}

	for i := 0; i < len(g.placedCells); i++ {
		pc := g.placedCells[i]
		ebitenutil.DrawRect(screen, float64(50+(pc.X*40)), float64(25+(pc.Y*40)), float64(40), float64(40), pc.Color)
	}
}

func (g *Game) drawEndScreen(screen *ebiten.Image) {
	label := "Press Enter To Restart..."
	// basicfont.Face7x13 is a built-in bitmap font
	text.Draw(
		screen,
		label,
		basicfont.Face7x13,
		0,                             // 10px padding from left
		6+basicfont.Face7x13.Ascent/2, // vertically centered
		color.White,
	)
}

func (g *Game) drawErrorScreen(screen *ebiten.Image) {
	label := fmt.Sprintf("Error: %v", g.error)
	// basicfont.Face7x13 is a built-in bitmap font
	text.Draw(
		screen,
		label,
		basicfont.Face7x13,
		0,                             // 10px padding from left
		6+basicfont.Face7x13.Ascent/2, // vertically centered
		color.White,
	)
}
