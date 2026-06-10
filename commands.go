package main

import (
	"fmt"
	"os"

	"github.com/mhetem/pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	next          *string
	previous      *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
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
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	msg := "Welcome to the Pokedex!\nUsage:\n\n"
	for _, value := range CommandRegistry {
		desc := fmt.Sprintf("%s: %s\n", value.name, value.description)
		msg = msg + desc
	}
	fmt.Println(msg)

	return nil
}

func commandMap(c *config) error {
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

func commandMapBack(c *config) error {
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
