package main

import (
	"errors"
	"fmt"
)

func commandHelp(cfg *config, args ...string) error {
	if len(args) != 0 {
		return errors.New("invalid command")
	}
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range cfg.commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}
