package pokeapi

import (
	"net/http"
	"time"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokecache"
)

type Client struct {
	cache      *pokecache.Cache
	httpClient http.Client
}

// NewClient creates the client and its cache once; reuse it for every request.
func NewClient(cacheInterval time.Duration) *Client {
	return &Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: 10 * time.Second,
		},
	}
}
