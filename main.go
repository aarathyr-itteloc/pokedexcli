package main

import (
	"time"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		client:   pokeapi.NewClient(5 * time.Minute),
		pokedex:  make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
