package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	pokecache "pokedexcli/internal"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(args []string) error
}

type locationAreasBatch struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []locationArea `json:"results"`
}

type locationArea struct {
	Name              string              `json:"name"`
	PokemonEncounters []pokemonEncounters `json:"pokemon_encounters"`
	// ID   int    `json:"id"`  // Uncomment if needed
}

type pokemonEncounters struct {
	Pokemon pokemon `json:"pokemon"`
}

type pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

var cliCommands map[string]cliCommand
var mapAreasBatch locationAreasBatch = locationAreasBatch{}
var cache = pokecache.NewCache(time.Duration(5) * time.Second)
var pokedex = map[string]pokemon{}

func init() {
	cliCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Display pokemon within this area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect catched pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Watch Pokedex",
			callback:    commandPokedex,
		},
	}
}

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			text := scanner.Text()
			words := cleanInput(text)

			if len(words) == 0 {
				continue
			}

			commandName := strings.ToLower(words[0])
			args := []string{}
			if len(words) > 1 {
				args = words[1:]
			}

			command, exists := cliCommands[commandName]
			if !exists {
				fmt.Println("Unknown Command")
				continue
			}

			err := command.callback(args)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}

		}
	}
}

func commandExit(args []string) error {
	var err error
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("Error occurred while closing")
		}
	}()
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return err
}

func commandHelp(args []string) error {
	var err error
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, v := range cliCommands {
		fmt.Printf("%s: %s\n", v.name, v.description)
	}
	return err
}

func commandMap(args []string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if mapAreasBatch.Next != "" {
		url = mapAreasBatch.Next
	}

	body, ok := cache.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Failed loading pokemon map")
		}
		body, err = io.ReadAll(res.Body)
		cache.Add(url, body)
		defer res.Body.Close()
		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		}
		if err != nil {
			return fmt.Errorf("%v", err)
		}
	}

	//fmt.Printf("%s", string(body))

	err := json.Unmarshal(body, &mapAreasBatch)
	if err != nil {
		return fmt.Errorf("failed to unmarshal mapArea byte %v", body)
	}
	fmt.Printf("%v\n", mapAreasBatch)
	for m := range mapAreasBatch.Results {

		fmt.Printf("%s\n", mapAreasBatch.Results[m].Name)
	}

	return nil
}

func commandMapb(args []string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if mapAreasBatch.Previous != "" {
		url = mapAreasBatch.Previous
	}

	if mapAreasBatch.Previous == "" {
		return fmt.Errorf("you're on the first page")
	}

	body, ok := cache.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Failed loading pokemon map")
		}
		body, err = io.ReadAll(res.Body)
		cache.Add(url, body)
		defer res.Body.Close()
		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		}
		if err != nil {
			return fmt.Errorf("%v", err)
		}
	}
	//fmt.Printf("%s", string(body))

	err := json.Unmarshal(body, &mapAreasBatch)
	if err != nil {
		return fmt.Errorf("failed to unmarshal mapArea byte %v", body)
	}
	fmt.Printf("%v\n", mapAreasBatch)
	for m := range mapAreasBatch.Results {

		fmt.Printf("%s\n", mapAreasBatch.Results[m].Name)
	}
	return nil
}

func commandExplore(args []string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + args[0]

	body, ok := cache.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Failed loading pokemon map")
		}
		body, err = io.ReadAll(res.Body)
		cache.Add(url, body)
		defer res.Body.Close()
		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		}
		if err != nil {
			return fmt.Errorf("%v", err)
		}
	}
	//fmt.Printf("%s", string(body))

	var locArea locationArea

	err := json.Unmarshal(body, &locArea)
	if err != nil {
		return fmt.Errorf("failed to unmarshal mapArea byte %v", body)
	}
	//fmt.Printf("%v\n", locArea)
	fmt.Println("Found Pokemon:")
	for m := range locArea.PokemonEncounters {

		fmt.Printf(" - %s\n", locArea.PokemonEncounters[m].Pokemon.Name)
	}
	return nil
}

func commandCatch(args []string) error {

	url := "https://pokeapi.co/api/v2/pokemon/" + args[0]

	body, ok := cache.Get(url)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Failed loading pokemon map")
		}
		body, err = io.ReadAll(res.Body)
		cache.Add(url, body)
		defer res.Body.Close()
		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		}
		if err != nil {
			return fmt.Errorf("%v", err)
		}
	}
	//fmt.Printf("%s", string(body))

	var pok pokemon

	err := json.Unmarshal(body, &pok)
	if err != nil {
		return fmt.Errorf("failed to unmarshal mapArea byte %v", body)
	}
	//fmt.Printf("%v\n", locArea)
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	baseCatchRate := 100.0
	catchRate := baseCatchRate / (1.0 + float64(pok.BaseExperience)/100.0)
	roll := rand.Float64() * 100.0

	catched := roll <= catchRate

	if catched {
		fmt.Printf("%s was caught!\n", pok.Name)
		pokedex[args[0]] = pok
	} else {
		fmt.Printf("%s escaped!\n", pok.Name)
	}

	return nil
}

func commandInspect(args []string) error {
	pok, ok := pokedex[args[0]]

	if !ok {
		fmt.Println("you have not caught the pokemon")
	} else {
		fmt.Printf("Name: %s\n", pok.Name)
		fmt.Printf("BaseExperience: %d\n", pok.BaseExperience)
	}
	return nil
}

func commandPokedex(args []string) error {
	fmt.Println("Your Pokedex:")
	for _, v := range pokedex {
		fmt.Printf(" - %s\n", v.Name)
	}
	return nil
}

func cleanInput(text string) []string {
	result := []string{}

	result = strings.Fields(text)
	return result
}
