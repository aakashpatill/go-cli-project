package main

import ("fmt")

func commandPokedex(conf *config, args ...string) error {
	// if len(args) != 1 {
	// 	return errors.New("Add valid text")
	// }
	fmt.Printf("Your Pokedex: \n")
	val := conf.caughtPokemon
	if len(val) >= 1 {
		for _, v := range val {
			fmt.Printf("\t -%s \n", v.Name)
		}
	} else {
		fmt.Printf("Catch a pokenmon first!!")
	}
	return nil
}