package pokedexcli

type Locations struct {
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
}

type LocationArea struct {
	EncounterMethodRates []EncounterMethodRate `json:"encounter_method_rates"`
	GameIndex            int                   `json:"game_index"`
	ID                   int                   `json:"id"`
	Location             NamedAPIResource      `json:"location"`
	Name                 string                `json:"name"`
	Names                []Name                `json:"names"`
	PokemonEncounters    []PokemonEncounter    `json:"pokemon_encounters"`
}

// Encounter methods (like old-rod, surf, etc.)
type EncounterMethodRate struct {
	EncounterMethod NamedAPIResource       `json:"encounter_method"`
	VersionDetails  []EncounterVersionRate `json:"version_details"`
}

// Version and rate info under encounter methods
type EncounterVersionRate struct {
	Rate    int              `json:"rate"`
	Version NamedAPIResource `json:"version"`
}

// Generic "name + url" type used across PokéAPI
type NamedAPIResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Names in multiple languages
type Name struct {
	Language NamedAPIResource `json:"language"`
	Name     string           `json:"name"`
}

// Each Pokémon that appears in the area
type PokemonEncounter struct {
	Pokemon        NamedAPIResource          `json:"pokemon"`
	VersionDetails []PokemonEncounterVersion `json:"version_details"`
}

// Per-version encounter information
type PokemonEncounterVersion struct {
	EncounterDetails []EncounterDetail `json:"encounter_details"`
	MaxChance        int               `json:"max_chance"`
	Version          NamedAPIResource  `json:"version"`
}

// Details for each specific encounter type
type EncounterDetail struct {
	Chance          int                `json:"chance"`
	ConditionValues []NamedAPIResource `json:"condition_values"`
	MaxLevel        int                `json:"max_level"`
	Method          NamedAPIResource   `json:"method"`
	MinLevel        int                `json:"min_level"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Attempts       int
	Count          int
	Caught         bool
	Height         int     `json:"height"`
	IsDefault      bool    `json:"is_default"`
	Order          int     `json:"order"`
	Weight         int     `json:"weight"`
	Stats          []Stats `json:"stats"`
	Types          []Types `json:"types"`
}

type Stats struct {
	BaseStat int              `json:"base_stat"`
	Effort   int              `json:"effort"`
	Stat     NamedAPIResource `json:"stat"`
}

type Types struct {
	Slot int              `json:"slot"`
	Type NamedAPIResource `json:"type"`
}
