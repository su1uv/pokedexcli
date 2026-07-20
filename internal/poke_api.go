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
