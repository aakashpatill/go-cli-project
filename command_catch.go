package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(conf *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Enter name of pokemon to catch")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s ...\n", pokemonName)

	pokemon, err := conf.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	res := rand.Intn(pokemon.BaseExperience)

	if res > 40 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)
	fmt.Println("You may now inspect it with the inspect command.")

	conf.caughtPokemon[pokemon.Name] = pokemon
	return nil

}
