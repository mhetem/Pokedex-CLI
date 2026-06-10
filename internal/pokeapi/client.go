package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/mhetem/pokedex/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	Cache      *pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		Cache: pokecache.NewCache(5 * time.Second),
	}
}

func (c *Client) ListLocations(pageURL *string) (LocationListResponse, error) {
	url := "https://pokeapi.co/api/v2/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	value, ok := c.Cache.Get(url)
	if ok {
		list := LocationListResponse{}
		err := json.Unmarshal(value, &list)
		if err != nil {
			return LocationListResponse{}, err
		}
		return list, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationListResponse{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationListResponse{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationListResponse{}, err
	}
	c.Cache.Add(url, body)
	list := LocationListResponse{}
	err = json.Unmarshal(body, &list)
	if err != nil {
		return LocationListResponse{}, err
	}
	return list, nil

}
