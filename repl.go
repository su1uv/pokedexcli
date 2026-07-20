package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/su1uv/pokedexcli/internal"
)

type config struct {
	next     string
	previous string
	cache    *internal.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

var supportedCommands map[string]cliCommand

func registerCommands() {
	supportedCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 location areas",
			callback:    commandMapb,
		},
	}
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n")
	for _, cmd := range supportedCommands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if cfg.next != "" {
		url = cfg.next
	}

	locations, err := internal.GetLocations(url, cfg.cache)
	if err != nil {
		return fmt.Errorf("error getting the locations: %w", err)
	}
	cfg.next = *locations.Next
	cfg.previous = ""
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.previous == "" {
		return fmt.Errorf("you are on the first page")
	}
	locations, err := internal.GetLocations(cfg.previous, cfg.cache)
	if err != nil {
		return fmt.Errorf("error getting the locations: %w", err)
	}
	cfg.next = *locations.Next
	cfg.previous = ""
	if locations.Previous != nil {
		cfg.previous = *locations.Previous
	}

	for _, location := range locations.Results {
		fmt.Println((location.Name))
	}

	return nil
}

func cleanInput(txt string) []string {

	return strings.Fields(strings.ToLower(txt))
}
