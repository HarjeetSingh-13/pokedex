package pokedexcli

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
	input    string
	expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input : "Charmander Bulbasaur          PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},	
		},
	}
	for _, c := range cases {
	actual := CleanInput(c.input)
	if len(actual) != len(c.expected){
		t.Errorf("Invalid length input for %s, expected: %+v, acutal: %+v", c.input, c.expected, actual)
		return
	}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Invalid output received for %s, expected: %+v, acutal: %+v", c.input, c.expected, actual)
				return
			}
		}
	}
}