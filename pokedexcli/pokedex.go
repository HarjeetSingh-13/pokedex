package pokedexcli

import (
	"strings"
)

var CommandUsage string

func Usage() {
	var temp strings.Builder
	for _, v := range Commands {
		temp.Write([]byte(v.Name))
		temp.Write([]byte(": "))
		temp.Write([]byte(v.Description))
		temp.Write([]byte("\n"))
	}
	CommandUsage = temp.String()
}

func CleanInput(text string) []string {
	lower := strings.ToLower(text)
	output := strings.Fields(lower)
	return output
}
