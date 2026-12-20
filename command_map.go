package main

import (
	"fmt"

	"github.com/johannarilo/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config) error {
	url := ""
	if cfg.Next != nil {
		url = *cfg.Next
	}

	locationAreas, err := pokeapi.GetLocationArea(url)

	if err != nil {
		return err
	}

	cfg.Next = locationAreas.Next
	cfg.Previous = locationAreas.Previous

	for _, res := range locationAreas.Results {
		fmt.Println(res.Name)
	}
	return nil
}

func commandMapBack(cfg *config) error {

	url := ""
	if cfg.Previous != nil {
		url = *cfg.Previous
	} else {
		fmt.Println("you're on the first page")
		return nil
	}

	locationAreas, err := pokeapi.GetLocationArea(url)

	if err != nil {
		return err
	}

	cfg.Next = locationAreas.Next
	cfg.Previous = locationAreas.Previous

	for _, res := range locationAreas.Results {
		fmt.Println(res.Name)
	}

	return nil
}
