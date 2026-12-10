package pokeapi

import (
	"fmt"
	"net/url"
)

const LocationAreaURL = "https://pokeapi.co/api/v2/location-area/"

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaResponse struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Location `json:"results"`
}

type PokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"pokemon"`
}

type LocationArea struct {
	Name              string             `json:"name"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

func (c *Client) ListLocations(pageURL string) (LocationAreaResponse, error) {
	var data LocationAreaResponse
	if err := c.getJSON(pageURL, &data); err != nil {
		return LocationAreaResponse{}, err
	}
	return data, nil
}

func (c *Client) GetLocationArea(name string) (LocationArea, error) {
	endpoint := LocationAreaURL + url.PathEscape(name)

	var area LocationArea
	if err := c.getJSON(endpoint, &area); err != nil {
		return LocationArea{}, fmt.Errorf("could not explore %q: %w", name, err)
	}
	return area, nil
}
