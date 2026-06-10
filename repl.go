package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	var result []string
	lower := strings.ToLower(text)
	result = strings.Fields(lower)

	return result
}

func startRepl(c *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := strings.ToLower(scanner.Text())
		words := strings.Fields(text)
		args := words[1:]
		if len(words) == 0 {
			continue
		}
		command, ok := CommandRegistry[words[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(c, args)
		if err != nil {
			fmt.Println(err)
		}
	}
}
