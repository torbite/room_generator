package rog

var parser = map[int]string{
	0: " ",
	1: "H",
	2: "C",
}

const filler = " "
const lineFiller = "-"

func GetRowPrettyString(rowVal []int) string {

	var finalString = ""
	for index, item := range rowVal {
		var prettyItem, ok = parser[item]
		if !ok {
			prettyItem = parser[0]
		}
		finalString += prettyItem

		var nextItem int
		if index+1 >= len(rowVal) {
			nextItem = 1
		} else {
			nextItem = rowVal[index+1]
		}

		if nextItem != 0 && item != 0 {
			finalString += lineFiller
		} else {
			finalString += filler
		}
	}
	return finalString
}
