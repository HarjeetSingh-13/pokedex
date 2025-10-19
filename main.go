package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/HarjeetSingh-13/pokedex/pokedexcli"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to the Pokedex!")
	pokedexcli.Usage()
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := pokedexcli.CleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}
		command := input[0]
		if val, ok := pokedexcli.Commands[command]; ok {
			var err error
			if len(input)>1 {
				err = val.Callback(input[1])
			} else{
				err = val.Callback("")
			}
			if err != nil {
				// fmt.Println(err)
				fmt.Println("Error getting the output.")
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
