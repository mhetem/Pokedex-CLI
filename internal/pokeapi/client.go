package pokeapi

import (
	"encoding/json"
	"fmt"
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

func (c *Client) GetLocationArea(arg string) (LocationAreaDetail, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + arg

	value, ok := c.Cache.Get(url)
	if ok {
		area := LocationAreaDetail{}
		err := json.Unmarshal(value, &area)
		if err != nil {
			return LocationAreaDetail{}, err
		}
		return area, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	defer res.Body.Close()

	if res.StatusCode > 299 {
		return LocationAreaDetail{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	c.Cache.Add(url, body)
	area := LocationAreaDetail{}
	err = json.Unmarshal(body, &area)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	return area, nil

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

func (c *Client) GetPokemonByName(arg string) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + arg
	value, ok := c.Cache.Get(url)
	if ok {
		var poke Pokemon
		err := json.Unmarshal(value, &poke)
		if err != nil {
			return Pokemon{}, err
		}
		return poke, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}

	defer res.Body.Close()

	if res.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}
	c.Cache.Add(url, body)
	poke := Pokemon{}
	err = json.Unmarshal(body, &poke)
	if err != nil {
		return Pokemon{}, err
	}
	return poke, nil
}
