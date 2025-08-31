package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

func commandHelp(con *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, value := range getCommands() {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}
	return nil
}

func commandExit(con *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func cleanInput(text string) []string {
	words := strings.Fields(text)
	cleanedWords := make([]string, 0)
	for _, word := range words {
		cleanedWords = append(cleanedWords, strings.ToLower(word))
	}
	return cleanedWords
}

func commandMap(con *config) error {
	var resp *http.Response
	var err error
	var url string

	if con.Next == "" && con.Previous == "" {
		url = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	} else {
		url = con.Next
	}

	data, ok := con.cache.Get(url)
	if ok {
		err := json.Unmarshal(data, con)
		if err != nil {
			return err
		}
		for i := 0; i < len(con.Results); i++ {
			fmt.Printf("%s\n", con.Results[i].Name)
		}
		return nil
	}

	if con.Next == "" && con.Previous == "" {
		resp, err = http.Get(url)
		if err != nil {
			return err
		}
	} else {
		resp, err = http.Get(con.Next)
		if err != nil {
			return err
		}
	}

	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	con.cache.Add(url, data)

	err = json.Unmarshal(data, con)
	if err != nil {
		return err
	}

	for i := 0; i < len(con.Results); i++ {
		fmt.Printf("%s\n", con.Results[i].Name)
	}
	return nil
}

func commandMapb(con *config) error {
	var resp *http.Response
	var err error

	data, ok := con.cache.Get(con.Previous)
	if ok {
		err := json.Unmarshal(data, con)
		if err != nil {
			return err
		}
		for i := 0; i < len(con.Results); i++ {
			fmt.Printf("%s\n", con.Results[i].Name)
		}
		return nil
	}

	if con.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		resp, err = http.Get(con.Previous)
		if err != nil {
			return err
		}
	}

	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	con.cache.Add(con.Previous, data)

	err = json.Unmarshal(data, con)
	if err != nil {
		return err
	}

	for i := 0; i < len(con.Results); i++ {
		fmt.Printf("%s\n", con.Results[i].Name)
	}
	return nil
}

func commandExplore(con *config) error {
	if len(con.Args) < 2 {
		fmt.Println("usage: explore <location>")
		return nil
	}
	location := con.Args[1]

	var resp *http.Response
	var err error
	fullUrl := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", location)
	pokeData := pokemonEncounters{}

	data, ok := con.cache.Get(fullUrl)
	if ok {
		err := json.Unmarshal(data, &pokeData)
		if err != nil {
			return err
		}
		fmt.Printf("Exploring %s...\n", location)
		fmt.Println("Found Pokemon:")
		for i := 0; i < len(pokeData.PokemonEncounters); i++ {
			fmt.Printf(" - %s\n", pokeData.PokemonEncounters[i].Pokemon.Name)
		}
		return nil
	}
	resp, err = http.Get(fullUrl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	con.cache.Add(fullUrl, data)

	err = json.Unmarshal(data, &pokeData)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", location)
	fmt.Println("Found Pokemon:")
	for i := 0; i < len(pokeData.PokemonEncounters); i++ {
		fmt.Printf(" - %s\n", pokeData.PokemonEncounters[i].Pokemon.Name)
	}
	return nil
}

func commandCatch(con *config) error {
	if len(con.Args) < 2 {
		fmt.Println("usage: catch <pokemon>")
		return nil
	}

	pokemon := strings.ToLower(con.Args[1])
	var resp *http.Response
	var err error

	if _, ok := con.Pokedex[pokemon]; ok {
		fmt.Printf("%s is already in your Pokedex!\n", pokemon)
		return nil
	}
	fullUrl := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemon)
	pokeData := pokemonData{}

	resp, err = http.Get(fullUrl)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Could not find Pokemon %s\n", pokemon)
		return nil
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &pokeData)
	if err != nil {
		return err
	}

	baseXp := pokeData.BaseExperience
	const maxCatch = 100
	const difficultyFactor = 3
	chance := maxCatch - (baseXp / difficultyFactor)
	if chance < 5 {
		chance = 5
	}
	if chance > 95 {
		chance = 95
	}
	roll := rand.Intn(100) + 1

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	if roll <= chance {
		fmt.Printf("%s was caught!\n", pokemon)
		fmt.Println("You may now inspect it with the inspect command.")
		con.Pokedex[pokemon] = pokeData
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
	return nil
}

func commandInspect(con *config) error {
	if len(con.Args) < 2 {
		fmt.Println("usage: inspect <pokemon>")
		return nil
	}
	pokemon := strings.ToLower(con.Args[1])
	data, ok := con.Pokedex[pokemon]
	if !ok {
		fmt.Printf("%s has not been caught\n", pokemon)
		return nil
	}

	fmt.Printf(" - Name: %s\n", data.Name)
	fmt.Printf(" - Height: %d\n", data.Height)
	fmt.Printf(" - Weight: %d\n", data.Weight)
	fmt.Printf(" - BaseXP: %d\n", data.BaseExperience)

	return nil
}

func commandPokedex(con *config) error {
	if len(con.Pokedex) == 0 {
		fmt.Println("Your Pokedex is empty!")
		return nil
	}

	for key := range con.Pokedex {
		fmt.Printf(" - %s\n", key)
	}
	return nil
}
