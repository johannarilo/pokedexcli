package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type LocationArea struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

const baseUrl = "https://pokeapi.co/api/v2/location-area/"

func GetLocationArea(url string) (LocationArea, error) {
	fullUrl := baseUrl
	if url != "" {
		fullUrl = url
	}
	res, err := http.Get(fullUrl)
	if err != nil {
		return LocationArea{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationArea{}, err
	}

	var locationArea LocationArea

	if err := json.Unmarshal(data, &locationArea); err != nil {
		return LocationArea{}, err
	}

	return locationArea, nil

}
