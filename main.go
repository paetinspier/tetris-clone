package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type GameStatus int

const (
	StatePre GameStatus = iota
	StateIntra
	StatePost
	StateError
)

type Game struct {
	status       GameStatus
	level        int
	blockCount   int
	currentBlock *Block
	nextBlock    *Block
	score        int
	frameCount   int
	placedCells  []Cell
	error        error
	gameSpeed    int
}

func (g *Game) Update() error {
	// TODO:
	//  rotate blocks on key press

	// restart game on game end
	if g.status == StatePost && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.start()
	}
	// start game on initial startup
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) && g.currentBlock == nil {
		g.status = StateIntra
		g.start()
	}
	// block movement
	// right
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) && g.currentBlock != nil {
		g.currentBlock.MoveRight(g)
	}
	// left
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) && g.currentBlock != nil {
		g.currentBlock.MoveLeft(g)
	}
	// down/speed up
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) && g.currentBlock != nil {
		if g.currentBlock != nil {
			g.currentBlock.MoveDown(g)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.currentBlock != nil {
		g.currentBlock.Rotate()
	}
	// standard block movement
	if g.status == StateIntra && g.currentBlock != nil {
		g.frameCount++

		if g.frameCount >= 60 {
			g.currentBlock.MoveDown(g)
			g.frameCount = 0
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.status {
	case StatePre:
		g.drawStartScreen(screen)
		break
	case StateIntra:
		g.drawGameScreen(screen)
		break
	case StatePost:
		g.drawEndScreen(screen)
		break
	case StateError:
		g.drawErrorScreen(screen)
		break
	}

	if g.status == StateIntra {

	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 500, 900
}

func (g *Game) start() {
	g.status = StateIntra
	g.level = 1
	g.blockCount = 0
	g.score = 0
	g.frameCount = 0
	g.placedCells = []Cell{}
	g.error = nil
	g.currentBlock = CreateBlock(GetRandomBlockType(), g)
	g.nextBlock = CreateBlock(GetRandomBlockType(), g)
	g.gameSpeed = 60
}

func (g *Game) saveCurrentBlock() {
	cell1 := Cell{X: g.currentBlock.x1, Y: g.currentBlock.y1, Color: g.currentBlock.blockColor}
	cell2 := Cell{X: g.currentBlock.x2, Y: g.currentBlock.y2, Color: g.currentBlock.blockColor}
	cell3 := Cell{X: g.currentBlock.x3, Y: g.currentBlock.y3, Color: g.currentBlock.blockColor}
	cell4 := Cell{X: g.currentBlock.x4, Y: g.currentBlock.y4, Color: g.currentBlock.blockColor}

	g.placedCells = append(g.placedCells, cell1, cell2, cell3, cell4)
	if cell1.Y == 0 || cell2.Y == 0 || cell3.Y == 0 || cell4.Y == 0 {
		g.status = StatePost
	}
	g.updateScore()
	g.blockCount++
	if g.blockCount%20 == 0 {
		g.level++
		if g.gameSpeed > 5 {
			g.gameSpeed -= 5	
		} else {
			g.gameSpeed = 1
		}
	}
}

func (g *Game) updateScore() {
	rows := []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	rowsToRemove := []int{}

	for _, b := range g.placedCells {
		rows[b.Y]++

		if rows[b.Y] == 10 {
			rowsToRemove = append(rowsToRemove, b.Y)
		}
	}

	// update score
	if len(rowsToRemove) == 1 {
		g.score += 100 * g.level
	}
	if len(rowsToRemove) == 2 {
		g.score += 300 * g.level
	}
	if len(rowsToRemove) == 3 {
		g.score += 500 * g.level
	}
	if len(rowsToRemove) == 4 {
		g.score += 800 * g.level
	}
	// remove rows

	for _, rtr := range rowsToRemove {
		var newCells []Cell
		newCells = make([]Cell, 0, len(g.placedCells))
		for _, c := range g.placedCells {
			// 1) If this cell is in the row to remove, skip it
			if c.Y == rtr {
				continue
			}
			// 2) If it’s below the removed row, move it up one
			if c.Y < rtr {
				c.Y++
			}
			// 3) Keep it
			newCells = append(newCells, c)
		}
		// Swap in the filtered & shifted slice
		g.placedCells = newCells
	}

}

func main() {
	ebiten.SetWindowSize(500, 900)
	ebiten.SetWindowTitle("Tetris Clone")
	if err := ebiten.RunGame(&Game{status: StatePre, level: 1, score: 0}); err != nil {
		log.Fatal(err)
	}
}
