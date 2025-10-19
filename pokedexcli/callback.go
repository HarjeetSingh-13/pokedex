package pokedexcli

import (
	"bytes"
	"math/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func CommandExit(_ string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp(_ string) error {
	fmt.Println("Usage:")
	fmt.Println(CommandUsage[:len(CommandUsage)-1])
	return nil
}

var output Locations
var cache = NewCache(5*time.Minute)
var CatchedPokemons = map[string]Pokemon{}

func CommandMap(_ string) error {
	url := "https://pokeapi.co/api/v2/location-area?limit=20&offset=0"
	if output.Next != "" {
		url = output.Next
	}
	data, err := getApiCall(url)
	if err != nil {
		return err
	}
	err = json.NewDecoder(bytes.NewReader(data)).Decode(&output)
	if err != nil {
		return fmt.Errorf("error decoding the json data")
	}
	for _, v := range output.Results {
		fmt.Println(v.Name)
	}
	return nil
}

func CommandBmap(_ string) error {
	url := "https://pokeapi.co/api/v2/location-area?limit=20&offset=0"
	if output.Previous != "" {
		url = output.Previous
	}
	data, err := getApiCall(url)
	if err != nil {
		return err
	}
	err = json.NewDecoder(bytes.NewReader(data)).Decode(&output)
	if err != nil {
		return fmt.Errorf("error decoding the json data")
	}
	for _, v := range output.Results {
		fmt.Println(v.Name)
	}
	return nil
}

func CommandExplore(location string) error {
	if location == "" {
		return fmt.Errorf("no location value entered")
	}
	fmt.Println("Exploring pastoria-city-area...")
	url := "https://pokeapi.co/api/v2/location-area/"+location
	data, err := getApiCall(url)
	if err != nil {
		return err
	}
	var pokemonData LocationArea
	err = json.NewDecoder(bytes.NewReader(data)).Decode(&pokemonData)
	if err != nil {
		return fmt.Errorf("error decoding the json data")
	}
	fmt.Println("Found Pokemon:")
	for _, v := range pokemonData.PokemonEncounters{
		fmt.Println(" - ",v.Pokemon.Name)
	}
	return nil
}

func CommandCatch(pokemon string) error {
	if pokemon == "" {
		return fmt.Errorf("no pokemon provided")
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	url := "https://pokeapi.co/api/v2/pokemon/"+pokemon
	data, err := getApiCall(url)
	if err != nil {
		return err
	}
	var pokemonDetails Pokemon
	err = json.NewDecoder(bytes.NewReader(data)).Decode(&pokemonDetails)
	if err != nil {
		return err
	}
	pokemonDetails.Attempts += 1
	ok := catchOrNot(pokemonDetails.BaseExperience, pokemonDetails.Attempts)
	if ok {
		pokemonDetails.Caught = true
		pokemonDetails.Count += 1
		fmt.Printf("%s was caught!\n", pokemon)
	} else {
		pokemonDetails.Caught = false
		fmt.Printf("%s escaped!\n", pokemon)
	}
	CatchedPokemons[pokemon] = pokemonDetails
	return nil
}

func CommandInspect(pokemon string) error {
	pokemonData, ok := CatchedPokemons[pokemon]
	if !ok || !pokemonData.Caught {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Println("Name: ", pokemonData.Name)
	fmt.Println("Height: ", pokemonData.Height)
	fmt.Println("Weight: ", pokemonData.Weight)
	fmt.Println("Stats:")
	for _, v := range pokemonData.Stats {
		fmt.Printf(" -%s: %d\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Println("Types:")
	for _, v := range pokemonData.Types {
		fmt.Printf(" -%s\n", v.Type.Name)
	}
	return nil
}

func CommandPokedex(_ string) error {
	fmt.Println("Your Pokedex:")
	for _, v := range CatchedPokemons {
		if v.Caught {
			fmt.Println(" - ", v.Name)
		}
	}
	return nil
}

func getApiCall(url string) ([]byte, error) {
	body, ok := cache.Get(url)
	if ok {
		return body, nil
	}
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	body, err = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	cache.Add(url, body)
	return body, nil
}

func catchOrNot(exp , attempts int) bool {
	exp = max(1, exp - attempts*75)
	r1 := rand.New(rand.NewSource(time.Now().UnixNano()))
	a := r1.Intn(exp)
	r2 := rand.New(rand.NewSource(time.Now().UnixNano()+1220))
	b := r2.Intn(exp)
	return a == b
}
