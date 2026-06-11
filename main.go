package main

import (
	"time"

	"github.com/mhetem/pokedex/internal/pokeapi"
)

func main() {
	client := pokeapi.NewClient(30 * time.Second)
	c := &config{
		pokeapiClient: client,
		next:          nil,
		previous:      nil,
		pokedex:       make(map[string]pokeapi.Pokemon),
	}
	startRepl(c)

}
