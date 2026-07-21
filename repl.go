package main

import (
	"fmt"
	"math/rand"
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
	callback    func(*config, []string) error
}

var supportedCommands map[string]cliCommand
var pokedex map[string]internal.PokemonInfo

func registerCommands() {
	pokedex = make(map[string]internal.PokemonInfo)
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
		"explore": {
			name:        "explore",
			description: "Displays the names of the pokemons found in the given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon to adds them to your Pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "It takes a name of a Pokemon and prints the name, height, weight, stats and type(s) of the Pokemon",
			callback:    commandInspect,
		},
	}
}

func commandExit(cfg *config, params []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, params []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n")
	for _, cmd := range supportedCommands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(cfg *config, params []string) error {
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

func commandMapb(cfg *config, params []string) error {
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

func commandExplore(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("error <area_name> is needed")
	}
	fullUrl := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%v", params[0])
	locationAreaInfo, err := internal.GetLocationAreaInfo(fullUrl, cfg.cache)
	if err != nil {
		return fmt.Errorf("error getting the location-area info: %w", err)
	}

	for _, v := range locationAreaInfo.PokemonEncounters {
		fmt.Printf("- %v\n", v.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("error <pokemon> is needed")
	}
	fullUrl := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%v/", params[0])
	pokemonInfo, err := internal.GetPokemonInfo(fullUrl, cfg.cache)
	if err != nil {
		return fmt.Errorf("error getting the pokemon info: %w", err)
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemonInfo.Name)
	chance := rand.Intn(10)
	if chance == 0 {
		fmt.Printf("%v escaped!\n", pokemonInfo.Name)
		return nil
	}
	if pokemonInfo.BaseExperience%chance == 0 {
		fmt.Printf("%v was caught!\n", pokemonInfo.Name)
		pokedex[pokemonInfo.Name] = pokemonInfo
		return nil
	}
	fmt.Printf("%v escaped!\n", pokemonInfo.Name)

	return nil
}

func commandInspect(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("error <pokemon> is needed")
	}
	pokemon, ok := pokedex[params[0]]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range pokemon.Stats {
		fmt.Printf("\t- %v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf("\t- %v\n", pokemonType.Type.Name)
	}

	return nil
}

func cleanInput(txt string) []string {

	return strings.Fields(strings.ToLower(txt))
}
