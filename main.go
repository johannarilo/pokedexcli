package main

import (
	"time"

	"github.com/johannarilo/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	pokePokedex := pokeapi.NewPokedex()
	cfg := &config{
		commands:       getCommands(),
		pokeapiClient:  pokeClient,
		pokeapiPokedex: pokePokedex,
	}
	startRepl(cfg)
}
