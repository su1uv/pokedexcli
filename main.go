package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/su1uv/pokedexcli/internal"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	registerCommands()

	config := config{
		next:     "",
		previous: "",
		cache:    internal.NewCache(5 * time.Second),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		if err := scanner.Err(); err != nil {
			fmt.Printf("something went wrong: %s\n", err.Error())
		}

		cleanedUserInput := cleanInput(userInput)
		userCommand := cleanedUserInput[0]

		command, ok := supportedCommands[userCommand]
		if ok {
			if err := command.callback(&config, cleanedUserInput[1:]); err != nil {
				fmt.Printf("something went wrong: %s\n", err.Error())
			}
		} else {
			fmt.Print("Unknown command\n")
		}
	}

}
