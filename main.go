package main

import (
	"github.com/torbite/room_generator/rog"
	"fmt"
)

func handleErr(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// fmt.Println("a")
	config, err := rog.LoadConfig()
	handleErr(err)

	prefabs, err := rog.LoadPrefabs()
	handleErr(err)

	fmt.Println(config.WorldGridLength)
	for _, room := range prefabs.Rooms {
		fmt.Println("ROOM: ", room.Name)
		room.RenderRoom()
		fmt.Println()
	}

	fmt.Println()
	fmt.Println()
	fmt.Println()

	var world = rog.World{}
	world.GenerateWorld(config.WorldGridLength)
}
