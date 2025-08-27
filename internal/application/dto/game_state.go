package dto

type PlayerDTO struct {
	Name string `json:"name"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

type PokemonDTO struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Level int    `json:"level"`
	HP    int    `json:"hp"`
	MaxHP int    `json:"maxhp"`
	Type  string `json:"type"`
}

type BattleDTO struct {
	Player PokemonDTO `json:"player"`
	Wild   PokemonDTO `json:"wild"`
	Moves  []string   `json:"moves"`
}

type TeamDTO struct {
	Team []PokemonDTO `json:"team"`
	Box  []PokemonDTO `json:"box"`
}

type GameStateDTO struct {
	Player    PlayerDTO              `json:"player"`
	Pokemon   PokemonDTO             `json:"pokemon"`
	Seen      int                    `json:"seen"`
	Caught    int                    `json:"caught"`
	Pokeballs int                    `json:"pokeballs"`
	Potions   int                    `json:"potions"`
	Grass     []map[string]int       `json:"grass"`
	Battle    *BattleDTO             `json:"battle,omitempty"`
	Team      []PokemonDTO           `json:"team"`
}