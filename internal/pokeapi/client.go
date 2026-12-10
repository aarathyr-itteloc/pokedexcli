package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokecache"
)

type Client struct {
	cache      *pokecache.Cache
	httpClient http.Client
}

func NewClient(cacheInterval time.Duration) *Client {
	return &Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// getJSON fills dst from the cache if the URL is there, otherwise from the
// network. Bytes are cached only after the request and decoding both succeed.
func (c *Client) getJSON(url string, dst any) error {
	if cached, ok := c.cache.Get(url); ok {
		return json.Unmarshal(cached, dst)
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode > 299 {
		return fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return err
	}

	c.cache.Add(url, body)
	return nil
}
