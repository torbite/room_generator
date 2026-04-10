package rog

type Creature struct {
	Name    string  `json:"name"`
	MaxLife int     `json:"maxLife"`
	Body    [][]int `json:"body"`
	Position [2]int
}
