package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationsPayload struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaInfo struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func GetLocations(url string, c *Cache) (LocationsPayload, error) {
	cached, ok := c.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return LocationsPayload{}, fmt.Errorf("error getting a response: %w", err)
		}
		if res.StatusCode > 299 {
			return LocationsPayload{}, fmt.Errorf("error status code is not successfull: %d", res.StatusCode)
		}

		body, err := io.ReadAll(res.Body)
		if err != nil {
			return LocationsPayload{}, fmt.Errorf("error reading the body content: %w", err)
		}
		defer res.Body.Close()
		defer c.Add(url, body)
		cached = body
		fmt.Println("GET REQUEST!")
	} else {
		fmt.Println("CACHED!")
	}

	var locationsPayload LocationsPayload
	if err := json.Unmarshal(cached, &locationsPayload); err != nil {
		return LocationsPayload{}, fmt.Errorf("error unmarshalling respose body: %w", err)
	}

	return locationsPayload, nil
}

func GetLocationAreaInfo(url string, c *Cache) (LocationAreaInfo, error) {
	cached, ok := c.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return LocationAreaInfo{}, fmt.Errorf("error getting response: %w", err)
		}
		if res.StatusCode > 299 {
			return LocationAreaInfo{}, fmt.Errorf("error status code is no successfull: %w", err)
		}

		body, err := io.ReadAll(res.Body)
		if err != nil {
			return LocationAreaInfo{}, fmt.Errorf("error reading the body content: %w", err)
		}
		defer res.Body.Close()
		defer c.Add(url, body)
		cached = body
	}

	var locationAreaInfo LocationAreaInfo
	if err := json.Unmarshal(cached, &locationAreaInfo); err != nil {
		return LocationAreaInfo{}, fmt.Errorf("error unmarshalling response body: %w", err)
	}

	return locationAreaInfo, nil

}
