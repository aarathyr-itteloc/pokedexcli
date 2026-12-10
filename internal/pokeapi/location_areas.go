package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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

func (c *Client) ListLocations(url string) (LocationAreaResponse, error) {
	var data LocationAreaResponse

	// 1. Cache hit: decode the cached bytes, no HTTP request.
	if cached, ok := c.cache.Get(url); ok {
		log.Printf("[DEBUG] cache hit: %s", url) // TEMPORARY
		if err := json.Unmarshal(cached, &data); err != nil {
			return LocationAreaResponse{}, err
		}
		return data, nil
	}

	// 2. Cache miss: fetch from the network.
	log.Printf("[DEBUG] network request: %s", url) // TEMPORARY
	res, err := c.httpClient.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode > 299 {
		return LocationAreaResponse{}, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return LocationAreaResponse{}, err
	}

	// 3. Only now, after the request and decoding both succeeded, cache the bytes.
	c.cache.Add(url, body)
	return data, nil
}
