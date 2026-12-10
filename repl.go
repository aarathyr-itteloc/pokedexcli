package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

type config struct {
	commands map[string]cliCommand
	client   *pokeapi.Client
	pokedex  map[string]pokeapi.Pokemon
	Next     string
	Previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
			description: "Display a list o locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display a list o locations, previous page",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "List the Pokemon in a location area: explore <area_name>",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch a Pokemon: catch <pokemon_name>",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Show details of a caught Pokemon: inspect <pokemon_name>",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List the Pokemon you have caught",
			callback:    commandPokedex,
		},
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.commands[words[0]]
		if !ok {
			fmt.Println("Unknown command, use 'help' to get a list of commands")
			continue
		}

		args := words[1:]
		if err := command.callback(cfg, args...); err != nil {
			fmt.Println(err)
		}

	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "errore di lettura dell'input:", err)
	}
}
