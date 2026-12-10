package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("usage: inspect <pokemon_name>")
	}

	pokemon, ok := cfg.pokedex[args[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	printPokemon(os.Stdout, pokemon)
	return nil
}

func printPokemon(w io.Writer, p pokeapi.Pokemon) {
	fmt.Fprintf(w, "Name: %s\n", p.Name)
	fmt.Fprintf(w, "Height: %d\n", p.Height)
	fmt.Fprintf(w, "Weight: %d\n", p.Weight)
	fmt.Fprintln(w, "Stats:")
	for _, s := range p.Stats {
		fmt.Fprintf(w, "  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Fprintln(w, "Types:")
	for _, t := range p.Types {
		fmt.Fprintf(w, "  - %s\n", t.Type.Name)
	}
}
