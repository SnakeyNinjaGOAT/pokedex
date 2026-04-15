package main

import (
	"fmt"
	"math/rand"
	"os"
)

type cliCommand struct {
	name        string
	description string
	config      *config

	callback func(args []string) error
}

type config struct {
	Next     string
	Previous string
}

func commandHelp(args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, command := range commands {
		fmt.Printf("%s: %s", command.name, command.description)
		fmt.Println()
	}
	return nil
}

func hasArgs(args []string) bool {
	return len(args) > 0
}

func commandMap(args []string) error {

	locationAreas, err := GetAreas()

	if err != nil {
		return err
	}
	printAreas(locationAreas)
	return nil
}

func commandMapB(args []string) error {
	locationAreas, err := GetPreviousAreas()
	if err != nil {
		return err
	}
	printAreas(locationAreas)
	return nil

}

func printAreas(locations []LocationArea) {
	for _, location := range locations {
		fmt.Println(location.Name)
	}
}

func commandExplore(args []string) error {

	if !hasArgs(args) {
		return fmt.Errorf("This command requires a <location> argument")
	}

	pokeEncounters, err := GetPokemonEncounters(args[0])

	if err != nil {
		return err
	}

	for _, encounter := range pokeEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(args []string) error {
	if !hasArgs(args) {
		return noArgsError("catch")
	}

	pokemon, err := GetPokemon(args[0])
	fmt.Println(pokemon.Name)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	caught := isCaught(pokemon)

	if caught {
		pokeDex[pokemon.Name] = pokemon
		fmt.Printf("Caught %s!!!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("Failed to catch %s", pokemon.Name)
	return nil
}

func isCaught(pokemon Pokemon) bool {
	targetSize := float64(pokemon.Height + pokemon.Weight)
	baseExperience := float64(pokemon.BaseExperience)

	catchRate := 0.0

	if baseExperience > targetSize {

		catchRate = (1.0 / (baseExperience / targetSize))
	} else if baseExperience < targetSize {

		catchRate = (1.0 / (targetSize / baseExperience))
	} else {

		catchRate = 0.5
	}

	if catchRate < .1 {
		catchRate = 0.3
	} else if catchRate > .95 {
		catchRate = 0.9
	}

	randomNum := rand.Float64()

	return randomNum <= catchRate

}

func commandInspect(args []string) error {
	if !hasArgs(args) {
		return noArgsError("inspect")
	}

	pokemon, found := pokeDex[args[0]]

	if found {
		printStats(pokemon)
		return nil
	}

	fmt.Println("you have not caught that pokemon\n")
	return nil
}

func printStats(pokemon Pokemon) {
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("ID: %d\n", pokemon.Id)
	fmt.Printf("Height: %d dm\n", pokemon.Height)
	fmt.Printf("Weight: %d hg\n", pokemon.Weight)
	fmt.Printf("Base Experience: %d\n", pokemon.BaseExperience)
	fmt.Printf("Is Default: %t\n", pokemon.IsDefault)

	// Types
	fmt.Println("\nTypes:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	// Abilities
	fmt.Println("\nAbilities:")
	for _, ability := range pokemon.Abilities {
		hidden := ""
		if ability.IsHidden {
			hidden = " (hidden)"
		}
		fmt.Printf("  - %s%s\n", ability.Ability.Name, hidden)
	}

	// Stats
	fmt.Println("\nStats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  %s: %d (effort: %d)\n", stat.Stat.Name, stat.BaseStat, stat.Effort)
	}

	if len(pokemon.Forms) > 0 {
		fmt.Println("\nForms:")
		for _, form := range pokemon.Forms {
			fmt.Printf("  - %s\n", form.Name)
		}
	}

	// Species
	fmt.Printf("\nSpecies: %s\n", pokemon.Species.Name)

	fmt.Println()
}

func commandPokedex(args []string) error {
	fmt.Println("Your Pokedex:")
	for name, _ := range pokeDex {
		fmt.Printf("\t - %s\n", name)
	}
	return nil
}

func commandExit(args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	fmt.Println("Current Cache: ")
	cache.PrintContents()
	os.Exit(0)
	return nil
}

func noArgsError(command string) error {
	return fmt.Errorf("The %s command requires an argument")
}

var commands map[string]cliCommand

func initCommands() {
	mapConfig := &config{}
	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			config:      nil,
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 locations areas of the Pokemon world",
			config:      mapConfig,

			callback: commandMap,
		},
		"mapb": {
			name:        "map",
			description: "Displays the previous 20 location ares of the Pokemon world",
			config:      mapConfig,

			callback: commandMapB,
		},
		"explore": {
			name:        "explore <location>",
			description: "Displays all pokemon in a given location",
			config:      &config{},
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon name>",
			description: "Attempt to catch a pokemon with a given name",
			config:      nil,
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon name>",
			description: "Displays the stats of a pokemon in the pokedex, this pokemon has to have been caught",
			config:      nil,
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "displays all pokemon currently in the pokedex",
			config:      nil,
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			config:      nil,
			callback:    commandExit,
		},
	}
}
