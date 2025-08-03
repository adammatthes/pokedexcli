package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"math/rand"
	"log"
	"io"
)

type pokemonResponse struct {
	Abilities []struct {
		Ability struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"ability"`
		IsHidden bool `json:"is_hidden"`
		Slot int `json:"slot"` 
	} `json:"abilities"`
	BaseExperience int `json:"base_experience"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Forms []struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	Height int `json:"height"`
	HeldItems []struct {
		Item struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"item"`
		VersionDetails []struct {
			Rarity int `json:"rarity"`
			Version struct {
				Name string `json:"name"`
				URL string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"held_items"`
	ID int `json:"id"`
	IsDefault bool `json:"is_default"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves []struct {
		Move struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt int `json:"level_learned_at"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL string `json:"url"`
			} `json:"move_learn_method"`
			Order int `json:"order"`
			VersionGroup struct {
				Name string `json:"name"`
				URL string `json:"url"`
			} `json:"version_group"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Name string `json:"name"`
	Order int `json:"order"`
	PastAbilities []struct {
		Abilities []struct {
			Ability any `json:"ability"`
			IsHidden bool `json:"is_hidden"`
			Slot int `json:"slot"`
		} `json:"abilities"`
		Generation struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"generation"`
	} `json:"past_abilites"`
	PastTypes []any `json:"past_types"`
	Species struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"species"`
	Sprites struct {
		BackDefault string `json:"back_default"`
		BackFemale string `json:"back_female"`
		BackShiny string `json:"back_shiny"`
		BackShinyFemale string `json:"back_shiny_female"`
		FrontDefault string `json:"front_default"`
		FrontFemale string `json:"front_female"`
		FrontShiny string `json:"front_shiny"`
		FrontShinyFemale string `json:"front_shiny_female"`
		Other struct {
			DreamWorld struct {
				FrontDefault string `json:"front_default"`
				FrontFemale string `json:"front_female"`
			} `json:"dream_world"`
			Home struct {
				FrontDefault string `json:"front_default"`
				FrontFemale string `json:"front_female"`
				FrontShiny string `json:"front_shiny"`
				FrontShinyFemale string `json:"front_shiny_female"`
			} `json:"home"`
			OfficialArtwork struct {
				FrontDefault string `json:"front_default"`
				FrontShiny string `json:"front_shiny"`
			} `json:"official-artwork"`
			Showdown struct {
				BackDefault string `json:"back_default"`
				BackFemale string `json:"back_female"`
				BackShiny string `json:"back_shiny"`
				BackShinyFemale string `json:"back_shiny_female"`
				FrontDefault string `json:"front_default"`
				FrontFemale string `json:"front_female"`
				FrontShiny string `json:"front_shiny"`
				FrontShinyFemale string `json:"front_shiny_female"`
			} `json:"showdown"`
		} `json:"other"`
		Versions struct {
			GenerationI struct {
				RedBlue struct {
					BackDefault string `json:"back_default"`
					BackGray string `json:"back_gray"`
					BackTransparent string `json:"back_transparent"`
					FrontDefault string `json:"front_default"`
					FrontGray string `json:"front_gray"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"red-blue"`
				Yellow struct {
					BackDefault string `json:"back_default"`
					BackGray string `json:"back_gray"`
					BackTransparent string `json:"back_transparent"`
					FrontDefault string `json:"front_default"`
					FrontGray string `json:"front_gray"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"yellow"`
			} `json:"generation-i"`
			GenerationII struct {
				Crystal struct {
					BackDefault string `json:"back_default"`
					BackShiny string `json:"back_shiny"`
					BackShinyTransparent string `json:"back_shiny_transparent"`
					BackTransparent string `json:"back_transparent"`
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyTransparent string `json:"front_shiny_transparent"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"crystal"`
				Gold struct {
					BackDefault string `json:"back_default"`
					BackShiny string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"gold"`
				Silver struct {
					BackDefault string `json:"back_default"`
					BackShiny string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"silver"`
			} `json:"generation-ii"`
			GenerationIII struct {
				Emerald struct {
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
				} `json:"emerald"`
				FireRedLeafGreen struct {
					BackDefault string `json:"back_default"`
					BackShiny string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
				} `json:"firered-leafgreen"`
				RubySapphire struct {
					BackDefault string `json:"back_default"`
					BackShiny string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny string `json:"front_shiny"`
				} `json:"ruby-sapphire"`
			} `json:"generation-iii"`
			GenerationIV struct {
				DiamondPearl struct {
					BackDefault string `json:"back_default"`
					BackFemale string `json:"back_female"`
					BackShiny string `json:"back_shiny"`
					BackShinyFemale string `json:"back_shiny_female"`
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"diamond-pearl"`
				HeartGoldSoulSilver struct {
					BackDefault string `json:"back_default"`
					BackFemale string `json:"back_female"`
					BackShiny string `json:"back_shiny"`
					BackShinyFemale string `json:"back_shiny_female"`
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"heartgold-soulsilver"`
				Platinum struct {
					BackDefault string `json:"back_default"`
					BackFemale string `json:"back_female"`
					BackShiny string `json:"back_shiny"`
					BackShinyFemale string `json:"back_shiny_female"`
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"platinum"`
			} `json:"generation-iv"`
			GenerationV struct {
				BlackWhite struct {
					Animated struct {
						BackDefault string `json:"back_default"`
						BackFemale string `json:"back_female"`
						BackShiny string `json:"back_shiny"`
						BackShinyFemale string `json:"back_shiny_female"`
						FrontDefault string `json:"front_default"`
						FrontFemale string `json:"front_female"`
						FrontShiny string `json:"front_shiny"`
						FrontShinyFemale string `json:"front_shiny_female"`
					} `json:"animated"`
					BackDefault string `json:"back_default"`
					BackFemale string `json:"back_female"`
					BackShiny string `json:"back_shiny"`
					BackShinyFemale string `json:"back_shiny_female"`
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"black-white"`
			} `json:"generation-v"`
			GenerationVI struct {
				OmegaRubyAlphaSapphire struct {
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"omegaruby-alphasapphire"`
				XY struct {
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"x-y"`
			} `json:"generation-vi"`
			GenerationVII struct {
				Icons struct {
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
				} `json:"icons"`
				UltraSunUltraMoon struct {
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
					FrontShiny string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"ultra-sun-ultra-moon"`
			} `json:"generation-vii"`
			GenerationVIII struct {
				Icons struct {
					FrontDefault string `json:"front_default"`
					FrontFemale string `json:"front_female"`
				} `json:"icons"`
			} `json:"generation-viii"`
		} `json:"versions"`
	} `json:"sprites"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort int `json:"effort"`
		Stat struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

var pokedex = map[string]pokemonResponse{}

func init() {
	pokedex = map[string]pokemonResponse{} 
}

func catchPokemon() (pokemonResponse, bool) {
	
	url := fmt.Sprintf(config.pokemonFormat, config.currentPokemon)
	
	_, ok := pokedex[url]
	if ok {
		fmt.Printf("%s already in pokedex")
		return pokemonResponse{}, false
	}

	response, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}

	result := pokemonResponse{}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return pokemonResponse{}, false
	}

	chanceFactor := result.BaseExperience

	roll := rand.Intn(1000)
	if roll < chanceFactor {
		return pokemonResponse{}, false
	}

	return result, true

}
