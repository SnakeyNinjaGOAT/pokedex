package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/SnakeyNinjaGOAT/pokedexcli/internal/pokecache"
)

var cache *pokecache.Cache
var pokeDex map[string]Pokemon

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	initCommands()
	cache = pokecache.NewCache(10 * time.Second)
	pokeDex = make(map[string]Pokemon)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()

		cleanedText := cleanInput(text)

		firstWord := cleanedText[0]

		command, ok := commands[firstWord]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if len(cleanedText) > 1 {
			command.callback(cleanedText[1:])
		} else {

			command.callback(cleanedText)
		}

		fmt.Println()
	}
}
