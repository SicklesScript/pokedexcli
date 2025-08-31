package main

import (
	"github.com/sicklesscript/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Count    int         `json:"count"`
	Next     string      `json:"next"`
	Previous string      `json:"previous"`
	Results  []locations `json:"results"`
	cache    pokecache.Cache
	Args     []string
	Pokedex  map[string]pokemonData
}

type locations struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type pokemonEncounters struct {
	PokemonEncounters []pokemon `json:"pokemon_encounters"`
}

type pokemon struct {
	Pokemon pokemonList `json:"pokemon"`
}

type pokemonList struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type pokemonData struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
}
