package main

import (
	"image/color"
	"math/rand"
)

type BlockType int

const (
	L BlockType = iota
	O
	T
	S
	Z
	J
	I
)

type Block struct {
	x1            int
	y1            int
	x2            int
	y2            int
	x3            int
	y3            int
	x4            int
	y4            int
	blockType     BlockType
	blockPosition int
	blockColor    color.Color
}

type Cell struct {
	X     int
	Y     int
	Color color.Color
}

var allBlockTypes = []BlockType{L, O, T, S, Z, J, I}

func GetRandomBlockType() BlockType {
	return allBlockTypes[rand.Intn(len(allBlockTypes))]
}

func CreateBlock(bt BlockType, g *Game) *Block {
	if bt == I {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            5,
			y2:            1,
			x3:            5,
			y3:            2,
			x4:            5,
			y4:            3,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{0, 144, 255, 1},
		}
	}
	if bt == L {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            5,
			y2:            1,
			x3:            5,
			y3:            2,
			x4:            6,
			y4:            2,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{255, 0, 35, 1},
		}
	}
	if bt == O {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            6,
			y2:            0,
			x3:            5,
			y3:            1,
			x4:            6,
			y4:            1,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{255, 210, 0, 1},
		}
	}
	if bt == Z {
		return &Block{
			x1:            4,
			y1:            0,
			x2:            5,
			y2:            0,
			x3:            5,
			y3:            1,
			x4:            6,
			y4:            1,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{255, 104, 0, 1},
		}
	}
	if bt == S {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            6,
			y2:            0,
			x3:            4,
			y3:            1,
			x4:            5,
			y4:            1,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{0, 255, 72, 1},
		}
	}
	if bt == T {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            4,
			y2:            1,
			x3:            5,
			y3:            1,
			x4:            6,
			y4:            1,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{0, 255, 72, 1},
		}
	}
	if bt == J {
		return &Block{
			x1:            5,
			y1:            0,
			x2:            5,
			y2:            1,
			x3:            5,
			y3:            2,
			x4:            4,
			y4:            2,
			blockType:     bt,
			blockPosition: 0,
			blockColor:    color.RGBA{114, 0, 255, 1},
		}
	}
	return &Block{
		x1:            5,
		y1:            0,
		x2:            5,
		y2:            1,
		x3:            5,
		y3:            2,
		x4:            4,
		y4:            2,
		blockType:     bt,
		blockPosition: 0,
		blockColor:    color.RGBA{114, 0, 255, 1},
	}
}

func (b *Block) MoveLeft(g *Game) {
	// Don’t go off the left edge
	if b.x1 == 0 || b.x2 == 0 || b.x3 == 0 || b.x4 == 0 {
		return
	}

	// 2) collision with placed blocks?
	// build the “would-be” positions of current block
	nextPositions := make([]Cell, 4)
	for i, c := range b.Cells() {
		nextPositions[i] = Cell{c.X - 1, c.Y, c.Color}
	}

	// check each placed block…
	for _, pc := range g.placedCells {
		// against each future position
		for _, np := range nextPositions {
			if pc.Y == np.Y && pc.X == np.X {
				return
			}
		}
	}

	// Safe to move
	b.x1--
	b.x2--
	b.x3--
	b.x4--
}

func (b *Block) MoveRight(g *Game) {
	// Don’t go off the right edge (assuming width is 10)
	if b.x1 == 9 || b.x2 == 9 || b.x3 == 9 || b.x4 == 9 {
		return
	}

	// 2) collision with placed blocks?
	// build the “would-be” positions of current block
	nextPositions := make([]Cell, 4)
	for i, c := range b.Cells() {
		nextPositions[i] = Cell{c.X + 1, c.Y, c.Color}
	}

	// check each placed block…
	// …and each cell of that block
	for _, pc := range g.placedCells {
		// against each future position
		for _, np := range nextPositions {
			if pc.Y == np.Y && pc.X == np.X {
				return
			}
		}
	}

	// Safe to move
	b.x1++
	b.x2++
	b.x3++
	b.x4++
}

// give Block a Cells() method
func (b *Block) Cells() []Cell {
	return []Cell{
		{b.x1, b.y1, b.blockColor},
		{b.x2, b.y2, b.blockColor},
		{b.x3, b.y3, b.blockColor},
		{b.x4, b.y4, b.blockColor},
	}
}

func (b *Block) MoveDown(g *Game) {
	// 1) bottom‐of‐field check
	for _, c := range b.Cells() {
		if c.Y == 19 {
			g.saveCurrentBlock()
			g.currentBlock = g.nextBlock
			g.nextBlock = CreateBlock(GetRandomBlockType(), g)
			return
		}
	}

	// 2) collision with placed blocks?
	// build the “would-be” positions of current block
	nextPositions := make([]Cell, 4)
	for i, c := range b.Cells() {
		nextPositions[i] = Cell{c.X, c.Y + 1, c.Color}
	}

	for _, pc := range g.placedCells {
		// against each future position
		for _, np := range nextPositions {
			if pc.Y == np.Y && pc.X == np.X {
				g.saveCurrentBlock()
				g.currentBlock = g.nextBlock
				g.nextBlock = CreateBlock(GetRandomBlockType(), g)
				return
			}
		}
	}

	// 3) no collision, so actually move down
	b.y1++
	b.y2++
	b.y3++
	b.y4++
}

func (b *Block) Rotate() {
	switch b.blockType {
	case O:
		return
	case L:
		rotateL(b)
	case I:
		return
	case J:
		return
	case T:
		return
	case S:
		return
	case Z:
		return
	}
}

func rotateL(b *Block) {
	// increment block position
	if b.blockPosition == 3 {
		b.blockPosition = 0
	} else {
		b.blockPosition++
	}

	// update cell coordinates

	switch b.blockPosition {
	case 0:
		b.x1 += 1
		b.y1 -= 2
		b.y2 -= 1
		b.x3 -= 1
		b.x4 -= 1
		b.y4 += 1
	case 1:
		b.x1 += 1
		b.y1 += 1
		b.x3 -= 1
		b.y3 -= 1
		b.x4 -= 2
	case 2:
		b.x1 -= 1
		b.y1 += 1
		b.x3 += 1
		b.y3 -= 1
		b.y4 -= 2
	case 3:
		b.x1 -= 1
		b.y2 += 1
		b.x3 += 1
		b.y3 += 2
		b.x4 += 2
		b.y4 += 1
	}
}
