package rog

type Position [2]int

var surroundingOffsets []Position = []Position{
	// {1, 1},
	{1, 0},
	// {1, -1},
	{0, 1},
	// {0, 0},
	{0, -1},
	// {-1, 1},
	{-1, 0},
	// {-1, -1},
}

func (pos Position) GetSurroundingPositions() []Position {
	var offsets []Position
	for _, off := range surroundingOffsets {
		offsets = append(offsets, Position{pos[0] + off[0], pos[1] + off[1]})
	}
	return offsets
}

func (pos Position) IsValidGridPosition(worldGridLength [2]int) bool {
	if pos[0] >= 0 && pos[0] < worldGridLength[0] && pos[1] >= 0 && pos[1] < worldGridLength[1] {
		return true
	}
	return false
}

func (pos Position) GetValidGridSurroundingPositions(worldGridLength [2]int) []Position {
	var offsets []Position
	for _, off := range surroundingOffsets {
		var new_pos Position = Position{pos[0] + off[0], pos[1] + off[1]}
		if new_pos.IsValidGridPosition(worldGridLength) {
			offsets = append(offsets, new_pos)
		}
	}
	return offsets
}

func (pos Position) GetValidWorldSurroundingPositions(worldGrid WorldGrid, worldGridLength [2]int) []Position {
	var PossibleOffsets []Position = pos.GetValidGridSurroundingPositions(worldGridLength)
	var CorrectSplit []Position
	for _, p := range PossibleOffsets {
		if worldGrid.getPosValue(p) == 0 {
			CorrectSplit = append(CorrectSplit, p)
		}
	}
	return CorrectSplit
}
