package rog

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const basePath = "/Users/tiagocastroorbite/Tiago/Python/2026-files/room_gen/configs"

type Config struct {
	WorldGridLength [2]int `yaml:"WorldGridLength"`
}

type Prefabs struct {
	Rooms     []Room     `json:"rooms"`
	Creatures []Creature `json:"creatures"`
}

func LoadConfig() (Config, error) {
	var path = fmt.Sprintf("%s/config.yaml", basePath)
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var configuration Config
	err = yaml.Unmarshal(data, &configuration)
	if err != nil {
		return Config{}, err
	}
	return configuration, nil
}

func LoadPrefabs() (Prefabs, error) {
	var path = fmt.Sprintf("%s/prefabs.json", basePath)
	var data, err = os.ReadFile(path)
	if err != nil {
		return Prefabs{}, err
	}

	var prefabs Prefabs
	err = json.Unmarshal(data, &prefabs)
	if err != nil {
		return Prefabs{}, err
	}
	return prefabs, nil
}
