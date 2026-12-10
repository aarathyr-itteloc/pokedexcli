package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// catchThreshold sets the difficulty: the chance of a catch is
// catchThreshold / baseExperience, capped at 100%.
const catchThreshold = 50

// caught reports whether a roll in [0, baseExp) is a successful catch.
// Higher base experience means a smaller share of rolls succeed.
func caught(roll int) bool {
	return roll < catchThreshold
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("usage: catch <pokemon_name>")
	}
	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := cfg.client.GetPokemon(name)
	if err != nil {
		return err
	}

	// Intn panics if its argument is <= 0, and some Pokemon have no base experience.
	baseExp := max(pokemon.BaseExperience, 1)

	if !caught(rand.Intn(baseExp)) {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)
	fmt.Println("You may now inspect it with the inspect command.")
	cfg.pokedex[pokemon.Name] = pokemon
	return nil
}
