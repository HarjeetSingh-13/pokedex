package pokedexcli

type CliCommand struct {
	Name        string
	Description string
	Callback    func(data string) error
}

var Commands = map[string]CliCommand{
	"exit": {
		Name:        "exit",
		Description: "Exit the Pokedex",
		Callback:    CommandExit,
	},
	"help": {
		Name:        "help",
		Description: "Displays a help message",
		Callback:    CommandHelp,
	},
	"map": {
		Name:        "map",
		Description: "Displays list of 20 location areas in the Pokemon world",
		Callback:    CommandMap,
	},
	"bmap": {
		Name:        "bmap",
		Description: "Displays previous list of locations or new locations if no request was made earlier",
		Callback:    CommandBmap,
	},
	"explore": {
		Name:        "explore",
		Description: "Displays list of all the Pokémon in area",
		Callback:    CommandExplore,
	},
	"catch": {
		Name:        "catch",
		Description: "Catch the pokemon",
		Callback:    CommandCatch,
	},
	"inspect": {
		Name:        "inspect",
		Description: "Get info about caught pokemons",
		Callback:    CommandInspect,
	},
	"pokedex": {
		Name:        "pokedex",
		Description: "Get list of all the caught pokemons",
		Callback:    CommandPokedex,
	},
}
