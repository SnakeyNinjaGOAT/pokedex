package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var baseURL = "https://pokeapi.co/api/v2/"
var locationURL = baseURL + "location-area"
var pokemonURL = baseURL + "pokemon"

func GetAreas() ([]LocationArea, error) {

	command := commands["map"]
	finalURL := locationURL + "?offset=0&limit=20"
	if command.config != nil && command.config.Next != "" {
		finalURL = command.config.Next
	}

	locationResponse, err := GetLocationAreaResponse(finalURL)
	if err != nil {
		return []LocationArea{}, err
	}

	command.config.Next = locationResponse.Next
	command.config.Previous = locationResponse.Previous

	commands["map"] = command

	return locationResponse.Results, nil

}

func GetPokemonEncounters(location string) ([]PokemonEncounter, error) {
	finalURL := locationURL + "/" + location
	fmt.Println("URL: " + finalURL)
	if cachedData, found := cache.Get(finalURL); found {
		var locationArea LocationArea
		if err := json.Unmarshal(cachedData, &locationArea); err != nil {
			return []PokemonEncounter{}, err
		}
		return locationArea.PokemonEncounters, nil
	}

	req, err := http.NewRequest("GET", finalURL, nil)
	if err != nil {
		return []PokemonEncounter{}, err
	}
	client := http.Client{}

	res, err := client.Do(req)

	if err != nil {
		return []PokemonEncounter{}, err
	}

	if status, err := GetStatus(res); status != 2 || err != nil {
		return []PokemonEncounter{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return []PokemonEncounter{}, err
	}

	var locationArea LocationArea
	err = json.Unmarshal(body, &locationArea)
	if err != nil {
		return []PokemonEncounter{}, err
	}

	cache.Add(finalURL, body)

	return locationArea.PokemonEncounters, nil
}

func GetLocationAreaResponse(url string) (LocationAreaResponse, error) {

	if cachedData, found := cache.Get(url); found {

		var locationResponse LocationAreaResponse
		if err := json.Unmarshal(cachedData, &locationResponse); err != nil {
			return LocationAreaResponse{}, err
		}
		return locationResponse, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	client := http.Client{}

	res, err := client.Do(req)

	if err != nil {
		return LocationAreaResponse{}, err
	}

	if status, err := GetStatus(res); status != 2 || err != nil {
		return LocationAreaResponse{}, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	var locationResponse LocationAreaResponse
	err = json.Unmarshal(body, &locationResponse)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	cache.Add(url, body)

	return locationResponse, nil
}

func GetPreviousAreas() ([]LocationArea, error) {
	command := commands["mapb"]
	finalURL := locationURL

	if command.config != nil && command.config.Previous == "" {

		location, err := GetLocationAreaResponse(finalURL)
		if err != nil {
			return []LocationArea{}, err
		}

		areaCount := location.Count
		finalURL = GenerateLocationURL(areaCount)
	} else {
		finalURL = command.config.Previous
	}

	location, err := GetLocationAreaResponse(finalURL)
	if err != nil {
		return []LocationArea{}, err
	}

	command.config.Next = location.Next
	command.config.Previous = location.Previous

	commands["mapb"] = command

	return location.Results, nil

}

func GenerateLocationURL(count int) string {
	offset := count - (count % 20)
	return fmt.Sprintf("%s/?offset=%v&limit=20", locationURL, offset)
}

func GetPokemon(pokemonName string) (Pokemon, error) {
	finalURL := pokemonURL + "/" + pokemonName

	if cachedData, found := cache.Get(finalURL); found {
		var pokemon Pokemon
		err := json.Unmarshal(cachedData, &pokemon)
		if err != nil {
			return Pokemon{}, err
		}

		return pokemon, nil
	}
	req, err := http.NewRequest("GET", finalURL, nil)

	if err != nil {
		return Pokemon{}, err
	}

	client := http.Client{}
	res, err := client.Do(req)

	if err != nil {
		return Pokemon{}, err
	}

	body, err := io.ReadAll(res.Body)

	if err != nil {
		return Pokemon{}, err
	}

	var pokemon Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}

func GetStatus(res *http.Response) (int, error) {
	if res.StatusCode >= 100 && res.StatusCode < 200 {
		return 1, nil
	} else if res.StatusCode >= 200 && res.StatusCode < 300 {
		return 2, nil
	} else if res.StatusCode >= 300 && res.StatusCode < 400 {
		return 3, nil
	} else if res.StatusCode >= 400 && res.StatusCode < 500 {
		return 4, fmt.Errorf("Bad request %v: %s", res.StatusCode, res.Status)
	} else if res.StatusCode >= 500 && res.StatusCode < 600 {
		return 5, fmt.Errorf("Internal Server Error %v: %s", res.StatusCode, res.Status)
	} else {
		return -1, fmt.Errorf("Unknown response code %v: %s", res.StatusCode, res.Status)
	}
}
