package main

import (
	"fmt"
	"math/rand"
	"os"

	"github.com/mhetem/pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	next          *string
	previous      *string
	pokedex       map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

var CommandRegistry = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
}

func init() {
	CommandRegistry["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	}
	CommandRegistry["map"] = cliCommand{
		name:        "map",
		description: "Displays the name of locations",
		callback:    commandMap,
	}
	CommandRegistry["mapb"] = cliCommand{
		name:        "mapb",
		description: "Displays the name os previous locations",
		callback:    commandMapBack,
	}
	CommandRegistry["explore"] = cliCommand{
		name:        "explore",
		description: "Show pokemons on the location",
		callback:    commandExplore,
	}
	CommandRegistry["catch"] = cliCommand{
		name:        "catch",
		description: "Try to catch a pokemon!",
		callback:    commandCatch,
	}
	CommandRegistry["inspect"] = cliCommand{
		name:        "inspect",
		description: "Inspect any caught pokemon",
		callback:    commandInspect,
	}
	CommandRegistry["pokedex"] = cliCommand{
		name:        "pokedex",
		description: "Check all the pokemon you have captured",
		callback:    commandPokedex,
	}
}

func commandExit(c *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, args []string) error {
	msg := "Welcome to the Pokedex!\nUsage:\n\n"
	for _, value := range CommandRegistry {
		desc := fmt.Sprintf("%s: %s\n", value.name, value.description)
		msg = msg + desc
	}
	fmt.Println(msg)

	return nil
}

func commandMap(c *config, args []string) error {
	resp, err := c.pokeapiClient.ListLocations(c.next)
	if err != nil {
		return err
	}
	for _, location := range resp.Results {
		fmt.Println(location.Name)
	}
	c.previous = resp.Previous
	c.next = resp.Next
	return nil
}

func commandMapBack(c *config, args []string) error {
	if c.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	resp, err := c.pokeapiClient.ListLocations(c.previous)
	if err != nil {
		return err
	}
	for _, location := range resp.Results {
		fmt.Println(location.Name)
	}
	c.previous = resp.Previous
	c.next = resp.Next
	return nil
}

func commandExplore(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("argument not typed")
	}

	areaName := args[0]
	resp, err := c.pokeapiClient.GetLocationArea(areaName)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\nFound Pokemon:\n", areaName)
	for _, pokemon := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("No pokemon typed")
	}
	pokemon := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	data, err := c.pokeapiClient.GetPokemonByName(pokemon)
	if err != nil {
		return err
	}
	difficulty := data.BaseExperience
	roll := rand.Intn(difficulty + 100)

	if roll > difficulty {
		fmt.Printf("%s was caught!\n", pokemon)
		fmt.Println("You may now inspect it with the inspect command.")
		c.pokedex[data.Name] = data
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}

	return nil
}

func commandInspect(c *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("No pokemon typed")
	}
	pokemon, ok := c.pokedex[args[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("-%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, tp := range pokemon.Types {
		fmt.Printf("-%s\n", tp.Type.Name)
	}

	return nil
}

func commandPokedex(c *config, args []string) error {
	fmt.Println("Your Pokedex:")
	for pokemon, _ := range c.pokedex {
		fmt.Printf(" - %s\n", pokemon)
	}

	return nil
}
