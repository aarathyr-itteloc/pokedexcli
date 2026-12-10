package main

import (
	"fmt"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

func printLocations(url string, cfg *config) error {
	data, err := cfg.client.ListLocations(url)
	if err != nil {
		return err
	}

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	cfg.Next = ""
	if data.Next != nil {
		cfg.Next = *data.Next
	}
	cfg.Previous = ""
	if data.Previous != nil {
		cfg.Previous = *data.Previous
	}
	return nil
}

func commandMap(cfg *config, args ...string) error {
	url := pokeapi.LocationAreaURL
	if cfg.Next != "" {
		url = cfg.Next
	}
	return printLocations(url, cfg)
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return printLocations(cfg.Previous, cfg)
}
