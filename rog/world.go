package rog

import (
	"fmt"
	"math"
	"math/rand"
)

type WorldGrid [][]int

type World struct {
	Rooms                 []Room
	PlayerInitialPosition Position
	WorldGrid             WorldGrid
}

// --------------------------- utils ---------------------------------- //

// ------------------------- world functions ---------------------------- //

func (worldGrid WorldGrid) renderGrid() {
	fmt.Println()
	maxW := 1
	for _, row := range worldGrid {
		for _, v := range row {
			if w := len(fmt.Sprintf("%d", v)); w > maxW {
				maxW = w
			}
		}
	}
	for _, row := range worldGrid {
		for i, v := range row {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%*d", maxW, v)
		}
		fmt.Println()
	}
	fmt.Println()
}

func (worldGrid WorldGrid) getPosValue(pos Position) int {
	return worldGrid[pos[1]][pos[0]]
}

func (worldGrid *WorldGrid) setPosition(posToChange Position, valueToChangeTo int) {
	(*worldGrid)[posToChange[1]][posToChange[0]] = valueToChangeTo
}

func (world *World) GenerateWorld(worldGridSize Position) {
	var sizeX = worldGridSize[0]
	var sizeY = worldGridSize[1]

	var midx int
	// var lastylayer int
	midx = int(math.Floor(float64(sizeX) / 2))
	// lastylayer = sizeY - 1

	var initialPosition = Position{
		midx, 0,
	}

	(*world).PlayerInitialPosition = initialPosition

	var worldGrid WorldGrid = [][]int{}
	for y := 0; y < sizeY; y++ {
		var Row []int = []int{}
		for x := 0; x < sizeX; x++ {
			Row = append(Row, 0)
		}
		worldGrid = append(worldGrid, Row)
	}

	worldGrid.renderGrid()
	worldGrid.setPosition(initialPosition, 1)

	var currentGridPos Position = initialPosition

	var CorrectSplit []Position = currentGridPos.GetValidWorldSurroundingPositions(worldGrid, worldGridSize)

	for i := 2; ; i++ {
		CorrectSplit = currentGridPos.GetValidWorldSurroundingPositions(worldGrid, worldGridSize)

		fmt.Println(CorrectSplit)
		if len(CorrectSplit) <= 0 {
			break
		}

		var possiblePathsToFollow int = 3

		if len(CorrectSplit) < possiblePathsToFollow {
			possiblePathsToFollow = len(CorrectSplit)
		}

		// var openings = rand.Intn(possiblePathsToFollow)

		var randomChoice Position = CorrectSplit[rand.Intn(len(CorrectSplit))]
		worldGrid.setPosition(randomChoice, i)
		currentGridPos = randomChoice
	}
	worldGrid.renderGrid()
}
