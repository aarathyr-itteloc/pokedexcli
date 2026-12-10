package main

import (
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

func commandPokedex(cfg *config, args ...string) error {
	printPokedex(os.Stdout, cfg.pokedex)
	return nil
}

func printPokedex(w io.Writer, pokedex map[string]pokeapi.Pokemon) {
	if len(pokedex) == 0 {
		fmt.Fprintln(w, "Your Pokedex is empty. Use catch <pokemon_name> to add one.")
		return
	}

	// L'ordine di iterazione di una map in Go è casuale: si ordinano
	// i nomi per avere sempre lo stesso output.
	names := make([]string, 0, len(pokedex))
	for name := range pokedex {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Fprintln(w, "Your Pokedex:")
	for _, name := range names {
		fmt.Fprintf(w, " - %s\n", name)
	}
}
