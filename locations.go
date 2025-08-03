package main

import (
	"net/http"
	"log"
	"io"
	"encoding/json"
	"fmt"
)


type apiResponse struct {
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"results"`
}

type specificLocation struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID int `json:"id"`
	Location struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"location"`
	Name string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL string  `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance int `json:"chance"`
				ConditionValues []struct {
					Name string `json:"name"`
					URL string `json:"url"`
				} `json:"condition_values"`
				MaxLevel int `json:"max_level"`
				Method struct {
					Name string `json:"name"`
					URL string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version struct {
				Name string `json:"name"`
				URL string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type configurations struct {
	Next string
	Previous string
	Format string
	idFormat string
	pokemonFormat string
	currentIdSearch string
	currentPokemon string
	CurrentOffset int
}

var config configurations

func getPokeLoc() apiResponse {
	var body []byte

	url := fmt.Sprintf(config.Format, config.CurrentOffset)

	cacheData, ok := cache.Get(url)

	if !ok {
		response, err := http.Get(url)
		if err != nil {
			log.Fatal(err)
		}

		body, err = io.ReadAll(response.Body)
		defer response.Body.Close()
		if response.StatusCode > 299 {
			log.Fatalf("Error code: %d Status: %s", response.StatusCode, body)
		}
		if err != nil {
			log.Fatal(err)
		}
		cache.Add(url, body)
	} else {
		body = cacheData
	}
	
	locationData := apiResponse{}
	err := json.Unmarshal(body, &locationData)
	if err != nil {
		return locationData
	}

	return locationData
	
}

func findByName() (specificLocation) {
	var body []byte

	url := config.currentIdSearch
	cacheData, ok := cache.Get(url)
	if !ok {
		response, err := http.Get(url)
		if err != nil {
			log.Fatal(err)
		}
		body, err = io.ReadAll(response.Body)
		if response.StatusCode > 299 {
			log.Fatalf("Error code: %d Status: %s", response.StatusCode, body)
		}
		if err != nil {
			log.Fatal(err)
		}
		cache.Add(url, body)
	} else {
		body = cacheData
	}

	locationData := specificLocation{}
	err := json.Unmarshal(body, &locationData)
	if err != nil {
		log.Fatal(err)
	}

	return locationData
}

func updateConfig(modifier int) {
	config.Previous = fmt.Sprintf(config.Format, config.CurrentOffset)
	config.CurrentOffset += modifier
	config.Next = fmt.Sprintf(config.Format, config.CurrentOffset)
}

func setIdSearch(location string) {
	config.currentIdSearch = fmt.Sprintf(config.idFormat, location)
}

func setPokemon(pokemon string) {
	config.currentPokemon = pokemon
}

func getCurrentOffset() int {
	return config.CurrentOffset
}

func init() {
	config = configurations {
		Next: "",
		Previous: "",
		Format: "https://pokeapi.co/api/v2/location-area/?offset=%d&limit=20",
		idFormat: "https://pokeapi.co/api/v2/location-area/%s",
		pokemonFormat: "https://pokeapi.co/api/v2/pokemon/%s",
		currentPokemon: "",
		currentIdSearch: "",
		CurrentOffset: 0}
	
	config.Next = fmt.Sprintf(config.Format, config.CurrentOffset + 20)
	config.Previous = fmt.Sprintf(config.Format, config.CurrentOffset)
}
