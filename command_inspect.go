package main

import (
	"errors"
	"fmt"
)

func commandInspect(conf *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Enter name of pokemon to inspect \n")
	}

	name := args[0]

	val, ok := conf.caughtPokemon[name]
	if !ok {
		fmt.Printf("you have not caught that pokemon")
	} else {
		fmt.Printf("Name : %s \n", val.Name)
		fmt.Printf("Height : %d \n", val.Height)
		fmt.Printf("Weight : %d \n", val.Weight)

		fmt.Println("Stats : ")
		fmt.Printf("-hp : %d\n", val.Stats[0].BaseStat)
		fmt.Printf("-attack : %d\n", val.Stats[1].BaseStat)
		fmt.Printf("-defence : %d\n", val.Stats[2].BaseStat)
		fmt.Printf("-special-attack : %d\n", val.Stats[3].BaseStat)
		fmt.Printf("-special-defence : %d\n", val.Stats[4].BaseStat)
		fmt.Printf("-speed : %d\n", val.Stats[5].BaseStat)

		fmt.Println("Types : ")
		for i := 0; i < len(val.Types); i++ {
			fmt.Printf("- %s \n", val.Types[i].Type.Name)
		}
		return nil

	}
	return nil
}
